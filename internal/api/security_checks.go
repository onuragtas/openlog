package api

import (
	"errors"
	"net/http"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/libs/release/customcheck"
)

// Custom checks (docs/contracts/custom-checks.md, D-175). Reading needs security.read. Writing one and trying a query need a signed-in
// person; switching one off is possible from anywhere that may change security settings, a phone included.

const maxCheckBody = 256 << 10

func (s *Server) checkRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/security/checks", auth.ActReadSecurity, s.listChecks)
	route("POST /api/v1/security/checks", auth.ActManageChecks, s.createCheck)
	route("GET /api/v1/security/checks/hosts", auth.ActReadSecurity, s.listCheckHosts)
	route("GET /api/v1/security/checks/templates", auth.ActReadSecurity, s.listCheckTemplates)
	route("POST /api/v1/security/checks/tests", auth.ActManageChecks, s.testCheck)
	route("GET /api/v1/security/checks/tests/{test_id}", auth.ActManageChecks, s.getCheckTest)
	route("GET /api/v1/security/checks/{id}", auth.ActReadSecurity, s.getCheck)
	route("PUT /api/v1/security/checks/{id}", auth.ActManageChecks, s.updateCheck)
	route("DELETE /api/v1/security/checks/{id}", auth.ActManageChecks, s.deleteCheck)
	route("PUT /api/v1/security/checks/{id}/enabled", auth.ActWriteSecurity, s.enableCheck)
	route("POST /api/v1/security/checks/{id}/restore", auth.ActManageChecks, s.restoreCheck)
}

// ---- response shapes ----

type checkResultRowJSON struct {
	Values []string `json:"values"`
}

type checkProblemJSON struct {
	Code    string         `json:"code"`
	Subject string         `json:"subject"`
	Text    *security.Text `json:"text"`
}

type checkStateJSON struct {
	// Status is waiting (no result yet), silent, ok, violated or error.
	Status string `json:"status"`
	Error  string `json:"error"`
	// ErrorText explains the error in both languages, null for a code that openlog does not know.
	ErrorText     *security.Text       `json:"error_text"`
	LastRunAt     *string              `json:"last_run_at"`
	LastSuccessAt *string              `json:"last_success_at"`
	DurationMs    int64                `json:"duration_ms"`
	RowCount      int                  `json:"row_count"`
	Truncated     bool                 `json:"truncated"`
	Value         *float64             `json:"value"`
	Rows          []checkResultRowJSON `json:"rows"`
	Problems      []checkProblemJSON   `json:"problems"`
	// LastLineAt is when the log of a watched database last said something.
	LastLineAt *string `json:"last_line_at"`
}

type checkJSON struct {
	ID             string                   `json:"id"`
	Type           string                   `json:"type"`
	Origin         string                   `json:"origin"`
	Enabled        bool                     `json:"enabled"`
	Version        int                      `json:"version"`
	Definition     security.CheckDefinition `json:"definition"`
	HostName       string                   `json:"host_name"`
	State          checkStateJSON           `json:"state"`
	OpenFindings   int                      `json:"open_findings"`
	CreatedByEmail string                   `json:"created_by_email"`
	UpdatedByEmail string                   `json:"updated_by_email"`
	CreatedAt      string                   `json:"created_at"`
	UpdatedAt      string                   `json:"updated_at"`
}

type checkVersionJSON struct {
	Version        int                      `json:"version"`
	Definition     security.CheckDefinition `json:"definition"`
	RestoredFrom   *int                     `json:"restored_from"`
	CreatedByEmail string                   `json:"created_by_email"`
	CreatedAt      string                   `json:"created_at"`
}

type checkRunJSON struct {
	Version    int      `json:"version"`
	Status     string   `json:"status"`
	Error      string   `json:"error"`
	RowCount   int      `json:"row_count"`
	Value      *float64 `json:"value"`
	Runs       int      `json:"runs"`
	FirstAt    string   `json:"first_at"`
	LastAt     string   `json:"last_at"`
	DurationMs int64    `json:"duration_ms"`
}

type checkDetailJSON struct {
	checkJSON
	Versions []checkVersionJSON `json:"versions"`
	Runs     []checkRunJSON     `json:"runs"`
}

func resultState(r *customcheck.Result) checkStateJSON {
	out := checkStateJSON{Status: r.Status, Error: r.Error, ErrorText: security.CheckErrorText(r.Error), DurationMs: r.Millis, RowCount: r.RowCount, Truncated: r.Truncated, Value: r.Value,
		Rows: []checkResultRowJSON{}, Problems: []checkProblemJSON{}}
	if !r.StartedAt.IsZero() {
		at := formatTime(r.StartedAt)
		out.LastRunAt = &at
	}
	for _, p := range r.Problems {
		out.Problems = append(out.Problems, checkProblemJSON{Code: p.Code, Subject: p.Subject, Text: security.ProblemText(p.Code)})
	}
	for _, row := range r.Rows {
		v := row.Values
		if v == nil {
			v = []string{}
		}
		out.Rows = append(out.Rows, checkResultRowJSON{Values: v})
	}
	return out
}

func checkResponse(c *security.Check) checkJSON {
	out := checkJSON{ID: c.ID, Type: c.Type, Origin: c.Origin, Enabled: c.Enabled, Version: c.Version, Definition: c.Definition, HostName: c.HostName,
		OpenFindings: c.Findings, CreatedByEmail: c.CreatedByEmail, UpdatedByEmail: c.UpdatedByEmail, CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt),
		State: checkStateJSON{Status: "waiting", Rows: []checkResultRowJSON{}, Problems: []checkProblemJSON{}}}
	if st := c.State; st != nil {
		if st.StartedAt.Year() > 1970 { // a watch whose log arrives and whose audit nobody looked at has no run
			out.State = resultState(&st.Result)
			out.State.LastSuccessAt = optTime(st.LastSuccessAt)
		} else {
			out.State.Status = st.Status
		}
		out.State.LastLineAt = optTime(st.LastLineAt)
		if out.State.Status == customcheck.StatusOK && c.Definition.Watch != nil && st.LastLineAt == nil {
			out.State.Status = "no_log" // the audit is on, and nobody has seen a line of it: that is not clean
		}
	}
	if c.Silent {
		out.State.Status = "silent"
	}
	return out
}

// ---- handlers ----

func (s *Server) listChecks(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := s.security.ListChecks(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]checkJSON, 0, len(list))
	for i := range list {
		out = append(out, checkResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"checks": out, "can_manage": allowedWithStepUp(p, auth.ActManageChecks)})
	return nil
}

func (s *Server) writeCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal, status int, c *security.Check) error {
	versions, runs, err := s.security.CheckHistory(r.Context(), p.OrgID, c.ID)
	if err != nil {
		return err
	}
	out := checkDetailJSON{checkJSON: checkResponse(c), Versions: make([]checkVersionJSON, 0, len(versions)), Runs: make([]checkRunJSON, 0, len(runs))}
	for _, v := range versions {
		out.Versions = append(out.Versions, checkVersionJSON{Version: v.Version, Definition: v.Definition, RestoredFrom: v.RestoredFrom, CreatedByEmail: v.CreatedByEmail, CreatedAt: formatTime(v.CreatedAt)})
	}
	for _, x := range runs {
		out.Runs = append(out.Runs, checkRunJSON{Version: x.Version, Status: x.Status, Error: x.Error, RowCount: x.Rows, Value: x.Value, Runs: x.Runs,
			FirstAt: formatTime(x.FirstAt), LastAt: formatTime(x.LastAt), DurationMs: x.DurationMs})
	}
	writeJSON(w, status, out)
	return nil
}

func (s *Server) getCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	c, err := s.security.GetCheck(r.Context(), p.OrgID, r.PathValue("id"))
	if err != nil {
		return err
	}
	return s.writeCheck(w, r, p, http.StatusOK, c)
}

func (s *Server) createCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		ID         string                   `json:"id"`
		Definition security.CheckDefinition `json:"definition"`
	}
	if err := decodeJSONLimit(r, &in, maxCheckBody); err != nil {
		return err
	}
	c, err := s.security.CreateCheck(r.Context(), p.OrgID, in.ID, in.Definition, s.securityActor(r, p))
	if err != nil {
		return err
	}
	return s.writeCheck(w, r, p, http.StatusCreated, c)
}

func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Version    int                      `json:"version"`
		Definition security.CheckDefinition `json:"definition"`
	}
	if err := decodeJSONLimit(r, &in, maxCheckBody); err != nil {
		return err
	}
	if in.Version < 1 {
		return badRequest("version is required: the one that was edited")
	}
	c, err := s.security.UpdateCheck(r.Context(), p.OrgID, r.PathValue("id"), in.Version, in.Definition, s.securityActor(r, p))
	if errors.Is(err, security.ErrConflict) {
		return &apiError{http.StatusConflict, "failed_precondition", "somebody else changed this check in the meantime; load it again"}
	}
	if err != nil {
		return err
	}
	return s.writeCheck(w, r, p, http.StatusOK, c)
}

func (s *Server) restoreCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Version int `json:"version"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	c, err := s.security.RestoreCheck(r.Context(), p.OrgID, r.PathValue("id"), in.Version, s.securityActor(r, p))
	if err != nil {
		return err
	}
	return s.writeCheck(w, r, p, http.StatusOK, c)
}

func (s *Server) deleteCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	if err := s.security.DeleteCheck(r.Context(), p.OrgID, r.PathValue("id"), s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) enableCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return badRequest("enabled is required")
	}
	if *in.Enabled { // it sends the query to the host again
		if ae := authorize(p, auth.ActManageChecks); ae != nil {
			return ae
		}
	}
	if err := s.security.SetCheckEnabled(r.Context(), p.OrgID, r.PathValue("id"), *in.Enabled, s.securityActor(r, p)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listCheckHosts(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	type hostJSON struct {
		HostID       string                 `json:"host_id"`
		HostName     string                 `json:"host_name"`
		AgentVersion string                 `json:"agent_version"`
		LastSeenAt   string                 `json:"last_seen_at"`
		Online       bool                   `json:"online"`
		Databases    []customcheck.Database `json:"databases"`
	}
	list, err := s.security.CheckHosts(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	out := make([]hostJSON, 0, len(list))
	for _, h := range list {
		out = append(out, hostJSON{h.HostID, h.HostName, h.AgentVersion, formatTime(h.LastSeenAt), h.Online, h.Databases})
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": out})
	return nil
}

func (s *Server) listCheckTemplates(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	list, err := security.CheckTemplates()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": list})
	return nil
}

type checkTestJSON struct {
	ID        string               `json:"id"`
	Status    string               `json:"status"`
	CreatedAt string               `json:"created_at"`
	Columns   []customcheck.Column `json:"columns"`
	Result    *checkStateJSON      `json:"result"`
}

func checkTestResponse(t *security.CheckTest) checkTestJSON {
	out := checkTestJSON{ID: t.ID, Status: t.Status, CreatedAt: formatTime(t.CreatedAt), Columns: t.Columns}
	if out.Columns == nil {
		out.Columns = []customcheck.Column{}
	}
	if t.Result != nil {
		st := resultState(t.Result)
		out.Result = &st
	}
	return out
}

func (s *Server) testCheck(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		HostID string            `json:"host_id"`
		Query  customcheck.Query `json:"query"`
	}
	if err := decodeJSONLimit(r, &in, maxCheckBody); err != nil {
		return err
	}
	t, err := s.security.TestCheck(r.Context(), p.OrgID, in.HostID, in.Query, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusAccepted, checkTestResponse(t))
	return nil
}

func (s *Server) getCheckTest(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	t, err := s.security.GetCheckTest(r.Context(), p.OrgID, r.PathValue("test_id"), p.UserID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, checkTestResponse(t))
	return nil
}
