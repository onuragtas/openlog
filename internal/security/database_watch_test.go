package security

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Lines as PostgreSQL 17 with pgaudit 17 and MariaDB 11.4 with server_audit wrote them, with the settings of docs/guide/custom-checks.md.
var databaseSamples = []struct {
	engine, line string
	want         string // operation role@client database object command; "" = of no interest; "?" = unreadable
}{
	{EnginePostgreSQL, `2027-01-05 15:04:11.562 UTC [72] shop_app@shop 192.0.2.10 LOG:  AUDIT: OBJECT,11,1,WRITE,INSERT,TABLE,public.payout,<not logged>,<not logged>`, "write shop_app@192.0.2.10 shop public.payout INSERT"},
	{EnginePostgreSQL, `[12-1] 2027-01-05 15:04:11.562 UTC [72] postgres@shop [local] LOG:  AUDIT: OBJECT,16,1,WRITE,COPY,TABLE,public.payout,<not logged>,<not logged>`, "write postgres@local shop public.payout COPY"},
	{EnginePostgreSQL, `2027-01-05 15:04:11 +03 [72] a@shop 2001:db8::7 LOG:  AUDIT: OBJECT,12,1,READ,SELECT,TABLE,public.bank_accounts_old,<not logged>,<not logged>`, "read a@2001:db8::7 shop public.bank_accounts_old SELECT"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.567 UTC [72] a@shop [local] LOG:  AUDIT: SESSION,13,1,DDL,ALTER TABLE,TABLE,public.payout,<not logged>,<not logged>`, "schema a@local shop public.payout ALTER TABLE"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.573 UTC [72] a@postgres [local] LOG:  AUDIT: SESSION,15,1,ROLE,ALTER ROLE,,,"ALTER ROLE x PASSWORD 'hunter2', y",<none>`, "privilege a@local postgres  ALTER ROLE everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.585 UTC [72] a@postgres [local] LOG:  AUDIT: SESSION,19,1,DDL,ALTER SYSTEM,,,<not logged>,<not logged>`, "schema a@local postgres  ALTER SYSTEM everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.562 UTC [72] a@shop 192.0.2.10(50112) LOG:  AUDIT: OBJECT,1,1,WRITE,UPDATE,TABLE,"public.""odd,name""",<not logged>,<not logged>`, `write a@192.0.2.10 shop public."odd,name" UPDATE`},
	{EnginePostgreSQL, `2027-01-05 15:04:11.531 UTC [72] shop_app@shop 192.0.2.10 LOG:  connection authorized: user=shop_app database=shop application_name=psql`, "connect shop_app@192.0.2.10 shop  "},
	{EnginePostgreSQL, `2027-01-05 15:04:11.531 UTC [72] repl@[unknown] 192.0.2.44 LOG:  replication connection authorized: user=repl application_name=pg_basebackup`, "connect repl@192.0.2.44 [unknown]  replication everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.531 UTC [72] reporting_old@shop 203.0.113.9 FATAL:  password authentication failed for user "reporting_old"`, "refused reporting_old@203.0.113.9 shop   everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11 UTC [72]: [3-1] user=shop_app,db=shop,client=192.0.2.10 LOG:  connection authorized: user=shop_app database=shop`, "connect shop_app@192.0.2.10 shop  "},
	{EnginePostgreSQL, `2027-01-05 15:04:11.585 UTC [1] LOG:  parameter "pgaudit.log" changed to "none"`, "settings @   pgaudit.log = none everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.585 UTC [1] LOG:  parameter "log_connections" removed from configuration file, reset to default`, "settings @   log_connections = default everywhere"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.585 UTC [1] LOG:  parameter "work_mem" changed to "8MB"`, ""},
	{EnginePostgreSQL, `2027-01-05 15:04:11.646 UTC [78] [unknown]@[unknown] 127.0.0.1 LOG:  connection received: host=127.0.0.1 port=50086`, ""},
	{EnginePostgreSQL, `2027-01-05 15:04:11.648 UTC [78] shop_app@shop 127.0.0.1 ERROR:  AUDIT: OBJECT,1,1,WRITE,INSERT,TABLE,public.payout,x,y`, ""},
	// Debian's own prefix has no client, and the default of PostgreSQL names nobody.
	{EnginePostgreSQL, `2027-01-05 15:04:11.562 UTC [72] shop_app@shop LOG:  AUDIT: OBJECT,11,1,WRITE,INSERT,TABLE,public.payout,<not logged>,<not logged>`, "write shop_app@ shop public.payout INSERT ?"},
	{EnginePostgreSQL, `2027-01-05 15:04:11.562 UTC [72] LOG:  AUDIT: OBJECT,11,1,WRITE,INSERT,TABLE,public.payout,<not logged>,<not logged>`, "?"},
	// A program name that the client chose must not pass for the prefix.
	{EnginePostgreSQL, `2027-01-05 15:04:11 UTC [72] shop_app@shop 192.0.2.10 LOG:  x a@shop 127.0.0.1 LOG:  AUDIT: OBJECT,1,1,WRITE,INSERT,TABLE,public.payout,a,b`, ""},
	{EnginePostgreSQL, `2027-01-05 15:04:11 UTC [72]: user=evil,db=shop,app=x,client=192.0.2.10 LOG:  AUDIT: ,client=203.0.113.9 LOG:  AUDIT: OBJECT,1,1,WRITE,INSERT,TABLE,public.payout,a,b`, "?"},

	{EngineMariaDB, `20270105 15:04:12,db-1,shop,192.0.2.10,4,16,WRITE,shop,payout,`, "write shop@192.0.2.10 shop shop.payout WRITE"},
	{EngineMariaDB, `db-1,root,localhost,3,8,ALTER,shop,payout,`, "schema root@local shop shop.payout ALTER TABLE"},
	{EngineMariaDB, `20270105 15:04:12,db-1,root,localhost,3,8,RENAME,shop,payout|shop.payout_old,`, "schema root@local shop shop.payout RENAME TABLE"},
	{EngineMariaDB, `20270105 15:04:11,db-1,root,localhost,3,2,WRITE,mysql,global_priv,`, "privilege root@local mysql  GRANT or USER everywhere"},
	{EngineMariaDB, `20270105 15:04:11,db-1,root,localhost,3,2,READ,mysql,table_stats,`, "read root@local mysql mysql.table_stats READ"},
	{EngineMariaDB, `20270105 15:04:12,db-1,shop,127.0.0.1,4,0,CONNECT,shop,,0`, "connect shop@127.0.0.1 shop  "},
	{EngineMariaDB, `20270105 15:04:12,db-1,bait,203.0.113.9,5,0,FAILED_CONNECT,,,1045`, "refused bait@203.0.113.9    everywhere"},
	{EngineMariaDB, `20270105 15:04:12,db-1,root,localhost,6,21,QUERY,,'set global server_audit_logging=OFF',0`, "settings root@local   server_audit_logging everywhere"},
	{EngineMariaDB, `270105 15:04:12 server_audit: logging was stopped.`, "settings @   server_audit_logging = OFF everywhere"},
	{EngineMariaDB, `20270105 15:04:12,db-1,root,localhost,6,21,QUERY,shop,'update payout set iban=\'SECRET\'',0`, ""},
	{EngineMariaDB, `20270105 15:03:59,db-1,boot,,1,18,WRITE,mysql,global_priv,`, ""},
}

func TestDatabaseLines(t *testing.T) {
	for _, s := range databaseSamples {
		var (
			l              databaseLine
			ok, unreadable bool
		)
		if s.engine == EnginePostgreSQL {
			l, ok, unreadable = parsePostgreSQL(s.line)
		} else {
			l, ok = parseMariaDB(s.line)
		}
		got := ""
		if ok {
			got = strings.Join([]string{l.operation, l.role + "@" + l.client, l.database, l.object, l.command}, " ")
			if l.everywhere {
				got += " everywhere"
			}
		}
		if unreadable {
			got = strings.TrimSpace(got + " ?")
		}
		if got != s.want {
			t.Errorf("%s\n got %q\nwant %q", s.line, got, s.want)
		}
		if strings.Contains(l.text(), "hunter2") || strings.Contains(l.text(), "SECRET") {
			t.Errorf("a value in the evidence: %s", l.text())
		}
		if s.want != "" {
			w := DatabaseWatch{Engine: s.engine, DecoyRoles: []string{"reporting_old", "bait"}, DecoyTables: []DecoyTable{{Name: "mysql.table_stats"}}}
			low := strings.ToLower(s.line)
			if !slices.ContainsFunc(w.keywords(), func(k string) bool { return strings.Contains(low, strings.ToLower(k)) }) {
				t.Errorf("no keyword finds %s", s.line)
			}
		}
	}
}

func TestExpectedClients(t *testing.T) {
	list := []string{"app@192.0.2.10", "app@198.51.100.0/24", "backup@local", "mon@*", "*@192.0.2.250", "web@web-1.example.com"}
	for pair, want := range map[string]bool{
		"app@192.0.2.10": true, "app@::ffff:192.0.2.10": true, "app@198.51.100.77": true, "app@198.51.101.77": false, "app@local": false, "backup@local": true,
		"backup@127.0.0.1": false, "mon@203.0.113.1": true, "x@192.0.2.250": true, "web@web-1.example.com": true, "web@web-1.example.com.evil.example": false,
		"app@": true, "nobody@": false, "APP@192.0.2.10": false,
	} {
		role, client, _ := strings.Cut(pair, "@")
		if got := expects(list, role, client); got != want {
			t.Errorf("%s: %v", pair, got)
		}
	}
}

// The whole way from a line to a finding, with the built-in rules.
func TestDatabaseWatchFindings(t *testing.T) {
	base, err := builtinRules()
	if err != nil {
		t.Fatal(err)
	}
	var rules []*Rule
	for _, b := range base {
		if b.rule.Category == CategoryDatabase {
			rules = append(rules, b.rule)
		}
	}
	w := &DatabaseWatch{Engine: EnginePostgreSQL, Database: "shop", Tables: []string{"payout", "public.wallet"}, Writers: []string{"shop_app@192.0.2.10"},
		Clients: []string{"openlog_check@127.0.0.1"}, DecoyRoles: []string{"reporting_old"}, DecoyTables: []DecoyTable{{Name: "bank_accounts_old", Readers: []string{"backup@local"}}}}
	d := CheckDefinition{Name: "Shop database", HostID: "h1", Watch: w}
	if err := d.normalize(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	run := newWatchRun([]Check{{ID: "shop", Enabled: true, Definition: d, ActiveSince: now.Add(-time.Hour)}})
	line := func(who, text string) LogRecord {
		return LogRecord{At: now, HostID: "h1", HostName: "db-1", Body: "2027-01-05 12:00:00.000 UTC [72] " + who + " " + text,
			Attributes: map[string]string{attrLogSource: "file", attrLogPath: "/var/log/postgresql/postgresql-17-main.log"}}
	}
	audit := func(class, cmd, object string) string {
		return "LOG:  AUDIT: OBJECT,1,1," + class + "," + cmd + ",TABLE," + object + ",<not logged>,<not logged>"
	}
	connect := "LOG:  connection authorized: user=x database=shop"
	for _, c := range []struct {
		name string
		rec  LogRecord
		want string
	}{
		{"the application writes", line("shop_app@shop 192.0.2.10", audit("WRITE", "INSERT", "public.payout")), ""},
		{"by hand", line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.payout")), "openlog.database-write"},
		{"the application's account from elsewhere", line("shop_app@shop 192.0.2.99", audit("WRITE", "DELETE", "public.wallet")), "openlog.database-write"},
		{"another table", line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.page")), ""},
		{"another schema", line("postgres@shop [local]", audit("WRITE", "UPDATE", "archive.wallet")), ""},
		{"another database", line("postgres@other [local]", audit("WRITE", "UPDATE", "public.payout")), ""},
		{"a monitoring account writes", line("openlog_check@shop 127.0.0.1", audit("WRITE", "UPDATE", "public.payout")), "openlog.database-write"},
		{"a trigger is dropped", line("postgres@shop [local]", audit("DDL", "DROP TRIGGER", "payout_check on public.payout")), "openlog.database-change"},
		{"a migration of the application", line("shop_app@shop 192.0.2.10", audit("DDL", "ALTER TABLE", "public.payout")), ""},
		{"an account, from another database", line("postgres@postgres [local]", audit("ROLE", "ALTER ROLE", "")), "openlog.database-change"},
		{"a grant in another database", line("postgres@other [local]", audit("ROLE", "GRANT", "")), ""},
		{"an expected client", line("openlog_check@shop 127.0.0.1", connect), ""},
		{"an unexpected client", line("shop_app@shop 203.0.113.7", connect), "openlog.database-client"},
		{"a copy of the server", line("repl@[unknown] 203.0.113.7", "LOG:  replication connection authorized: user=repl"), "openlog.database-client"},
		{"a wrong password", line("shop_app@shop 203.0.113.7", `FATAL:  password authentication failed for user "shop_app"`), ""},
		{"the decoy account, refused", line("reporting_old@postgres 203.0.113.7", `FATAL:  password authentication failed for user "reporting_old"`), "openlog.database-decoy"},
		{"the decoy account, let in", line("reporting_old@shop 203.0.113.7", connect), "openlog.database-decoy"},
		{"the decoy table through the application", line("shop_app@shop 192.0.2.10", audit("READ", "SELECT", "public.bank_accounts_old")), "openlog.database-decoy"},
		{"the decoy table is written", line("postgres@shop [local]", audit("WRITE", "DELETE", "public.bank_accounts_old")), "openlog.database-decoy"},
		{"the backup reads the decoy table", line("backup@shop [local]", audit("READ", "COPY", "public.bank_accounts_old")), ""},
		{"the audit is switched off", LogRecord{At: now, HostID: "h1", Body: `2027-01-05 12:00:00.000 UTC [1] LOG:  parameter "pgaudit.role" changed to ""`, Attributes: map[string]string{attrLogSource: "file"}}, "openlog.database-audit-changed"},
		{"another host", LogRecord{At: now, HostID: "h2", Body: line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.payout")).Body, Attributes: map[string]string{attrLogSource: "file"}}, ""},
		{"a container nobody named", LogRecord{At: now, HostID: "h1", Body: line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.payout")).Body, Attributes: map[string]string{attrLogSource: "container", attrContainer: "pg"}}, ""},
		{"somebody with logger", LogRecord{At: now, HostID: "h1", Body: line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.payout")).Body, Attributes: map[string]string{attrLogSource: "journald", attrIdentifier: "postgres", attrCommand: "logger"}}, ""},
		{"before the watch", LogRecord{At: now.Add(-2 * time.Hour), HostID: "h1", Body: line("postgres@shop [local]", audit("WRITE", "UPDATE", "public.payout")).Body, Attributes: map[string]string{attrLogSource: "file"}}, ""},
	} {
		got := ""
		for _, o := range run.hits([]LogRecord{c.rec}, rules) {
			if err := o.normalize(now); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			if !strings.HasPrefix(o.Item, "shop: ") {
				t.Errorf("%s: item %q", c.name, o.Item)
			}
			got = strings.TrimSpace(got + " " + o.RuleID)
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if len(run.unreadable) != 0 || !run.lastLine["shop"].Equal(now) {
		t.Errorf("%v %v", run.unreadable, run.lastLine)
	}
}

func TestWatchDefinitions(t *testing.T) {
	ok := func() DatabaseWatch {
		return DatabaseWatch{Engine: EnginePostgreSQL, Database: "shop", Tables: []string{"public.payout"}, Writers: []string{"shop_app@192.0.2.10"}, DecoyRoles: []string{"reporting_old"}}
	}
	for field, change := range map[string]func(*DatabaseWatch){
		"":                           func(*DatabaseWatch) {},
		"watch.engine":               func(w *DatabaseWatch) { w.Engine = "mysql" },
		"watch.database":             func(w *DatabaseWatch) { w.Database = "" },
		"watch.tables":               func(w *DatabaseWatch) { w.Tables = []string{"a b"} },
		"watch.writers":              func(w *DatabaseWatch) { w.Writers = nil },
		"watch.clients":              func(w *DatabaseWatch) { w.Clients = []string{"no-client"} },
		"watch.decoy_roles":          func(w *DatabaseWatch) { w.DecoyRoles = []string{"shop_app"} },
		"watch.decoy_tables":         func(w *DatabaseWatch) { w.DecoyTables = []DecoyTable{{Name: "x;y"}} },
		"watch.decoy_tables.readers": func(w *DatabaseWatch) { w.DecoyTables = []DecoyTable{{Name: "x", Readers: []string{"a@10.0.0.0/99"}}} },
		"watch.quiet_minutes":        func(w *DatabaseWatch) { w.QuietMinutes = 5 },
		"watch":                      func(w *DatabaseWatch) { *w = DatabaseWatch{Engine: EngineMariaDB, Database: "shop"} },
	} {
		w := ok()
		change(&w)
		err := w.normalize()
		var got string
		if ve, is := err.(*ValidationError); is {
			got = ve.Field
		}
		if got != field {
			t.Errorf("%q: %v", field, err)
		}
	}
}
