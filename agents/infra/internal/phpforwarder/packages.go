package phpforwarder

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
)

// The Composer packages of an application (php-agent.md §2.4): one datagram without a trace, forwarded as the OTLP log record that the
// other language agents send themselves (docs/contracts/apm.md §14).

// EventAppPackages is the event name of a package list.
const EventAppPackages = "app.packages"

const (
	// maxPackagesPerMessage is more than fits into a datagram.
	maxPackagesPerMessage = 5000
	// packagesRepeat is how long an unchanged list of a service is not sent again. The extension sends one per start of a pool, and
	// commands that run for a while send one each.
	packagesRepeat = 12 * time.Hour
	// maxPackageServices bounds what is remembered about lists that were sent.
	maxPackageServices = 1000
)

type packageList struct {
	resource  []*commonpb.KeyValue
	scopeVer  string
	body      string
	truncated bool
}

// decodePackages validates a list. What is in it goes on as it is: openlog treats names and versions as what the sender claims.
func decodePackages(w *wireMessage, resource []*commonpb.KeyValue) (*packageList, error) {
	if w.TraceID != "" || len(w.Spans) > 0 {
		return nil, errors.New("packages: a list has no trace")
	}
	if len(w.Packages) == 0 || len(w.Packages) > maxPackagesPerMessage {
		return nil, errors.New("packages: must have 1..5000 entries")
	}
	for _, p := range w.Packages {
		if len(p) != 2 || p[0] == "" || p[1] == "" || len(p[0]) > 256 || len(p[1]) > 128 {
			return nil, errors.New("packages: every entry is [name, version]")
		}
	}
	sort.Slice(w.Packages, func(i, j int) bool { return w.Packages[i][0] < w.Packages[j][0] })
	body, err := json.Marshal(w.Packages)
	if err != nil {
		return nil, err
	}
	l := &packageList{resource: resource, body: string(body), truncated: w.PackagesTruncated}
	for _, kv := range resource {
		if kv.Key == "telemetry.distro.version" {
			l.scopeVer = kv.Value.GetStringValue()
		}
	}
	return l, nil
}

// key identifies the service a list is about.
func (l *packageList) key() string {
	var sb strings.Builder
	for _, kv := range l.resource {
		switch kv.Key {
		case "service.name", "service.namespace", "deployment.environment.name", "container.id":
			sb.WriteString(kv.Key + "\x00" + kv.Value.GetStringValue() + "\x00")
		}
	}
	return sb.String()
}

// sentPackages is the hash of a list: a thousand lists themselves would be more memory than the agent may use.
type sentPackages struct {
	hash [sha256.Size]byte
	at   time.Time
}

// forwardPackages emits a list unless the same one was sent a short while ago.
func (f *Forwarder) forwardPackages(l *packageList, now time.Time) {
	f.emitMu.Lock()
	defer f.emitMu.Unlock()
	k, hash := l.key(), sha256.Sum256([]byte(l.body))
	if s, ok := f.sentPackages[k]; ok && s.hash == hash && now.Sub(s.at) < packagesRepeat {
		return
	}
	if len(f.sentPackages) >= maxPackageServices {
		clear(f.sentPackages)
	}
	f.sentPackages[k] = sentPackages{hash, now}
	attrs := []*commonpb.KeyValue{strKV("app.packages.ecosystem", "Packagist")}
	if l.truncated {
		attrs = append(attrs, &commonpb.KeyValue{Key: "app.packages.truncated", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_BoolValue{BoolValue: true}}})
	}
	ts := uint64(now.UnixNano())
	f.o.EmitLogs(&logspb.LogsData{ResourceLogs: []*logspb.ResourceLogs{{
		Resource: &resourcepb.Resource{Attributes: append(append([]*commonpb.KeyValue{}, l.resource...), hostAttributes(f.o.HostResource)...)},
		ScopeLogs: []*logspb.ScopeLogs{{Scope: &commonpb.InstrumentationScope{Name: ScopeName, Version: l.scopeVer}, LogRecords: []*logspb.LogRecord{{
			TimeUnixNano: ts, ObservedTimeUnixNano: ts, SeverityNumber: logspb.SeverityNumber_SEVERITY_NUMBER_INFO, EventName: EventAppPackages,
			Body: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: l.body}}, Attributes: attrs,
		}}}},
	}}})
}
