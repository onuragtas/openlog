package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// What the learning rules know, until when they learn, and what an administrator expects (docs/contracts/security.md §4.1, D-183). The
// permissions are those of the findings.

func (s *Server) learningRoutes(route func(string, auth.Action, accountFunc)) {
	route("GET /api/v1/security/learning", auth.ActReadSecurity, s.getLearning)
	route("POST /api/v1/security/learning/end", auth.ActWriteSecurity, s.endLearning)
	route("PUT /api/v1/security/rules/{id}/mode", auth.ActWriteSecurity, s.setRuleMode)
	route("GET /api/v1/security/learned", auth.ActReadSecurity, s.listLearned)
	route("POST /api/v1/security/learned/remove", auth.ActWriteSecurity, s.removeLearned)
	route("GET /api/v1/security/expected", auth.ActReadSecurity, s.listExpected)
	route("POST /api/v1/security/expected", auth.ActWriteSecurity, s.addExpected)
	route("POST /api/v1/security/expected/import", auth.ActWriteSecurity, s.importExpected)
	route("DELETE /api/v1/security/expected/{id}", auth.ActWriteSecurity, s.endExpected)
}

type learningRuleJSON struct {
	RuleID       string `json:"rule_id"`
	Title        string `json:"title"`
	Severity     string `json:"severity"`
	Days         int    `json:"days"`
	ExpectedKind string `json:"expected_kind"`
	Strict       bool   `json:"strict"`
	// Reports is false while the rule reports nothing whatever it sees.
	Reports       bool    `json:"reports"`
	HostsLearning int     `json:"hosts_learning"`
	HostsLearned  int     `json:"hosts_learned"`
	NextUntil     *string `json:"next_until"`
	LastUntil     *string `json:"last_until"`
}

type learningHostRuleJSON struct {
	RuleID   string `json:"rule_id"`
	Since    string `json:"since"`
	Until    string `json:"until"`
	Learning bool   `json:"learning"`
	// EndedEarly: a person ended it before its time.
	EndedEarly bool `json:"ended_early"`
}

type learningHostJSON struct {
	HostID   string                 `json:"host_id"`
	HostName string                 `json:"host_name"`
	Rules    []learningHostRuleJSON `json:"rules"`
}

type immediateRuleJSON struct {
	RuleID   string `json:"rule_id"`
	Title    string `json:"title"`
	Severity string `json:"severity"`
	Category string `json:"category"`
}

func learningHosts(in []security.LearningHost, now time.Time) []learningHostJSON {
	out := make([]learningHostJSON, 0, len(in))
	for _, h := range in {
		x := learningHostJSON{HostID: h.HostID, HostName: h.HostName, Rules: []learningHostRuleJSON{}}
		for _, r := range h.Rules {
			x.Rules = append(x.Rules, learningHostRuleJSON{RuleID: r.RuleID, Since: formatTime(r.Since), Until: formatTime(r.Until), Learning: r.Until.After(now), EndedEarly: r.Ended})
		}
		out = append(out, x)
	}
	return out
}

func (s *Server) getLearning(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := s.security.Learning(r.Context(), p.OrgID, r.URL.Query().Get("host_id"))
	if err != nil {
		return err
	}
	rules := make([]learningRuleJSON, 0, len(l.Rules))
	for _, x := range l.Rules {
		rules = append(rules, learningRuleJSON{RuleID: x.RuleID, Title: x.Title, Severity: x.Severity, Days: x.Days, ExpectedKind: x.ExpectedKind, Strict: x.Strict,
			Reports: x.Reports, HostsLearning: x.Learning, HostsLearned: x.Learned, NextUntil: optTime(x.NextUntil), LastUntil: optTime(x.LastUntil)})
	}
	immediate := make([]immediateRuleJSON, 0, len(l.Immediate))
	for _, x := range l.Immediate {
		immediate = append(immediate, immediateRuleJSON{RuleID: x.ID, Title: x.Rule.Title, Severity: x.Rule.Severity, Category: x.Rule.Category})
	}
	now := s.now()
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules, "hosts": learningHosts(l.Hosts, now), "immediate": immediate, "hosts_without_log": learningHosts(l.WithoutLog, now)})
	return nil
}

func (s *Server) endLearning(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		RuleID string `json:"rule_id"`
		HostID string `json:"host_id"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if err := s.security.EndLearning(r.Context(), p.OrgID, in.RuleID, in.HostID, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) setRuleMode(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Strict   *bool  `json:"strict"`
		Severity string `json:"severity"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Strict == nil {
		return badRequest("strict is required")
	}
	if err := s.security.SetRuleStrict(r.Context(), p.OrgID, r.PathValue("id"), *in.Strict, in.Severity, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---- learned ----

type learnedJSON struct {
	ID          string `json:"id"`
	RuleID      string `json:"rule_id"`
	HostID      string `json:"host_id"`
	HostName    string `json:"host_name"`
	Value       string `json:"value"`
	User        string `json:"user"`
	Source      string `json:"source"`
	TargetUser  string `json:"target_user"`
	Program     string `json:"program"`
	Destination string `json:"destination"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Tool        string `json:"tool"`
	FirstSeenAt string `json:"first_seen_at"`
	LastSeenAt  string `json:"last_seen_at"`
	Occurrences int64  `json:"occurrences"`
	Reported    bool   `json:"reported"`
	Expected    bool   `json:"expected"`
}

var learnedList = listSpec{columns: map[string]string{"last_seen": "last_seen"}, sort: "last_seen", limit: 50, maxLimit: 200}

func (s *Server) listLearned(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := learnedList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := security.LearnedFilter{RuleID: q.Get("rule_id"), HostID: q.Get("host_id"), Query: strings.TrimSpace(q.Get("q")), Limit: l.limit, Offset: l.offset}
	if len(f.Query) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	list, total, err := s.security.Learned(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	out := make([]learnedJSON, 0, len(list))
	for _, x := range list {
		out = append(out, learnedJSON{ID: x.ID, RuleID: x.RuleID, HostID: x.HostID, HostName: x.HostName, Value: x.Value, User: x.User, Source: x.Source, TargetUser: x.Target,
			Program: x.Program, Destination: x.Dest, Port: x.Port, Protocol: x.Protocol, Tool: x.Tool, FirstSeenAt: formatTime(x.FirstSeen), LastSeenAt: formatTime(x.LastSeen),
			Occurrences: x.Occurrences, Reported: x.Reported, Expected: x.Expected})
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) removeLearned(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := decodeJSONLimit(r, &in, 1<<20); err != nil {
		return err
	}
	n, err := s.security.ForgetLearned(r.Context(), p.OrgID, in.IDs, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": n})
	return nil
}

// ---- expected ----

// expectableJSON is what an entry compares. Empty fields mean any.
type expectableJSON struct {
	Kind       string `json:"kind"`
	HostID     string `json:"host_id"`
	HostName   string `json:"host_name"`
	User       string `json:"user"`
	Network    string `json:"network"`
	TargetUser string `json:"target_user"`
	Command    string `json:"command"`
}

type expectedJSON struct {
	expectableJSON
	ID             string  `json:"id"`
	Reason         string  `json:"reason"`
	Origin         string  `json:"origin"`
	CreatedByEmail string  `json:"created_by_email"`
	CreatedAt      string  `json:"created_at"`
	ExpiresAt      *string `json:"expires_at"`
	EndedAt        *string `json:"ended_at"`
	LastUsedAt     *string `json:"last_used_at"`
}

func expectable(x *security.Expected) expectableJSON {
	return expectableJSON{Kind: x.Kind, HostID: x.HostID, HostName: x.HostName, User: x.User, Network: x.Network, TargetUser: x.Target, Command: x.Command}
}

func expectableResponse(f *security.Finding) *expectableJSON {
	x := f.Expectable()
	if x == nil {
		return nil
	}
	out := expectable(x)
	return &out
}

func expectedResponses(in []security.Expected) []expectedJSON {
	out := make([]expectedJSON, 0, len(in))
	for i := range in {
		x := &in[i]
		out = append(out, expectedJSON{expectableJSON: expectable(x), ID: x.ID, Reason: x.Reason, Origin: x.Origin, CreatedByEmail: x.CreatedBy, CreatedAt: formatTime(x.CreatedAt),
			ExpiresAt: optTime(x.ExpiresAt), EndedAt: optTime(x.EndedAt), LastUsedAt: optTime(x.LastUsedAt)})
	}
	return out
}

var expectedList = listSpec{columns: map[string]string{"created": "created"}, sort: "created", limit: 50, maxLimit: 200}

func (s *Server) listExpected(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := expectedList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	state, err := choices(r, "state", "active", "ended")
	if err != nil {
		return err
	}
	kind, err := choices(r, "kind", security.ExpectSSH, security.ExpectSudo)
	if err != nil {
		return err
	}
	list, total, err := s.security.ListExpected(r.Context(), p.OrgID, strings.Join(kind[:min(len(kind), 1)], ""), len(state) == 1 && state[0] == "ended", l.limit, l.offset)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": expectedResponses(list), "total": total, "has_more": l.offset+len(list) < total})
	return nil
}

func optionalTime(name, v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := parseTime(v)
	if err != nil {
		return nil, badRequest("%s: %v", name, err)
	}
	return &t, nil
}

func (s *Server) addExpected(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		expectableJSON
		Reason    string `json:"reason"`
		ExpiresAt string `json:"expires_at"`
		FindingID string `json:"finding_id"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	until, err := optionalTime("expires_at", in.ExpiresAt)
	if err != nil {
		return err
	}
	x := security.Expected{Kind: in.Kind, HostID: in.HostID, User: in.User, Network: in.Network, Target: in.TargetUser, Command: in.Command, Reason: in.Reason, ExpiresAt: until}
	if in.FindingID != "" {
		x.Origin = security.OriginFinding
	}
	res, err := s.security.AddExpected(r.Context(), p.OrgID, []security.Expected{x}, in.FindingID, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, map[string]any{"entries": expectedResponses(res.Entries), "closed_findings": res.Closed})
	return nil
}

func (s *Server) importExpected(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Text      string `json:"text"`
		Reason    string `json:"reason"`
		ExpiresAt string `json:"expires_at"`
		DryRun    bool   `json:"dry_run"`
	}
	if err := decodeJSONLimit(r, &in, 1<<20); err != nil {
		return err
	}
	until, err := optionalTime("expires_at", in.ExpiresAt)
	if err != nil {
		return err
	}
	list, bad, err := s.security.ParseExpected(r.Context(), p.OrgID, in.Text)
	if err != nil {
		return err
	}
	lines := make([]map[string]any, 0, len(bad))
	for _, b := range bad {
		lines = append(lines, map[string]any{"line": b.Line, "message": b.Message})
	}
	out := map[string]any{"errors": lines, "saved": false, "closed_findings": 0}
	// All or nothing: half a list looks like a whole one.
	if in.DryRun || len(bad) > 0 || len(list) == 0 {
		out["entries"] = expectedResponses(list)
		writeJSON(w, http.StatusOK, out)
		return nil
	}
	for i := range list {
		list[i].Reason, list[i].ExpiresAt = in.Reason, until
	}
	res, err := s.security.AddExpected(r.Context(), p.OrgID, list, "", s.securityActor(r, p))
	if err != nil {
		return err
	}
	out["entries"], out["saved"], out["closed_findings"] = expectedResponses(res.Entries), true, res.Closed
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) endExpected(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.EndExpected(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
