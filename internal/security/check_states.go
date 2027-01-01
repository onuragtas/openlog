package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// What is wrong with a check itself: it does not run, it went silent, or the audit log its watch reads is off. None of it may look like
// "nothing was found".

// States of CategoryCheckState (field State).
const (
	StateCheckFailed = "check_failed"
	StateCheckSilent = "check_silent"
	StateAuditOff    = "audit_off"
	StateAuditSetup  = "audit_setup"
	StateAuditSilent = "audit_silent"
)

const (
	checkSilentAfter = 15 * time.Minute
	// failuresBefore is how many runs in a row fail before it is a finding: a database that restarts is no news. A check that runs seldom
	// is reported at its first failure.
	failuresBefore = 2
	seldom         = 30 * time.Minute
	// unreadableFor is how long a line that could not be read counts.
	unreadableFor = time.Hour
)

// problemText explains a code of an inspection in the languages of the consoles, and says whether it means that the watch may see
// nothing.
var problemText = map[string]struct {
	off bool
	Text
}{
	customcheck.ProblemAuditMissing:        {true, Text{"the audit extension (pgaudit, server_audit) is not loaded", "denetim eklentisi (pgaudit, server_audit) yüklü değil"}},
	customcheck.ProblemAuditOff:            {true, Text{"the audit log is switched off", "denetim logu kapalı"}},
	customcheck.ProblemAuditClasses:        {true, Text{"the audit log leaves out schema and privilege changes, or the access to tables", "denetim logunda şema ve yetki değişiklikleri ya da tablolara erişim yok"}},
	customcheck.ProblemAuditRole:           {true, Text{"pgaudit.role is empty or names a role that does not exist, so no table is audited", "pgaudit.role boş ya da olmayan bir rolün adı; hiçbir tablo denetlenmiyor"}},
	customcheck.ProblemAuditOverride:       {true, Text{"a role or database has an audit setting of its own, which can hide what it does", "bir rolün ya da veritabanının kendi denetim ayarı var; yaptıklarını gizleyebilir"}},
	customcheck.ProblemConnections:         {true, Text{"connections are not logged", "bağlantılar loglanmıyor"}},
	customcheck.ProblemLinePrefix:          {true, Text{"the log lines do not say which role did it, on which database and from where (log_line_prefix)", "log satırları hangi rolün, hangi veritabanında, nereden yaptığını söylemiyor (log_line_prefix)"}},
	customcheck.ProblemTableNotAudited:     {true, Text{"writes to this table are not audited: the audit role lacks INSERT, UPDATE or DELETE on it", "bu tabloya yazma denetlenmiyor: denetim rolünün INSERT, UPDATE ya da DELETE izni yok"}},
	customcheck.ProblemDecoyNotAudited:     {true, Text{"the decoy table is not audited: the audit role lacks a right on it", "yem tablo denetlenmiyor: denetim rolünün bu tabloda bir izni eksik"}},
	customcheck.ProblemTableMissing:        {false, Text{"this table does not exist", "bu tablo yok"}},
	customcheck.ProblemDecoyRoleMissing:    {false, Text{"the decoy account does not exist", "yem hesap yok"}},
	customcheck.ProblemDecoyRoleNoLogin:    {false, Text{"the decoy account may not sign in; give it LOGIN, so that it looks real", "yem hesap giriş yapamıyor; gerçek görünmesi için LOGIN verin"}},
	customcheck.ProblemDecoyRolePrivileged: {false, Text{"the decoy account has a right, a membership or an administrator's attribute: its password opens something", "yem hesabın bir yetkisi, üyeliği ya da yönetici özelliği var: parolası bir yeri açıyor"}},
	customcheck.ProblemDecoyTableMissing:   {false, Text{"the decoy table does not exist", "yem tablo yok"}},
	customcheck.ProblemValuesInLog:         {false, Text{"the audit log holds statements, and with them values", "denetim logunda sorgu metinleri, dolayısıyla değerler var"}},
}

// checkErrors explains the codes of a run that failed, for both consoles. Those of a database that are not here are shown as they are.
var checkErrors = map[string]Text{
	"not_allowed":             {"The host does not let queries from openlog run on this database (sql_from_openlog).", "Sunucu, openlog'dan gelen sorguların bu veritabanında çalışmasına izin vermiyor (sql_from_openlog)."},
	"unknown_database":        {"The host has no database with this name in custom_checks.databases.", "Sunucunun custom_checks.databases ayarında bu adda bir veritabanı yok."},
	"timeout":                 {"The query took longer than its time limit.", "Sorgu süre sınırını aştı."},
	"connection":              {"The host cannot reach the database.", "Sunucu veritabanına ulaşamıyor."},
	"password_unavailable":    {"The host cannot read the password of the database account.", "Sunucu, veritabanı hesabının parolasını okuyamıyor."},
	"superuser_refused":       {"The database account is an administrator. Give the checks an account that can only read.", "Veritabanı hesabı yönetici. Kontrollere yalnız okuyabilen bir hesap verin."},
	"privileged_role_refused": {"The database account may read the server's files or end sessions of others. Give the checks an account that can only read.", "Veritabanı hesabı sunucunun dosyalarını okuyabiliyor ya da başkalarının oturumunu kapatabiliyor. Kontrollere yalnız okuyabilen bir hesap verin."},
	"not_one_row":             {"A number check needs exactly one row.", "Sayı kontrolü tam bir satır ister."},
	"no_value":                {"The number is NULL. Use coalesce(…, 0) if that means zero.", "Sayı NULL. Sıfır demekse coalesce(…, 0) kullanın."},
	"not_a_number":            {"The first column is not a number.", "İlk kolon sayı değil."},
	"invalid_definition":      {"The agent of the host is older and does not understand this check.", "Sunucudaki agent daha eski, bu kontrolü anlamıyor."},
	"sqlstate_42501":          {"The database account may not read one of these tables or columns.", "Veritabanı hesabının bu tablolardan ya da kolonlardan birini okuma yetkisi yok."},
	"sqlstate_42P01":          {"One of the tables does not exist.", "Tablolardan biri yok."},
	"sqlstate_42703":          {"One of the columns does not exist.", "Kolonlardan biri yok."},
	"sqlstate_42601":          {"The query is not one valid SELECT.", "Sorgu tek ve geçerli bir SELECT değil."},
	"sqlstate_0A000":          {"The database does not allow this inside a check. Write one plain SELECT.", "Veritabanı buna bir kontrolün içinde izin vermiyor. Tek ve sade bir SELECT yazın."},
	"sqlstate_25006":          {"The query tried to write. Checks can only read.", "Sorgu yazmaya çalıştı. Kontroller yalnız okuyabilir."},
	"sqlstate_57014":          {"The query took longer than its time limit.", "Sorgu süre sınırını aştı."},
	"sqlstate_28P01":          {"The database refused the account or its password.", "Veritabanı hesabı ya da parolayı reddetti."},
	"mysql_1045":              {"The database refused the account or its password.", "Veritabanı hesabı ya da parolayı reddetti."},
	"mysql_1142":              {"The database account may not read one of these tables.", "Veritabanı hesabının bu tablolardan birini okuma yetkisi yok."},
	"mysql_1143":              {"The database account may not read one of these columns.", "Veritabanı hesabının bu kolonlardan birini okuma yetkisi yok."},
	"mysql_1146":              {"One of the tables does not exist.", "Tablolardan biri yok."},
	"mysql_1054":              {"One of the columns does not exist.", "Kolonlardan biri yok."},
	"mysql_1064":              {"The query is not one valid SELECT.", "Sorgu tek ve geçerli bir SELECT değil."},
	"mysql_1792":              {"The query tried to write. Checks can only read.", "Sorgu yazmaya çalıştı. Kontroller yalnız okuyabilir."},
	"mysql_1969":              {"The query took longer than its time limit.", "Sorgu süre sınırını aştı."},
	"mysql_3024":              {"The query took longer than its time limit.", "Sorgu süre sınırını aştı."},
}

// CheckErrorText explains why a check did not run; nil = the code says all there is.
func CheckErrorText(code string) *Text {
	if t, ok := checkErrors[code]; ok {
		return &t
	}
	return nil
}

// ProblemText explains what is wrong with the audit log of a database.
func ProblemText(code string) *Text {
	if t, ok := problemText[code]; ok {
		return &t.Text
	}
	return nil
}

// problemLines is a problem only the log itself shows.
const problemLines = "line_prefix"

func (s *sensorRun) checkStates(ctx context.Context) error {
	st := s.e.store
	checks, err := st.ListChecks(ctx, s.st.OrgID)
	if err != nil {
		return err
	}
	var failed, silent, off, setup, quiet []hostState
	state := func(c *Check, at time.Time, reason, detail, text string) hostState {
		database := ""
		if c.Definition.Query != nil {
			database = c.Definition.Query.Database
		} else {
			database = c.Definition.Watch.Database
		}
		return hostState{host: c.Definition.HostID, name: c.HostName, at: at, text: text,
			check: map[string]string{"Check": c.ID, "Name": c.Definition.Name, "Database": database, "Reason": reason, "Detail": detail}}
	}
	for i := range checks {
		c := &checks[i]
		if !c.Enabled {
			continue
		}
		if r := c.State; r != nil && c.reports() {
			if r.Status == customcheck.StatusError && (r.Failures >= failuresBefore || c.interval() >= seldom) {
				failed = append(failed, state(c, r.StartedAt, r.Error, "", strings.TrimSpace(fmt.Sprintf("%s, %d runs in a row. %s", r.Error, r.Failures, checkErrors[r.Error].EN))))
			} else if r.Status != customcheck.StatusError && r.Result.Truncated && c.Definition.Query != nil && c.Definition.Query.Kind == customcheck.KindEvents {
				failed = append(failed, state(c, r.StartedAt, "too_many_rows", "", fmt.Sprintf("more than %d new rows in one run; those that were left out are not reported", customcheck.EventRows)))
			}
			for _, p := range r.Result.Problems {
				known, ok := problemText[p.Code]
				text := orDefault(known.EN, p.Code)
				if p.Subject != "" {
					text = p.Subject + ": " + text
				}
				if x := state(c, r.StartedAt, p.Code, p.Subject, text); known.off || !ok {
					off = append(off, x)
				} else {
					setup = append(setup, x)
				}
			}
		}
		if c.silent(s.now) {
			at := c.lastResult()
			text := "no result since " + at.UTC().Format(time.RFC3339)
			if c.State == nil {
				text = "no host has run it since it was switched on or edited at " + at.UTC().Format(time.RFC3339)
			}
			silent = append(silent, state(c, at, "", "", text))
		}
		if c.Definition.Watch == nil {
			continue
		}
		if at, ok := c.quiet(s.now); ok {
			quiet = append(quiet, state(c, at, "", "", "no line of this database since "+at.UTC().Format(time.RFC3339)))
		}
		if c.State != nil && c.State.UnreadableAt != nil && s.now.Sub(*c.State.UnreadableAt) < unreadableFor && !hasProblem(c.State.Result.Problems, problemLines) {
			off = append(off, state(c, *c.State.UnreadableAt, problemLines, "", "lines of the audit log do not say which role did it, on which database and from where; they cannot be judged"))
		}
	}
	for _, x := range []struct {
		state string
		now   []hostState
	}{{StateCheckFailed, failed}, {StateAuditOff, off}, {StateAuditSetup, setup}} {
		if err := s.syncState(ctx, x.state, x.now); err != nil {
			return err
		}
	}
	// Silence is judged only against an ingest that was listening for all of it.
	if ok, err := st.ingestListening(ctx, s.now, checkSilentAfter); err != nil || !ok {
		return err
	}
	if err := s.syncState(ctx, StateCheckSilent, silent); err != nil {
		return err
	}
	return s.syncState(ctx, StateAuditSilent, quiet)
}

func hasProblem(list []customcheck.Problem, code string) bool {
	for _, p := range list {
		if p.Code == code {
			return true
		}
	}
	return false
}

// pruneChecks deletes what no longer has a use.
func (s *Store) pruneChecks(ctx context.Context, now time.Time) error {
	b := &pgx.Batch{}
	b.Queue(`DELETE FROM security_check_runs WHERE last_at < $1`, now.Add(-checkHistoryKept))
	b.Queue(`DELETE FROM security_check_tests WHERE created_at < $1`, now.Add(-time.Hour))
	b.Queue(`DELETE FROM security_check_hosts WHERE last_seen_at < $1`, now.Add(-30*24*time.Hour))
	return s.pool.SendBatch(ctx, b).Close()
}
