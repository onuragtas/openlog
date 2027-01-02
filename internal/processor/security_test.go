package processor

import (
	"io"
	"log/slog"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"

	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/otlputil"
	"github.com/onuragtas/openlog/internal/queue"
)

func text(s string) *commonpb.AnyValue {
	return &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: s}}
}

func sensorRecord(event, id, body string) *logspb.LogRecord {
	return &logspb.LogRecord{TimeUnixNano: ts1, Body: text(body), Attributes: []*commonpb.KeyValue{{Key: "event.name", Value: text(event)},
		{Key: "openlog.security.event_id", Value: text(id)}}}
}

// Whether a row is evidence depends on the Kafka record it came in, and the proof of one record says nothing about the next.
func TestHostProofBelongsToTheRecord(t *testing.T) {
	msg := &collogs.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{Resource: hostResource(), ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{
		{TimeUnixNano: ts1, Body: text("Accepted publickey")},
		sensorRecord("openlog.security.process", "e1", `{"program":"/usr/bin/bash","command_line":"bash -i","user":"root","count":3}`),
		sensorRecord("openlog.security.connection", "e2", `{"program":"/usr/bin/curl","remote_ip":"203.0.113.9","remote_port":443}`),
		sensorRecord("openlog.security.datagram", "e4", `{"program":"/usr/bin/dig","remote_ip":"203.0.113.53","remote_port":53,"protocol":"udp"}`),
		sensorRecord("openlog.security.files", "e3", `{broken`),
		sensorRecord("openlog.security.status", "", `{}`),
	}}}}}}
	host := otlputil.AttrString(msg.ResourceLogs[0].Resource.Attributes, otlputil.AttrHostID)
	with := func(verified string) map[string]string {
		h := goodHeaders()
		if verified != "" {
			h[queue.HeaderVerifiedHost] = verified
		}
		return h
	}
	p := New(config.Processor{}, "openlog", nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	rows := p.decode(&chunk{recs: []*kgo.Record{record(t, lt, 0, 1, msg, with(host)), record(t, lt, 0, 2, msg, with("")), record(t, lt, 0, 3, msg, with("another"))}})
	if len(rows.Logs) != 3 || rows.Logs[0].HostVerified != HostProven || rows.Logs[1].HostVerified != HostNotProven || rows.Logs[2].HostVerified != HostNotProven {
		t.Fatalf("logs: %+v", rows.Logs)
	}
	if len(rows.SecurityEvents) != 3 || rows.Dropped["unproven_security_event"] != 10 || rows.Dropped["invalid_security_event"] != 2 {
		t.Fatalf("%d security events, dropped %v", len(rows.SecurityEvents), rows.Dropped)
	}
	a, b := rows.SecurityEvents[0], rows.SecurityEvents[1]
	if a.Kind != "process" || a.CommandLine != "bash -i" || a.Count != 3 || a.EventID != "e1" || b.RemoteIP != "203.0.113.9" || b.RemotePort != 443 || b.Count != 1 {
		t.Fatalf("%+v\n%+v", a, b)
	}
	if c := rows.SecurityEvents[2]; c.Kind != "datagram" || c.Program != "/usr/bin/dig" || c.RemoteIP != "203.0.113.53" || c.RemotePort != 53 {
		t.Fatalf("%+v", c)
	}
	for _, table := range Tables {
		for _, v := range rows.Values(table) {
			if len(v) != len(Columns[table]) {
				t.Errorf("%s: %d values for %d columns", table, len(v), len(Columns[table]))
			}
		}
	}
}
