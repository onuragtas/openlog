package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// Writing a rule with a form and trying it before it is stored (docs/contracts/security.md §4.2 and §4.3, D-197). Nothing here changes anything, but it
// is for whoever may write rules: a preview reads every log of the organization.

func (s *Server) ruleFormRoutes(mux *http.ServeMux, route func(string, auth.Action, accountFunc)) {
	route("POST /api/v1/security/rules/form", auth.ActWriteSecurity, s.securityRuleForm)
	route("GET /api/v1/security/rules/templates", auth.ActWriteSecurity, s.securityRuleTemplates)
	for pattern, h := range map[string]func(http.ResponseWriter, *http.Request, *query.Scope, *auth.Principal) error{
		"POST /api/v1/security/rules/preview": s.previewSecurityRule, "GET /api/v1/security/rules/lines": s.securityRuleLines} {
		mux.Handle(pattern, s.wrap(pattern, func(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
			noStore(w)
			p, ok := auth.PrincipalFrom(r.Context()) // wrap lets everybody in who may read telemetry
			if !ok {
				return &apiError{http.StatusForbidden, "permission_denied", "permission denied"}
			}
			if ae := authorize(p, auth.ActWriteSecurity); ae != nil {
				return ae
			}
			return h(w, r, sc, p)
		}))
	}
}

// maxRulePreviewBody leaves room for a rule at its limit, as YAML or as a form, and the lines to try it with.
const maxRulePreviewBody = 1 << 20

func (s *Server) previewSecurityRule(w http.ResponseWriter, r *http.Request, _ *query.Scope, p *auth.Principal) error {
	var in security.PreviewInput
	if err := decodeJSONLimit(r, &in, maxRulePreviewBody); err != nil {
		return err
	}
	out, err := s.rulePreviews.Preview(r.Context(), p.OrgID, p.TenantID, in)
	if errors.Is(err, security.ErrPreviewBusy) {
		return &apiError{http.StatusTooManyRequests, "resource_exhausted", "another preview of this organization is still running; retry in a few seconds"}
	}
	if err != nil {
		return securityError(err)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// securityRuleForm turns YAML into a form, a form into YAML, or a log line into a form to start from.
func (s *Server) securityRuleForm(w http.ResponseWriter, r *http.Request, _ *auth.Principal) error {
	var in struct {
		Source string             `json:"source"`
		Copy   bool               `json:"copy"`
		Form   *security.RuleForm `json:"form"`
		Line   *security.RuleLine `json:"line"`
	}
	if err := decodeJSONLimit(r, &in, maxRulePreviewBody); err != nil {
		return err
	}
	out := struct {
		Source   string                 `json:"source"`
		Form     *security.RuleForm     `json:"form"`
		Reason   string                 `json:"form_reason"`
		Problems []security.RuleProblem `json:"problems"`
	}{Source: in.Source, Problems: []security.RuleProblem{}}
	switch {
	case in.Form != nil && in.Source == "" && in.Line == nil:
		out.Form = in.Form
		out.Source, out.Problems = in.Form.YAML()
	case in.Line != nil && in.Source == "" && in.Form == nil:
		if in.Line.Message == "" || len(in.Line.Message) > 8192 || len(in.Line.Program) > 200 {
			return badRequest("line: a message of at most 8192 bytes and a program of at most 200")
		}
		out.Form = security.FormFromLine(strings.TrimSpace(in.Line.Program), in.Line.Message)
		out.Source, _ = out.Form.YAML()
	case in.Source != "" && in.Form == nil && in.Line == nil:
		out.Form, out.Reason = security.FormOf(in.Source, in.Copy)
		if in.Copy && out.Form != nil {
			out.Source, _ = out.Form.YAML()
		}
	default:
		return badRequest("exactly one of source, form and line is required")
	}
	if out.Problems == nil {
		out.Problems = []security.RuleProblem{}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// securityRuleTemplates lists rules to start from. lang is that of the texts a finding will have.
func (s *Server) securityRuleTemplates(w http.ResponseWriter, r *http.Request, _ *auth.Principal) error {
	list, err := security.RuleTemplates(r.URL.Query().Get("lang"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": list})
	return nil
}

func (s *Server) securityRuleLines(w http.ResponseWriter, r *http.Request, sc *query.Scope, _ *auth.Principal) error {
	q := r.URL.Query()
	text, program := strings.TrimSpace(q.Get("q")), strings.TrimSpace(q.Get("program"))
	if len(text) > 200 || len(program) > 200 {
		return badRequest("q and program: at most 200 bytes")
	}
	hours, err := intParam(r, "hours", 24, 168)
	if err != nil {
		return err
	}
	if !slices.Contains(security.PreviewHours[1:], hours) {
		return badRequest("hours must be 1, 24 or 168")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	now := time.Now()
	lines, err := security.RecentLines(ctx, sc, text, program, now.Add(-time.Duration(hours)*time.Hour), now)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": lines})
	return nil
}
