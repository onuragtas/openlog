package api

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/anomaly"
	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/auth"
)

// Sudden changes that openlog finds without a rule (docs/contracts/alerting.md §8, api.md "Anomalies", D-204). The detection itself runs in
// openlog-alert; here they are read, called normal and configured.

// SetAnomalies enables the endpoints. running: the installation has the detection switched on (OPENLOG_ANOMALIES_ENABLED). Must be called before Run.
func (s *Server) SetAnomalies(store *anomaly.Store, running bool) {
	s.anomalies, s.anomaliesRunning = store, running
	s.srv.Handler = s.Handler()
}

func (s *Server) anomalyRoutes(mux *http.ServeMux) {
	if s.anomalies == nil || s.accounts == nil {
		return
	}
	route := func(pattern string, act auth.Action, h alertFunc) {
		mux.Handle(pattern, s.instrument(pattern, func(rec *statusRecorder, r *http.Request) {
			noStore(rec)
			p, r := s.authenticate(rec, r)
			if p == nil {
				return
			}
			if ae := authorize(p, act); ae != nil {
				writeError(rec, ae)
				return
			}
			if err := h(rec, r, p); err != nil {
				s.writeAlertError(rec, pattern, err)
			}
		}))
	}
	route("GET /api/v1/anomalies", auth.ActReadTelemetry, s.listAnomalies)
	route("GET /api/v1/anomalies/settings", auth.ActReadTelemetry, s.getAnomalySettings)
	route("PUT /api/v1/anomalies/settings", auth.ActManageAlerts, s.updateAnomalySettings)
	// Reads the curve: it runs through wrap, which binds the query scope to the principal's tenant.
	mux.Handle("GET /api/v1/anomalies/{id}", s.wrap("GET /api/v1/anomalies/{id}", s.getAnomaly))
	route("POST /api/v1/anomalies/{id}/expected", auth.ActWriteAlerts, s.expectAnomaly)
}

type anomalySubjectJSON struct {
	Type        string `json:"type"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Environment string `json:"environment"`
	Namespace   string `json:"namespace,omitempty"`
}

func anomalySubject(x anomaly.Subject, namespace string) anomalySubjectJSON {
	return anomalySubjectJSON{Type: x.Type, ID: x.ID, Name: x.Name, Environment: x.Environment, Namespace: namespace}
}

type anomalyDeploymentJSON struct {
	Service         string `json:"service"`
	Version         string `json:"version"`
	PreviousVersion string `json:"previous_version"`
	At              string `json:"at"`
}

type anomalyJSON struct {
	ID         string                 `json:"id"`
	Area       string                 `json:"area"`
	Subject    anomalySubjectJSON     `json:"subject"`
	Signal     string                 `json:"signal"`
	Direction  string                 `json:"direction"`
	State      string                 `json:"state"`
	Severity   string                 `json:"severity"`
	Value      float64                `json:"value"`
	NormalLow  float64                `json:"normal_low"`
	NormalHigh float64                `json:"normal_high"`
	Ratio      float64                `json:"ratio"`
	Unit       string                 `json:"unit"`
	StartedAt  string                 `json:"started_at"`
	LastSeenAt string                 `json:"last_seen_at"`
	EndedAt    *string                `json:"ended_at"`
	EndReason  *string                `json:"end_reason"`
	IncidentID *string                `json:"incident_id"`
	Expected   bool                   `json:"expected"`
	Deployment *anomalyDeploymentJSON `json:"deployment"`
	Related    []string               `json:"related"`
}

type anomalyPointJSON struct {
	T          string   `json:"t"`
	Value      *float64 `json:"value"`
	NormalLow  *float64 `json:"normal_low"`
	NormalHigh *float64 `json:"normal_high"`
}

type anomalyDetailJSON struct {
	anomalyJSON
	Series           []anomalyPointJSON `json:"series"`
	StepSeconds      int                `json:"step_seconds"`
	Why              []string           `json:"why"`
	RelatedAnomalies []anomalyJSON      `json:"related_anomalies"`
}

func anomalyResponse(a *anomaly.Anomaly) anomalyJSON {
	if a.EndedAt != nil { // the last value is a normal one again; what it was about is the peak
		over := *a
		over.Value, a = over.Peak, &over
	}
	out := anomalyJSON{ID: a.ID, Area: a.Area, Subject: anomalySubject(a.Subject, a.Namespace), Signal: a.Signal, Direction: a.Direction, State: "active", Severity: a.Severity,
		Value: a.Value, NormalLow: a.Low, NormalHigh: a.High, Ratio: a.Ratio(), Unit: a.Unit, StartedAt: formatTime(a.StartedAt), LastSeenAt: formatTime(a.LastSeenAt),
		EndedAt: optTime(a.EndedAt), EndReason: optString(a.EndReason), IncidentID: optString(a.IncidentID), Expected: a.Expected, Related: a.Related}
	if a.EndedAt != nil {
		out.State = "ended"
	}
	if d := a.Deployment; d != nil {
		out.Deployment = &anomalyDeploymentJSON{d.Service, d.Version, d.PreviousVersion, d.At}
		if t, err := time.Parse(time.RFC3339, d.At); err == nil {
			out.Deployment.At = formatTime(t)
		}
	}
	if out.Related == nil {
		out.Related = []string{}
	}
	return out
}

func (s *Server) listAnomalies(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	q := r.URL.Query()
	f := anomaly.Filter{State: q.Get("state"), Area: q.Get("area"), Limit: 50}
	if f.State == "" {
		f.State = "active"
	}
	if !slices.Contains([]string{"active", "ended", "all"}, f.State) {
		return badRequest("state must be active, ended or all")
	}
	if f.Area != "" && !slices.Contains(anomaly.Areas, f.Area) {
		return badRequest("area must be service, web, host or log")
	}
	for name, dst := range map[string]*int{"limit": &f.Limit, "offset": &f.Offset} {
		v := q.Get(name)
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || name == "limit" && (n < 1 || n > 200) {
			return badRequest("limit must be 1 to 200 and offset 0 or more")
		}
		*dst = n
	}
	list, total, err := s.anomalies.List(r.Context(), p.OrgID, f)
	if err != nil {
		return err
	}
	c, err := s.anomalies.Coverage(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	if !s.anomaliesRunning {
		c = anomaly.Coverage{State: anomaly.CoverageOff}
	}
	out := make([]anomalyJSON, 0, len(list))
	for i := range list {
		out = append(out, anomalyResponse(&list[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"anomalies": out, "total": total, "has_more": f.Offset+len(list) < total,
		"coverage": map[string]any{"watched": c.Watched, "learning": c.Learning, "learning_until": optTime(c.LearningUntil), "skipped": c.Skipped, "state": c.State, "checked_at": optTime(c.CheckedAt)}})
	return nil
}

func (s *Server) getAnomaly(w http.ResponseWriter, r *http.Request, sc *query.Scope) error {
	noStore(w)
	ctx := r.Context()
	p, _ := auth.PrincipalFrom(ctx)
	a, err := s.anomalies.Get(ctx, p.OrgID, r.PathValue("id"))
	if errors.Is(err, anomaly.ErrNotFound) {
		return notFound("no such anomaly")
	}
	if err != nil {
		return err
	}
	group, err := s.anomalies.Group(ctx, p.OrgID, a.GroupID)
	if err != nil {
		return err
	}
	set, err := s.anomalies.Settings(ctx, p.OrgID)
	if err != nil {
		return err
	}
	holiday, err := s.anomalies.Holidays(ctx, p.OrgID)
	if err != nil {
		return err
	}
	curve, err := anomaly.Curve(ctx, sc, &a, set, holiday, s.now())
	if err != nil {
		return err
	}
	out := anomalyDetailJSON{anomalyJSON: anomalyResponse(&a), StepSeconds: anomaly.StepSeconds, Why: slices.Clone(a.Why), Series: []anomalyPointJSON{}, RelatedAnomalies: []anomalyJSON{}}
	for _, c := range curve {
		out.Series = append(out.Series, anomalyPointJSON{T: formatTime(c.At), Value: optFloat(c.Value), NormalLow: optFloat(c.Low), NormalHigh: optFloat(c.High)})
	}
	if len(group) > 1 && group[0].ID == a.ID {
		out.Why = append(out.Why, "began_first")
	}
	for i := range group {
		if group[i].ID != a.ID {
			out.RelatedAnomalies = append(out.RelatedAnomalies, anomalyResponse(&group[i]))
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) expectAnomaly(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Scope string `json:"scope"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	a, err := s.anomalies.MarkExpected(r.Context(), p.OrgID, r.PathValue("id"), in.Scope, s.alertActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, anomalyResponse(&a))
	return nil
}

type anomalyMutedJSON struct {
	Subject        anomalySubjectJSON `json:"subject"`
	Signal         *string            `json:"signal"`
	CreatedAt      string             `json:"created_at"`
	CreatedByEmail string             `json:"created_by_email"`
}

func (s *Server) getAnomalySettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	set, err := s.anomalies.Settings(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeAnomalySettings(w, set)
	return nil
}

func writeAnomalySettings(w http.ResponseWriter, set anomaly.Settings) {
	muted := []anomalyMutedJSON{}
	for _, m := range set.Muted {
		muted = append(muted, anomalyMutedJSON{Subject: anomalySubject(m.Subject, ""), Signal: optString(m.Signal), CreatedAt: formatTime(m.CreatedAt), CreatedByEmail: m.CreatedByEmail})
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": set.Enabled, "areas": set.Areas, "sensitivity": set.Sensitivity, "notify": set.Notify, "muted": muted,
		"updated_at": optTime(set.UpdatedAt), "updated_by_email": set.UpdatedByEmail})
}

func (s *Server) updateAnomalySettings(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Enabled     *bool    `json:"enabled"`
		Areas       []string `json:"areas"`
		Sensitivity string   `json:"sensitivity"`
		Notify      string   `json:"notify"`
		Muted       *[]struct {
			Subject struct {
				Type        string `json:"type"`
				ID          string `json:"id"`
				Name        string `json:"name"`
				Environment string `json:"environment"`
			} `json:"subject"`
			Signal *string `json:"signal"`
		} `json:"muted"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if in.Enabled == nil || in.Areas == nil || in.Muted == nil { // a client that forgets one would switch something off
		return &alert.ValidationError{Msg: "enabled, areas, sensitivity, notify and muted are required"}
	}
	set := anomaly.Settings{Enabled: *in.Enabled, Areas: in.Areas, Sensitivity: in.Sensitivity, Notify: in.Notify}
	for _, m := range *in.Muted {
		x := anomaly.Muted{Subject: anomaly.Subject{Type: m.Subject.Type, ID: m.Subject.ID, Name: m.Subject.Name, Environment: m.Subject.Environment}}
		if m.Signal != nil {
			x.Signal = *m.Signal
		}
		set.Muted = append(set.Muted, x)
	}
	got, err := s.anomalies.UpdateSettings(r.Context(), p.OrgID, set, s.alertActor(r, p))
	if err != nil {
		return err
	}
	writeAnomalySettings(w, got)
	return nil
}
