// Package send delivers payloads to openlog, signed with the host's key (docs/contracts/host-identity.md).
package send

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/protobuf/proto"

	"github.com/onuragtas/openlog/libs/release/hostidentity"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Event is one event to send.
type Event struct {
	Kind string
	At   time.Time
	Body any
}

// Payload encodes events as an OTLP export request. Every event gets its id here, once: a payload that is sent again has the same ones.
func Payload(hostID, hostName, version string, events []Event) ([]byte, error) {
	recs := make([]*logspb.LogRecord, 0, len(events))
	for _, e := range events {
		body, err := json.Marshal(e.Body)
		if err != nil {
			return nil, err
		}
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return nil, err
		}
		recs = append(recs, &logspb.LogRecord{TimeUnixNano: uint64(e.At.UnixNano()), Body: text(string(body)),
			Attributes: []*commonpb.KeyValue{{Key: "event.name", Value: text(sensorevent.Prefix + e.Kind)},
				{Key: sensorevent.AttrEventID, Value: text(hex.EncodeToString(id[:]))}}})
	}
	return proto.Marshal(&collogs.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{
		Resource:  &resourcepb.Resource{Attributes: []*commonpb.KeyValue{{Key: "host.id", Value: text(hostID)}, {Key: "host.name", Value: text(hostName)}}},
		ScopeLogs: []*logspb.ScopeLogs{{Scope: &commonpb.InstrumentationScope{Name: "openlog-security-agent", Version: version}, LogRecords: recs}}}}})
}

func text(s string) *commonpb.AnyValue {
	return &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: strings.ToValidUTF8(s, "?")}}
}

// Client posts payloads.
type Client struct {
	Endpoint   string
	LicenseKey string
	// Key returns the host's key. It is asked for every request: the infra agent may create it after the sensor has started, or replace it.
	Key     func() (*hostidentity.Key, error)
	Version string
	HTTP    *http.Client
	Now     func() time.Time
}

// Error is a payload that was not taken.
type Error struct {
	Err error
	// Permanent: this payload will never be taken.
	Permanent bool
	// After is how long the server asks to wait.
	After time.Duration
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

const path = "/v1/logs"

// Send posts one payload. rejected is how many of its events the server took the payload without.
func (c *Client) Send(ctx context.Context, payload []byte) (rejected int64, err error) {
	key, err := c.Key()
	if err != nil {
		return 0, &Error{Err: fmt.Errorf("no host key to sign with: %w", err), After: 30 * time.Second}
	}
	var body bytes.Buffer
	zw := gzip.NewWriter(&body)
	if _, err := zw.Write(payload); err != nil {
		return 0, &Error{Err: err}
	}
	if err := zw.Close(); err != nil {
		return 0, &Error{Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+path, &body)
	if err != nil {
		return 0, &Error{Err: err}
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	sig, err := key.Sign(hostidentity.Request{Method: http.MethodPost, Path: path, LicenseKey: c.LicenseKey, BodySHA256: hostidentity.BodyDigest(payload)}, now())
	if err != nil {
		return 0, &Error{Err: err}
	}
	req.Header.Set("Content-Type", "application/x-protobuf")
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set("openlog-license-key", c.LicenseKey)
	req.Header.Set(hostidentity.Header, sig)
	req.Header.Set("User-Agent", "openlog-security-agent/"+c.Version)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, &Error{Err: err}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 == 2 {
		var out collogs.ExportLogsServiceResponse
		if proto.Unmarshal(b, &out) == nil {
			rejected = out.GetPartialSuccess().GetRejectedLogRecords()
		}
		return rejected, nil
	}
	e := &Error{Err: fmt.Errorf("openlog answered %s", resp.Status)}
	if reason := resp.Header.Get(hostidentity.RefusedHeader); reason != "" {
		e.Err = fmt.Errorf("openlog refused the identity of this host: %s", reason)
		e.Permanent = reason == hostidentity.ReasonPayloadMismatch
	}
	if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
		e.After = min(time.Duration(s)*time.Second, 5*time.Minute)
	}
	switch resp.StatusCode {
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
		e.Permanent = true
	}
	return 0, e
}

// AsError returns the *Error in err.
func AsError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return &Error{Err: err}
}
