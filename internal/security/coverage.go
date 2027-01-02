package security

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What is watched, what waits for a setting and what is off (docs/contracts/security-operations.md §13, D-185). Silence looks the same whether nothing happens or nobody looks;
// this is the one page that tells the two apart.

// States of an area and of a technique.
const (
	CoverageOn      = "on"
	CoverageWaiting = "waiting" // it needs a setting, or data that does not arrive
	CoverageOff     = "off"     // somebody switched it off
)

// Areas, in the order they are shown. The consoles have a text for each and for each reason.
const (
	AreaChannels     = "channels"
	AreaSensors      = "sensors"
	AreaSystemLog    = "system_log"
	AreaProcesses    = "processes"
	AreaConnections  = "connections"
	AreaPorts        = "ports"
	AreaSetup        = "setup"
	AreaBackups      = "backups"
	AreaDecoyFiles   = "decoy_files"
	AreaDecoySSH     = "decoy_ssh"
	AreaVulns        = "vulnerabilities"
	AreaDatabases    = "databases"
	AreaCustomChecks = "custom_checks"
	AreaScanNetwork  = "scan_network"
	AreaScanWeb      = "scan_web"
	AreaScanGitHub   = "scan_github"
	AreaScanImage    = "scan_image"
	AreaCodeScans    = "code_scans"
	AreaOutside      = "outside"
	AreaInbound      = "inbound"
	AreaDMARC        = "dmarc"
	AreaOrigin       = "program_origin"
	AreaMachines     = "machines"
	AreaReview       = "review"
	AreaBlocking     = "blocking"
	AreaIdentity     = "host_identity"
)

// Area is one thing that can be watched.
type Area struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Reason is a code: why it is not fully on. "" when it is.
	Reason string `json:"reason"`
	// On and Total count hosts, channels or targets, where that says something; Total 0 = it does not.
	On    int `json:"on"`
	Total int `json:"total"`
	// Optional: openlog watches as well as it can without it.
	Optional bool `json:"optional"`
}

// CoverageHost is a Linux host and what of it is seen.
type CoverageHost struct {
	HostID   string `json:"host_id"`
	HostName string `json:"host_name"`
	// Sensor is ok, silent, degraded or none.
	Sensor      string `json:"sensor"`
	SystemLog   bool   `json:"system_log"`
	Files       bool   `json:"files"`
	Processes   bool   `json:"processes"`
	Connections bool   `json:"connections"`
	// Learning: its connections or ports are still being learned.
	Learning   bool `json:"learning"`
	DecoyFiles bool `json:"decoy_files"`
	// Missing counts what of this is not there, which is what the list is sorted by.
	Missing int `json:"missing"`
}

// Technique is one of MITRE ATT&CK with the rules about it.
type Technique struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Tactics []string `json:"tactics"`
	State   string   `json:"state"`
	Rules   []string `json:"rules"`
}

// CoverageRule is a rule and whether it can find anything now.
type CoverageRule struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Severity string   `json:"severity"`
	State    string   `json:"state"`
	Reason   string   `json:"reason"` // as in the compliance view
	Tags     []string `json:"tags"`
}

// Coverage is the whole page.
type Coverage struct {
	Areas      []Area         `json:"areas"`
	Hosts      []CoverageHost `json:"hosts"`
	Techniques []Technique    `json:"techniques"`
	Rules      []CoverageRule `json:"rules"`
}

// CoverageInput is what only the telemetry knows.
type CoverageInput struct {
	// States are those of the compliance view.
	States map[string]CheckState
	// SystemLog are the hosts that sent their system log in the last day.
	SystemLog map[string]bool
}

var techniqueTag = regexp.MustCompile(`^attack\.(t\d{4}(?:\.\d{3})?)$`)

// techniqueNames are the names MITRE gives the techniques that built-in rules are about. ATT&CK is a registered trademark of The MITRE Corporation.
var techniqueNames = map[string]string{
	"T1003.007": "OS Credential Dumping: Proc Filesystem", "T1055.008": "Process Injection: Ptrace System Calls", "T1059.006": "Command and Scripting Interpreter: Python",
	"T1005": "Data from Local System", "T1014": "Rootkit", "T1021.004": "Remote Services: SSH", "T1027": "Obfuscated Files or Information", "T1036": "Masquerading",
	"T1036.005": "Masquerading: Match Legitimate Name or Location", "T1037.004": "Boot or Logon Initialization Scripts: RC Scripts", "T1041": "Exfiltration Over C2 Channel", "T1053.003": "Scheduled Task/Job: Cron", "T1059": "Command and Scripting Interpreter",
	"T1059.004": "Command and Scripting Interpreter: Unix Shell", "T1068": "Exploitation for Privilege Escalation", "T1070.002": "Indicator Removal: Clear Linux or Mac System Logs",
	"T1070.003": "Indicator Removal: Clear Command History", "T1070.004": "Indicator Removal: File Deletion", "T1071": "Application Layer Protocol", "T1078": "Valid Accounts",
	"T1078.003": "Valid Accounts: Local Accounts", "T1090.003": "Proxy: Multi-hop Proxy", "T1095": "Non-Application Layer Protocol", "T1098": "Account Manipulation", "T1098.004": "Account Manipulation: SSH Authorized Keys",
	"T1133": "External Remote Services", "T1136.003": "Create Account: Cloud Account", "T1213.003": "Data from Information Repositories: Code Repositories",
	"T1485": "Data Destruction", "T1567": "Exfiltration Over Web Service", "T1567.001": "Exfiltration Over Web Service: Exfiltration to Code Repository",
	"T1583.001": "Acquire Infrastructure: Domains", "T1584.001": "Compromise Infrastructure: Domains", "T1584.002": "Compromise Infrastructure: DNS Server",
	"T1677": "Poisoned Pipeline Execution", "T1098.007": "Account Manipulation: Additional Local or Domain Groups", "T1105": "Ingress Tool Transfer", "T1110": "Brute Force", "T1110.001": "Brute Force: Password Guessing",
	"T1110.003": "Brute Force: Password Spraying", "T1111": "Multi-Factor Authentication Interception", "T1136.001": "Create Account: Local Account", "T1190": "Exploit Public-Facing Application",
	"T1195.002": "Supply Chain Compromise: Compromise Software Supply Chain", "T1200": "Hardware Additions", "T1205": "Traffic Signaling", "T1489": "Service Stop", "T1490": "Inhibit System Recovery",
	"T1496": "Resource Hijacking", "T1546.004": "Event Triggered Execution: Unix Shell Configuration Modification", "T1555": "Credentials from Password Stores",
	"T1562": "Impair Defenses", "T1610": "Deploy Container", "T1611": "Escape to Host", "T1505.003": "Server Software Component: Web Shell", "T1525": "Implant Internal Image", "T1543.002": "Create or Modify System Process: Systemd Service",
	"T1547.006": "Boot or Logon Autostart Execution: Kernel Modules and Extensions", "T1548.001": "Abuse Elevation Control Mechanism: Setuid and Setgid",
	"T1548.003": "Abuse Elevation Control Mechanism: Sudo and Sudo Caching", "T1552": "Unsecured Credentials", "T1552.001": "Unsecured Credentials: Credentials In Files", "T1552.004": "Unsecured Credentials: Private Keys",
	"T1554": "Compromise Host Software Binary", "T1556": "Modify Authentication Process", "T1556.003": "Modify Authentication Process: Pluggable Authentication Modules",
	"T1562.001": "Impair Defenses: Disable or Modify Tools", "T1562.004": "Impair Defenses: Disable or Modify System Firewall", "T1562.006": "Impair Defenses: Indicator Blocking",
	"T1562.012": "Impair Defenses: Disable or Modify Linux Audit System", "T1565.001": "Data Manipulation: Stored Data Manipulation", "T1565.002": "Data Manipulation: Transmitted Data Manipulation",
	"T1566": "Phishing", "T1571": "Non-Standard Port", "T1574.006": "Hijack Execution Flow: Dynamic Linker Hijacking", "T1586.002": "Compromise Accounts: Email Accounts", "T1620": "Reflective Code Loading",
}

// Coverage puts together what the settings, the sensors and the telemetry say.
func (s *Store) Coverage(ctx context.Context, orgID string, in CoverageInput) (*Coverage, error) {
	out := &Coverage{Areas: []Area{}, Hosts: []CoverageHost{}, Techniques: []Technique{}, Rules: []CoverageRule{}}
	if err := s.coverageRules(ctx, orgID, in, out); err != nil {
		return nil, err
	}
	if err := s.coverageHosts(ctx, orgID, in, out); err != nil {
		return nil, err
	}
	return out, s.coverageAreas(ctx, orgID, in, out)
}

func ruleState(st CheckState) string {
	switch {
	case st.Active:
		return CoverageOn
	case st.Reason == IdleDisabled:
		return CoverageOff
	}
	return CoverageWaiting
}

func (s *Store) coverageRules(ctx context.Context, orgID string, in CoverageInput, out *Coverage) error {
	list, err := s.ListRules(ctx, orgID)
	if err != nil {
		return err
	}
	techniques := map[string]*Technique{}
	for _, v := range list {
		r := CoverageRule{ID: v.ID, Title: v.ID, State: CoverageOff, Reason: IdleDisabled, Tags: []string{}}
		if v.Rule != nil {
			r.Title, r.Severity, r.Tags = v.Rule.Title, v.Rule.Severity, append(r.Tags, v.Rule.Tags...)
		}
		st, ok := in.States["rule:"+v.ID]
		switch {
		case ok:
			r.State, r.Reason = ruleState(st), st.Reason
		case v.Enabled && v.Error == "": // of the organization
			r.State, r.Reason = CoverageOn, ""
		case v.Enabled:
			r.State, r.Reason = CoverageWaiting, IdleFailing
		}
		out.Rules = append(out.Rules, r)
		var tactics []string
		for _, tag := range r.Tags {
			if name, ok := strings.CutPrefix(tag, "attack."); ok && !techniqueTag.MatchString(tag) {
				tactics = append(tactics, strings.ReplaceAll(name, "-", "_"))
			}
		}
		for _, tag := range r.Tags {
			m := techniqueTag.FindStringSubmatch(strings.ToLower(tag))
			if m == nil {
				continue
			}
			id := strings.ToUpper(m[1])
			t := techniques[id]
			if t == nil {
				t = &Technique{ID: id, Name: techniqueNames[id], Tactics: []string{}, State: CoverageOff, Rules: []string{}}
				techniques[id] = t
			}
			t.Rules = append(t.Rules, v.ID)
			for _, x := range tactics {
				if !slices.Contains(t.Tactics, x) {
					t.Tactics = append(t.Tactics, x)
				}
			}
			if r.State == CoverageOn || t.State == CoverageOff {
				t.State = r.State
			}
		}
	}
	for _, id := range sortedKeys(techniques) {
		out.Techniques = append(out.Techniques, *techniques[id])
	}
	return nil
}

const maxCoverageHosts = 2000

func (s *Store) coverageHosts(ctx context.Context, orgID string, in CoverageInput, out *Coverage) error {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT coalesce(h.host_id, x.host_id), coalesce(nullif(h.host_name, ''), nullif(x.host_name, ''), coalesce(h.host_id, x.host_id)), x.host_id IS NOT NULL,
			coalesce(x.last_contact_at < $2, false), coalesce((x.status->>'files')::bool, false), coalesce((x.status->>'processes')::bool, false), coalesce((x.status->>'connections')::bool, false),
			x.status_at IS NOT NULL, coalesce(x.learning_since > $3, false), coalesce((SELECT p.notes::text ~ '[1-9][0-9]* decoy files are watched' FROM security_posture p WHERE p.org_id = $1 AND p.host_id = x.host_id AND p.check_name = $5), false)
		FROM (SELECT * FROM agent_hosts WHERE org_id = $1 AND last_sync_at > $4 AND agent_os IN ('', 'linux')) h
		FULL JOIN (SELECT * FROM security_sensors WHERE org_id = $1) x ON x.host_id = h.host_id ORDER BY 2, 1 LIMIT $6`,
		orgID, now.Add(-sensorSilentAfter), now.Add(-OutboundLearning), now.Add(-24*time.Hour), sensorevent.CheckDecoys, maxCoverageHosts)
	if err != nil {
		return err
	}
	out.Hosts, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (CoverageHost, error) {
		var (
			h                        CoverageHost
			sensor, silent, reported bool
		)
		err := row.Scan(&h.HostID, &h.HostName, &sensor, &silent, &h.Files, &h.Processes, &h.Connections, &reported, &h.Learning, &h.DecoyFiles)
		h.SystemLog = in.SystemLog[h.HostID]
		switch {
		case !sensor:
			h.Sensor = "none"
		case silent:
			h.Sensor, h.Files, h.Processes, h.Connections = SensorSilent, false, false, false
		case reported && (!h.Files || !h.Processes || !h.Connections):
			h.Sensor = SensorDegraded
		default:
			h.Sensor = SensorOK
		}
		for _, ok := range []bool{h.Sensor == SensorOK, h.SystemLog, h.Files, h.Processes, h.Connections} {
			if !ok {
				h.Missing++
			}
		}
		return h, err
	})
	slices.SortStableFunc(out.Hosts, func(a, b CoverageHost) int { return b.Missing - a.Missing })
	return err
}

// Reasons of an area that is not fully on.
const (
	WhyNoChannel    = "no_channel"
	WhyNoHosts      = "no_hosts"
	WhySomeHosts    = "some_hosts"
	WhyNotInstalled = "not_installed"
	WhyNotSet       = "not_set"
	WhySwitchedOff  = "switched_off"
	WhyNoData       = "no_data"
	WhyNoScanner    = "no_scanner"
	WhyNoTarget     = "no_target"
	WhyObserve      = "observe"
)

func (s *Store) coverageAreas(ctx context.Context, orgID string, in CoverageInput, out *Coverage) error {
	now := s.clock()
	route, err := s.loadRouting(ctx, orgID)
	if err != nil {
		return err
	}
	add := func(a Area) { out.Areas = append(out.Areas, a) }
	// perHost is about what some of the hosts have.
	perHost := func(id, none string, has func(h *CoverageHost) bool) {
		a := Area{ID: id, State: CoverageWaiting, Total: len(out.Hosts)}
		for i := range out.Hosts {
			if has(&out.Hosts[i]) {
				a.On++
			}
		}
		switch {
		case a.Total == 0:
			a.Reason = WhyNoHosts
		case a.On == 0:
			a.Reason = none
		case a.On < a.Total:
			a.State, a.Reason = CoverageOn, WhySomeHosts
		default:
			a.State = CoverageOn
		}
		add(a)
	}
	channels := route.securityChannels(now)
	if len(channels) > 0 {
		add(Area{ID: AreaChannels, State: CoverageOn, On: len(channels)})
	} else {
		add(Area{ID: AreaChannels, State: CoverageWaiting, Reason: WhyNoChannel})
	}
	sensors := WhyNotInstalled
	if slices.ContainsFunc(out.Hosts, func(h CoverageHost) bool { return h.Sensor == SensorSilent }) {
		sensors = WhyNoData
	}
	perHost(AreaSensors, sensors, func(h *CoverageHost) bool { return h.Sensor == SensorOK || h.Sensor == SensorDegraded })
	perHost(AreaSystemLog, WhyNotSet, func(h *CoverageHost) bool { return h.SystemLog })
	perHost(AreaProcesses, WhyNotInstalled, func(h *CoverageHost) bool { return h.Processes })

	var x struct {
		alerts, learned, custom, watch, origin, dmarc, review, firewall, scans bool
		users                                                                  []string
		ports, posture, backups, decoys, network, web, github, image           int
		identity                                                               string
		identities, code                                                       int
	}
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(s.outbound_alerts OR s.outbound_learned, true), coalesce(s.outbound_learned, true), coalesce(s.decoy_users, '{}'),
			EXISTS (SELECT 1 FROM security_checks c WHERE c.org_id = o.id AND c.enabled AND c.type <> 'database_watch'),
			EXISTS (SELECT 1 FROM security_checks c WHERE c.org_id = o.id AND c.enabled AND c.type = 'database_watch'),
			EXISTS (SELECT 1 FROM security_origin_settings g WHERE g.org_id = o.id AND g.state = 'on'),
			EXISTS (SELECT 1 FROM security_dmarc_reports d WHERE d.org_id = o.id AND d.end_at > $2),
			EXISTS (SELECT 1 FROM security_review_settings r WHERE r.org_id = o.id AND (r.enabled OR r.own_enabled)),
			EXISTS (SELECT 1 FROM security_firewalls f WHERE f.org_id = o.id AND f.enabled),
			EXISTS (SELECT 1 FROM security_scan_settings c WHERE c.org_id = o.id AND c.enabled),
			(SELECT count(*) FROM security_port_hosts p WHERE p.org_id = o.id AND p.snapshot_at > $3),
			(SELECT count(DISTINCT p.host_id) FROM security_posture p WHERE p.org_id = o.id AND p.complete_at > $3),
			(SELECT count(*) FROM security_posture p WHERE p.org_id = o.id AND p.complete_at > $3 AND p.check_name = '`+sensorevent.CheckBackups+`'),
			(SELECT count(*) FROM security_scan_targets t WHERE t.org_id = o.id AND t.enabled AND t.kind = '`+scantarget.KindHost+`'),
			(SELECT count(*) FROM security_scan_targets t WHERE t.org_id = o.id AND t.enabled AND t.kind = '`+scantarget.KindDomain+`'),
			(SELECT count(*) FROM security_scan_targets t WHERE t.org_id = o.id AND t.enabled AND t.kind = '`+scantarget.KindGitHub+`'),
			(SELECT count(*) FROM security_scan_targets t WHERE t.org_id = o.id AND t.enabled AND t.kind = '`+scantarget.KindImage+`'),
			(SELECT count(*) FROM security_scan_scopes c WHERE c.org_id = o.id AND c.scanner NOT LIKE 'openlog-%' AND c.last_complete_started_at > $4),
			o.host_identity_mode, (SELECT count(*) FROM host_identities i WHERE i.org_id = o.id AND i.status = 'active')
		FROM organizations o LEFT JOIN security_settings s ON s.org_id = o.id WHERE o.id = $1`, orgID, now.Add(-dmarcFresh), now.Add(-24*time.Hour), now.Add(-scanFresh)).
		Scan(&x.alerts, &x.learned, &x.users, &x.custom, &x.watch, &x.origin, &x.dmarc, &x.review, &x.firewall, &x.scans, &x.ports, &x.posture, &x.backups, &x.network, &x.web, &x.github, &x.image,
			&x.code, &x.identity, &x.identities); err != nil {
		return mapErr(err)
	}
	if x.alerts {
		perHost(AreaConnections, WhyNotInstalled, func(h *CoverageHost) bool { return h.Connections })
	} else {
		add(Area{ID: AreaConnections, State: CoverageOff, Reason: WhySwitchedOff})
	}
	total := len(out.Hosts)
	// counted is about hosts that the database counted.
	counted := func(id, none string, on int, optional bool) {
		a := Area{ID: id, State: CoverageOn, On: on, Total: total, Optional: optional}
		switch {
		case total == 0:
			a.State, a.Reason = CoverageWaiting, WhyNoHosts
		case on == 0:
			a.State, a.Reason = CoverageWaiting, none
		case on < total:
			a.Reason = WhySomeHosts
		}
		a.On = min(on, total)
		add(a)
	}
	counted(AreaPorts, WhyNoData, x.ports, false)
	counted(AreaSetup, WhyNotInstalled, x.posture, false)
	counted(AreaBackups, WhyNotInstalled, x.backups, false)
	for i := range out.Hosts {
		if out.Hosts[i].DecoyFiles {
			x.decoys++
		}
	}
	counted(AreaDecoyFiles, WhyNotSet, x.decoys, true)
	plain := func(id string, on bool, off, why string, optional bool) {
		a := Area{ID: id, State: CoverageOn, Optional: optional}
		if !on {
			a.State, a.Reason = off, why
		}
		add(a)
	}
	plain(AreaDecoySSH, len(x.users) > 0, CoverageWaiting, WhyNotSet, true)
	vulns := in.States[CheckHostVulns]
	plain(AreaVulns, vulns.Active, CoverageWaiting, WhyNoData, false)
	plain(AreaDatabases, x.watch, CoverageWaiting, WhyNotSet, true)
	plain(AreaCustomChecks, x.custom, CoverageWaiting, WhyNotSet, true)
	scan := func(id string, targets int) {
		a := Area{ID: id, State: CoverageOn, On: targets, Optional: true}
		switch {
		case !x.scans:
			a.State, a.Reason = CoverageWaiting, WhyNoScanner
		case targets == 0:
			a.State, a.Reason = CoverageWaiting, WhyNoTarget
		}
		add(a)
	}
	scan(AreaScanNetwork, x.network)
	scan(AreaScanWeb, x.web)
	scan(AreaScanGitHub, x.github)
	scan(AreaScanImage, x.image)
	plain(AreaCodeScans, x.code > 0, CoverageWaiting, WhyNoData, true)
	outside, err := s.ExposureSettings(ctx, orgID)
	if err != nil {
		return err
	}
	plain(AreaOutside, outside.Enabled, CoverageWaiting, WhyNotSet, true)
	inbound, err := s.Inbound(ctx, orgID)
	if err != nil {
		return err
	}
	plain(AreaInbound, inbound.Alerts, CoverageWaiting, WhyNotSet, true)
	plain(AreaDMARC, x.dmarc, CoverageWaiting, WhyNotSet, true)
	plain(AreaOrigin, x.origin, CoverageWaiting, WhyNotSet, true)
	discovery, err := s.Discovery(ctx, orgID)
	if err != nil {
		return err
	}
	plain(AreaMachines, discovery.AlertNew, CoverageOff, WhySwitchedOff, true)
	plain(AreaReview, x.review, CoverageWaiting, WhyNotSet, true)
	plain(AreaBlocking, x.firewall, CoverageWaiting, WhyNotSet, true)
	switch x.identity {
	case "enforce":
		add(Area{ID: AreaIdentity, State: CoverageOn, On: x.identities})
	case "observe":
		add(Area{ID: AreaIdentity, State: CoverageOn, Reason: WhyObserve, On: x.identities})
	default:
		add(Area{ID: AreaIdentity, State: CoverageOff, Reason: WhySwitchedOff})
	}
	return nil
}
