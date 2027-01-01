package heartbeat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPing(t *testing.T) {
	status, hits := 200, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/secret-id" || !strings.HasPrefix(r.UserAgent(), "openlog/") {
			t.Errorf("request %s by %s", r.URL.Path, r.UserAgent())
		}
		if status == 302 {
			w.Header().Set("Location", "/elsewhere")
		}
		w.WriteHeader(status)
	}))
	ctx := context.Background()
	if err := Ping(ctx, srv.URL+"/secret-id"); err != nil || hits != 1 {
		t.Fatalf("%v, %d requests", err, hits)
	}
	for _, status = range []int{302, 404, 500} {
		if err := Ping(ctx, srv.URL+"/secret-id"); err == nil || strings.Contains(err.Error(), "secret-id") {
			t.Errorf("HTTP %d: %v", status, err)
		}
	}
	srv.Close()
	for _, u := range []string{srv.URL + "/secret-id", "http://no-such-host.invalid/secret-id", "http://[::1/secret-id"} {
		if err := Ping(ctx, u); err == nil || strings.Contains(err.Error(), "secret-id") {
			t.Errorf("the error must not hold the address: %v", err)
		}
	}
}
