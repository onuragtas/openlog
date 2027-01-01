package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/auth"
	"github.com/onuragtas/openlog/internal/security"
)

// Where running programs come from (docs/contracts/program-origin.md, D-176). A CI sends what it built with a key that can do nothing else.

const maxBuildBody = 1 << 20

func (s *Server) originRoutes(route func(pattern string, act auth.Action, h accountFunc)) {
	route("GET /api/v1/security/origin", auth.ActReadSecurity, s.getOrigin)
	route("PUT /api/v1/security/origin/settings", auth.ActWriteSecurity, s.updateOrigin)
	route("GET /api/v1/security/origin/programs", auth.ActReadSecurity, s.listOrigin)
	route("POST /api/v1/security/origin/accept", auth.ActWriteSecurity, s.acceptOrigin)
	route("GET /api/v1/security/builds", auth.ActReadSecurity, s.listBuilds)
	route("POST /api/v1/security/builds", auth.ActIngestBuilds, s.addBuild)
}

type buildJSON struct {
	ID         string `json:"id"`
	Job        string `json:"job"`
	Build      string `json:"build"`
	Commit     string `json:"commit"`
	BuiltAt    string `json:"built_at"`
	ReceivedAt string `json:"received_at"`
	// Accepted: no CI built it; a person said that what runs is right, and Note says why.
	Accepted bool   `json:"accepted"`
	Note     string `json:"note"`
	SentBy   string `json:"sent_by"`
}

type buildListJSON struct {
	buildJSON
	Artifacts int `json:"artifacts"`
}

type originItemJSON struct {
	HostID     string     `json:"host_id"`
	HostName   string     `json:"host_name"`
	Kind       string     `json:"kind"`
	Name       string     `json:"name"`
	Reference  string     `json:"reference"`
	Hash       string     `json:"hash"`
	UsedBy     []string   `json:"used_by"`
	Size       int64      `json:"size"`
	Skipped    string     `json:"skipped"`
	Since      string     `json:"since"`
	Verdict    string     `json:"verdict"`
	ReportedAt string     `json:"reported_at"`
	Build      *buildJSON `json:"build"`
	Previous   *buildJSON `json:"previous_build"`
}

func buildResponse(b *security.Build) *buildJSON {
	if b == nil {
		return nil
	}
	return &buildJSON{ID: b.ID, Job: b.Job, Build: b.Number, Commit: b.Commit, BuiltAt: formatTime(b.BuiltAt), ReceivedAt: formatTime(b.ReceivedAt),
		Accepted: b.Accepted, Note: b.Note, SentBy: b.SentBy}
}

func (s *Server) getOrigin(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	o, err := s.security.OriginOverview(r.Context(), p.OrgID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": o.Settings.State, "paths": o.Settings.Paths, "image_prefixes": o.Settings.ImagePrefixes,
		"verdicts": o.Verdicts, "hosts": o.Hosts, "silent_hosts": o.Silent, "builds": o.Builds, "last_build_at": optTime(o.LastBuildAt), "builds_silent": o.BuildsSilent})
	return nil
}

func (s *Server) updateOrigin(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		State         string   `json:"state"`
		Paths         []string `json:"paths"`
		ImagePrefixes []string `json:"image_prefixes"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	if _, err := s.security.UpdateOriginSettings(r.Context(), p.OrgID, security.OriginSettings{State: in.State, Paths: in.Paths, ImagePrefixes: in.ImagePrefixes},
		s.securityActor(r, p)); err != nil {
		return err
	}
	return s.getOrigin(w, r, p)
}

var originList = listSpec{columns: map[string]string{"verdict": "verdict"}, sort: "verdict", asc: map[string]bool{"verdict": true}, limit: 50, maxLimit: 200}

func (s *Server) listOrigin(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := originList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	verdicts, err := choices(r, "verdict", security.VerdictOutside, security.VerdictUnchecked, security.VerdictWaiting, security.VerdictMatch, security.VerdictUnknown,
		security.VerdictChanged)
	if err != nil {
		return err
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		return badRequest("q: at most 200 bytes")
	}
	items, total, err := s.security.OriginItems(r.Context(), p.OrgID, security.OriginFilter{HostID: r.URL.Query().Get("host_id"), Search: q, Verdicts: verdicts,
		Limit: l.limit, Offset: l.offset})
	if err != nil {
		return err
	}
	out := make([]originItemJSON, 0, len(items))
	for i := range items {
		x := &items[i]
		out = append(out, originItemJSON{HostID: x.HostID, HostName: x.HostName, Kind: x.Kind, Name: x.Name, Reference: x.Reference, Hash: x.Hash, UsedBy: x.UsedBy,
			Size: x.Size, Skipped: x.Skipped, Since: formatTime(x.Since), Verdict: x.Verdict, ReportedAt: formatTime(x.ReportedAt), Build: buildResponse(x.Build),
			Previous: buildResponse(x.Before)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"programs": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

func (s *Server) acceptOrigin(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &in); err != nil {
		return err
	}
	n, err := s.security.AcceptOrigin(r.Context(), p.OrgID, in.Reason, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"accepted": n})
	return nil
}

var buildList = listSpec{columns: map[string]string{"received": "received"}, sort: "received", limit: 20, maxLimit: 100}

func (s *Server) listBuilds(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	l, err := buildList.parse(r, s.cfg.MaxRows)
	if err != nil {
		return err
	}
	list, total, err := s.security.Builds(r.Context(), p.OrgID, l.limit, l.offset)
	if err != nil {
		return err
	}
	out := make([]buildListJSON, 0, len(list))
	for i := range list {
		out = append(out, buildListJSON{buildJSON: *buildResponse(&list[i]), Artifacts: list[i].Artifacts})
	}
	writeJSON(w, http.StatusOK, map[string]any{"builds": out, "total": total, "has_more": l.offset+len(out) < total})
	return nil
}

// buildNumber takes 123 and "123": a shell script writes either.
type buildNumber string

func (n *buildNumber) UnmarshalJSON(b []byte) error {
	if bytes.HasPrefix(b, []byte(`"`)) {
		return json.Unmarshal(b, (*string)(n))
	}
	var v json.Number
	err := json.Unmarshal(b, &v)
	*n = buildNumber(v)
	return err
}

func (s *Server) addBuild(w http.ResponseWriter, r *http.Request, p *auth.Principal) error {
	var in struct {
		Job       string      `json:"job"`
		Build     buildNumber `json:"build"`
		Commit    string      `json:"commit"`
		BuiltAt   *time.Time  `json:"built_at"`
		Artifacts []struct {
			Path   string `json:"path"`
			SHA256 string `json:"sha256"`
			Image  string `json:"image"`
			Digest string `json:"digest"`
		} `json:"artifacts"`
	}
	if err := decodeJSONLimit(r, &in, maxBuildBody); err != nil {
		return err
	}
	b := security.Build{Job: in.Job, Number: string(in.Build), Commit: in.Commit}
	if in.BuiltAt != nil {
		b.BuiltAt = in.BuiltAt.UTC()
	}
	list := make([]security.Artifact, len(in.Artifacts))
	for i, x := range in.Artifacts {
		list[i] = security.Artifact{Path: x.Path, SHA256: x.SHA256, Image: x.Image, Digest: x.Digest}
	}
	got, err := s.security.AddBuild(r.Context(), p.OrgID, b, list, s.securityActor(r, p))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, buildListJSON{buildJSON: *buildResponse(got), Artifacts: got.Artifacts})
	return nil
}
