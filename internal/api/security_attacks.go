package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/telegrambot"
)

// Attacks, addresses in findings and the Telegram accounts of people (docs/contracts/security.md §13 and §14, alerting.md §5.3, D-174).

// SetSecurityAddresses lets findings say whose an address is. Must be called before Run.
func (s *Server) SetSecurityAddresses(b *security.AddressBook) {
	s.addresses = b
	s.srv.Handler = s.Handler()
}

// SetTelegram enables linking Telegram accounts. Must be called before Run.
func (s *Server) SetTelegram(t *telegrambot.Store) {
	s.telegram = t
	s.srv.Handler = s.Handler()
}

// addressWait bounds what a page waits for an address nobody asked about yet.
const addressWait = 1500 * time.Millisecond

func (s *Server) attackRoutes(route func(string, auth.Action, accountFunc)) {
	route("GET /api/v1/security/attacks", auth.ActReadSecurity, s.listAttacks)
	route("GET /api/v1/security/attacks/{id}", auth.ActReadSecurity, s.getAttack)
	route("POST /api/v1/security/attacks/{id}/status", auth.ActWriteSecurity, s.setAttackStatus)
	if s.addresses != nil {
		route("GET /api/v1/security/addresses", auth.ActReadSecurity, s.getAddressSettings)
		route("PUT /api/v1/security/addresses", auth.ActWriteSecurity, s.updateAddressSettings)
		route("GET /api/v1/security/exposure", auth.ActReadSecurity, s.getExposure) // security_exposure.go
		route("PUT /api/v1/security/exposure", auth.ActWriteSecurity, s.updateExposure)
	}
	if s.telegram != nil {
		route("GET /api/v1/security/telegram", auth.ActReadSecurity, s.getTelegram)
		route("POST /api/v1/security/telegram/code", auth.ActLinkTelegram, s.createTelegramCode)
		route("DELETE /api/v1/security/telegram/links/{user_id}", auth.ActWriteSecurity, s.deleteTelegramLink)
	}
}

// ---- attacks ----

type attackJSON struct {
	ID           string `json:"id"`
	Status       string `json:"status"`
	Severity     string `json:"severity"`
	BaseSeverity string `json:"base_severity"`
	// RaisedBy says why severity is above base_severity: hosts, phases.
	RaisedBy     []string `json:"raised_by"`
	Title        string   `json:"title"`
	HostIDs      []string `json:"host_ids"`
	Hosts        []string `json:"hosts"`
	Phases       []string `json:"phases"`
	Findings     int      `json:"finding_count"`
	OpenFindings int      `json:"open_finding_count"`
	FirstSeenAt  string   `json:"first_seen_at"`
	LastSeenAt   string   `json:"last_seen_at"`
}

func attackResponse(a *security.Attack) attackJSON {
	return attackJSON{ID: a.ID, Status: a.Status, Severity: a.Severity, BaseSeverity: a.BaseSeverity, RaisedBy: a.RaisedBy, Title: a.Title, HostIDs: a.Hosts, Hosts: a.HostNames,
		Phases: a.Phases, Findings: a.Findings, OpenFindings: a.OpenFindings, FirstSeenAt: formatTime(a.FirstSeenAt), LastSeenAt: formatTime(a.LastSeenAt)}
}

var attackList = listSpec{columns: map[string]string{"last_seen": "last_seen"}, sort: "last_seen", limit: 50, maxLimit: 200}

func (s *Server) listAttacks(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := attackList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	f := security.AttackFilter{HostID: r.URL.Query().Get("host_id"), Limit: l.limit, Offset: l.offset}
	if f.Statuses, err = choices(r, "status", security.StatusOpen, security.StatusAcknowledged, security.StatusResolved); err != nil {
		return err
	}
	list, total, err := s.security.Attacks(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	out := make([]attackJSON, 0, len(list))
	for i := range list {
		out = append(out, attackResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"attacks": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

type attackDetailJSON struct {
	attackJSON
	Members  []findingJSON     `json:"findings"`
	Timeline []attackEventJSON `json:"timeline"`
}

type attackEventJSON struct {
	At        string           `json:"at"`
	FindingID string           `json:"finding_id"`
	Severity  string           `json:"severity"`
	Subject   security.Subject `json:"subject"`
	Title     string           `json:"title"`
	Text      string           `json:"text"`
	Phase     string           `json:"phase"`
}

func (s *Server) writeAttack(w http.ResponseWriter, a *security.Attack) {
	out := attackDetailJSON{attackJSON: attackResponse(a), Members: []findingJSON{}, Timeline: []attackEventJSON{}}
	for i := range a.Members {
		out.Members = append(out.Members, findingResponse(&a.Members[i]))
	}
	for _, e := range a.Timeline() {
		out.Timeline = append(out.Timeline, attackEventJSON{At: formatTime(e.At), FindingID: e.FindingID, Severity: e.Severity, Subject: e.Subject, Title: e.Title, Text: e.Text, Phase: e.Phase})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getAttack(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	a, err := s.security.ViewAttack(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return err
	}
	s.writeAttack(w, a)
	return nil
}

func (s *Server) setAttackStatus(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if _, err := s.security.SetAttackStatus(r.Context(), p.OrgID, r.PathValue("id"), in.Status, in.Note, time.Time{}, s.securityActor(r, p)); err != nil {
		return err
	}
	a, err := s.security.Attack(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	s.writeAttack(w, a)
	return nil
}

// ---- addresses ----

type addressJSON struct {
	Address     string            `json:"address"`
	Public      bool              `json:"public"`
	Hostname    string            `json:"hostname"`
	ASN         uint32            `json:"asn"`
	Network     string            `json:"network"`
	NetworkName string            `json:"network_name"`
	Country     string            `json:"country"`
	Lists       []addressListJSON `json:"lists"`
	// Host is set when the address is one of the organization's own hosts'.
	Host    *security.Subject `json:"host"`
	Scanner bool              `json:"scanner"`
	Report  *addressReport    `json:"report"`
	Checked *string           `json:"checked_at"`
}

type addressListJSON struct {
	List string `json:"list"`
	Kind string `json:"kind"`
}

type addressReport struct {
	Score        int     `json:"score"`
	Reports      int     `json:"reports"`
	LastReported *string `json:"last_reported_at"`
	UsageType    string  `json:"usage_type"`
}

func (s *Server) findingAddresses(ctx context.Context, p *auth.Principal, f *security.Finding) []addressJSON {
	out := []addressJSON{}
	if s.addresses == nil {
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, addressWait)
	defer cancel()
	for _, a := range s.addresses.Lookup(ctx, p.OrgID, p.TenantID, f.Addresses()) {
		x := addressJSON{Address: a.Address, Public: a.Public, Hostname: a.Hostname, ASN: a.ASN, Network: a.Network, NetworkName: a.NetworkName, Country: a.Country, Lists: []addressListJSON{},
			Host: a.Host, Scanner: a.Scanner, Checked: optTime(a.CheckedAt)}
		for _, l := range a.Lists {
			x.Lists = append(x.Lists, addressListJSON{List: l.List, Kind: l.Kind})
		}
		if r := a.Report; r != nil {
			x.Report = &addressReport{Score: r.Score, Reports: r.Reports, LastReported: optTime(r.LastReported), UsageType: r.UsageType}
		}
		out = append(out, x)
	}
	return out
}

func (s *Server) writeAddressSettings(w http.ResponseWriter, r *http.Request, x *security.AddressSettings) error {
	lists, err := s.addresses.AddressLists(r.Context())
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(lists))
	for _, l := range lists {
		out = append(out, map[string]any{"list": l.ID, "name": l.Name, "kind": l.Kind, "enabled": l.URL != "", "home": l.Home, "licence": l.Licence, "entries": l.Entries,
			"synced_at": optTime(l.SyncedAt), "error": l.Error})
	}
	writeJSON(w, http.StatusOK, map[string]any{"lookups": x.Lookups, "lookups_allowed": s.addresses.LookupsAllowed(), "secrets_configured": s.security.SecretsConfigured(),
		"abuseipdb": map[string]any{"key_set": x.KeySet, "key_set_at": optTime(x.KeySetAt), "key_set_by_email": x.KeyEmail, "key_unreadable": x.KeyUnreadable, "used_today": x.UsedToday, "error": x.LastError},
		"lists":     out})
	return nil
}

func (s *Server) getAddressSettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	x, err := s.security.AddressSettings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	return s.writeAddressSettings(w, r, x)
}

func (s *Server) updateAddressSettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Lookups *bool   `json:"lookups"`
		Key     *string `json:"abuseipdb_key"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Lookups == nil {
		return badRequest("lookups is required")
	}
	x, err := s.security.UpdateAddressSettings(r.Context(), p.OrgID, *in.Lookups, in.Key, s.securityActor(r, p))
	if errors.Is(err, security.ErrNoKeyForSecrets) {
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	}
	if err != nil {
		return err
	}
	return s.writeAddressSettings(w, r, x)
}

// ---- Telegram accounts ----

func (s *Server) getTelegram(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	channels, links, err := s.telegram.State(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	cs := make([]map[string]any, 0, len(channels))
	for _, c := range channels {
		cs = append(cs, map[string]any{"id": c.ID, "name": c.Name, "bot": c.Bot, "listening": c.Listening, "last_poll_at": optTime(c.LastPollAt), "error": c.Error, "ignored": c.Ignored})
	}
	ls := make([]map[string]any, 0, len(links))
	for _, l := range links {
		ls = append(ls, map[string]any{"user_id": l.UserID, "email": l.Email, "telegram_name": l.TelegramName, "linked_at": formatTime(l.LinkedAt), "allowed": l.Allowed, "mine": l.UserID == p.UserID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"channels": cs, "links": ls})
	return nil
}

func (s *Server) createTelegramCode(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		ChannelID string `json:"channel_id"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	code, until, err := s.telegram.CreateCode(r.Context(), p.OrgID, p.UserID, in.ChannelID, s.securityActor(r, p))
	if errors.Is(err, telegrambot.ErrNoChannel) {
		return badRequest("channel_id: %v", err)
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, map[string]any{"command": "/link " + code, "expires_at": formatTime(until)})
	return nil
}

func (s *Server) deleteTelegramLink(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	err := s.telegram.Unlink(r.Context(), p.OrgID, r.PathValue("user_id"), s.securityActor(r, p))
	if errors.Is(err, telegrambot.ErrNotFound) {
		return notFound("not found")
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
