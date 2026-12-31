package api

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHostChanges(t *testing.T) {
	at := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	s, _ := scriptedServer(t, map[string][][]any{"`openlog`.hosts": {{"h1"}}, "inventory_changes": {
		{at, at.Add(-time.Hour), "package", "dpkg:nginx", "changed", `{"version":"1"}`, `{"version":"2"}`, "dpkg:nginx", `[{"category":"systemd_unit","key":"nginx.service","kind":"changed"}]`},
		{at, at.Add(-time.Hour), "user", "eve", "added", "", `{"uid":0}`, "", ""},
	}})
	code, body := costGet(t, s, "/api/v1/hosts/h1/changes?limit=1")
	if code != http.StatusOK {
		t.Fatalf("%d %s", code, body)
	}
	for _, want := range []string{`"has_more":true`, `"old":{"version":"1"}`, `"explained_by":"dpkg:nginx"`, `"related":[{"category":"systemd_unit"`, `"deployments":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %s", want, body)
		}
	}
	code, body = costGet(t, s, "/api/v1/hosts/h1/changes")
	if code != http.StatusOK || !strings.Contains(body, `"old":null,"new":{"uid":0},"explained_by":"","related":[]`) {
		t.Errorf("%d %s", code, body)
	}
	for _, bad := range []string{"category=process", "category=nope", "kind=x", "explained=1", "sort=old", "limit=0", "from=x"} {
		if code, body := costGet(t, s, "/api/v1/hosts/h1/changes?"+bad); code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", bad, code, body)
		}
	}
	s, _ = scriptedServer(t, nil)
	if code, _ := costGet(t, s, "/api/v1/hosts/h1/changes"); code != http.StatusNotFound {
		t.Errorf("unknown host: %d", code)
	}
}
