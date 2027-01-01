package security

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/objstore"
	"github.com/onuragtas/openlog/internal/serversettings"
	"github.com/onuragtas/openlog/internal/store/postgres"
)

// The copy of the security-relevant records outside the server (D-188). ClickHouse is in no backup, so with the server the traces of whoever
// destroyed it would be gone too. Every quarter of an hour what was recorded since goes to the S3 target of the backups: the log lines about
// sign-ins, sudo, accounts, cron and the kernel, the events of the security sensor, findings and the audit log. They are for reading, not for
// loading back: one JSON object per line, in an object per organization and quarter of an hour.

const (
	// ExportStateKey is the system_state document with the last result.
	ExportStateKey = "security_log_export"
	exportSlice    = 15 * time.Minute
	// exportDelay lets records arrive; what comes later than that is not copied.
	exportDelay = 5 * time.Minute
	// exportFirst is how far back the first copy goes, and exportBack how much is made up for after a failure.
	exportFirst = 24 * time.Hour
	exportBack  = 7 * 24 * time.Hour
	// exportStale is when a copy that fails is reported.
	exportStale = 6 * time.Hour
	// exportWindow is one query, and exportRows the most it returns.
	exportWindow = 5 * time.Minute
	exportRows   = 100_000
	// exportPart is the size at which another object is begun; it is held in memory.
	exportPart = 32 << 20
)

// exportPrograms write the lines that are copied from journald.
var exportPrograms = []string{"sshd", "sshd-session", "sshd-auth", "sudo", "su", "login", "systemd-logind", "systemd-journald", "polkitd", "pkexec", "audit", "auditd", "kernel",
	"cron", "CRON", "crond", "anacron", "useradd", "userdel", "usermod", "groupadd", "groupdel", "groupmod", "gpasswd", "passwd", "chpasswd", "chage", "newusers"}

// exportFiles are the files of which every line is copied. syslog and messages repeat them, among everything else.
const exportFiles = `/(?:auth\.log|secure|audit\.log|cron|cron\.log|kern\.log)(?:[-.]\d+)?$`

// ExportState is the last result.
type ExportState struct {
	Enabled bool `json:"enabled"`
	// Until is the end of what was copied.
	Until         time.Time  `json:"until,omitzero"`
	Since         *time.Time `json:"since,omitempty"`
	LastSuccessAt *time.Time `json:"last_success_at,omitempty"`
	Error         string     `json:"error,omitempty"`
}

// Problem says why the copy is too old, "" when it is not.
func (s ExportState) Problem(now time.Time) string {
	last := s.LastSuccessAt
	if last == nil || (s.Since != nil && last.Before(*s.Since)) {
		last = s.Since
	}
	if !s.Enabled || last == nil || now.Sub(*last) < exportStale {
		return ""
	}
	msg := "The security logs were last copied to S3 at " + last.UTC().Format("2006-01-02 15:04 UTC") + "."
	if s.LastSuccessAt == nil {
		msg = "The security logs have not been copied to S3 yet."
	}
	if s.Error != "" {
		msg += " Last error: " + s.Error
	}
	return msg
}

// Exporter makes the copies. It runs in one process.
type Exporter struct {
	Store    *Store
	DB       *query.DB
	Settings func(ctx context.Context) (serversettings.Backup, error)
	// Objects opens the target (default backup.S3Store).
	Objects func(t config.BackupS3) objstore.Store
	Log     *slog.Logger
	Now     func() time.Time
}

// Run copies until ctx ends.
func (x *Exporter) Run(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		if err := x.Once(ctx); err != nil && ctx.Err() == nil {
			x.Log.Warn("cannot copy the security logs", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Once copies what is due.
func (x *Exporter) Once(ctx context.Context) error {
	now := time.Now().UTC()
	if x.Now != nil {
		now = x.Now().UTC()
	}
	set, err := x.Settings(ctx)
	if err != nil {
		return err
	}
	var st ExportState
	if _, _, err := postgres.GetSystemState(ctx, x.Store.pool, ExportStateKey, &st); err != nil {
		return err
	}
	on := set.SecurityLogs && set.S3.URL != ""
	if !on {
		if !st.Enabled {
			return nil
		}
		st.Enabled, st.Since, st.Error = false, nil, ""
		return postgres.PutSystemState(ctx, x.Store.pool, ExportStateKey, st)
	}
	if !st.Enabled {
		st.Enabled, st.Since = true, &now
	}
	switch {
	case st.Until.IsZero():
		st.Until = now.Add(-exportFirst).Truncate(exportSlice)
	case now.Sub(st.Until) > exportBack:
		x.Log.Warn("security logs were not copied for too long; some are left out", "from", st.Until, "to", now.Add(-exportBack))
		st.Until = now.Add(-exportBack).Truncate(exportSlice)
	}
	end := now.Add(-exportDelay).Truncate(exportSlice)
	for st.Until.Before(end) {
		if set.S3Err != nil {
			err = errors.New("the stored secret key cannot be decrypted (OPENLOG_SECRETS_KEY changed?): enter it again")
		} else {
			err = x.slice(ctx, set, st.Until)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			st.Error = Clean(err.Error(), 500)
			break
		}
		st.Until, st.LastSuccessAt, st.Error = st.Until.Add(exportSlice), &now, ""
		if err := postgres.PutSystemState(ctx, x.Store.pool, ExportStateKey, st); err != nil {
			return err
		}
	}
	return errors.Join(err, postgres.PutSystemState(ctx, x.Store.pool, ExportStateKey, st))
}

type exportOrg struct{ ID, Tenant string }

func (x *Exporter) slice(ctx context.Context, set serversettings.Backup, from time.Time) error {
	open := x.Objects
	if open == nil {
		open = backup.S3Store
	}
	rows, err := x.Store.pool.Query(ctx, "SELECT id::text, tenant_id FROM organizations WHERE deleted_at IS NULL ORDER BY id")
	if err != nil {
		return err
	}
	orgs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[exportOrg])
	if err != nil {
		return err
	}
	to := open(set.S3)
	for _, o := range orgs {
		// The tenant id is not used: it may hold characters that mean something in an address.
		p := &exportParts{ctx: ctx, to: to, keys: set.Recipients, name: "security-logs/" + o.ID + "/" + from.Format("2006/01/02/1504")}
		if err := errors.Join(x.telemetry(ctx, o, from, p), x.records(ctx, o, from, p)); err != nil {
			return err
		}
		if err := p.flush(); err != nil {
			return err
		}
	}
	return nil
}

func (x *Exporter) telemetry(ctx context.Context, o exportOrg, from time.Time, p *exportParts) error {
	sc, err := x.DB.Scope(o.Tenant)
	if err != nil {
		return err
	}
	for at := from; at.Before(from.Add(exportSlice)); at = at.Add(exportWindow) {
		logs := selectRecords(sc, systemLogSources)
		whereTime(logs, at, at.Add(exportWindow))
		logs.Where("(attributes[{attr0:String}] = 'journald' AND attributes[{attr2:String}] IN {programs:Array(String)} OR attributes[{attr0:String}] = 'file' AND match(attributes[{attr1:String}], {files:String}))").
			Param("programs", exportPrograms).Param("files", exportFiles)
		rows, err := sc.Query(ctx, logs.OrderBy("ts", "hid").Limit(exportRows))
		if err != nil {
			return err
		}
		n := 0
		for rows.Next() {
			r, err := scanRecord(rows.Scan)
			if err != nil {
				rows.Close()
				return err
			}
			n++
			if err := p.add("log", r.At, map[string]any{"host_id": r.HostID, "host_name": r.HostName, "body": r.Body, "attributes": r.Attributes, "host_verified": r.Verified}); err != nil {
				rows.Close()
				return err
			}
		}
		err = errors.Join(rows.Err(), rows.Close())
		if err == nil && n == exportRows {
			err = p.add("truncated", at, map[string]any{"what": "log", "rows": n})
		}
		if err != nil {
			return err
		}
		events, err := ClickHouseSensor{DB: x.DB}.exported(ctx, o.Tenant, at, at.Add(exportWindow))
		if err != nil {
			return err
		}
		for _, e := range events {
			if !json.Valid([]byte(e.Detail)) { // must not hold up everything after it
				b, _ := json.Marshal(e.Detail)
				e.Detail = string(b)
			}
			if err := p.add("sensor_event", e.At, map[string]any{"host_id": e.HostID, "host_name": e.HostName, "kind": e.Kind, "event_id": e.EventID, "detail": json.RawMessage(e.Detail)}); err != nil {
				return err
			}
		}
		if len(events) == exportRows {
			if err := p.add("truncated", at, map[string]any{"what": "sensor_event", "rows": len(events)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c ClickHouseSensor) exported(ctx context.Context, tenantID string, from, to time.Time) ([]SensorRow, error) {
	files, err := c.Events(ctx, tenantID, true, from, to, SensorPosition{}, exportRows)
	if err != nil {
		return nil, err
	}
	rest, err := c.Events(ctx, tenantID, false, from, to, SensorPosition{}, exportRows)
	return append(files, rest...), err
}

// records adds what PostgreSQL holds. It is in the daily backup too; this is what happened since the last one.
func (x *Exporter) records(ctx context.Context, o exportOrg, from time.Time, p *exportParts) error {
	for kind, sql := range map[string]string{
		"finding": "SELECT updated_at, to_jsonb(f) - 'fingerprint' FROM security_findings f WHERE org_id = $1::uuid AND updated_at >= $2 AND updated_at < $3 ORDER BY updated_at LIMIT $4",
		"audit":   "SELECT created_at, to_jsonb(a) FROM audit_log a WHERE org_id = $1::uuid AND created_at >= $2 AND created_at < $3 ORDER BY created_at LIMIT $4",
	} {
		rows, err := x.Store.pool.Query(ctx, sql, o.ID, from, from.Add(exportSlice), exportRows)
		if err != nil {
			return err
		}
		for rows.Next() {
			var (
				at  time.Time
				raw []byte
			)
			if err := rows.Scan(&at, &raw); err != nil {
				rows.Close()
				return err
			}
			if err := p.add(kind, at, map[string]any{"record": json.RawMessage(raw)}); err != nil {
				rows.Close()
				return err
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

// exportParts writes the objects of one organization and slice.
type exportParts struct {
	ctx  context.Context
	to   objstore.Store
	keys []string
	name string

	n   int
	buf bytes.Buffer
	gz  *gzip.Writer
}

func (p *exportParts) add(kind string, at time.Time, fields map[string]any) error {
	fields["type"], fields["time"] = kind, at.UTC().Format(time.RFC3339Nano)
	b, err := json.Marshal(fields)
	if err != nil {
		return fmt.Errorf("%s: %w", kind, err)
	}
	if p.gz == nil {
		p.gz = gzip.NewWriter(&p.buf)
	}
	if _, err := p.gz.Write(append(b, '\n')); err != nil {
		return err
	}
	if p.buf.Len() >= exportPart {
		return p.flush()
	}
	return nil
}

// flush writes what there is; nothing is written for a quarter of an hour without records.
func (p *exportParts) flush() error {
	if p.gz == nil {
		return nil
	}
	if err := p.gz.Close(); err != nil {
		return err
	}
	name, body := p.name, p.buf.Bytes()
	if p.n++; p.n > 1 {
		name += fmt.Sprintf("-%d", p.n)
	}
	name += ".ndjson.gz"
	if len(p.keys) > 0 {
		var enc bytes.Buffer
		if err := backup.Encrypt(&enc, p.keys, body); err != nil {
			return err
		}
		name, body = name+".age", enc.Bytes()
	}
	ctx, cancel := context.WithTimeout(p.ctx, 5*time.Minute)
	defer cancel()
	if err := p.to.Put(ctx, name, bytes.NewReader(body), int64(len(body))); err != nil {
		return err
	}
	p.gz = nil
	p.buf.Reset()
	return nil
}
