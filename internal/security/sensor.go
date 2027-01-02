package security

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// How the sensor stream reads (docs/contracts/security-sensor.md §5). It follows inserted_at, so an event that waited in a sensor's
// queue for days is found like any other. A row can become visible a moment after its inserted_at; the overlaps cover that, and reading
// a row twice changes nothing.
const (
	sensorInterval     = 10 * time.Second
	sensorIdleInterval = time.Minute // of an organization without a sensor: only its host identities are looked at
	sensorOverlap      = 20 * time.Second
	sensorWideEvery    = time.Minute
	sensorWideOverlap  = 10 * time.Minute
	sensorPage         = 5000
	sensorFilePage     = 40 // reports hold up to thousands of files
	sensorMaxPages     = 10
	// sensorGapWait is how long a file report waits for the one before it.
	sensorGapWait = 30 * time.Second
	// sensorSeen bounds the ids of handled events kept in memory, which only saves work.
	sensorSeen = 100_000
)

// SensorRow is one row of security_events.
type SensorRow struct {
	InsertedAt time.Time
	At         time.Time
	HostID     string
	HostName   string
	EventID    string
	Kind       string
	Detail     string
}

// SensorPosition is a place in the order of Events; the zero value is the start. It orders rows stored together by the host's clock: after an outage a whole queue can arrive at one instant.
type SensorPosition struct {
	InsertedAt time.Time
	HostID     string
	At         time.Time
	EventID    string
}

// SensorReader reads the events of the security sensors of one tenant.
type SensorReader interface {
	// Events returns up to limit rows stored in [from, to) after the position, in a total order. files selects file reports, otherwise
	// all other kinds.
	Events(ctx context.Context, tenantID string, files bool, from, to time.Time, after SensorPosition, limit int) ([]SensorRow, error)
}

// ClickHouseSensor reads security_events through the tenant-scoped query layer.
type ClickHouseSensor struct{ DB *query.DB }

// Events implements SensorReader.
func (c ClickHouseSensor) Events(ctx context.Context, tenantID string, files bool, from, to time.Time, after SensorPosition, limit int) ([]SensorRow, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	op := "!="
	if files {
		op = "="
	}
	q := sc.From(query.SecurityEvents).Columns("toUnixTimestamp64Milli(inserted_at) AS ins", "toUnixTimestamp64Nano(timestamp) AS ts",
		"host_id AS hid", "host_name AS hname", "event_id AS eid", "kind AS k", "detail AS d").
		Where("inserted_at >= fromUnixTimestamp64Milli({t_from:Int64}) AND inserted_at < fromUnixTimestamp64Milli({t_to:Int64})").
		Param("t_from", from.UnixMilli()).Param("t_to", to.UnixMilli()).
		Where("kind "+op+" {files:String}").Param("files", sensorevent.KindFiles)
	if !after.InsertedAt.IsZero() {
		q.Where("(toUnixTimestamp64Milli(inserted_at), host_id, toUnixTimestamp64Nano(timestamp), event_id) > ({after_ms:Int64}, {after_host:String}, {after_ts:Int64}, {after_id:String})").
			Param("after_ms", after.InsertedAt.UnixMilli()).Param("after_host", after.HostID).Param("after_ts", after.At.UnixNano()).Param("after_id", after.EventID)
	}
	rows, err := sc.Query(ctx, q.OrderBy("ins", "hid", "ts", "eid").Limit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SensorRow
	for rows.Next() {
		var (
			r       SensorRow
			ins, ts int64
		)
		if err := rows.Scan(&ins, &ts, &r.HostID, &r.HostName, &r.EventID, &r.Kind, &r.Detail); err != nil {
			return nil, err
		}
		r.InsertedAt, r.At = time.UnixMilli(ins).UTC(), time.Unix(0, ts).UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}

// seenSet remembers the newest ids in two generations.
type seenSet struct {
	mu       sync.Mutex
	cur, old map[string]struct{}
}

func (s *seenSet) has(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, a := s.cur[id]
	_, b := s.old[id]
	return a || b
}

func (s *seenSet) add(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		if s.cur == nil || len(s.cur) >= sensorSeen/2 {
			s.old, s.cur = s.cur, make(map[string]struct{})
		}
		s.cur[id] = struct{}{}
	}
}

// RunSensorOnce handles the sensor streams that are due and returns how many there were.
func (e *Engine) RunSensorOnce(ctx context.Context) (int, error) {
	due, err := e.store.claimSensorStreams(ctx, e.o.Instance, streamsAtOnce)
	if err != nil {
		return 0, err
	}
	var wg sync.WaitGroup
	for _, st := range due {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), runTimeout)
			defer cancel()
			next := st
			err := e.runSensor(rctx, st, &next)
			msg, result := "", "ok"
			if err != nil {
				msg, result = err.Error(), "error"
				e.o.Log.Warn("security sensor events not evaluated", "org_id", st.OrgID, "err", err)
			}
			wait := sensorIdleInterval
			if st.Sensors {
				wait = sensorInterval
			}
			if next.Behind && err == nil {
				wait = 0
			}
			fctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer stop()
			if err := e.store.finishSensorStream(fctx, e.o.Instance, &next, wait, Clean(msg, 2000)); err != nil {
				result = "lease_lost"
				e.o.Log.Warn("cannot record security sensor evaluation", "org_id", st.OrgID, "err", err)
			}
			e.cSensorRuns.WithLabelValues(result).Inc()
		}()
	}
	wg.Wait()
	return len(due), nil
}

func (e *Engine) runSensor(ctx context.Context, st sensorStream, next *sensorStream) error {
	rules, err := e.store.sensorRules(ctx, st.OrgID)
	if err != nil {
		return err
	}
	run := &sensorRun{e: e, st: &st, rules: rules, now: e.o.Now().UTC(), setuid: map[string]map[string]bool{}}
	// Silence and identity do not depend on what ClickHouse answers, so they come first.
	if err := run.hostStates(ctx); err != nil {
		return fmt.Errorf("host states: %w", err)
	}
	if err := run.signIns(ctx); err != nil {
		return fmt.Errorf("sign-ins: %w", err)
	}
	if err := run.checkStates(ctx); err != nil {
		return fmt.Errorf("custom checks: %w", err)
	}
	// Reported at the end, so that it does not hold up the sensors' events.
	vulns := run.exploitedPackages(ctx)
	if vulns != nil {
		vulns = fmt.Errorf("exploited packages: %w", vulns)
	}
	if err := run.operatingSystems(ctx); err != nil {
		vulns = errors.Join(vulns, fmt.Errorf("operating systems: %w", err))
	}
	if err := run.noChannel(ctx); err != nil {
		vulns = errors.Join(vulns, fmt.Errorf("channels: %w", err))
	}
	if err := run.newPorts(ctx); err != nil {
		vulns = errors.Join(vulns, fmt.Errorf("listening ports: %w", err))
	}
	if st.Sensors {
		if err := run.systemLogs(ctx); err != nil {
			vulns = errors.Join(vulns, err)
		}
	}
	vulns = errors.Join(vulns, run.exploitedLibraries(ctx), run.containerImages(ctx), run.exposure(ctx)) // exploited.go, images.go, exposure.go
	if e.o.Sensor == nil || !st.Sensors {
		return errors.Join(vulns, run.programOrigin(ctx)) // containers need no sensor
	}
	if run.outbound, err = e.store.outboundPolicy(ctx, st.OrgID); err != nil {
		return err
	}
	if run.outbound.learnedCounts {
		if run.outbound.learned, err = e.learnedOutbound(ctx, st.OrgID, run.outbound.learning, run.now); err != nil {
			return err
		}
		if run.outbound.fresh, err = e.store.freshDestinations(ctx, st.OrgID, run.now, run.outbound); err != nil {
			return err
		}
	}
	if run.inbound, err = e.store.inboundPolicy(ctx, st.OrgID); err != nil {
		return err
	}
	from := st.Cursor.Add(-sensorOverlap)
	switch {
	case st.Cursor.IsZero():
		from = run.now.Add(-24 * time.Hour) // the first sensor of the organization has just been noticed
	case run.now.Sub(st.LastWide) >= sensorWideEvery:
		from, next.LastWide = st.Cursor.Add(-sensorWideOverlap), run.now
	}
	to := run.now.Add(time.Second) // clocks of the database and this process differ a little
	reached := to
	// File reports first: whether a setuid program is known depends on them.
	for _, files := range []bool{true, false} {
		at, err := run.read(ctx, files, from, to)
		if err != nil {
			return err
		}
		if at.Before(reached) {
			reached = at
		}
	}
	next.Cursor = later(reached, st.Cursor)
	if run.waitFrom.IsZero() {
		next.Behind = reached.Before(to)
	} else if run.waitFrom.Before(next.Cursor) {
		next.Cursor = run.waitFrom // a report waits for the one before it; read it again
	}
	if next.Cursor.After(run.now) {
		next.Cursor = run.now
	}
	return errors.Join(vulns, run.programOrigin(ctx))
}

// sensorRun is one evaluation of an organization's sensor events.
type sensorRun struct {
	e        *Engine
	st       *sensorStream
	rules    []*Rule
	now      time.Time
	outbound *outboundPolicy
	inbound  *inboundPolicy
	setuid   map[string]map[string]bool // host -> known setuid programs; nil = the host has not reported them
	waitFrom time.Time
}

func (s *sensorRun) read(ctx context.Context, files bool, from, to time.Time) (time.Time, error) {
	limit := sensorPage
	if files {
		limit = sensorFilePage
	}
	var pos SensorPosition
	for range sensorMaxPages {
		rows, err := s.e.o.Sensor.Events(ctx, s.st.TenantID, files, from, to, pos, limit)
		if err != nil {
			return from, err
		}
		fresh := make([]SensorRow, 0, len(rows))
		for _, r := range rows {
			// PostgreSQL stores no NUL, and an event it refuses would stop the whole organization at that event.
			if s.e.sensorSeen.has(s.st.OrgID+r.EventID) || strings.Contains(r.Detail, `\u0000`) {
				continue
			}
			if r.At.After(s.now) {
				r.At = s.now // a clock that is ahead must not make this the newest word forever
			}
			fresh = append(fresh, r)
		}
		var done []string
		if files {
			done, err = s.fileReports(ctx, fresh)
		} else {
			done, err = s.events(ctx, fresh)
		}
		if err != nil {
			return from, err
		}
		for i := range done {
			done[i] = s.st.OrgID + done[i]
		}
		s.e.sensorSeen.add(done)
		if len(rows) < limit {
			return to, nil
		}
		last := rows[len(rows)-1]
		pos = SensorPosition{InsertedAt: last.InsertedAt, HostID: last.HostID, At: last.At, EventID: last.EventID}
	}
	return pos.InsertedAt, nil
}

func (s *sensorRun) match(e *Event, text string) []Observation {
	var out []Observation
	for _, r := range s.rules {
		if fields, ok := r.matchSensor(e); ok {
			out = append(out, sensorObservation(r, e, fields, text))
		}
	}
	return out
}

// matchSensor is Match for an event of the sensor. An organization's own rule is about TCP, as it was when sensors saw nothing else, unless it asks
// for the protocol.
func (r *Rule) matchSensor(e *Event) (map[string]string, bool) {
	if e.Fields["Protocol"] == sensorevent.ProtocolUDP && !r.Builtin && !testsField(r.match, "Protocol") {
		return nil, false
	}
	return r.Match(e)
}

func (s *sensorRun) observe(ctx context.Context, obs []Observation) error {
	for part := range slices.Chunk(obs, MaxFindingsPerWrite) {
		res, err := s.e.store.Observe(ctx, s.st.OrgID, part)
		if err != nil {
			return err
		}
		s.e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		s.e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	return nil
}

// newEvent makes an event of a row. Every row was signed by its host (0107_security_sensor).
func newEvent(category string, r *SensorRow, fields map[string]string, key ...string) Event {
	h := sha256.Sum256([]byte(strings.Join(append([]string{category, r.HostID, r.EventID}, key...), "\x00")))
	return Event{At: r.At, HostID: r.HostID, HostName: r.HostName, Category: category, Fields: fields, Verified: ptr(true), key: [16]byte(h[:16])}
}

// ---- status, processes, connections ----

func (s *sensorRun) events(ctx context.Context, rows []SensorRow) ([]string, error) {
	var (
		obs      []Observation
		statuses = map[string]sensorStatus{}
		conns    []outboundSeen
		done     []string
	)
	listed, err := s.e.store.listedKind(ctx)
	if err != nil {
		return nil, err
	}
	programs, err := s.newPrograms(ctx, rows)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		r := &rows[i]
		done = append(done, r.EventID)
		switch r.Kind {
		case sensorevent.KindStatus:
			var st sensorevent.Status
			if json.Unmarshal([]byte(r.Detail), &st) != nil {
				continue
			}
			if old, ok := statuses[r.HostID]; !ok || r.At.After(old.At) {
				statuses[r.HostID] = sensorStatus{At: r.At, HostName: r.HostName, Status: st}
			}
			if st.LostRecent > 0 {
				e := newEvent(CategoryHostState, r, map[string]string{"State": StateEventsLost, "Detail": strconv.FormatInt(st.LostRecent, 10)})
				obs = append(obs, s.match(&e, fmt.Sprintf("the sensor dropped %d events before they could be sent (%d since it was installed)", st.LostRecent, st.Lost))...)
			}
		case sensorevent.KindPosture:
			if err := s.postureReport(ctx, r); err != nil {
				return nil, err
			}
		case sensorevent.KindDecoy:
			obs = append(obs, s.decoyObservations(r)...)
		case sensorevent.KindNotice:
			obs = append(obs, s.noticeObservations(r)...)
		case sensorevent.KindAttach:
			obs = append(obs, s.attachObservations(r)...)
		case sensorevent.KindInbound:
			obs = append(obs, s.inboundObservations(r)...)
		case sensorevent.KindPrograms: // origin.go; each in turn, because the next version is judged by what ran before
			if err := s.programs(ctx, r); err != nil {
				return nil, err
			}
		case sensorevent.KindProcess:
			var p sensorevent.Process
			if json.Unmarshal([]byte(r.Detail), &p) != nil {
				continue
			}
			e, text, err := s.processEvent(ctx, r, &p, programs)
			if err != nil {
				return nil, err
			}
			obs = append(obs, s.match(&e, text)...)
		case sensorevent.KindConnection, sensorevent.KindDatagram:
			var c sensorevent.Connection
			if json.Unmarshal([]byte(r.Detail), &c) != nil {
				continue
			}
			e, text, seen, ok := s.connectionEvent(r, &c, listed)
			if !ok {
				continue
			}
			if seen != nil {
				conns = append(conns, *seen)
			}
			obs = append(obs, s.match(&e, text)...)
		}
	}
	if err := s.e.store.saveSensorEvents(ctx, s.st.OrgID, statuses, conns); err != nil {
		return nil, err
	}
	if err := s.observe(ctx, obs); err != nil {
		return nil, err
	}
	// After the findings, as in the log: a crash in between repeats them, which changes nothing.
	return done, s.e.store.saveBaselines(ctx, s.st.OrgID, programs.updates, nil)
}

// processEvent is what a rule sees of a started program, and how the evidence says it.
func (s *sensorRun) processEvent(ctx context.Context, r *SensorRow, p *sensorevent.Process, programs *programsSeen) (Event, string, error) {
	known := ""
	if p.SetUID && !p.Container {
		set, err := s.knownSetuid(ctx, r.HostID)
		if err != nil {
			return Event{}, "", err
		}
		if set != nil {
			known = yes(set[p.Program])
		}
	}
	fields := processFields(p, known)
	fields["NewProgram"] = programs.field(r.EventID)
	e := newEvent(CategoryProcess, r, fields)
	e.context = processContext(p)
	text := orDefault(p.CommandLine, p.Program)
	if p.Count > 1 {
		text += fmt.Sprintf(" (%d times)", p.Count)
	}
	return e, text, nil
}

// connectionEvent is the same for a connection. seen is what the allowlist remembers of it, if anything.
func (s *sensorRun) connectionEvent(r *SensorRow, c *sensorevent.Connection, listed func(string) string) (e Event, text string, seen *outboundSeen, ok bool) {
	protocol := ""
	if r.Kind == sensorevent.KindDatagram {
		protocol = sensorevent.ProtocolUDP
	}
	scope, dest := destination(c.RemoteIP)
	if scope == "" {
		return e, "", nil, false
	}
	tool := sensorevent.Tool(c.Program)
	if scope != ScopeLoopback && c.Program != "" && len(c.Program) <= 512 {
		seen = &outboundSeen{HostID: r.HostID, Program: c.Program, Protocol: protocol, Destination: dest, Port: int(c.RemotePort), Tool: tool, Count: int64(c.Count), At: r.At}
	}
	port := strconv.Itoa(int(c.RemotePort))
	service := portText(protocol, int(c.RemotePort))
	fields := map[string]string{"Image": c.Program, "User": c.User, "DestinationIp": c.RemoteIP, "DestinationPort": port, "DestinationService": service,
		"Protocol":         orDefault(protocol, "tcp"),
		"DestinationScope": scope, "Destination": dest, "Tool": tool, "Container": yes(c.Container),
		"Listed":  listed(c.RemoteIP),
		"Allowed": s.outbound.allowed(r.HostID, c.Program, protocol, scope, c.RemoteIP, int(c.RemotePort), r.At)}
	if fields["Allowed"] == "false" {
		fields["Destination"], fields["DestinationService"] = s.outbound.fold(r.HostID, c.Program, protocol, dest, int(c.RemotePort))
	}
	e = newEvent(CategoryConnection, r, fields)
	e.context = connectionContext(c, service)
	return e, fmt.Sprintf("%s connected to %s", c.Program, netJoin(c.RemoteIP, service)), seen, true
}

// netJoin takes a port as portText writes it.
func netJoin(ip, port string) string {
	if strings.Contains(ip, ":") {
		return "[" + ip + "]:" + port
	}
	return ip + ":" + port
}

func (s *sensorRun) knownSetuid(ctx context.Context, host string) (map[string]bool, error) {
	if set, ok := s.setuid[host]; ok {
		return set, nil
	}
	set, err := s.e.store.filePaths(ctx, s.st.OrgID, host, sensorevent.CategorySUID)
	if err == nil {
		s.setuid[host] = set
	}
	return set, err
}

// ---- files ----

func (s *sensorRun) fileReports(ctx context.Context, rows []SensorRow) ([]string, error) {
	type item struct {
		row *SensorRow
		rep sensorevent.Files
	}
	byHost := map[string][]item{}
	var done []string
	for i := range rows {
		it := item{row: &rows[i]}
		if json.Unmarshal([]byte(rows[i].Detail), &it.rep) != nil || !slices.Contains(sensorevent.Categories, it.rep.Category) {
			done = append(done, rows[i].EventID)
			continue
		}
		byHost[rows[i].HostID] = append(byHost[rows[i].HostID], it)
	}
	for _, host := range sortedKeys(byHost) {
		items := byHost[host]
		slices.SortStableFunc(items, func(a, b item) int {
			// Between sessions the time they were stored decides: the session number is the host's clock, and that can be set back. Those of two
			// sessions that were stored at one instant, as after an outage, have only the number.
			if a.rep.Session != b.rep.Session {
				return cmp.Or(a.row.InsertedAt.Compare(b.row.InsertedAt), cmp.Compare(a.rep.Session, b.rep.Session))
			}
			return cmp.Compare(a.rep.Seq, b.rep.Seq)
		})
		last, err := s.e.store.lastFileReport(ctx, s.st.OrgID, host)
		if err != nil {
			return done, err
		}
		for _, it := range items {
			// The reports of a host are changes on top of each other. A missing one is waited for a little; after that the sensor
			// must have lost it, and it says so itself.
			gap := it.rep.Session == last.Session && it.rep.Seq > last.Seq+1
			if gap && s.now.Sub(it.row.InsertedAt) < sensorGapWait {
				if s.waitFrom.IsZero() || it.row.InsertedAt.Before(s.waitFrom) {
					s.waitFrom = it.row.InsertedAt
				}
				break
			}
			if err := s.fileReport(ctx, it.row, &it.rep); err != nil {
				return done, err
			}
			last = fileHead{Session: it.rep.Session, Seq: it.rep.Seq}
			done = append(done, it.row.EventID)
		}
	}
	return done, nil
}

// fileReport applies one report: findings first, then what is known. A crash in between repeats the findings, which changes nothing.
func (s *sensorRun) fileReport(ctx context.Context, r *SensorRow, rep *sensorevent.Files) error {
	known, apply, err := s.e.store.knownFiles(ctx, s.st.OrgID, r, rep)
	if err != nil || !apply {
		return err
	}
	d := diffFiles(known, rep)
	var obs []Observation
	for _, c := range reportedChanges(&d, rep, known == nil) {
		e := c.event(r, rep.Category)
		obs = append(obs, s.match(&e, c.text())...)
	}
	if err := s.observe(ctx, obs); err != nil {
		return err
	}
	delete(s.setuid, r.HostID)
	return s.e.store.saveFiles(ctx, s.st.OrgID, r, rep, d, known == nil)
}

// reportedChanges are the changes of a report that the rules see.
func reportedChanges(d *fileDiff, rep *sensorevent.Files, first bool) []fileChange {
	changes := slices.Clone(d.Changes)
	if first && rep.Complete {
		return append(changes, programBaseline(rep)...)
	}
	if n := len(changes); n > maxChangesPerReport {
		return append(changes[:maxChangesPerReport], fileChange{Path: "(" + rep.Category + ")", Change: ChangeMany,
			Detail: fmt.Sprintf("%d files changed at once, more than are reported one by one", n)})
	}
	return changes
}

func (c *fileChange) event(r *SensorRow, category string) Event {
	e := newEvent(CategoryFile, r, c.fields(category), c.Path, c.Change, c.Detail, c.Account)
	e.context = c.context()
	return e
}

// ---- connections ----

// Scopes of a destination.
const (
	ScopeLoopback = "loopback"
	ScopeInternal = "internal"
	ScopeExternal = "external"
)

var (
	sharedSpace = netip.MustParsePrefix("100.64.0.0/10") // carrier-grade NAT, which private networks and VPNs use too
	broadcast   = netip.AddrFrom4([4]byte{255, 255, 255, 255})
)

// destination says where an address is and how it is written down. Internal addresses are all the same destination: which machine of
// the own network an address belongs to changes, and that a program talks to the own network is what there is to know. An IPv6 address
// stands for its /64.
func destination(addr string) (scope, dest string) {
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return "", ""
	}
	ip = ip.Unmap().WithZone("")
	switch {
	case ip.IsLoopback() || ip.IsUnspecified():
		return ScopeLoopback, ScopeLoopback
	case ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip == broadcast || sharedSpace.Contains(ip):
		return ScopeInternal, ScopeInternal
	}
	return ScopeExternal, sourceNetwork(ip.String())
}

func hashKey(parts ...string) [16]byte {
	h := sha256.New()
	for _, p := range parts {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(p)))
		h.Write(n[:])
		h.Write([]byte(p))
	}
	return [16]byte(h.Sum(nil)[:16])
}
