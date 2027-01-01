package processor

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

func TestAddLogsAppPackages(t *testing.T) {
	rec := func(body string, attrs ...*commonpb.KeyValue) *logspb.LogRecord {
		return &logspb.LogRecord{TimeUnixNano: ts1, EventName: EventAppPackages, Attributes: attrs, Body: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: body}}}
	}
	eco := s("app.packages.ecosystem", "npm")
	app := &resourcepb.Resource{Attributes: []*commonpb.KeyValue{s("service.name", "shop"), s("service.namespace", "web"), s("deployment.environment.name", "prod"),
		s("host.id", "h1"), s("service.version", "1.2"), s("process.runtime.name", "nodejs"), s("process.runtime.version", "22.1.0")}}
	many := make([]string, 0, MaxAppPackages+1)
	for i := range MaxAppPackages + 1 {
		many = append(many, `["p`+strconv.Itoa(i)+`","1"]`)
	}
	r := NewRows()
	r.AddLogs("t1", recv, &collogs.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{
		{Resource: app, ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{
			rec(`[["express","4.18.2",1],["@scope/x","1.0.0"],["express","4.18.2"],["express","3.0.0"],["","1"],["a","b\nc"],["short"],[1,2],["`+strings.Repeat("n", 300)+`","1"]]`, eco),
			rec("["+strings.Join(many, ",")+"]", eco),
			rec("[]", eco, &commonpb.KeyValue{Key: "app.packages.truncated", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_BoolValue{BoolValue: true}}}),
			rec("not json", eco), rec(`[["",""],[1]]`, eco), rec("[]", s("app.packages.ecosystem", "Debian")), rec("[]"), rec(strings.Repeat(" ", 1<<20)+"[]", eco),
		}}}},
		{Resource: hostResource(), ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{rec("[]", eco)}}}}, // no service
	}})
	if len(r.Logs) != 0 || len(r.ServicePackages) != 3 || r.Dropped["invalid_app_packages"] != 6 {
		t.Fatalf("%d logs, %d lists, dropped %v", len(r.Logs), len(r.ServicePackages), r.Dropped)
	}
	p := r.ServicePackages[0]
	if !reflect.DeepEqual(p.Names, []string{"express", "@scope/x", "express"}) || !reflect.DeepEqual(p.Versions, []string{"4.18.2", "1.0.0", "3.0.0"}) ||
		!reflect.DeepEqual(p.Loaded, []uint8{1, 0, 0}) || p.Truncated {
		t.Errorf("%+v", p)
	}
	if p.ServiceName != "shop" || p.Namespace != "web" || p.Environment != "prod" || p.HostID != "h1" || p.ServiceVersion != "1.2" || p.Runtime != "nodejs 22.1.0" || p.ReportedAt.After(recv) {
		t.Errorf("%+v", p)
	}
	if p := r.ServicePackages[1]; len(p.Names) != MaxAppPackages || !p.Truncated {
		t.Errorf("%d packages, truncated %v", len(p.Names), p.Truncated)
	}
	if !r.ServicePackages[2].Truncated {
		t.Error("what the agent left out is not noted")
	}
	if got := len(r.Values(TableServicePackages)[0]); got != len(Columns[TableServicePackages]) {
		t.Errorf("%d values for %d columns", got, len(Columns[TableServicePackages]))
	}
}
