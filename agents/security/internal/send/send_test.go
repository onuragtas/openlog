package send

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestSendSignsWhatItSends(t *testing.T) {
	key, err := hostidentity.NewKey("h1")
	if err != nil {
		t.Fatal(err)
	}
	status, reason, rejected := 200, "", int64(0)
	var ids []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		zr, _ := gzip.NewReader(r.Body)
		body, _ := io.ReadAll(zr)
		c, err := hostidentity.Parse(r.Header.Get(hostidentity.Header))
		if err != nil || c.HostID != "h1" || !c.Verify(hostidentity.Request{Method: "POST", Path: "/v1/logs", LicenseKey: "k", BodySHA256: hostidentity.BodyDigest(body)}) {
			t.Errorf("the signature does not fit: %v", err)
		}
		var req collogs.ExportLogsServiceRequest
		if err := proto.Unmarshal(body, &req); err != nil {
			t.Error(err)
		}
		a := req.ResourceLogs[0].ScopeLogs[0].LogRecords[0].Attributes
		if a[0].Value.GetStringValue() != "openlog.security.status" {
			t.Error(a)
		}
		ids = append(ids, a[1].Value.GetStringValue())
		if reason != "" {
			w.Header().Set(hostidentity.RefusedHeader, reason)
			w.Header().Set("Retry-After", "60")
		}
		w.WriteHeader(status)
		b, _ := proto.Marshal(&collogs.ExportLogsServiceResponse{PartialSuccess: &collogs.ExportLogsPartialSuccess{RejectedLogRecords: rejected}})
		_, _ = w.Write(b)
	}))
	defer srv.Close()
	c := &Client{Endpoint: srv.URL, LicenseKey: "k", Key: func() (*hostidentity.Key, error) { return key, nil }, HTTP: srv.Client()}
	p, err := Payload("h1", "web-1", "1", []Event{{sensorevent.KindStatus, time.Now(), sensorevent.Status{}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status    int
		reason    string
		rejected  int64
		ok, final bool
	}{{200, "", 0, true, false}, {200, "", 1, true, false}, {503, "", 0, false, false}, {403, hostidentity.ReasonKeyMismatch, 0, false, false},
		{403, hostidentity.ReasonOff, 0, false, false}, {403, hostidentity.ReasonPayloadMismatch, 0, false, true}, {400, "", 0, false, true}, {401, "", 0, false, false}} {
		status, reason, rejected = tc.status, tc.reason, tc.rejected
		n, err := c.Send(context.Background(), p)
		if (err == nil) != tc.ok || n != tc.rejected || err != nil && AsError(err).Permanent != tc.final {
			t.Errorf("%+v: %d, %v", tc, n, err)
		}
		if tc.reason != "" && AsError(err).After != time.Minute {
			t.Errorf("%+v: waits %s", tc, AsError(err).After)
		}
	}
	for _, id := range ids {
		if id != ids[0] || len(id) != 32 {
			t.Fatalf("a retry has another id: %v", ids)
		}
	}
	c.Key = func() (*hostidentity.Key, error) { return nil, hostidentity.ErrNoKey }
	if _, err := c.Send(context.Background(), p); err == nil || AsError(err).Permanent {
		t.Fatal("sent without a key")
	}
}
