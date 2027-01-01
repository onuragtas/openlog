package phpforwarder

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func packagesMsg(t *testing.T, service string, change func(m map[string]any)) []byte {
	t.Helper()
	m := map[string]any{"v": 1, "pid": 7, "resource": map[string]any{"service.name": service, "telemetry.distro.version": "1.2", "host.id": "forged"},
		"packages": [][]string{{"symfony/http-kernel", "v5.4.10"}, {"monolog/monolog", "3.5.0"}}}
	if change != nil {
		change(m)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPackagesAreForwardedOncePerChange(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	var got []*logspb.LogsData
	traces := 0
	f := New(Options{HostResource: &resourcepb.Resource{Attributes: []*commonpb.KeyValue{strKV("host.id", "h1"), strKV("service.name", "infra")}},
		EmitLogs: func(ld *logspb.LogsData) { got = append(got, ld) }, Emit: func(*tracepb.TracesData, int) { traces++ }, Now: func() time.Time { return now }})
	f.Handle(packagesMsg(t, "shop", nil))
	f.Handle(packagesMsg(t, "shop", nil)) // another worker, or a command
	f.Handle(packagesMsg(t, "blog", nil))
	f.Handle(packagesMsg(t, "shop", func(m map[string]any) {
		m["packages"], m["packages_truncated"] = [][]string{{"monolog/monolog", "3.6.0"}}, true
	}))
	now = now.Add(packagesRepeat + time.Second)
	f.Handle(packagesMsg(t, "blog", nil))
	f.Flush()
	if len(got) != 4 || traces != 0 {
		t.Fatalf("%d lists and %d traces", len(got), traces)
	}
	rl := got[0].ResourceLogs[0]
	attrs := map[string]string{}
	for _, kv := range rl.Resource.Attributes {
		attrs[kv.Key] = kv.Value.GetStringValue()
	}
	if attrs["service.name"] != "shop" || attrs["host.id"] != "h1" {
		t.Errorf("resource %v", attrs)
	}
	r := rl.ScopeLogs[0].LogRecords[0]
	if r.EventName != "app.packages" || r.Body.GetStringValue() != `[["monolog/monolog","3.5.0"],["symfony/http-kernel","v5.4.10"]]` || len(r.Attributes) != 1 || r.Attributes[0].Value.GetStringValue() != "Packagist" {
		t.Errorf("%v", r)
	}
	if a := got[2].ResourceLogs[0].ScopeLogs[0].LogRecords[0].Attributes; len(a) != 2 || !a[1].Value.GetBoolValue() {
		t.Errorf("a cut list does not say so: %v", a)
	}
}

func TestDecodePackagesValidation(t *testing.T) {
	for name, change := range map[string]func(m map[string]any){
		"empty":         func(m map[string]any) { m["packages"] = [][]string{} },
		"no version":    func(m map[string]any) { m["packages"] = [][]string{{"a/b"}} },
		"empty name":    func(m map[string]any) { m["packages"] = [][]string{{"", "1"}} },
		"long name":     func(m map[string]any) { m["packages"] = [][]string{{strings.Repeat("a", 257), "1"}} },
		"with a trace":  func(m map[string]any) { m["trace_id"] = testTrace },
		"not strings":   func(m map[string]any) { m["packages"] = [][]any{{"a/b", 1}} },
		"bad resource":  func(m map[string]any) { m["resource"] = map[string]any{"service.name": 1} },
		"without a pid": func(m map[string]any) { m["pid"] = 0 },
	} {
		if _, err := decode(packagesMsg(t, "shop", change)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
