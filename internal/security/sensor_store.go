package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// ---- stream ----

// sensorStream is a claimed row of security_sensor_streams.
type sensorStream struct {
	OrgID, TenantID  string
	Cursor, LastWide time.Time
	// Sensors: the organization has a security sensor. Without one only the identities of its hosts are looked at.
	Sensors bool
	Behind  bool
}

func (s *Store) claimSensorStreams(ctx context.Context, instance string, n int) ([]sensorStream, error) {
	now := s.clock()
	if _, err := s.pool.Exec(ctx, `INSERT INTO security_sensor_streams (org_id, next_run_at)
		SELECT o.id, $1 FROM organizations o WHERE o.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM security_sensor_streams x WHERE x.org_id = o.id)
		  AND (EXISTS (SELECT 1 FROM host_identities i WHERE i.org_id = o.id) OR EXISTS (SELECT 1 FROM security_sensors x WHERE x.org_id = o.id)
		    OR EXISTS (SELECT 1 FROM security_origin_settings g WHERE g.org_id = o.id)
		    OR EXISTS (SELECT 1 FROM sign_in_failures f JOIN memberships m ON m.user_id = f.user_id WHERE m.org_id = o.id))
		ON CONFLICT DO NOTHING`, now); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `WITH due AS (SELECT x.org_id FROM security_sensor_streams x
			JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
			WHERE x.next_run_at <= $4 AND x.lease_until < now() ORDER BY x.next_run_at LIMIT $2 FOR UPDATE OF x SKIP LOCKED)
		UPDATE security_sensor_streams s SET owner = $1, lease_until = now() + make_interval(secs => $3)
		FROM due, organizations o WHERE s.org_id = due.org_id AND o.id = s.org_id
		RETURNING s.org_id::text, o.tenant_id, s.cursor_at, s.last_wide_at, EXISTS (SELECT 1 FROM security_sensors x WHERE x.org_id = s.org_id)`,
		instance, n, streamLease.Seconds(), now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (sensorStream, error) {
		var (
			st           sensorStream
			cursor, wide *time.Time
		)
		err := row.Scan(&st.OrgID, &st.TenantID, &cursor, &wide, &st.Sensors)
		if cursor != nil {
			st.Cursor = cursor.UTC()
		}
		if wide != nil {
			st.LastWide = wide.UTC()
		}
		return st, err
	})
}

func (s *Store) finishSensorStream(ctx context.Context, instance string, st *sensorStream, wait time.Duration, msg string) error {
	now := s.clock()
	tag, err := s.pool.Exec(ctx, `UPDATE security_sensor_streams SET owner = '', lease_until = 'epoch', next_run_at = $3, cursor_at = $4, last_wide_at = $5,
		last_run_at = $6, last_error = $7 WHERE org_id = $1 AND owner = $2 AND lease_until > now()`,
		st.OrgID, instance, now.Add(wait), nullTime(st.Cursor), nullTime(st.LastWide), now, msg)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return err
}

// ---- status and connections ----

type sensorStatus struct {
	At       time.Time
	HostName string
	Status   sensorevent.Status
}

type outboundSeen struct {
	HostID, Program, Destination string
	Protocol                     string // "" = TCP
	Port                         int
	Tool                         string
	Count                        int64
	At                           time.Time
}

func (s *Store) saveSensorEvents(ctx context.Context, orgID string, statuses map[string]sensorStatus, conns []outboundSeen) error {
	b := &pgx.Batch{}
	for _, host := range sortedKeys(statuses) {
		st := statuses[host]
		// Ingest writes the contact every few seconds, and the first status can be here before it. An old one creates nothing: the sensor may have been
		// forgotten since.
		if s.clock().Sub(st.At) < 2*time.Minute {
			b.Queue(`INSERT INTO security_sensors (org_id, host_id, host_name, first_contact_at, last_contact_at) VALUES ($1, $2, $3, $4, $4) ON CONFLICT DO NOTHING`,
				orgID, host, Clean(st.HostName, 300), st.At)
		}
		b.Queue(`UPDATE security_sensors SET status = $3::jsonb, status_at = $4,
			learning_since = CASE WHEN $5 THEN coalesce(learning_since, $4) ELSE learning_since END,
			udp_learning_since = CASE WHEN $6 THEN coalesce(udp_learning_since, $4) ELSE udp_learning_since END
			WHERE org_id = $1 AND host_id = $2 AND (status_at IS NULL OR status_at < $4)`, orgID, host, st.Status, st.At, st.Status.Connections, st.Status.UDP)
	}
	conns, udpSince, err := s.boundDatagrams(ctx, orgID, conns)
	if err != nil {
		return err
	}
	for _, host := range sortedKeys(udpSince) { // the event can be here before the status that announces it
		b.Queue(`UPDATE security_sensors SET udp_learning_since = coalesce(udp_learning_since, $3) WHERE org_id = $1 AND host_id = $2`, orgID, host, udpSince[host])
	}
	type key struct {
		host, program, dest string
		port                int
	}
	merged := map[key]*[2]time.Time{}
	times, counts := map[key][]time.Time{}, map[key][]int64{}
	tools := map[key]string{}
	var keys []key
	for _, c := range conns {
		k := key{c.HostID, c.Program, storedDestination(c.Protocol, c.Destination), c.Port}
		times[k], counts[k] = append(times[k], c.At), append(counts[k], max(1, c.Count))
		if t := merged[k]; t == nil {
			merged[k], tools[k] = &[2]time.Time{c.At, c.At}, c.Tool
			keys = append(keys, k)
		} else {
			if c.At.Before(t[0]) {
				t[0] = c.At
			}
			t[1] = later(t[1], c.At)
		}
	}
	slices.SortFunc(keys, func(a, b key) int {
		return strings.Compare(a.host+"\x00"+a.program+"\x00"+a.dest, b.host+"\x00"+b.program+"\x00"+b.dest)
	})
	for _, k := range keys {
		b.Queue(`INSERT INTO security_outbound_seen AS x (org_id, host_id, program, destination, port, tool, first_seen, last_seen, occurrences)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, (SELECT sum(n) FROM unnest($10::bigint[]) n)) ON CONFLICT (org_id, host_id, program, destination, port) DO UPDATE SET
			first_seen = least(x.first_seen, EXCLUDED.first_seen), last_seen = greatest(x.last_seen, EXCLUDED.last_seen),
			occurrences = x.occurrences + (SELECT coalesce(sum(e.n), 0) FROM unnest($9::timestamptz[], $10::bigint[]) e(at, n) WHERE e.at > x.last_seen)`,
			orgID, k.host, k.program, k.dest, k.port, tools[k], merged[k][0], merged[k][1], times[k], counts[k])
	}
	if b.Len() == 0 {
		return nil
	}
	return s.pool.SendBatch(ctx, b).Close()
}

// boundDatagrams folds what is new of a program that has maxDatagramRows destinations over UDP already into one entry, and returns since when each host sent any.
func (s *Store) boundDatagrams(ctx context.Context, orgID string, conns []outboundSeen) ([]outboundSeen, map[string]time.Time, error) {
	type key struct {
		dest string
		port int
	}
	type who struct{ host, program string }
	since, known := map[string]time.Time{}, map[who]map[key]bool{}
	var hosts, programs []string
	for _, c := range conns {
		if c.Protocol != sensorevent.ProtocolUDP {
			continue
		}
		if at, ok := since[c.HostID]; !ok || c.At.Before(at) {
			since[c.HostID] = c.At
		}
		if w := (who{c.HostID, c.Program}); known[w] == nil {
			known[w] = map[key]bool{}
			hosts, programs = append(hosts, c.HostID), append(programs, c.Program)
		}
	}
	if len(known) == 0 {
		return conns, since, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT x.host_id, x.program, x.destination, x.port FROM unnest($2::text[], $3::text[]) k(host_id, program)
		JOIN security_outbound_seen x ON x.org_id = $1 AND x.host_id = k.host_id AND x.program = k.program WHERE x.destination LIKE 'udp:%'`, orgID, hosts, programs)
	if err != nil {
		return nil, nil, err
	}
	var (
		w who
		k key
	)
	if _, err := pgx.ForEachRow(rows, []any{&w.host, &w.program, &k.dest, &k.port}, func() error {
		_, k.dest = splitStored(k.dest)
		known[w][k] = true
		return nil
	}); err != nil {
		return nil, nil, err
	}
	out := slices.Clone(conns)
	for i := range out {
		c := &out[i]
		if c.Protocol != sensorevent.ProtocolUDP {
			continue
		}
		have, k := known[who{c.HostID, c.Program}], key{c.Destination, c.Port}
		if !have[k] && len(have) >= maxDatagramRows {
			if c.Port = 0; c.Destination != ScopeInternal {
				c.Destination = DestinationAny
			}
			continue
		}
		have[k] = true
	}
	return out, since, nil
}

// ---- files ----

type fileHead struct{ Session, Seq int64 }

// lastFileReport is the newest report applied for a host, of any category.
func (s *Store) lastFileReport(ctx context.Context, orgID, host string) (fileHead, error) {
	var h fileHead
	err := s.pool.QueryRow(ctx, `SELECT session, seq FROM security_file_heads WHERE org_id = $1 AND host_id = $2 ORDER BY seen_at DESC, session DESC, seq DESC LIMIT 1`,
		orgID, host).Scan(&h.Session, &h.Seq)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return h, err
}

// knownFiles returns what is known of the category (nil = nothing yet) and whether the report is to be applied: not when it was already, and
// not when it is only a change of something unknown.
func (s *Store) knownFiles(ctx context.Context, orgID string, r *SensorRow, rep *sensorevent.Files) (map[string]sensorevent.File, bool, error) {
	var (
		h    fileHead
		seen time.Time
	)
	err := s.pool.QueryRow(ctx, `SELECT session, seq, seen_at FROM security_file_heads WHERE org_id = $1 AND host_id = $2 AND category = $3`,
		orgID, r.HostID, rep.Category).Scan(&h.Session, &h.Seq, &seen)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// One that could not be read completely is a baseline too; what turns up later is then new, which it is to openlog.
		return nil, rep.Complete || rep.Error != "", nil
	case err != nil:
		return nil, false, err
	case h.Session == rep.Session && rep.Seq <= h.Seq, h.Session != rep.Session && (r.InsertedAt.Before(seen) || r.InsertedAt.Equal(seen) && rep.Session < h.Session):
		return nil, false, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT data FROM security_files WHERE org_id = $1 AND host_id = $2 AND category = $3`, orgID, r.HostID, rep.Category)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := map[string]sensorevent.File{}
	for rows.Next() {
		var (
			raw []byte
			f   sensorevent.File
		)
		if err := rows.Scan(&raw); err != nil {
			return nil, false, err
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			return nil, false, err
		}
		out[f.Path] = f
	}
	return out, true, rows.Err()
}

func (s *Store) saveFiles(ctx context.Context, orgID string, r *SensorRow, rep *sensorevent.Files, d fileDiff, baseline bool) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		b.Queue(`INSERT INTO security_file_heads (org_id, host_id, category, session, seq, seen_at, baseline_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (org_id, host_id, category) DO UPDATE SET session = EXCLUDED.session, seq = EXCLUDED.seq, seen_at = EXCLUDED.seen_at`,
			orgID, r.HostID, rep.Category, rep.Session, rep.Seq, r.InsertedAt, r.At)
		if baseline { // what an earlier life of the host left behind
			b.Queue(`DELETE FROM security_files WHERE org_id = $1 AND host_id = $2 AND category = $3`, orgID, r.HostID, rep.Category)
		}
		if len(d.Delete) > 0 {
			b.Queue(`DELETE FROM security_files WHERE org_id = $1 AND host_id = $2 AND category = $3 AND path = ANY($4)`, orgID, r.HostID, rep.Category, d.Delete)
		}
		if len(d.Upsert) > 0 {
			paths, data := make([]string, len(d.Upsert)), make([]string, len(d.Upsert))
			for i := range d.Upsert {
				raw, err := json.Marshal(cleanFile(d.Upsert[i]))
				if err != nil {
					return err
				}
				paths[i], data[i] = d.Upsert[i].Path, string(raw)
			}
			b.Queue(`INSERT INTO security_files (org_id, host_id, category, path, data, changed_at)
				SELECT $1, $2, $3, n.path, n.data::jsonb, $6 FROM unnest($4::text[], $5::text[]) AS n(path, data)
				ON CONFLICT (org_id, host_id, category, path) DO UPDATE SET data = EXCLUDED.data, changed_at = EXCLUDED.changed_at`,
				orgID, r.HostID, rep.Category, paths, data, r.At)
		}
		return tx.SendBatch(ctx, b).Close()
	})
}

// cleanFile removes what PostgreSQL cannot store. The path stays as it is: it is the key.
func cleanFile(f sensorevent.File) sensorevent.File {
	strip := func(s string) string { return strings.ReplaceAll(strings.ToValidUTF8(s, "?"), "\x00", "") }
	f.Target, f.Owner, f.Group, f.User, f.Package = strip(f.Target), strip(f.Owner), strip(f.Group), strip(f.User), strip(f.Package)
	return f
}

// filePaths returns the paths known of a category; nil = the host never reported it.
func (s *Store) filePaths(ctx context.Context, orgID, host, category string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT coalesce(f.path, '') FROM security_file_heads h
		LEFT JOIN security_files f ON f.org_id = h.org_id AND f.host_id = h.host_id AND f.category = h.category
		WHERE h.org_id = $1 AND h.host_id = $2 AND h.category = $3`, orgID, host, category)
	if err != nil {
		return nil, err
	}
	paths, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	out := map[string]bool{}
	for _, p := range paths {
		out[p] = true
	}
	return out, nil
}

// ---- what people see ----

// States of a sensor.
const (
	SensorOK       = "ok"
	SensorSilent   = "silent"
	SensorDegraded = "degraded"
)

// Sensor is a host with openlog-security-agent.
type Sensor struct {
	HostID, HostName string
	State            string
	FirstContactAt   time.Time
	LastContactAt    time.Time
	Status           sensorevent.Status
	StatusAt         *time.Time
	// LearningUntil is when the host's outbound connections have been learned; nil = they are not watched.
	LearningUntil *time.Time
	// UDPLearningUntil is the same for UDP, which has a period of its own; nil = the sensor has not seen any yet.
	UDPLearningUntil *time.Time
	OpenFindings     int
}

// SensorCategory is what is known of one category of a host's files.
type SensorCategory struct {
	Category   string
	Files      int
	BaselineAt time.Time
	LastAt     time.Time
}

// SensorFile is a file and when openlog last saw it change.
type SensorFile struct {
	Category  string
	File      sensorevent.File
	ChangedAt time.Time
}

// OutboundLearning is how long a host's connections are watched before anything is proposed or reported.
const OutboundLearning = 7 * 24 * time.Hour

const sensorCols = `SELECT x.host_id, coalesce(nullif(x.host_name, ''), h.host_name, ''), x.first_contact_at, x.last_contact_at, x.status, x.status_at, x.learning_since, x.udp_learning_since,
	(SELECT count(*) FROM security_findings f WHERE f.org_id = x.org_id AND f.subject_type = 'host' AND f.subject_id = x.host_id AND ` + statusExpr + ` IN ('open', 'acknowledged'))
	FROM security_sensors x` + hostNameJoin

func (s *Store) scanSensor(row pgx.CollectableRow, ends learningEnds) (Sensor, error) {
	var (
		x        Sensor
		raw      []byte
		learning *time.Time
		udp      *time.Time
	)
	if err := row.Scan(&x.HostID, &x.HostName, &x.FirstContactAt, &x.LastContactAt, &raw, &x.StatusAt, &learning, &udp, &x.OpenFindings); err != nil {
		return x, err
	}
	if err := json.Unmarshal(raw, &x.Status); err != nil {
		return x, err
	}
	if learning != nil {
		until, _ := ends.until(RuleOutbound, x.HostID, *learning, OutboundLearning)
		x.LearningUntil = &until
	}
	if udp != nil {
		until, _ := ends.until(RuleOutbound, x.HostID, *udp, OutboundLearning)
		x.UDPLearningUntil = &until
	}
	x.State = SensorOK
	switch {
	case s.clock().Sub(x.LastContactAt) > sensorSilentAfter:
		x.State = SensorSilent
	case x.StatusAt != nil && (x.Status.Shedding > 0 || x.Status.Shed > 0 || !x.Status.Files || !x.Status.Processes || !x.Status.Connections):
		x.State = SensorDegraded
	}
	return x, nil
}

// Sensors lists the hosts with a security sensor, by name.
func (s *Store) Sensors(ctx context.Context, orgID, search string, limit, offset int) ([]Sensor, int, error) {
	const where = ` WHERE x.org_id = $1 AND ($2 = '' OR position(lower($2) IN lower(x.host_id)) > 0 OR position(lower($2) IN lower(x.host_name)) > 0)`
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_sensors x`+where, orgID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	ends, err := s.learningEnds(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, sensorCols+where+` ORDER BY lower(x.host_name), x.host_id LIMIT $3 OFFSET $4`, orgID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Sensor, error) { return s.scanSensor(row, ends) })
	return out, total, err
}

// Sensor returns the sensor of one host, what is known of its files, and the files that changed last.
func (s *Store) Sensor(ctx context.Context, orgID, host string) (*Sensor, []SensorCategory, []SensorFile, error) {
	ends, err := s.learningEnds(ctx, orgID)
	if err != nil {
		return nil, nil, nil, err
	}
	rows, err := s.pool.Query(ctx, sensorCols+` WHERE x.org_id = $1 AND x.host_id = $2`, orgID, host)
	if err != nil {
		return nil, nil, nil, err
	}
	x, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (Sensor, error) { return s.scanSensor(row, ends) })
	if err != nil {
		return nil, nil, nil, mapErr(err)
	}
	rows, err = s.pool.Query(ctx, `SELECT h.category, h.baseline_at, h.seen_at, (SELECT count(*) FROM security_files f WHERE f.org_id = h.org_id
		AND f.host_id = h.host_id AND f.category = h.category) FROM security_file_heads h WHERE h.org_id = $1 AND h.host_id = $2`, orgID, host)
	if err != nil {
		return nil, nil, nil, err
	}
	cats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (SensorCategory, error) {
		var c SensorCategory
		return c, row.Scan(&c.Category, &c.BaselineAt, &c.LastAt, &c.Files)
	})
	if err != nil {
		return nil, nil, nil, err
	}
	slices.SortFunc(cats, func(a, b SensorCategory) int {
		return slices.Index(sensorevent.Categories, a.Category) - slices.Index(sensorevent.Categories, b.Category)
	})
	rows, err = s.pool.Query(ctx, `SELECT f.category, f.data, f.changed_at FROM security_files f JOIN security_file_heads h
		ON h.org_id = f.org_id AND h.host_id = f.host_id AND h.category = f.category
		WHERE f.org_id = $1 AND f.host_id = $2 AND f.changed_at > h.baseline_at ORDER BY f.changed_at DESC, f.path LIMIT 20`, orgID, host)
	if err != nil {
		return nil, nil, nil, err
	}
	files, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (SensorFile, error) {
		var (
			f   SensorFile
			raw []byte
		)
		if err := row.Scan(&f.Category, &raw, &f.ChangedAt); err != nil {
			return f, err
		}
		return f, json.Unmarshal(raw, &f.File)
	})
	return &x, cats, files, err
}

// ForgetSensor removes a host whose sensor was uninstalled on purpose. When it reports again it starts with a new baseline.
func (s *Store) ForgetSensor(ctx context.Context, orgID, host string, a Actor) error {
	return s.dropSensorState(ctx, orgID, host, a, "security.sensor.forget", []string{
		`DELETE FROM security_sensors WHERE org_id = $1 AND host_id = $2`,
		`DELETE FROM security_file_heads WHERE org_id = $1 AND host_id = $2`,
		`DELETE FROM security_files WHERE org_id = $1 AND host_id = $2`,
		`DELETE FROM security_posture WHERE org_id = $1 AND host_id = $2`,
		`DELETE FROM security_outbound_seen WHERE org_id = $1 AND host_id = $2`,
		`DELETE FROM security_learning WHERE org_id = $1 AND host_id = $2 AND rule_id = '` + RuleNewProgram + `'`,
		`DELETE FROM security_baselines WHERE org_id = $1 AND host_id = $2 AND rule_id = '` + RuleNewProgram + `'`,
		`DELETE FROM security_origin_items WHERE org_id = $1 AND host_id = $2 AND kind = 'program'`,
		`DELETE FROM security_origin_hosts WHERE org_id = $1 AND host_id = $2 AND kind = 'program'`})
}

// ResetBaseline takes the next complete report of every category as the new state of the host's files, for a host that was reinstalled.
func (s *Store) ResetBaseline(ctx context.Context, orgID, host string, a Actor) error {
	return s.dropSensorState(ctx, orgID, host, a, "security.sensor.reset_baseline", []string{
		`DELETE FROM security_file_heads WHERE org_id = $1 AND host_id = $2`, `DELETE FROM security_files WHERE org_id = $1 AND host_id = $2`})
}

func (s *Store) dropSensorState(ctx context.Context, orgID, host string, a Actor, action string, statements []string) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, `SELECT host_name FROM security_sensors WHERE org_id = $1 AND host_id = $2 FOR UPDATE`, orgID, host).Scan(&name); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		for _, sql := range statements {
			b.Queue(sql, orgID, host)
		}
		audit(b, orgID, a, action, "host", host, map[string]any{"name": name})
		return tx.SendBatch(ctx, b).Close()
	})
}

// ---- outbound allowlist ----

// Decisions of an outbound rule.
const (
	OutboundAllow  = "allow"
	OutboundReject = "reject"
)

// DestinationAny in a rule is every address.
const DestinationAny = "any"

const maxOutboundRules = 2000

// OutboundRule is what an administrator decided about a program's connections.
type OutboundRule struct {
	ID          string
	HostID      string // "" = every host
	Program     string
	Destination string // an address, a network, internal or any
	Port        int    // 0 = every port
	// Protocol is ProtocolUDP for UDP alone. "" covers TCP and UDP: who allowed a destination before there was a choice allowed the destination.
	Protocol  string
	Decision  string
	Note      string
	CreatedBy string
	CreatedAt time.Time
}

func (r *OutboundRule) covers(host, program, protocol, scope string, ip netip.Addr, port int) bool {
	if r.Protocol != "" && r.Protocol != protocol || r.HostID != "" && r.HostID != host || r.Program != program || r.Port != 0 && r.Port != port {
		return false
	}
	switch r.Destination {
	case DestinationAny:
		return true
	case ScopeInternal:
		return scope == ScopeInternal
	}
	if !ip.IsValid() {
		return false
	}
	if p, err := netip.ParsePrefix(r.Destination); err == nil {
		return p.Contains(ip)
	}
	a, err := netip.ParseAddr(r.Destination)
	return err == nil && a.Unmap() == ip
}

// outboundPolicy is the allowlist as the evaluation needs it.
type outboundPolicy struct {
	alerts   bool
	rules    map[string][]OutboundRule // by program
	learning map[learner]time.Time     // the ends of the learning
	// learnedCounts: what was seen while learning is allowed (outbound_learned.go). learned and fresh are loaded by the engine.
	learnedCounts bool
	learned       *learnedOutbound
	fresh         map[outboundKey]map[string]bool
	ends          learningEnds
}

// allowed is "true" or "false", or "" when nobody asked: alerts are off, the host was still learning at that time, or the address is not outside.
func (p *outboundPolicy) allowed(host, program, protocol, scope, addr string, port int, at time.Time) string {
	who := learner{host, protocol}
	until, ok := p.learning[who]
	if p.learned != nil && ok {
		until = p.learned.cutoff[who]
	}
	if !p.alerts || !ok || at.Before(until) || scope != ScopeExternal {
		return ""
	}
	parsed, _ := netip.ParseAddr(addr)
	ip := parsed.Unmap().WithZone("")
	switch p.decision(host, program, protocol, scope, ip, port) {
	case OutboundAllow:
		return "true"
	case OutboundReject:
		return "false"
	}
	if p.learned == nil {
		return "false"
	}
	_, dest := destination(addr)
	return yes(p.learned.covers(host, program, protocol, dest, port))
}

// decision is what a person said about a connection, "" = nothing. What was said about UDP alone counts before what was said about both, and else an allowed one before a
// rejected one.
func (p *outboundPolicy) decision(host, program, protocol, scope string, ip netip.Addr, port int) string {
	found := ""
	for _, only := range []string{sensorevent.ProtocolUDP, ""} {
		for _, r := range p.rules[program] {
			if r.Protocol == only && r.covers(host, program, protocol, scope, ip, port) && found != OutboundAllow {
				found = r.Decision
			}
		}
		if found != "" {
			break
		}
	}
	return found
}

func (s *Store) outboundPolicy(ctx context.Context, orgID string) (*outboundPolicy, error) {
	p := &outboundPolicy{rules: map[string][]OutboundRule{}, learning: map[learner]time.Time{}}
	var err error
	if p.alerts, p.learnedCounts, err = s.outboundAlerts(ctx, orgID); err != nil {
		return nil, err
	}
	if p.ends, err = s.learningEnds(ctx, orgID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT host_id, '', learning_since FROM security_sensors WHERE org_id = $1 AND learning_since IS NOT NULL
		UNION ALL SELECT host_id, 'udp', udp_learning_since FROM security_sensors WHERE org_id = $1 AND udp_learning_since IS NOT NULL`, orgID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			who   learner
			since time.Time
		)
		if err := rows.Scan(&who.host, &who.protocol, &since); err != nil {
			rows.Close()
			return nil, err
		}
		p.learning[who], _ = p.ends.until(RuleOutbound, who.host, since, OutboundLearning)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rules, err := s.outboundRules(ctx, orgID)
	for _, r := range rules {
		p.rules[r.Program] = append(p.rules[r.Program], r)
	}
	return p, err
}

func (s *Store) outboundAlerts(ctx context.Context, orgID string) (on, learned bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT outbound_alerts OR outbound_learned, outbound_learned FROM security_settings WHERE org_id = $1`, orgID).Scan(&on, &learned)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, true, nil
	}
	return on, learned, err
}

func (s *Store) outboundRules(ctx context.Context, orgID string) ([]OutboundRule, error) {
	rows, err := s.pool.Query(ctx, `SELECT r.id::text, r.host_id, r.program, r.destination, r.port, r.decision, r.note, coalesce(u.email, ''), r.created_at
		FROM security_outbound_rules r LEFT JOIN users u ON u.id = r.created_by WHERE r.org_id = $1 ORDER BY r.program, r.destination, r.port, r.host_id`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (OutboundRule, error) {
		var r OutboundRule
		err := row.Scan(&r.ID, &r.HostID, &r.Program, &r.Destination, &r.Port, &r.Decision, &r.Note, &r.CreatedBy, &r.CreatedAt)
		r.Protocol, r.Destination = splitStored(r.Destination)
		return r, err
	})
}

// OutboundProposal is a connection seen while learning that no rule covers.
type OutboundProposal struct {
	HostID      string // "" = seen on several hosts, proposed for all
	Program     string
	Destination string
	Port        int
	Protocol    string // "" = TCP
	// Tool is set for shells, interpreters and download tools. They connect to whatever they are told to, so having seen one says nothing
	// about what is normal: they are shown for a person to decide and are not part of the proposal.
	Tool      string
	Hosts     int
	FirstSeen time.Time
	LastSeen  time.Time
}

// Outbound is everything the allowlist screen shows.
type Outbound struct {
	Alerts bool
	// Learned: what was seen while learning is allowed until somebody rejects it. Proposals are then those connections, for review.
	Learned   bool
	Rules     []OutboundRule
	Proposals []OutboundProposal
	// Learning counts hosts that are still learning; what they connected to is not proposed yet.
	Learning, LearnedHosts int
	// LearningUDP counts those that still learn UDP, which hosts do for themselves from when their sensor first saw it.
	LearningUDP int
}

// maxSingleDestinations: a program that talks to more addresses on a port talks to a service with changing ones, and is proposed for any.
const maxSingleDestinations = 5

// Outbound returns the allowlist and what is proposed for it.
func (s *Store) Outbound(ctx context.Context, orgID string) (*Outbound, error) {
	policy, err := s.outboundPolicy(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := &Outbound{Alerts: policy.alerts, Learned: policy.learnedCounts, Rules: []OutboundRule{}, Proposals: []OutboundProposal{}}
	if rules, err := s.outboundRules(ctx, orgID); err != nil {
		return nil, err
	} else if rules != nil {
		out.Rules = rules
	}
	now := s.clock()
	learned := map[string][]string{} // by protocol
	for who, until := range policy.learning {
		switch {
		case !now.Before(until):
			learned[who.protocol] = append(learned[who.protocol], who.host)
		case who.protocol == sensorevent.ProtocolUDP:
			out.LearningUDP++
		default:
			out.Learning++
		}
	}
	out.LearnedHosts = len(learned[""])
	rows, err := s.pool.Query(ctx, `SELECT host_id, program, destination, port, tool, first_seen, last_seen FROM security_outbound_seen
		WHERE org_id = $1 AND host_id = ANY(CASE WHEN destination LIKE 'udp:%' THEN $3::text[] ELSE $2::text[] END) ORDER BY program, port, destination, host_id LIMIT 20000`,
		orgID, learned[""], learned[sensorevent.ProtocolUDP])
	if err != nil {
		return nil, err
	}
	type seen struct {
		OutboundProposal
		host string
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (seen, error) {
		var x seen
		err := row.Scan(&x.host, &x.Program, &x.Destination, &x.Port, &x.Tool, &x.FirstSeen, &x.LastSeen)
		x.Protocol, x.Destination = splitStored(x.Destination)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	list := make([]outboundObservation, 0, len(all))
	for _, x := range all {
		list = append(list, outboundObservation{x.host, x.OutboundProposal})
	}
	out.Proposals = proposeOutbound(list, policy)
	return out, nil
}

type outboundObservation struct {
	host string
	OutboundProposal
}

// proposeOutbound folds what was seen into proposals and leaves out what a rule already decides.
func proposeOutbound(seen []outboundObservation, policy *outboundPolicy) []OutboundProposal {
	type key struct {
		program, protocol string
		port              int
	}
	dests := map[key]map[string]bool{}
	ports := map[string]map[int]bool{} // of UDP, by program
	var open []outboundObservation
	for _, x := range seen {
		scope, ip := seenDestination(x.Destination)
		if slices.ContainsFunc(policy.rules[x.Program], func(r OutboundRule) bool { return r.covers(x.host, x.Program, x.Protocol, scope, ip, x.Port) }) {
			continue
		}
		open = append(open, x)
		if scope == ScopeExternal {
			k := key{x.Program, x.Protocol, x.Port}
			if dests[k] == nil {
				dests[k] = map[string]bool{}
			}
			dests[k][x.Destination] = true
			if x.Protocol == sensorevent.ProtocolUDP {
				if ports[x.Program] == nil {
					ports[x.Program] = map[int]bool{}
				}
				ports[x.Program][x.Port] = true
			}
		}
	}
	type group struct {
		key
		dest string
	}
	hosts := map[group]map[string]bool{}
	merged := map[group]*OutboundProposal{}
	var order []group
	for _, x := range open {
		g := group{key{x.Program, x.Protocol, x.Port}, x.Destination}
		if x.Destination == ScopeInternal {
			// one destination
		} else if x.Protocol == sensorevent.ProtocolUDP && (len(ports[x.Program]) > maxSingleDestinations || ports[x.Program][0]) {
			g.dest, g.port = DestinationAny, 0 // others tell it where to send
		} else if len(dests[g.key]) > maxSingleDestinations {
			g.dest = DestinationAny
		}
		p := merged[g]
		if p == nil {
			c := x.OutboundProposal
			c.Destination, c.Port, c.HostID = g.dest, g.port, x.host
			p = &c
			merged[g], hosts[g] = p, map[string]bool{}
			order = append(order, g)
		}
		hosts[g][x.host] = true
		if x.FirstSeen.Before(p.FirstSeen) {
			p.FirstSeen = x.FirstSeen
		}
		p.LastSeen = later(p.LastSeen, x.LastSeen)
		if p.Hosts = len(hosts[g]); p.Hosts > 1 {
			p.HostID = ""
		}
	}
	out := make([]OutboundProposal, 0, len(order))
	for _, g := range order {
		out = append(out, *merged[g])
	}
	slices.SortStableFunc(out, func(a, b OutboundProposal) int { // what nobody has to think about first
		return strings.Compare(a.Tool, b.Tool)
	})
	return out
}

func (r *OutboundRule) normalize() error {
	r.HostID, r.Program, r.Note = strings.TrimSpace(r.HostID), strings.TrimSpace(r.Program), Clean(r.Note, 1000)
	if r.Program == "" || len(r.Program) > 512 || oneLine(r.Program, 512) != r.Program {
		return invalid("program", "must be 1-512 bytes")
	}
	if len(r.HostID) > 256 {
		return invalid("host_id", "is too long")
	}
	if r.Port < 0 || r.Port > 65535 {
		return invalid("port", "must be between 0 and 65535; 0 is every port")
	}
	if r.Protocol != "" && r.Protocol != sensorevent.ProtocolUDP {
		return invalid("protocol", "must be udp, or empty for TCP and UDP")
	}
	if r.Decision != OutboundAllow && r.Decision != OutboundReject {
		return invalid("decision", "must be allow or reject")
	}
	switch r.Destination = strings.ToLower(strings.TrimSpace(r.Destination)); r.Destination {
	case ScopeInternal, DestinationAny:
		return nil
	}
	if p, err := netip.ParsePrefix(r.Destination); err == nil {
		r.Destination = p.Masked().String()
		return nil
	}
	a, err := netip.ParseAddr(r.Destination)
	if err != nil || a.Zone() != "" {
		return invalid("destination", "must be an address, a network such as 203.0.113.0/24, internal or any")
	}
	r.Destination = a.Unmap().String()
	return nil
}

// DecideOutbound stores decisions. One about the same program, destination, port, protocol and host replaces the one before.
func (s *Store) DecideOutbound(ctx context.Context, orgID string, in []OutboundRule, a Actor) error {
	if len(in) == 0 || len(in) > 500 {
		return invalid("rules", "between 1 and 500 at once")
	}
	rules := slices.Clone(in)
	for i := range rules {
		if err := rules[i].normalize(); err != nil {
			return err
		}
	}
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		// The organization's row serializes the count with the inserts.
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_outbound_rules WHERE org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE)`, orgID).Scan(&n); err != nil {
			return err
		}
		if n+len(rules) > maxOutboundRules {
			return invalid("rules", "at most %d in one organization", maxOutboundRules)
		}
		b := &pgx.Batch{}
		for _, r := range rules {
			b.Queue(`INSERT INTO security_outbound_rules (org_id, host_id, program, destination, port, decision, note, created_by, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (org_id, host_id, program, destination, port) DO UPDATE SET
				decision = EXCLUDED.decision, note = EXCLUDED.note, created_by = EXCLUDED.created_by, created_at = EXCLUDED.created_at`,
				orgID, r.HostID, r.Program, storedDestination(r.Protocol, r.Destination), r.Port, r.Decision, r.Note, nullID(a.UserID), now)
			audit(b, orgID, a, "security.outbound."+r.Decision, "outbound_rule", r.Program, map[string]any{"host_id": r.HostID, "destination": r.Destination, "port": r.Port, "protocol": r.Protocol})
		}
		return tx.SendBatch(ctx, b).Close()
	})
}

// DeleteOutbound removes a decision. What it covered is proposed again.
func (s *Store) DeleteOutbound(ctx context.Context, orgID, id string, a Actor) error {
	if !validID(id) {
		return ErrNotFound
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var r OutboundRule
		if err := tx.QueryRow(ctx, `DELETE FROM security_outbound_rules WHERE org_id = $1 AND id = $2 RETURNING host_id, program, destination, port`, orgID, id).
			Scan(&r.HostID, &r.Program, &r.Destination, &r.Port); err != nil {
			return mapErr(err)
		}
		r.Protocol, r.Destination = splitStored(r.Destination)
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.outbound.delete", "outbound_rule", r.Program, map[string]any{"host_id": r.HostID, "destination": r.Destination, "port": r.Port, "protocol": r.Protocol})
		return tx.SendBatch(ctx, b).Close()
	})
}
