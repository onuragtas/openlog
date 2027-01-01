package security

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
)

// The compliance view (docs/contracts/security.md §11, D-164): which controls of CIS Controls v8 and ISO/IEC 27001:2022 Annex A
// something in openlog watches, and whether it has an open finding.
//
// It is a map and not an assessment. A control asks for processes and proof that no telemetry has, so the best it can say is that
// what openlog watches of a control has no open finding, and it says "not monitored" wherever nothing watches at the moment. The
// numbers identify the controls; the words are openlog's own, because the texts of both documents are copyrighted.

// Text is a text in the languages of the consoles.
type Text struct {
	EN string `json:"en"`
	TR string `json:"tr"`
}

// Status of a control.
const (
	ControlOpen         = "open_findings"
	ControlCovered      = "no_open_findings"
	ControlNotMonitored = "not_monitored"
)

// Why a check does not watch.
const (
	IdleDisabled = "disabled" // switched off
	IdleNoData   = "no_data"  // what it reads does not arrive
	IdleFailing  = "failing"  // it does not run, or runs into errors
	IdleOutdated = "outdated" // it ran, but not recently enough to rely on
)

// Checks that are not detection rules. A rule's check is "rule:" and its id.
const (
	CheckSystemLogs   = "system_logs"
	CheckInventory    = "host_inventory"
	CheckHostVulns    = "host_vulnerabilities"
	CheckAppLibraries = "app_libraries"
	CheckScanNetwork  = "scan_network"
	CheckScanWeb      = "scan_web"
	CheckScanCode     = "scan_code"
	CheckScanImage    = "scan_image"
	rulePrefix        = "rule:openlog."
)

// CheckState is what a check says now.
type CheckState struct {
	ID     string `json:"id"`
	Title  Text   `json:"title"`
	Active bool   `json:"active"`
	// Reason is why it is not active, "" when it is.
	Reason   string `json:"reason"`
	Open     int    `json:"open"`
	Accepted int    `json:"accepted"`
}

// Control is a control of a framework with the checks that watch a part of it.
type Control struct {
	ID       string       `json:"id"`
	Title    Text         `json:"title"`
	Status   string       `json:"status"`
	Open     int          `json:"open"`
	Accepted int          `json:"accepted"`
	Checks   []CheckState `json:"checks"`
}

// Framework is a list of controls. Total is how many the document has; openlog watches nothing of those that are not listed.
type Framework struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Total    int       `json:"total"`
	Controls []Control `json:"controls"`
}

var checkTitles = map[string]Text{
	CheckSystemLogs:                     {"System logs arrive from hosts", "Host'lardan sistem logu geliyor"},
	CheckInventory:                      {"Host inventory and its changes", "Host envanteri ve değişiklikleri"},
	CheckHostVulns:                      {"Known vulnerabilities in host packages", "Host paketlerindeki bilinen açıklar"},
	CheckAppLibraries:                   {"Known vulnerabilities in application libraries", "Uygulama kütüphanelerindeki bilinen açıklar"},
	CheckScanNetwork:                    {"Scans of hosts and networks", "Host ve ağ taramaları"},
	CheckScanWeb:                        {"Scans of domains and web pages", "Alan adı ve web taramaları"},
	CheckScanCode:                       {"Scans of repositories", "Repo taramaları"},
	CheckScanImage:                      {"Scans of container images", "Container image taramaları"},
	rulePrefix + "ssh-login-new-source": {"SSH login from a new address", "Yeni adresten SSH girişi"},
	rulePrefix + "ssh-success-after-failures": {"SSH login after repeated failures", "Art arda hatadan sonra SSH girişi"},
	rulePrefix + "ssh-password-login":         {"SSH login with a password", "Parolayla SSH girişi"},
	rulePrefix + "sudo-new-user":              {"First use of sudo by a user", "Bir kullanıcının ilk sudo kullanımı"},
	rulePrefix + "sudo-refused":               {"sudo refused", "Reddedilen sudo"},
	rulePrefix + "account-created":            {"Account created", "Hesap açıldı"},
	rulePrefix + "account-root-id":            {"Second account with root's id", "root kimlikli ikinci hesap"},
	rulePrefix + "privileged-group":           {"Member added to a privileged group", "Yetkili gruba üye eklendi"},
	rulePrefix + "password-changed":           {"Password changed", "Parola değişti"},
	rulePrefix + "log-tampering":              {"System log cleared or turned off", "Sistem logu silindi ya da kapatıldı"},
	rulePrefix + "journal-reset":              {"Journal rotated on request or replaced", "Journal istekle döndürüldü ya da değişti"},
	rulePrefix + "suspicious-command":         {"Suspicious command", "Şüpheli komut"},
}

type controlSpec struct {
	id     string
	title  Text
	checks []string
}

func rules(names ...string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = rulePrefix + n
	}
	return out
}

var frameworks = []struct {
	id, name string
	total    int
	controls []controlSpec
}{
	{"cis-v8", "CIS Controls v8", 153, []controlSpec{
		{"1.1", Text{"Know every server", "Her sunucuyu bil"}, []string{CheckInventory}},
		{"2.1", Text{"Know the installed software", "Kurulu yazılımı bil"}, []string{CheckInventory}},
		{"5.1", Text{"Know every account", "Her hesabı bil"}, rules("account-created")},
		{"5.4", Text{"Keep admin rights to few, separate accounts", "Yönetici yetkisini az ve ayrı hesapta tut"}, rules("account-root-id", "privileged-group", "sudo-new-user", "sudo-refused")},
		{"6.4", Text{"Remote access needs more than a password", "Uzaktan erişim paroladan fazlasını ister"}, rules("ssh-password-login")},
		{"7.5", Text{"Scan internal systems for vulnerabilities", "İç sistemlerde açık tara"}, []string{CheckHostVulns, CheckScanNetwork, CheckScanImage}},
		{"7.6", Text{"Scan what the internet can reach", "İnternetten erişilebileni tara"}, []string{CheckScanWeb}},
		{"7.7", Text{"Fix the vulnerabilities that were found", "Bulunan açıkları kapat"}, []string{CheckHostVulns, CheckAppLibraries, CheckScanNetwork, CheckScanWeb, CheckScanImage}},
		{"8.2", Text{"Logging is on and stays on", "Loglama açık ve açık kalıyor"}, append([]string{CheckSystemLogs}, rules("log-tampering", "journal-reset")...)},
		{"8.9", Text{"Logs are kept in one place", "Loglar tek yerde toplanıyor"}, []string{CheckSystemLogs}},
		{"8.11", Text{"Logs are reviewed", "Loglar inceleniyor"}, rules("ssh-login-new-source", "ssh-success-after-failures", "sudo-refused", "suspicious-command", "log-tampering")},
		{"13.2", Text{"Detect intrusions on servers", "Sunuculardaki sızmayı tespit et"}, rules("ssh-login-new-source", "ssh-success-after-failures", "suspicious-command")},
		{"16.4", Text{"Know the third-party code in applications", "Uygulamalardaki üçüncü taraf kodu bil"}, []string{CheckAppLibraries}},
		{"16.5", Text{"Keep third-party code up to date", "Üçüncü taraf kodu güncel tut"}, []string{CheckAppLibraries}},
		{"16.12", Text{"Check source code for flaws", "Kaynak kodda hata ara"}, []string{CheckScanCode}},
	}},
	{"iso-27001-2022", "ISO/IEC 27001:2022 Annex A", 93, []controlSpec{
		{"A.5.9", Text{"Know the assets", "Varlıkları bil"}, []string{CheckInventory}},
		{"A.5.16", Text{"Manage identities", "Kimlikleri yönet"}, rules("account-created", "account-root-id")},
		{"A.5.17", Text{"Protect passwords and keys", "Parola ve anahtarları koru"}, rules("password-changed", "ssh-password-login")},
		{"A.5.18", Text{"Give and review access rights", "Erişim yetkisini ver ve gözden geçir"}, rules("privileged-group")},
		{"A.8.2", Text{"Limit privileged access", "Ayrıcalıklı erişimi sınırla"}, rules("account-root-id", "privileged-group", "sudo-new-user", "sudo-refused")},
		{"A.8.5", Text{"Sign in securely", "Güvenli oturum aç"}, rules("ssh-login-new-source", "ssh-success-after-failures", "ssh-password-login")},
		{"A.8.7", Text{"Protect against malware", "Zararlı yazılıma karşı koru"}, rules("suspicious-command")},
		{"A.8.8", Text{"Manage technical vulnerabilities", "Teknik açıkları yönet"}, []string{CheckHostVulns, CheckAppLibraries, CheckScanNetwork, CheckScanWeb, CheckScanImage}},
		{"A.8.9", Text{"Control configuration", "Yapılandırmayı denetle"}, []string{CheckInventory}},
		{"A.8.15", Text{"Keep logs and protect them", "Log tut ve koru"}, append([]string{CheckSystemLogs}, rules("log-tampering", "journal-reset")...)},
		{"A.8.16", Text{"Watch for unusual activity", "Olağan dışı etkinliği izle"}, rules("ssh-login-new-source", "ssh-success-after-failures", "sudo-new-user", "sudo-refused", "suspicious-command")},
		{"A.8.19", Text{"Control software on live systems", "Canlı sistemdeki yazılımı denetle"}, []string{CheckInventory}},
		{"A.8.28", Text{"Write code securely", "Güvenli kod yaz"}, []string{CheckScanCode}},
		{"A.8.29", Text{"Test security before a release", "Güvenliği yayından önce test et"}, []string{CheckScanCode}},
	}},
}

// Compliance puts the state of the checks into the controls. A check without a state watches nothing.
func Compliance(states map[string]CheckState) []Framework {
	out := make([]Framework, 0, len(frameworks))
	for _, f := range frameworks {
		fw := Framework{ID: f.id, Name: f.name, Total: f.total, Controls: make([]Control, 0, len(f.controls))}
		for _, spec := range f.controls {
			c := Control{ID: spec.id, Title: spec.title, Status: ControlNotMonitored, Checks: make([]CheckState, 0, len(spec.checks))}
			for _, id := range spec.checks {
				st, ok := states[id]
				if !ok {
					st.Reason = IdleNoData
				}
				st.ID, st.Title = id, checkTitles[id]
				if st.Active {
					st.Reason = ""
					c.Status = ControlCovered
				}
				c.Open, c.Accepted = c.Open+st.Open, c.Accepted+st.Accepted
				c.Checks = append(c.Checks, st)
			}
			// What was found stays open when the check that found it stops.
			if c.Open > 0 {
				c.Status = ControlOpen
			}
			fw.Controls = append(fw.Controls, c)
		}
		out = append(out, fw)
	}
	return out
}

const (
	// rulesFresh is how long ago the rules may have been evaluated.
	rulesFresh = time.Hour
	// scanFresh is how old the last complete run of a scanner may be that does not announce its next one.
	scanFresh = 35 * 24 * time.Hour
)

// scanCheck says what a scope is, by its prefix and else by what the scanner is known for; "" when neither tells.
func scanCheck(scanner, scope string) string {
	// These look at mail and certificate records, and at the settings of an account: neither is a scan of a web service or of code.
	if scanner == ScannerName(scantarget.ScanDomain) || scanner == ScannerName(scantarget.ScanGitHub) {
		return ""
	}
	kind, _, _ := strings.Cut(strings.ToLower(scope), ":")
	switch kind {
	case "host", "network", "ip", "cidr":
		return CheckScanNetwork
	case "domain", "url", "web":
		return CheckScanWeb
	case "repository", "repo":
		return CheckScanCode
	case "image", "container":
		return CheckScanImage
	}
	switch scanner {
	case "openvas", "nessus", "nmap":
		return CheckScanNetwork
	case "nuclei", "zap":
		return CheckScanWeb
	case "semgrep", "codeql", "gosec", "gitleaks", "trufflehog":
		return CheckScanCode
	case "trivy", "grype":
		return CheckScanImage
	}
	return ""
}

// ComplianceStates reads what the rules and the scanners say; systemLogs tells whether hosts sent their system log lately. unmapped counts
// the open findings that belong to no check: of an organization's own rules, and of scans that openlog cannot place.
func (s *Store) ComplianceStates(ctx context.Context, orgID string, systemLogs bool) (states map[string]CheckState, unmapped int, err error) {
	now := s.clock()
	states = map[string]CheckState{}
	list, err := s.ListRules(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	streams, err := s.Streams(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	running := slices.ContainsFunc(streams, func(x StreamStatus) bool {
		return x.Stream == "builtin" && x.LastError == "" && x.LastRunAt != nil && now.Sub(*x.LastRunAt) < rulesFresh
	})
	for _, r := range list {
		if !r.Builtin {
			continue
		}
		st := CheckState{}
		switch {
		case !r.Enabled:
			st.Reason = IdleDisabled
		case r.Error != "" || !running:
			st.Reason = IdleFailing
		case !systemLogs:
			st.Reason = IdleNoData
		default:
			st.Active = true
		}
		states["rule:"+r.ID] = st
	}

	scopes, err := s.ScanScopes(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	for _, x := range scopes {
		id := scanCheck(x.Scanner, x.Scope)
		if id == "" {
			continue
		}
		st, seen := states[id]
		// One scope that is scanned is enough to watch; the page of the scans names the others.
		if x.LastCompleteAt != nil && !x.Overdue && x.LastStatus == "complete" && (now.Sub(*x.LastCompleteAt) < scanFresh || (x.NextDueAt != nil && x.NextDueAt.After(now))) {
			st.Active = true
		} else if !seen {
			st.Reason = IdleOutdated
		}
		states[id] = st
	}

	rows, err := s.pool.Query(ctx, `SELECT f.source, f.rule_id, f.scope, count(*) FILTER (WHERE `+statusExpr+` IN ('open', 'acknowledged')),
			count(*) FILTER (WHERE `+statusExpr+` = 'accepted')
		FROM security_findings f WHERE f.org_id = $1 AND f.status <> 'resolved' GROUP BY 1, 2, 3`, orgID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var source, rule, scope string
		var open, accepted int
		if err := rows.Scan(&source, &rule, &scope, &open, &accepted); err != nil {
			return nil, 0, err
		}
		id := "rule:" + rule
		if source != SourceRules {
			id = scanCheck(source, scope)
		}
		if _, known := checkTitles[id]; !known {
			unmapped += open
			continue
		}
		st, ok := states[id]
		if !ok {
			st.Reason = IdleNoData
		}
		st.Open, st.Accepted = st.Open+open, st.Accepted+accepted
		states[id] = st
	}
	return states, unmapped, rows.Err()
}
