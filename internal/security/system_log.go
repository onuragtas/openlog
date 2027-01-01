package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
)

// A host whose system log does not arrive (docs/contracts/security-operations.md §2, D-185). The rules over the log are then silent for it, which looks exactly like a
// host where nothing happens. Only hosts with a security sensor are judged: the others were not set up to be watched.

const (
	systemLogEvery = 5 * time.Minute
	// systemLogBack is how far back a host's log is looked for, and where its habits are read from.
	systemLogBack = 72 * time.Hour
	// systemLogNew is how long a new host has to send its first line.
	systemLogNew = time.Hour
	// A host that logs in most hours is reported after systemLogBusy without a line, every other after systemLogQuiet. The hourly line of cron is seldom exactly an hour
	// after the last.
	systemLogBusy  = 70 * time.Minute
	systemLogQuiet = 26 * time.Hour
	// systemLogAlive: something else of the host was stored this recently, so neither the host nor openlog's own pipeline stands still.
	systemLogAlive = 10 * time.Minute
)

// Reasons of StateNoSystemLog.
const (
	SystemLogNever   = "never"
	SystemLogStopped = "stopped"
)

// SystemLogHours is when a host sent its system log: the newest line, and the hours that have one, without an order.
type SystemLogHours struct {
	Last  time.Time
	Hours []time.Time
}

// SystemLogReader reads which hosts send their system log.
type SystemLogReader interface {
	// SystemLogHosts returns those of the hosts that sent a line since the given time.
	SystemLogHosts(ctx context.Context, tenantID string, hostIDs []string, since time.Time) (map[string]SystemLogHours, error)
	// SeenHosts returns the hosts of which anything was stored since the given time.
	SeenHosts(ctx context.Context, tenantID string, since time.Time) (map[string]bool, error)
}

// SystemLogHosts implements SystemLogReader.
func (l ClickHouseLogs) SystemLogHosts(ctx context.Context, tenantID string, hostIDs []string, since time.Time) (map[string]SystemLogHours, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	q := sc.From(query.Logs).Columns("host_id AS hid", "toUnixTimestamp64Nano(max(timestamp)) AS last", "groupUniqArray(200)(toUnixTimestamp(toStartOfHour(timestamp))) AS hours").
		Where("host_id IN {host_ids:Array(String)}").Param("host_ids", hostIDs).
		Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", since.UnixNano()).
		// The same lines the rules read (Page).
		Where("(attributes[{attr0:String}] = 'journald' OR attributes[{attr0:String}] = 'file' AND match(attributes[{attr1:String}], {files:String}))").
		Param("attr0", attrLogSource).Param("attr1", attrLogPath).Param("files", "/"+strings.TrimPrefix(systemLogFile.String(), "^")).
		GroupBy("hid").OrderBy("hid").Limit(len(hostIDs))
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]SystemLogHours{}
	for rows.Next() {
		var (
			host  string
			last  int64
			hours []uint32
		)
		if err := rows.Scan(&host, &last, &hours); err != nil {
			return nil, err
		}
		x := SystemLogHours{Last: time.Unix(0, last).UTC()}
		for _, h := range hours {
			x.Hours = append(x.Hours, time.Unix(int64(h), 0).UTC())
		}
		out[host] = x
	}
	return out, rows.Err()
}

// SeenHosts implements SystemLogReader.
func (l ClickHouseLogs) SeenHosts(ctx context.Context, tenantID string, since time.Time) (map[string]bool, error) {
	sc, err := l.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.Hosts).Columns("host_id AS hid").Where("last_seen >= fromUnixTimestamp64Milli({since:Int64})").
		Param("since", since.UnixMilli()).GroupBy("hid").OrderBy("hid").Limit(maxOSHosts))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var host string
		if err := rows.Scan(&host); err != nil {
			return nil, err
		}
		out[host] = true
	}
	return out, rows.Err()
}

// systemLogMissing judges one host: "" while its log arrives, or while it is too early to say. known is false when it sent nothing in systemLogBack.
func systemLogMissing(x SystemLogHours, known bool, firstContact, now time.Time) (reason string) {
	if !known {
		if now.Sub(firstContact) < systemLogNew {
			return ""
		}
		return SystemLogNever
	}
	limit := systemLogQuiet
	// Its habit: how many of the hours of the day before its last line have one.
	day, first := x.Last.Add(-24*time.Hour), x.Last
	n := 0
	for _, h := range x.Hours {
		if h.Before(day) {
			continue
		}
		n++
		if h.Before(first) {
			first = h
		}
	}
	if span := int(x.Last.Sub(first)/time.Hour) + 1; n >= 3 && n*5 >= span*4 {
		limit = systemLogBusy
	}
	if now.Sub(x.Last) < limit {
		return ""
	}
	return SystemLogStopped
}

// systemLogs keeps one finding per host with a sensor whose system log does not arrive. A host that is silent altogether, and every host while openlog's pipeline stands
// still, is not judged; what is open about it stays.
func (s *sensorRun) systemLogs(ctx context.Context) error {
	e := s.e
	if e.o.SystemLogs == nil {
		return nil
	}
	e.mu.Lock()
	due := s.now.Sub(e.systemLogAt[s.st.OrgID]) >= systemLogEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	if ok, err := e.store.ingestListening(ctx, s.now, systemLogBusy); err != nil || !ok {
		return err
	}
	sensors, err := e.store.reportingSensors(ctx, s.st.OrgID, s.now.Add(-sensorSilentAfter))
	if err != nil {
		return err
	}
	seen, err := e.o.SystemLogs.SeenHosts(ctx, s.st.TenantID, s.now.Add(-systemLogAlive))
	if err != nil {
		return err
	}
	var judged, missing []string
	for host := range sensors {
		if seen[host] {
			judged = append(judged, host)
		}
	}
	if len(judged) > 0 {
		// Most hosts logged lately, which is a small read; only the habits of the others are looked up.
		lately, err := e.o.SystemLogs.SystemLogHosts(ctx, s.st.TenantID, judged, s.now.Add(-systemLogBusy))
		if err != nil {
			return err
		}
		for _, host := range judged {
			if _, ok := lately[host]; !ok {
				missing = append(missing, host)
			}
		}
	}
	var before map[string]SystemLogHours
	if len(missing) > 0 {
		if before, err = e.o.SystemLogs.SystemLogHosts(ctx, s.st.TenantID, missing, s.now.Add(-systemLogBack)); err != nil {
			return err
		}
	}
	var obs []Observation
	for _, host := range missing {
		x, known := before[host]
		reason := systemLogMissing(x, known, sensors[host].at, s.now)
		if reason == "" {
			continue
		}
		text := "the security sensor reports, and no line of the system log arrived in the last 3 days"
		if reason == SystemLogStopped {
			text = "the last line of the system log is from " + x.Last.Format(time.RFC3339)
		}
		h := hostState{host: host, name: sensors[host].name, reason: reason, text: text, at: s.now}
		ev := h.event(StateNoSystemLog)
		for _, o := range s.match(&ev, text) {
			o.Kind, o.Scope, o.HostVerified, o.Urgent = KindState, "host-state:"+StateNoSystemLog, nil, true
			obs = append(obs, o)
		}
	}
	if len(judged) > 0 {
		res, err := e.store.syncHostStates(ctx, s.st.OrgID, "host-state:"+StateNoSystemLog, judged, false, obs)
		if err != nil {
			return fmt.Errorf("system logs: %w", err)
		}
		e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	e.mu.Lock()
	e.systemLogAt[s.st.OrgID] = s.now
	e.mu.Unlock()
	return nil
}

// reportingSensors returns the hosts whose sensor was heard of since the given time, with when it was first.
func (s *Store) reportingSensors(ctx context.Context, orgID string, since time.Time) (map[string]hostState, error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id, host_name, first_contact_at FROM security_sensors WHERE org_id = $1 AND last_contact_at >= $2`, orgID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]hostState{}
	for rows.Next() {
		var h hostState
		if err := rows.Scan(&h.host, &h.name, &h.at); err != nil {
			return nil, err
		}
		out[h.host] = h
	}
	return out, rows.Err()
}

// SystemLogSenders are the hosts that sent a line of their system log since the given time.
func SystemLogSenders(ctx context.Context, sc *query.Scope, since time.Time) (map[string]bool, error) {
	q := sc.From(query.Logs).Columns("host_id AS hid").Where("host_id != ''").
		Where("timestamp >= fromUnixTimestamp64Nano({t_from:Int64})").Param("t_from", since.UnixNano()).
		Where("(attributes[{attr0:String}] = 'journald' OR attributes[{attr0:String}] = 'file' AND match(attributes[{attr1:String}], {files:String}))").
		Param("attr0", attrLogSource).Param("attr1", attrLogPath).Param("files", "/"+strings.TrimPrefix(systemLogFile.String(), "^"))
	rows, err := sc.Query(ctx, q.GroupBy("hid").OrderBy("hid").Limit(maxOSHosts))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var host string
		if err := rows.Scan(&host); err != nil {
			return nil, err
		}
		out[host] = true
	}
	return out, rows.Err()
}
