package admin

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Failing writes must be visible in /readyz and must not fail it: a load balancer, the Compose health check and openlog-updater read the
// status code, and none of them can empty a full disk.
func TestHealthCheckIsShownWithoutFailingReadiness(t *testing.T) {
	s := New("127.0.0.1:0", slog.New(slog.NewTextHandler(io.Discard, nil)))
	var writes, pg error
	s.AddCheck("postgres", func(context.Context) error { return pg })
	s.AddHealthCheck("storage_writes", func(context.Context) error { return writes })
	get := func(path string) (int, string) {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code, rec.Body.String()
	}
	if code, body := get("/readyz?strict=1"); code != 200 || !strings.Contains(body, `"storage_writes":"ok"`) || s.Problem(context.Background()) != "" {
		t.Fatalf("healthy: %d %s", code, body)
	}
	writes = errors.New("nothing stored since 10:00")
	if code, body := get("/readyz"); code != 200 || !strings.Contains(body, "nothing stored since 10:00") {
		t.Fatalf("readyz: %d %s", code, body)
	}
	if code, _ := get("/readyz?strict=1"); code != 503 {
		t.Fatalf("strict: %d", code)
	}
	if p := s.Problem(context.Background()); p != "storage_writes: nothing stored since 10:00" {
		t.Fatalf("problem = %q", p)
	}
	pg = errors.New("down")
	if code, _ := get("/readyz"); code != 503 {
		t.Fatalf("a dependency check must still fail: %d", code)
	}
	if p := s.Problem(context.Background()); p != "postgres: down; storage_writes: nothing stored since 10:00" {
		t.Fatalf("problem = %q", p)
	}
}
