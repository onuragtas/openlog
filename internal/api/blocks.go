package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/firewall"
	"github.com/onuragtas/openlog/internal/ratelimit"
	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/security"
)

// Blocking an address at the firewall (docs/contracts/blocking.md, D-178). A person approves every block here, with a browser session and their
// password; the worker in internal/security/blocker.go carries it out.

// BlockingDeps is what blocking needs of the installation.
type BlockingDeps struct {
	// Guard says which addresses openlog may connect to on behalf of an administrator.
	Guard firewall.Guard
	// Openlog reports an address of this installation.
	Openlog  func(ctx context.Context, a netip.Addr) bool
	Resolver scantarget.Resolver
	// PublicURL is where firewalls fetch their list; "" = the address the browser used.
	PublicURL string
	// OwnHost replaces the lookup in the inventory (tests).
	OwnHost func(ctx context.Context, p *auth.Principal, a netip.Addr) (string, error)
}

// SetBlocking enables /api/v1/security/blocks and /firewalls. Must be called after SetSecurity and before Run.
func (s *Server) SetBlocking(d BlockingDeps) {
	s.blocking = &d
	s.srv.Handler = s.Handler()
}

const (
	blockListPath = "/api/v1/public/blocklists/"
	feedPurpose   = "blocklist"
	feedPerIP     = 60 // per minute
	feedMissPerIP = 10
	// feedTokenPrefix marks the token of a list, for secret scanners and for people.
	feedTokenPrefix = "olb_"
)

func (s *Server) blockRoutes(mux *http.ServeMux, route func(string, auth.Action, accountFunc)) {
	if s.blocking == nil {
		return
	}
	route("GET /api/v1/security/blocks", auth.ActReadSecurity, s.listBlocks)
	route("POST /api/v1/security/blocks", auth.ActBlockAddress, s.createBlock)
	route("POST /api/v1/security/blocks/check", auth.ActBlockAddress, s.checkBlock)
	route("POST /api/v1/security/blocks/{id}/unblock", auth.ActWriteSecurity, s.endBlock)
	route("GET /api/v1/security/firewalls", auth.ActReadSecurity, s.listFirewalls)
	route("POST /api/v1/security/firewalls", auth.ActBlockAddress, s.createFirewall)
	route("PUT /api/v1/security/firewalls/protected", auth.ActBlockAddress, s.updateProtected)
	route("PUT /api/v1/security/firewalls/{id}", auth.ActBlockAddress, s.updateFirewall)
	route("DELETE /api/v1/security/firewalls/{id}", auth.ActBlockAddress, s.deleteFirewall)
	route("POST /api/v1/security/firewalls/{id}/check", auth.ActBlockAddress, s.checkFirewall)
	route("POST /api/v1/security/firewalls/{id}/token", auth.ActBlockAddress, s.createFeedToken)
	route("DELETE /api/v1/security/firewalls/{id}/token", auth.ActBlockAddress, s.revokeFeedToken)
	if s.publicShares == nil { // its limiter is the one for requests without a login (dashboard_public.go)
		s.publicShares = newShareLimiter(defaultShareLimits)
	}
	const feed = "GET " + blockListPath + "{token}" // without a login: the token is the credential
	mux.Handle(feed, s.instrument(feed, func(rec *statusRecorder, r *http.Request) {
		noStore(rec)
		if err := s.blockList(rec, r); err != nil {
			s.writeAccountError(rec, feed, blockError(err))
		}
	}))
}

// blockError adds what blocking can answer to securityError.
func blockError(err error) error {
	var refused *firewall.Refusal
	var fw *security.FirewallError
	switch {
	case errors.As(err, &refused):
		return &apiError{http.StatusUnprocessableEntity, "failed_precondition", refused.Error()}
	case errors.As(err, &fw):
		return &apiError{http.StatusUnprocessableEntity, "failed_precondition", fw.Error()}
	case errors.Is(err, security.ErrFirewallInUse), errors.Is(err, security.ErrFirewallOff), errors.Is(err, security.ErrFirewallSecret), errors.Is(err, security.ErrAlreadyBlocked),
		errors.Is(err, security.ErrTooManyBlocks), errors.Is(err, security.ErrTooManyFirewall):
		return &apiError{http.StatusConflict, "failed_precondition", err.Error()}
	}
	return securityError(err)
}

// ---- response shapes ----

type blockJSON struct {
	ID             string                 `json:"id"`
	Address        string                 `json:"address"`
	Reason         string                 `json:"reason"`
	FindingID      string                 `json:"finding_id"`
	FindingTitle   string                 `json:"finding_title"`
	CreatedByEmail string                 `json:"created_by_email"`
	CreatedAt      string                 `json:"created_at"`
	ExpiresAt      string                 `json:"expires_at"`
	EndedAt        *string                `json:"ended_at"`
	EndReason      string                 `json:"end_reason"`
	EndedByEmail   string                 `json:"ended_by_email"`
	Firewalls      []security.BlockTarget `json:"firewalls"`
}

func blockResponse(b *security.Block) blockJSON {
	return blockJSON{ID: b.ID, Address: b.Address, Reason: b.Reason, FindingID: b.FindingID, FindingTitle: b.FindingTitle, CreatedByEmail: b.CreatedEmail,
		CreatedAt: formatTime(b.CreatedAt), ExpiresAt: formatTime(b.ExpiresAt), EndedAt: optTime(b.EndedAt), EndReason: b.EndReason, EndedByEmail: b.EndedEmail, Firewalls: b.Targets}
}

type firewallJSON struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`

	URL           string `json:"url"`
	Alias         string `json:"alias"`
	CACertificate string `json:"ca_certificate"`
	AccountID     string `json:"account_id"`
	List          string `json:"list"`
	FetchMinutes  int    `json:"fetch_minutes"`

	KeySet        bool    `json:"key_set"`
	KeySetAt      *string `json:"key_set_at"`
	KeySetByEmail string  `json:"key_set_by_email"`
	KeyUnreadable bool    `json:"key_unreadable"`

	TokenSet         bool    `json:"token_set"`
	TokenSetAt       *string `json:"token_set_at"`
	LastFetchAt      *string `json:"last_fetch_at"`
	LastFetchAddress string  `json:"last_fetch_address"`

	LastOKAt     *string `json:"last_ok_at"`
	LastError    string  `json:"last_error"`
	FailingSince *string `json:"failing_since"`
	Active       int     `json:"active"`
	Removing     int     `json:"removing"`

	// FeedURL is in the answer to creating a token and never again.
	FeedURL string `json:"feed_url,omitempty"`
}

func firewallResponse(f *security.Firewall) firewallJSON {
	return firewallJSON{ID: f.ID, Kind: f.Kind, Name: f.Name, Enabled: f.Enabled, URL: f.Config.URL, Alias: f.Config.Alias, CACertificate: f.Config.CAPEM,
		AccountID: f.Config.AccountID, List: f.Config.List, FetchMinutes: f.Config.FetchMinutes, KeySet: f.SecretSet, KeySetAt: optTime(f.SecretSetAt), KeySetByEmail: f.SecretEmail,
		KeyUnreadable: f.SecretUnreadable, TokenSet: f.TokenSet, TokenSetAt: optTime(f.TokenSetAt), LastFetchAt: optTime(f.LastFetchAt), LastFetchAddress: f.LastFetchAddr,
		LastOKAt: optTime(f.LastOKAt), LastError: f.LastError, FailingSince: optTime(f.FailingSince), Active: f.Active, Removing: f.Removing}
}

// ---- blocks ----

var blockLists = listSpec{columns: map[string]string{"expires": "expires"}, sort: "expires", limit: 50, maxLimit: 200}

func (s *Server) listBlocks(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := blockLists.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	state, err := choices(r, "state", "active", "ended")
	if err != nil {
		return err
	}
	list, total, err := s.security.Blocks(r.Context(), p.OrgID, len(state) == 1 && state[0] == "ended", l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]blockJSON, 0, len(list))
	for i := range list {
		out = append(out, blockResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"blocks": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) blockGuard(r *http.Request, p *auth.Principal) security.BlockGuard {
	own := s.blocking.OwnHost
	if own == nil {
		own = s.ownHostAt
	}
	return security.BlockGuard{Resolver: s.blocking.Resolver, Openlog: s.blocking.Openlog, Asker: s.clientIP(r),
		OwnHost: func(ctx context.Context, a netip.Addr) (string, error) { return own(ctx, p, a) }}
}

// ownHostAt returns the name of the organization's host that has reported this address in the last week.
func (s *Server) ownHostAt(ctx context.Context, p *auth.Principal, a netip.Addr) (string, error) {
	sc, err := s.db.Scope(p.TenantID)
	if err != nil {
		return "", err
	}
	// Names the address where it is in the text at all; the exact comparison is below.
	q := sc.From(query.InventoryItems).Columns("host_id", "data").Where("category = {category:String}").Param("category", "network_interface").
		Where("snapshot_time >= fromUnixTimestamp64Nano({since:Int64})").Param("since", s.now().Add(-7*24*time.Hour).UnixNano()).
		Where("position(data, {address:String}) > 0").Param("address", a.String()).GroupBy("host_id", "data").OrderBy("host_id").Limit(1000)
	rows, err := sc.Query(ctx, q)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	host := ""
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return "", err
		}
		var ifc struct {
			Addresses []string `json:"addresses"`
		}
		if json.Unmarshal([]byte(data), &ifc) != nil {
			continue
		}
		if slices.ContainsFunc(ifc.Addresses, func(v string) bool {
			if x, err := netip.ParsePrefix(v); err == nil {
				return x.Addr().Unmap() == a
			}
			x, err := netip.ParseAddr(v)
			return err == nil && x.Unmap() == a
		}) {
			host = id
		}
	}
	if err := rows.Err(); err != nil || host == "" {
		return "", err
	}
	names, err := s.hostNames(ctx, sc)
	if err != nil || names[host] == "" {
		return host, nil // the id says enough
	}
	return names[host], nil
}

// checkBlock tells the dialog why an address is refused before somebody fills in the rest.
func (s *Server) checkBlock(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Address string `json:"address"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	a, err := s.security.CheckAddress(r.Context(), p.OrgID, in.Address, s.blockGuard(r, p))
	var refused *firewall.Refusal
	switch {
	case errors.As(err, &refused):
		writeJSON(w, http.StatusOK, map[string]any{"address": strings.TrimSpace(in.Address), "allowed": false, "code": refused.Code, "detail": refused.Detail, "message": refused.Error()})
		return nil
	case err != nil:
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"address": a.String(), "allowed": true, "code": "", "detail": "", "message": ""})
	return nil
}

func (s *Server) createBlock(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Address       string   `json:"address"`
		Reason        string   `json:"reason"`
		DurationHours int      `json:"duration_hours"`
		FirewallIDs   []string `json:"firewall_ids"`
		FindingID     string   `json:"finding_id"`
		Renew         bool     `json:"renew"`
		Password      string   `json:"password"`
		Code          string   `json:"code"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.DurationHours < 0 || in.DurationHours > int(security.MaxBlockDuration.Hours()) {
		return badRequest("duration_hours: must be between 1 and %d", int(security.MaxBlockDuration.Hours()))
	}
	// The same confirmation as for what cannot be undone: a browser somebody left open must not be enough.
	if err := s.reauthenticate(r.Context(), r, p, in.Password, in.Code); err != nil {
		return err
	}
	b, err := s.security.BlockAddress(r.Context(), p.OrgID, security.BlockRequest{Address: in.Address, Reason: in.Reason, Duration: time.Duration(in.DurationHours) * time.Hour,
		FirewallIDs: in.FirewallIDs, FindingID: in.FindingID, Renew: in.Renew}, s.blockGuard(r, p), s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusCreated, blockResponse(b))
	return nil
}

func (s *Server) endBlock(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	b, err := s.security.Unblock(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusOK, blockResponse(b))
	return nil
}

// ---- firewalls ----

func (s *Server) listFirewalls(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.Firewalls(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	protected, err := s.security.Protected(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]firewallJSON, 0, len(list))
	for i := range list {
		out = append(out, firewallResponse(&list[i]))
	}
	resp := map[string]any{"firewalls": out, "protected": protected, "secrets_configured": s.security.SecretsConfigured(), "max_firewalls": security.MaxFirewalls,
		"max_active_blocks": security.MaxActiveBlocks, "max_duration_hours": int(security.MaxBlockDuration.Hours()), "default_duration_hours": int(security.DefaultBlockDuration.Hours()),
		"has_password": false}
	if p.UserID != "" { // what the dialog has to ask for
		if resp["has_password"], err = s.hasPassword(r.Context(), p.UserID); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, resp)
	return nil
}

type firewallInput struct {
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Enabled       *bool  `json:"enabled"`
	URL           string `json:"url"`
	Alias         string `json:"alias"`
	CACertificate string `json:"ca_certificate"`
	AccountID     string `json:"account_id"`
	List          string `json:"list"`
	FetchMinutes  int    `json:"fetch_minutes"`
	// APIKey goes in and never comes out. "" keeps the stored one.
	APIKey string `json:"api_key"`
}

func (in *firewallInput) firewall() security.Firewall {
	return security.Firewall{Kind: in.Kind, Name: in.Name, Enabled: in.Enabled == nil || *in.Enabled, Config: security.FirewallConfig{URL: in.URL, Alias: in.Alias, CAPEM: in.CACertificate,
		AccountID: in.AccountID, List: in.List, FetchMinutes: in.FetchMinutes}}
}

const maxFirewallBody = 128 << 10 // a chain of certificates

func (s *Server) createFirewall(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in firewallInput
	if err := decodeJSONLimit(r, &in, maxFirewallBody); err != nil {
		return err
	}
	f, err := s.security.CreateFirewall(r.Context(), p.OrgID, in.firewall(), strings.TrimSpace(in.APIKey), s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	out := firewallResponse(f)
	if f.Kind == firewall.KindFeed {
		if out, err = s.newFeedToken(r, p, f.ID); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusCreated, out)
	return nil
}

func (s *Server) updateFirewall(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in firewallInput
	if err := decodeJSONLimit(r, &in, maxFirewallBody); err != nil {
		return err
	}
	f, err := s.security.UpdateFirewall(r.Context(), p.OrgID, r.PathValue("id"), in.firewall(), strings.TrimSpace(in.APIKey), s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusOK, firewallResponse(f))
	return nil
}

func (s *Server) deleteFirewall(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	force := r.URL.Query().Get("force")
	if force != "" && force != "true" && force != "false" {
		return badRequest("force must be true or false")
	}
	left, err := s.security.DeleteFirewall(r.Context(), p.OrgID, r.PathValue("id"), force == "true", s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"left_behind": left})
	return nil
}

func (s *Server) checkFirewall(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	err := s.security.CheckFirewall(ctx, p.OrgID, r.PathValue("id"), s.blocking.Guard)
	var fw *security.FirewallError
	if errors.As(err, &fw) { // an answer about the firewall, not an error of this request
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": security.Clean(fw.Error(), 900)})
		return nil
	}
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "error": ""})
	return nil
}

func (s *Server) updateProtected(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Protected []string `json:"protected"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	list, err := s.security.SetProtected(r.Context(), p.OrgID, in.Protected, s.securityActor(r, p))
	if err != nil {
		return blockError(err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"protected": list})
	return nil
}

// ---- lists that a firewall fetches ----

func (s *Server) newFeedToken(r *http.Request, p *auth.Principal, id string) (firewallJSON, error) {
	token, err := auth.NewSecret(feedTokenPrefix)
	if err != nil {
		return firewallJSON{}, err
	}
	f, err := s.security.SetFeedToken(r.Context(), p.OrgID, id, auth.HashSecret(token), s.securityActor(r, p))
	if err != nil {
		return firewallJSON{}, err
	}
	base := strings.TrimRight(s.blocking.PublicURL, "/")
	if base == "" {
		scheme, host := requestOrigin(r)
		base = scheme + "://" + host
	}
	out := firewallResponse(f)
	out.FeedURL = base + blockListPath + token
	return out, nil
}

func (s *Server) createFeedToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	out, err := s.newFeedToken(r, p, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, out)
	return nil
}

func (s *Server) revokeFeedToken(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	f, err := s.security.SetFeedToken(r.Context(), p.OrgID, r.PathValue("id"), nil, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, firewallResponse(f))
	return nil
}

// emptyListAddress stands in a list with nothing in it when the caller asks for that: some firewalls take an empty file for a failed download and
// keep the old list, in which the last block would stay for ever. It is a documentation address that nobody has (RFC 5737).
const emptyListAddress = "192.0.2.1"

// blockList hands the active addresses to a firewall: plain text, one per line.
func (s *Server) blockList(w http.ResponseWriter, r *http.Request) error {
	lim, ip := s.publicShares.l, s.clientIP(r)
	missed := ratelimit.NewKey(feedPurpose, "miss:"+ip)
	if lim.Exceeded(missed, feedMissPerIP) || !lim.Allow(r.Context(), ratelimit.NewKey(feedPurpose, "ip:"+ip), feedPerIP) {
		return &apiError{http.StatusTooManyRequests, "resource_exhausted", "too many requests; retry later"}
	}
	q := r.URL.Query()
	want := func(netip.Addr) bool { return true }
	switch q.Get("family") {
	case "":
	case "4":
		want = netip.Addr.Is4
	case "6":
		want = netip.Addr.Is6
	default:
		return badRequest("family must be 4 or 6")
	}
	if v := q.Get("empty"); v != "" && v != "placeholder" {
		return badRequest("empty must be placeholder")
	}
	list, err := s.security.Feed(r.Context(), auth.HashSecret(r.PathValue("token")), ip, want)
	if errors.Is(err, security.ErrFeedUnknown) {
		lim.Allow(r.Context(), missed, feedMissPerIP)
		return notFound("this block list does not exist or its address was replaced")
	}
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, a := range list {
		b.WriteString(a.String() + "\n")
	}
	if len(list) == 0 && q.Get("empty") == "placeholder" && q.Get("family") != "6" {
		b.WriteString(emptyListAddress + "\n")
	}
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Robots-Tag", "noindex")
	_, err = w.Write([]byte(b.String()))
	return err
}
