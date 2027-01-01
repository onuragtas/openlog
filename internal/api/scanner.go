package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// openlog-scanner (docs/contracts/scanner.md, D-162). People choose what is scanned; the scanner asks for the scan that is due and sends
// what it found. The server checks a target again each time it hands one out.

// scannerState configures the scanner endpoints.
type scannerState struct {
	// available: to every organization. Where they are not the operators of the installation, the operator allows it to single ones.
	available bool
	prover    *scantarget.Prover
}

// SetScanner offers the scanner endpoints. available is false where organizations are customers of the installation (SaaS mode, open
// sign-up): the scanner stands in the operator's network. Must be called after SetSecurity and before Run.
func (s *Server) SetScanner(available bool, prover *scantarget.Prover) {
	s.scanner = &scannerState{available: available, prover: prover}
	s.srv.Handler = s.Handler()
}

var errScannerUnavailable = &apiError{http.StatusConflict, "failed_precondition", "scanning is not switched on for this organization: this installation is open to others, so its operator allows it per organization (Operator > organization > Allow scanning)"}

// scannerAvailable reports whether an organization may scan (D-162, D-171).
func (s *Server) scannerAvailable(ctx context.Context, orgID string) (bool, error) {
	if s.scanner.available {
		return true, nil
	}
	return s.security.ScannerAllowed(ctx, orgID)
}

func (s *Server) scannerRoutes(mux *http.ServeMux, route func(pattern string, act auth.Action, h accountFunc)) {
	if s.scanner == nil {
		return
	}
	only := func(h accountFunc) accountFunc {
		return func(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
			if ok, err := s.scannerAvailable(r.Context(), p.OrgID); err != nil {
				return err
			} else if !ok {
				return errScannerUnavailable
			}
			return h(w, r, p)
		}
	}
	route("GET /api/v1/security/scanner", auth.ActReadSecurity, s.getScanner)
	route("PUT /api/v1/security/scanner/settings", auth.ActManageScanner, only(s.updateScanner))
	route("GET /api/v1/security/scanner/candidates", auth.ActManageScanner, only(s.scanCandidates))
	route("GET /api/v1/security/scanner/targets", auth.ActReadSecurity, only(s.listScanTargets))
	route("POST /api/v1/security/scanner/targets", auth.ActManageScanner, only(s.addScanTarget))
	route("PUT /api/v1/security/scanner/targets/{id}", auth.ActManageScanner, only(s.updateScanTarget))
	route("DELETE /api/v1/security/scanner/targets/{id}", auth.ActManageScanner, only(s.deleteScanTarget))
	route("POST /api/v1/security/scanner/targets/{id}/verify", auth.ActManageScanner, only(s.verifyScanTarget))
	route("POST /api/v1/security/scanner/targets/{id}/run", auth.ActManageScanner, only(s.runScanTarget))
	route("GET /api/v1/security/scanner/jobs", auth.ActReadSecurity, only(s.listScanJobs))
	route("GET /api/v1/security/scanner/jobs/{id}/suppressed", auth.ActReadSecurity, only(s.listSuppressed))
	route("POST /api/v1/security/scanner/jobs/{id}/cancel", auth.ActWriteSecurity, only(s.cancelScanJob))
	s.scannerSetupRoutes(mux, route, only) // scanner_setup.go: enrolment and the settings that scanners take from here (D-170)
	// The scanner itself.
	route("POST /api/v1/security/scanner/claim", auth.ActRunScans, only(s.claimScan))
	route("POST /api/v1/security/scanner/jobs/{id}/heartbeat", auth.ActRunScans, only(s.scanHeartbeat))
	route("POST /api/v1/security/scanner/jobs/{id}/machines", auth.ActRunScans, only(s.scanMachines)) // machines.go
	route("POST /api/v1/security/scanner/jobs/{id}/facts", auth.ActRunScans, only(s.scanFacts))
}

// ---- response shapes ----

type scanWindowJSON struct {
	Start    string `json:"start"` // "01:00"
	End      string `json:"end"`
	Days     []int  `json:"days"`
	Timezone string `json:"timezone"`
}

type scanSettingsJSON struct {
	Enabled         bool           `json:"enabled"`
	Window          scanWindowJSON `json:"window"`
	MaxMinutes      int            `json:"max_minutes"`
	MinQoD          int            `json:"min_qod"`
	SourceAddresses []string       `json:"source_addresses"`
	// ConsentVersion is, in an answer, what somebody agreed to, and in a request what the person agrees to now.
	ConsentVersion int     `json:"consent_version"`
	ConsentEmail   string  `json:"consent_email"`
	ConsentAt      *string `json:"consent_at"`
}

type scanCheckJSON struct {
	Scan           string  `json:"scan"`
	NextRunAt      string  `json:"next_run_at"`
	Requested      bool    `json:"requested"`
	LastStatus     string  `json:"last_status"`
	LastFinishedAt *string `json:"last_finished_at"`
	LastCompleteAt *string `json:"last_complete_at"`
}

type scanProofJSON struct {
	RecordName string `json:"record_name"`
	URL        string `json:"url"`
	Value      string `json:"value"`
}

type scanTargetJSON struct {
	ID             string               `json:"id"`
	Kind           string               `json:"kind"`
	Ref            string               `json:"ref"`
	Name           string               `json:"name"`
	Address        string               `json:"address"`
	Options        security.ScanOptions `json:"options"`
	Enabled        bool                 `json:"enabled"`
	IntervalDays   int                  `json:"interval_days"`
	VerifiedAt     *string              `json:"verified_at"`
	VerifyMethod   string               `json:"verify_method"`
	VerifyError    string               `json:"verify_error"`
	Proof          *scanProofJSON       `json:"proof"`
	CreatedByEmail string               `json:"created_by_email"`
	CreatedAt      string               `json:"created_at"`
	Scans          []scanCheckJSON      `json:"scans"`
}

type scanJobJSON struct {
	ID           string   `json:"id"`
	TargetID     string   `json:"target_id"`
	Kind         string   `json:"kind"`
	Ref          string   `json:"ref"`
	Name         string   `json:"name"`
	Scan         string   `json:"scan"`
	Status       string   `json:"status"`
	Addresses    []string `json:"addresses"`
	Instance     string   `json:"instance"`
	StartedAt    string   `json:"started_at"`
	DeadlineAt   string   `json:"deadline_at"`
	FinishedAt   *string  `json:"finished_at"`
	Phase        string   `json:"phase"`
	Progress     int      `json:"progress"`
	CancelReason string   `json:"cancel_reason"`
	Error        string   `json:"error"`
	Findings     int      `json:"findings"`
	Suppressed   int      `json:"suppressed"`
}

func clock(minutes int) string {
	return time.Date(2000, 1, 1, 0, minutes, 0, 0, time.UTC).Format("15:04")
}

func parseClock(field, v string) (int, error) {
	t, err := time.Parse("15:04", v)
	if err != nil {
		return 0, badRequest("%s must be a time of the day such as 01:30", field)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func scanSettingsResponse(x *security.ScanSettings) scanSettingsJSON {
	return scanSettingsJSON{Enabled: x.Enabled, Window: scanWindowJSON{Start: clock(x.WindowStart), End: clock(x.WindowEnd), Days: x.WindowDays, Timezone: x.Timezone},
		MaxMinutes: x.MaxMinutes, MinQoD: x.MinQoD, SourceAddresses: x.SourceAddresses, ConsentVersion: x.ConsentVersion, ConsentEmail: x.ConsentEmail, ConsentAt: optTime(x.ConsentAt)}
}

func scanTargetResponse(t *security.ScanTarget) scanTargetJSON {
	out := scanTargetJSON{ID: t.ID, Kind: t.Kind, Ref: t.Ref, Name: t.Name, Address: t.Address, Options: t.Options, Enabled: t.Enabled, IntervalDays: t.IntervalDays,
		VerifiedAt: optTime(t.VerifiedAt), VerifyMethod: t.VerifyMethod, VerifyError: t.VerifyError, CreatedByEmail: t.CreatedBy, CreatedAt: formatTime(t.CreatedAt),
		Scans: []scanCheckJSON{}}
	if t.VerifyToken != "" {
		out.Proof = &scanProofJSON{RecordName: scantarget.ProofRecordPrefix + t.Ref, URL: "https://" + t.Ref + scantarget.ProofPath, Value: scantarget.ProofValuePrefix + t.VerifyToken}
	}
	for _, c := range t.Checks {
		out.Scans = append(out.Scans, scanCheckJSON{Scan: c.Scan, NextRunAt: formatTime(c.NextRunAt), Requested: c.Requested, LastStatus: c.LastStatus,
			LastFinishedAt: optTime(c.LastFinishedAt), LastCompleteAt: optTime(c.LastCompleteAt)})
	}
	return out
}

func scanJobResponse(j *security.ScanJob) scanJobJSON {
	return scanJobJSON{ID: j.ID, TargetID: j.TargetID, Kind: j.Kind, Ref: j.Ref, Name: j.Name, Scan: j.Scan, Status: j.Status, Addresses: j.Addresses, Instance: j.Instance,
		StartedAt: formatTime(j.StartedAt), DeadlineAt: formatTime(j.DeadlineAt), FinishedAt: optTime(j.FinishedAt), Phase: j.Phase, Progress: j.Progress,
		CancelReason: j.CancelReason, Error: j.Error, Findings: j.Findings, Suppressed: j.Suppressed}
}

// ---- settings and status ----

func (s *Server) getScanner(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	available, err := s.scannerAvailable(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	resp := map[string]any{"available": available, "consent_version": security.ConsentVersion, "max_targets": security.MaxScanTargets}
	if !available {
		writeJSON(w, http.StatusOK, resp)
		return nil
	}
	x, err := s.security.ScanSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	scanners, err := s.security.Scanners(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	list := make([]map[string]any, 0, len(scanners))
	for _, c := range scanners {
		list = append(list, map[string]any{"id": c.ID, "instance": c.Instance, "version": c.Version, "engines": c.Engines, "state": c.State, "last_seen_at": formatTime(c.LastSeenAt),
			"environment": c.Environment, "enrolled": c.Enrolled, "key_revoked": c.KeyRevoked})
	}
	resp["settings"], resp["scanners"] = scanSettingsResponse(x), list
	if err := s.scannerSetup(r.Context(), p.OrgID, resp); err != nil { // scanner_setup.go
		return err
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

func (s *Server) updateScanner(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in scanSettingsJSON
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	x := security.ScanSettings{Enabled: in.Enabled, WindowDays: in.Window.Days, Timezone: in.Window.Timezone, MaxMinutes: in.MaxMinutes, MinQoD: in.MinQoD,
		SourceAddresses: in.SourceAddresses}
	var err error
	if x.WindowStart, err = parseClock("window.start", in.Window.Start); err != nil {
		return err
	}
	if x.WindowEnd, err = parseClock("window.end", in.Window.End); err != nil {
		return err
	}
	out, err := s.security.UpdateScanSettings(r.Context(), p.OrgID, x, in.ConsentVersion, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, scanSettingsResponse(out))
	return nil
}

// ---- targets ----

func (s *Server) listScanTargets(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.ScanTargets(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]scanTargetJSON, 0, len(list))
	for i := range list {
		out = append(out, scanTargetResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"targets": out})
	return nil
}

func (s *Server) addScanTarget(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Kind         string               `json:"kind"`
		Ref          string               `json:"ref"`
		Address      string               `json:"address"`
		IntervalDays int                  `json:"interval_days"`
		Options      security.ScanOptions `json:"options"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	t := security.ScanTarget{Kind: in.Kind, IntervalDays: cmp.Or(in.IntervalDays, 7), Options: in.Options}
	var err error
	switch in.Kind {
	case scantarget.KindHost:
		var a netip.Addr
		if a, err = scantarget.HostAddr(in.Address); err == nil {
			sc, serr := s.scannerScope(p)
			if serr != nil {
				return serr
			}
			t.Ref, t.Address = in.Ref, a.String()
			if t.Name, err = s.hostHasAddress(r.Context(), sc, in.Ref, a); err != nil && !errors.Is(err, errHostAddress) {
				return err
			}
		}
	case scantarget.KindDomain:
		t.Ref, err = scantarget.Domain(in.Ref)
	case scantarget.KindImage:
		t.Ref, _, err = scantarget.Image(in.Ref)
	case scantarget.KindGitHub:
		t.Ref, err = scantarget.GitHub(in.Ref)
	case scantarget.KindNetwork:
		var network netip.Prefix
		if network, err = scantarget.Network(in.Ref); err == nil {
			t.Ref = network.String()
			if _, err = s.networkHosts(r.Context(), p, network); err != nil && !errors.Is(err, errNetworkHosts) { // machines.go
				return err
			}
		}
	default:
		return badRequest("kind must be host, domain, image, github or network")
	}
	if err != nil {
		return badRequest("%s: %v", in.Kind, err)
	}
	t.Name = cmp.Or(t.Name, t.Ref)
	out, err := s.security.AddScanTarget(r.Context(), p.OrgID, t, s.securityActor(r, p))
	switch {
	case errors.Is(err, security.ErrConflict):
		return &apiError{http.StatusConflict, "already_exists", "this target exists already; a host is scanned on one address"}
	case errors.Is(err, security.ErrLimit):
		return &apiError{http.StatusConflict, "failed_precondition", "the organization already has the maximum number of targets; remove some first"}
	case err != nil:
		return err
	}
	writeJSON(w, http.StatusCreated, scanTargetResponse(out))
	return nil
}

func (s *Server) updateScanTarget(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled      *bool                `json:"enabled"`
		IntervalDays int                  `json:"interval_days"`
		Options      security.ScanOptions `json:"options"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return badRequest("enabled is required")
	}
	t, err := s.security.UpdateScanTarget(r.Context(), p.OrgID, r.PathValue("id"), *in.Enabled, in.IntervalDays, in.Options, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, scanTargetResponse(t))
	return nil
}

func (s *Server) deleteScanTarget(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteScanTarget(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) verifyScanTarget(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	t, err := s.security.ScanTarget(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	if t.Kind != scantarget.KindDomain {
		return badRequest("only a domain has a proof")
	}
	method, perr := s.scanner.prover.Prove(r.Context(), t.Ref, t.VerifyToken)
	if perr == nil || errors.Is(perr, scantarget.ErrNoProof) || t.VerifiedAt == nil {
		reason := ""
		if perr != nil {
			reason = perr.Error()
		}
		if err := s.security.SetScanVerification(r.Context(), p.OrgID, t.ID, method, reason, s.securityActor(r, p)); err != nil {
			return err
		}
	}
	if t, err = s.security.ScanTarget(r.Context(), p.OrgID, t.ID); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, scanTargetResponse(t))
	return nil
}

func (s *Server) runScanTarget(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	err := s.security.RequestScan(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if errors.Is(err, security.ErrConflict) {
		return &apiError{http.StatusConflict, "failed_precondition", "the target is switched off, or its domain is not proven"}
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- what the organization has ----

// hostAddressWindow is how recently a host must have reported an address. An address moves to another machine when its lease ends.
const hostAddressWindow = 24 * time.Hour

// errHostAddress says that a host may not be scanned at an address.
var errHostAddress = errors.New("the host does not have this address")

// virtualInterface are bridges and tunnels of the machine itself: their addresses are the same on every host that runs containers, so
// a scan of one would reach the scanner's own.
var virtualInterface = regexp.MustCompile(`^(lo|docker|br-|veth|virbr|cni|flannel|cali|tunl|kube|dummy|podman|lxc|cilium|nodelocaldns)`)

type addressedHost struct {
	HostID    string   `json:"host_id"`
	HostName  string   `json:"host_name"`
	Addresses []string `json:"addresses"`
}

// scannerScope reads the inventory of the authenticated principal's organization. wrap does the same for everybody who may read
// telemetry; the scanner's key may not, and its answer contains no more of the inventory than that a target is still what it was.
func (s *Server) scannerScope(p *auth.Principal) (*query.Scope, error) { return s.db.Scope(p.TenantID) }

// hostAddresses returns the scannable addresses that hosts reported in their latest inventory.
func (s *Server) hostAddresses(ctx context.Context, sc *query.Scope) ([]addressedHost, error) {
	latest := sc.From(query.InventorySnapshots).Columns("host_id", "argMax(snapshot_id, snapshot_time)").GroupBy("host_id").
		Where("snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", s.now().Add(-hostAddressWindow).UnixNano())
	q := sc.From(query.InventoryItems).Columns("host_id", "item_key", "any(data)").Where("category = {category:String}").Param("category", "network_interface").
		WhereIn("(host_id, snapshot_id)", latest).GroupBy("host_id", "item_key").OrderBy("host_id", "item_key").Limit(s.cfg.MaxRows + 1)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []addressedHost
	n := 0
	for rows.Next() {
		var host, key, data string
		if err := rows.Scan(&host, &key, &data); err != nil {
			return nil, err
		}
		if n++; n > s.cfg.MaxRows {
			// Not all interfaces were seen, so it is not known whether an address belongs to one host only.
			return nil, &apiError{http.StatusConflict, "failed_precondition", "too many hosts to choose an address safely (OPENLOG_API_MAX_ROWS)"}
		}
		var ifc struct {
			Name      string   `json:"name"`
			Addresses []string `json:"addresses"`
		}
		if json.Unmarshal([]byte(data), &ifc) != nil || virtualInterface.MatchString(cmp.Or(ifc.Name, key)) {
			continue
		}
		if len(out) == 0 || out[len(out)-1].HostID != host {
			out = append(out, addressedHost{HostID: host, Addresses: []string{}})
		}
		h := &out[len(out)-1]
		for _, v := range ifc.Addresses {
			if p, err := netip.ParsePrefix(v); err == nil {
				v = p.Addr().String()
			}
			if a, err := scantarget.HostAddr(v); err == nil && !slices.Contains(h.Addresses, a.String()) {
				h.Addresses = append(h.Addresses, a.String())
			}
		}
	}
	return out, rows.Err()
}

// hostNames returns the name of each host.
func (s *Server) hostNames(ctx context.Context, sc *query.Scope) (map[string]string, error) {
	rows, err := sc.Query(ctx, sc.From(query.Hosts).Columns("host_id", "argMax(host_name, last_seen)").GroupBy("host_id"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

// hostHasAddress checks that a host, and no other, reports an address, and returns its name. A refusal wraps errHostAddress.
func (s *Server) hostHasAddress(ctx context.Context, sc *query.Scope, hostID string, a netip.Addr) (string, error) {
	hosts, err := s.hostAddresses(ctx, sc)
	if err != nil {
		return "", err
	}
	found := false
	for _, h := range hosts {
		if !slices.Contains(h.Addresses, a.String()) {
			continue
		}
		if h.HostID != hostID {
			return "", errorsJoin(errHostAddress, "another host reports the same one, so it is not clear which machine would be scanned")
		}
		found = true
	}
	if !found {
		return "", errorsJoin(errHostAddress, "its inventory of the last 24 hours does not list it")
	}
	names, err := s.hostNames(ctx, sc)
	return names[hostID], err
}

func errorsJoin(err error, detail string) error { return &detailedError{err, detail} }

type detailedError struct {
	err    error
	detail string
}

func (e *detailedError) Error() string { return e.err.Error() + ": " + e.detail }
func (e *detailedError) Unwrap() error { return e.err }

// scanCandidates lists what can be added without typing: hosts with their addresses, and images that containers run.
func (s *Server) scanCandidates(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	sc, err := s.scannerScope(p)
	if err != nil {
		return err
	}
	all, err := s.hostAddresses(r.Context(), sc)
	if err != nil {
		return err
	}
	names, err := s.hostNames(r.Context(), sc)
	if err != nil {
		return err
	}
	owners := map[string]int{}
	for _, h := range all {
		for _, a := range h.Addresses {
			owners[a]++
		}
	}
	hosts := []addressedHost{}
	for _, h := range all {
		h.HostName = cmp.Or(names[h.HostID], h.HostID)
		h.Addresses = slices.DeleteFunc(h.Addresses, func(a string) bool { return owners[a] > 1 })
		if len(h.Addresses) > 0 {
			hosts = append(hosts, h)
		}
	}
	slices.SortFunc(hosts, func(a, b addressedHost) int { return cmp.Compare(a.HostName, b.HostName) })
	images, err := s.runningImages(r.Context(), sc)
	if err != nil {
		return err
	}
	networks, err := s.candidateNetworks(r.Context(), p) // machines.go
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": hosts, "images": images, "networks": networks})
	return nil
}

func (s *Server) runningImages(ctx context.Context, sc *query.Scope) ([]string, error) {
	rows, err := sc.Query(ctx, sc.From(query.Containers).Columns("argMaxMerge(image_name)", "argMaxMerge(image_tags)").GroupBy("container_id", "host_id").
		Having("max(last_seen) >= fromUnixTimestamp64Nano({since:Int64})").Param("since", s.now().Add(-hostAddressWindow).UnixNano()).Limit(s.cfg.MaxRows))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var name, tags string
		if err := rows.Scan(&name, &tags); err != nil {
			return nil, err
		}
		if t := parseImageTags(tags); len(t) > 0 {
			name += ":" + t[0]
		}
		if ref, _, err := scantarget.Image(name); err == nil && !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	slices.Sort(out)
	return out, rows.Err()
}

// ---- runs ----

var scanJobList = listSpec{columns: map[string]string{"started": "started"}, sort: "started", limit: 20, maxLimit: 100}

func (s *Server) listScanJobs(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := scanJobList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	list, total, err := s.security.ScanJobs(r.Context(), p.OrgID, l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]scanJobJSON, 0, len(list))
	for i := range list {
		out = append(out, scanJobResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) listSuppressed(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.SuppressedEvents(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		out = append(out, map[string]any{"rule_id": e.RuleID, "host_id": e.HostID, "source_address": e.Source, "at": formatTime(e.At), "text": e.Text})
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": out})
	return nil
}

func (s *Server) cancelScanJob(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.CancelScan(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- the scanner's side ----

// claimScan answers with the scan that is due. A target that may not be scanned as it is now is recorded as a failed run and the next
// one is tried.
func (s *Server) claimScan(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Instance string                   `json:"instance"`
		Version  string                   `json:"version"`
		State    string                   `json:"state"`
		Engines  []security.ScannerEngine `json:"engines"`
		// Paused: the scanner only reports its state, because its machine is under pressure.
		Paused bool `json:"paused"`
		// Environment are the settings it does not take from the console, because its environment has them.
		Environment map[string]string `json:"environment"`
		// Features are what this version of the scanner knows; an older one sends none.
		Features []string `json:"features"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	name, err := s.security.SeeScanner(ctx, p.OrgID, p.APIKeyID, security.Scanner{Instance: in.Instance, Version: in.Version, State: in.State, Engines: in.Engines, Environment: in.Environment})
	if err != nil {
		return err
	}
	in.Instance = name
	options, err := s.security.ScannerConfig(ctx, p.OrgID)
	if err != nil {
		return err
	}
	if err := s.security.SweepScanJobs(ctx, p.OrgID); err != nil {
		return err
	}
	idle := func(reason string) error {
		writeJSON(w, http.StatusOK, map[string]any{"job": nil, "reason": reason, "config_revision": options.RevisionName()})
		return nil
	}
	newer := slices.Contains(in.Features, security.FeatureLight)
	if in.Paused && !newer {
		return idle("paused")
	}
	scans := []string{}
	_, own := in.Environment["scans"] // its environment decides which scans it does
	for _, e := range in.Engines {
		if e.Ready && (own || !slices.Contains(options.DisabledScans, e.Scan)) {
			scans = append(scans, e.Scan)
		}
	}
	var light []string
	if newer {
		light = security.LightScans(scans)
	}
	if in.Paused { // the machine is busy, which a scan that only reads an API does not add to
		if scans = light; len(scans) == 0 {
			return idle("paused")
		}
	}
	for range 5 {
		t, scan, reason, err := s.security.ScanDue(ctx, p.OrgID, scans, light)
		if err != nil {
			return err
		}
		if t == nil {
			return idle(reason)
		}
		addresses, exclude, refusal, err := s.checkScanTarget(ctx, p, t, s.securityActor(r, p))
		if err != nil {
			return err
		}
		if refusal != "" {
			if err := s.security.RefuseScan(ctx, p.OrgID, t, scan, in.Instance, p.APIKeyID, refusal, slices.Contains(light, scan)); err != nil && !errors.Is(err, security.ErrConflict) {
				return err
			}
			continue
		}
		j, err := s.security.StartScan(ctx, p.OrgID, t, scan, in.Instance, p.APIKeyID, addresses, slices.Contains(light, scan))
		if errors.Is(err, security.ErrConflict) {
			return idle(security.ScanIdleBusy)
		}
		if err != nil {
			return err
		}
		x, err := s.security.ScanSettings(ctx, p.OrgID)
		if err != nil {
			return err
		}
		s.accounts.Audit(ctx, p, s.accounts.Meta(r), "security.scanner.job.start", "security_scan_job", j.ID, map[string]any{"scan": j.Scan, "scope": j.Scope, "addresses": j.Addresses})
		writeJSON(w, http.StatusOK, map[string]any{"reason": "", "config_revision": options.RevisionName(), "job": map[string]any{"id": j.ID, "scan": j.Scan, "kind": j.Kind, "ref": j.Ref, "name": j.Name,
			"scanner": security.ScannerName(j.Scan), "scope": j.Scope, "addresses": j.Addresses, "options": t.Options, "min_qod": x.MinQoD,
			"started_at": formatTime(j.StartedAt), "deadline_at": formatTime(j.DeadlineAt), "exclude": exclude, "features": security.ScanFeatures,
			"requested": slices.ContainsFunc(t.Checks, func(c security.ScanCheck) bool { return c.Scan == j.Scan && c.Requested })}})
		return nil
	}
	return idle(security.ScanIdleNothing)
}

// checkScanTarget checks a target the way it was checked when it was added, now, and returns the addresses the scanner may connect to,
// and those of a network that it leaves alone.
// A refusal is a reason for people; an error is a failure of openlog itself.
func (s *Server) checkScanTarget(ctx context.Context, p *auth.Principal, t *security.ScanTarget, actor security.Actor) (addresses, exclude []string, refusal string, err error) {
	switch t.Kind {
	case scantarget.KindHost:
		a, err := scantarget.HostAddr(t.Address)
		if err != nil {
			return nil, nil, err.Error(), nil
		}
		sc, err := s.scannerScope(p)
		if err != nil {
			return nil, nil, "", err
		}
		if _, err := s.hostHasAddress(ctx, sc, t.Ref, a); errors.Is(err, errHostAddress) {
			return nil, nil, err.Error(), nil
		} else if err != nil {
			return nil, nil, "", err
		}
		return []string{a.String()}, nil, "", nil
	case scantarget.KindDomain:
		method, err := s.scanner.prover.Prove(ctx, t.Ref, t.VerifyToken)
		if errors.Is(err, scantarget.ErrNoProof) {
			err = errors.Join(err, s.security.SetScanVerification(ctx, p.OrgID, t.ID, "", err.Error(), actor))
		}
		if err != nil {
			return nil, nil, "the domain could not be proven again: " + err.Error(), nil
		}
		if err := s.security.SetScanVerification(ctx, p.OrgID, t.ID, method, "", actor); err != nil {
			return nil, nil, "", err
		}
		list, err := s.scanner.prover.Resolve(ctx, t.Ref)
		if err != nil {
			return nil, nil, err.Error(), nil
		}
		for _, a := range list {
			addresses = append(addresses, a.String())
		}
		return addresses, nil, "", nil
	case scantarget.KindNetwork:
		network, err := scantarget.Network(t.Ref)
		if err != nil {
			return nil, nil, err.Error(), nil
		}
		hosts, err := s.networkHosts(ctx, p, network)
		if errors.Is(err, errNetworkHosts) {
			return nil, nil, err.Error(), nil
		} else if err != nil {
			return nil, nil, "", err
		}
		return []string{network.String()}, security.KnownAddresses(hosts, network, s.now()), "", nil
	}
	return nil, nil, "", nil // an image and a GitHub account have no address of the organization's; the scanner checks the registry's
}

func (s *Server) scanHeartbeat(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Phase    string `json:"phase"`
		Progress int    `json:"progress"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	reason, err := s.security.ScanHeartbeat(r.Context(), p.OrgID, r.PathValue("id"), p.APIKeyID, in.Phase, in.Progress)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"stop": reason != "", "reason": reason})
	return nil
}

// scanFacts stores the lists a scan read, such as the keys of an account, and reports what was not there the last time.
func (s *Server) scanFacts(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Lists []security.ScanFacts `json:"lists"`
	}
	if err := decodeJSONLimit(r, &in, 8<<20); err != nil {
		return err
	}
	res, err := s.security.SaveScanFacts(r.Context(), p.OrgID, r.PathValue("id"), p.APIKeyID, in.Lists)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"opened": res.Opened + res.Reopened})
	return nil
}
