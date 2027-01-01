package api

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// Machines without an agent (docs/contracts/discovery.md, D-179): what hosts and the scanner saw on the organization's networks, and what
// people decided about it. Reading needs what reading hosts needs; deciding needs what changing findings needs.

type machineJSON struct {
	ID        string   `json:"id"`
	Address   string   `json:"address"`
	Addresses []string `json:"addresses"`
	MAC       string   `json:"mac"`
	// Vendor names the hypervisor a hardware address belongs to, or "random"; "" = not known.
	Vendor      string                   `json:"vendor"`
	Name        string                   `json:"name"`
	Gateway     bool                     `json:"gateway"`
	Ports       []machinePortJSON        `json:"ports"`
	SeenBy      []machineObserverJSON    `json:"seen_by"`
	Evidence    security.MachineEvidence `json:"evidence"`
	Guess       *security.MachineGuess   `json:"guess"`
	FirstSeenAt string                   `json:"first_seen_at"`
	LastSeenAt  string                   `json:"last_seen_at"`
	ProbedAt    *string                  `json:"probed_at"`
	State       string                   `json:"state"`
	Reason      string                   `json:"reason"`
	Until       *string                  `json:"until"`
	DecidedBy   string                   `json:"decided_by_email"`
	DecidedAt   *string                  `json:"decided_at"`
	HostID      string                   `json:"host_id"`
	ClosedAt    *string                  `json:"closed_at"`
}

type machinePortJSON struct {
	Port       int    `json:"port"`
	Via        string `json:"via"`
	LastSeenAt string `json:"last_seen_at"`
}

type machineObserverJSON struct {
	// HostID is "" when the scanner saw it; Network is then where it looked.
	HostID     string `json:"host_id"`
	HostName   string `json:"host_name"`
	Network    string `json:"network"`
	Via        string `json:"via"`
	Interface  string `json:"interface"`
	LastSeenAt string `json:"last_seen_at"`
}

func machineResponse(m *security.Machine, now time.Time) machineJSON {
	out := machineJSON{ID: m.ID, Address: m.Address.String(), Addresses: []string{}, MAC: m.MAC, Vendor: security.MACVendor(m.MAC), Name: m.Name, Gateway: m.Gateway, Ports: []machinePortJSON{},
		SeenBy: []machineObserverJSON{}, Evidence: m.Evidence, Guess: security.GuessSystem(m), FirstSeenAt: formatTime(m.FirstSeenAt), LastSeenAt: formatTime(m.LastSeenAt), ProbedAt: optTime(m.ProbedAt),
		State: m.State(now), HostID: m.HostID, ClosedAt: optTime(m.ClosedAt)}
	if out.State != security.MachineNew {
		out.Reason, out.Until, out.DecidedBy, out.DecidedAt = m.Reason, optTime(m.IgnoredUntil), m.DecidedEmail, optTime(m.DecidedAt)
	}
	for _, a := range m.Addresses {
		out.Addresses = append(out.Addresses, a.Address)
	}
	for _, p := range m.Ports {
		out.Ports = append(out.Ports, machinePortJSON{p.Port, p.Via, formatTime(p.LastSeenAt)})
	}
	for _, o := range m.SeenBy {
		x := machineObserverJSON{HostID: o.ID, HostName: o.Name, Via: o.Via, Interface: o.Interface, LastSeenAt: formatTime(o.LastSeenAt)}
		if network, ok := strings.CutPrefix(o.ID, security.NetworkObserver); ok {
			x.HostID, x.HostName, x.Network = "", "", network
		}
		out.SeenBy = append(out.SeenBy, x)
	}
	return out
}

func (s *Server) machineRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/machines", auth.ActReadTelemetry, s.listMachines)
	route("PUT /api/v1/machines/state", auth.ActWriteSecurity, s.decideMachines)
	route("PUT /api/v1/machines/settings", auth.ActWriteSecurity, s.updateDiscovery)
	route("GET /api/v1/machines/without-sensor", auth.ActReadSecurity, s.hostsWithoutSensor)
}

var machineList = listSpec{columns: map[string]string{"address": "address", "name": "name", "first_seen": "first_seen", "last_seen": "last_seen"}, sort: "last_seen",
	asc: map[string]bool{"address": true, "name": true}, limit: 50, maxLimit: 200}

// machineStates are the values of the list's filter state. closed are those that got an agent.
var machineStates = []string{security.MachineNew, security.MachineInstall, security.MachineCannotInstall, security.MachineNotOurs, security.MachineIgnored}

func (s *Server) listMachines(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := machineList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := security.MachineFilter{Query: strings.TrimSpace(q.Get("q")), Sort: l.sort, Asc: l.asc, Limit: l.limit, Offset: l.offset}
	if len(f.Query) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	for _, v := range strings.Split(q.Get("state"), ",") {
		switch {
		case v == "":
		case v == "closed":
			f.Closed = true
		case slices.Contains(machineStates, v):
			f.States = append(f.States, v)
		default:
			return badRequest("state must be closed or some of %s", strings.Join(machineStates, ", "))
		}
	}
	if f.Closed {
		f.States = nil
	}
	list, err := s.security.Machines(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	d, err := s.security.Discovery(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]machineJSON, 0, len(list.Machines))
	for _, m := range list.Machines {
		out = append(out, machineResponse(m, s.now()))
	}
	writeJSON(w, http.StatusOK, map[string]any{"machines": out, "total": list.Total, "has_more": l.offset+len(out) < list.Total, "by_state": list.ByState, "closed": list.Closed,
		"discovery": discoveryResponse(d)})
	return nil
}

func discoveryResponse(d *security.DiscoveryStatus) map[string]any {
	return map[string]any{"alert_new": d.AlertNew, "last_run_at": optTime(d.LastRunAt), "last_error": d.LastError, "reporting_hosts": d.Observers, "learning_until": optTime(d.LearningUntil)}
}

func (s *Server) decideMachines(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		IDs    []string   `json:"ids"`
		State  string     `json:"state"`
		Reason string     `json:"reason"`
		Until  *time.Time `json:"until"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	n, err := s.security.DecideMachines(r.Context(), p.OrgID, in.IDs, in.State, in.Reason, in.Until, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"changed": n})
	return nil
}

func (s *Server) updateDiscovery(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		AlertNew *bool `json:"alert_new"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.AlertNew == nil {
		return badRequest("alert_new is required")
	}
	if err := s.security.SetDiscovery(r.Context(), p.OrgID, *in.AlertNew, s.securityActor(r, p)); err != nil {
		return err
	}
	d, err := s.security.Discovery(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, discoveryResponse(d))
	return nil
}

// hostsWithoutSensor lists Linux hosts whose infra agent reports and that never had a security sensor.
func (s *Server) hostsWithoutSensor(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	hosts, err := s.machineReader().LinuxHosts(r.Context(), p.TenantID, s.now().Add(-hostAddressWindow))
	if err != nil {
		return err
	}
	total := len(hosts)
	if hosts, err = s.security.WithoutSensor(r.Context(), p.OrgID, hosts); err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(hosts))
	for _, h := range hosts[:min(len(hosts), s.cfg.MaxRows)] {
		out = append(out, map[string]any{"host_id": h.HostID, "host_name": h.HostName, "last_seen_at": formatTime(h.ReportedAt)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": out, "linux_hosts": total})
	return nil
}

// ---- networks for the scanner (scanner.md, D-179) ----

func (s *Server) machineReader() security.MachineReader { return security.ClickHouseMachines{DB: s.db} }

func (s *Server) hostNetworks(ctx context.Context, p *auth.Principal) ([]security.HostNetwork, error) {
	hosts, _, err := s.machineReader().HostNetworks(ctx, p.TenantID, s.now())
	if errors.Is(err, security.ErrLimit) {
		return nil, &apiError{http.StatusConflict, "failed_precondition", "the organization has too many hosts to compare their networks"}
	}
	return hosts, err
}

// errNetworkHosts says that a network may not be searched.
var errNetworkHosts = errors.New("no host of this organization has an address in this network")

// networkHosts returns what the hosts report, if at least one has an address in the network.
func (s *Server) networkHosts(ctx context.Context, p *auth.Principal, network netip.Prefix) ([]security.HostNetwork, error) {
	hosts, err := s.hostNetworks(ctx, p)
	if err != nil {
		return nil, err
	}
	if len(security.KnownAddresses(hosts, network, s.now())) == 0 {
		return nil, errorsJoin(errNetworkHosts, "its inventories of the last 24 hours do not list one")
	}
	return hosts, nil
}

type candidateNetwork struct {
	Network string `json:"network"`
	Hosts   int    `json:"hosts"`
}

func (s *Server) candidateNetworks(ctx context.Context, p *auth.Principal) ([]candidateNetwork, error) {
	hosts, err := s.hostNetworks(ctx, p)
	if err != nil {
		return nil, err
	}
	out := []candidateNetwork{}
	for n, c := range security.HostNetworksOf(hosts, s.now()) {
		out = append(out, candidateNetwork{n.String(), c})
	}
	slices.SortFunc(out, func(a, b candidateNetwork) int {
		return cmp.Or(cmp.Compare(b.Hosts, a.Hosts), cmp.Compare(a.Network, b.Network))
	})
	return out[:min(len(out), 200)], nil
}

// maxMachinesBody fits the 1022 machines of the largest network.
const maxMachinesBody = 4 << 20

// scanMachines stores what a discovery found. The scan decides the network, not the scanner.
func (s *Server) scanMachines(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Machines []security.ProbedMachine `json:"machines"`
	}
	if err := decodeJSONLimit(r, &in, maxMachinesBody); err != nil {
		return err
	}
	// Read anew: an agent can have been installed since the scan started.
	hosts, err := s.hostNetworks(r.Context(), p)
	if err != nil {
		return err
	}
	if err := s.security.SaveProbe(r.Context(), p.OrgID, r.PathValue("id"), p.APIKeyID, hosts, in.Machines); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{})
	return nil
}
