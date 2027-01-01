package processor

import (
	"encoding/json"
	"strings"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"

	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/otlputil"
)

// Application libraries (schema 0108_service_packages, docs/contracts/apm.md §14, D-164): a language agent sends the libraries of its
// process once per start as one OTLP log record; AddLogs routes it here instead of into logs.
//
// The event name has no "openlog." prefix on purpose: that prefix marks what only the infra agent of a host may send
// (docs/contracts/host-identity.md), and this comes from an application.

// EventAppPackages is the event name of a library list.
const EventAppPackages = "app.packages"

// TableServicePackages holds the current list per service, host and ecosystem.
const TableServicePackages = "service_packages"

const (
	attrPackagesEcosystem = "app.packages.ecosystem"
	attrPackagesTruncated = "app.packages.truncated"
)

// Bounds of one list. Agents stop earlier; these hold for whatever arrives.
const (
	MaxAppPackages     = 5000
	maxAppPackagesBody = 1 << 20
	maxPackageName     = 256
	maxPackageVersion  = 128
)

// appEcosystems are the OSV ecosystems a language agent reports.
var appEcosystems = map[string]bool{"npm": true, "Go": true, "PyPI": true, "Packagist": true, "Maven": true, "NuGet": true}

// ServicePackagesRow is one library list.
type ServicePackagesRow struct {
	TenantID       string
	ServiceName    string
	Namespace      string
	Environment    string
	HostID         string
	Ecosystem      string
	ServiceVersion string
	Runtime        string
	ReportedAt     time.Time
	Names          []string
	Versions       []string
	Loaded         []uint8
	Truncated      bool
}

// Values implements row.
func (r *ServicePackagesRow) Values() []any {
	return []any{r.TenantID, r.ServiceName, r.Namespace, r.Environment, r.HostID, r.Ecosystem, r.ServiceVersion, r.Runtime, r.ReportedAt,
		r.Names, r.Versions, r.Loaded, r.Truncated}
}

// addAppPackages reads a list: a JSON array of [name, version] or [name, version, 1], where 1 says that the package is in use.
func (r *Rows) addAppPackages(tenant string, ri resourceInfo, ts, receivedAt time.Time, attrs []*commonpb.KeyValue, body string) {
	ecosystem := otlputil.AttrString(attrs, attrPackagesEcosystem)
	var list [][]any
	if ri.serviceName == "" || !appEcosystems[ecosystem] || len(body) > maxAppPackagesBody || json.Unmarshal([]byte(body), &list) != nil {
		r.Dropped["invalid_app_packages"]++
		return
	}
	// A clock that runs ahead would keep a list in place long after later starts.
	if ts.After(receivedAt) {
		ts = receivedAt
	}
	row := ServicePackagesRow{TenantID: tenant, ServiceName: ri.serviceName, Namespace: ri.attrs["service.namespace"], Environment: apm.Environment(ri.attrs),
		HostID: ri.hostID, Ecosystem: ecosystem, ServiceVersion: clip(ri.attrs["service.version"], maxDBShortValue),
		Runtime:    clip(strings.TrimSpace(ri.attrs["process.runtime.name"]+" "+ri.attrs["process.runtime.version"]), maxDBShortValue),
		ReportedAt: ts.UTC().Truncate(time.Millisecond), Names: []string{}, Versions: []string{}, Loaded: []uint8{},
		Truncated: otlputil.AttrString(attrs, attrPackagesTruncated) == "true"}
	seen := map[[2]string]int{}
	for _, p := range list {
		if len(p) < 2 {
			continue
		}
		name, _ := p[0].(string)
		version, _ := p[1].(string)
		// Cut names would be other packages.
		if name == "" || version == "" || len(name) > maxPackageName || len(version) > maxPackageVersion || strings.ContainsAny(name+version, "\x00\n\r") {
			continue
		}
		var loaded uint8
		if len(p) > 2 {
			if v, ok := p[2].(float64); ok && v == 1 {
				loaded = 1
			}
		}
		if i, dup := seen[[2]string{name, version}]; dup {
			row.Loaded[i] = max(row.Loaded[i], loaded)
			continue
		}
		if len(row.Names) == MaxAppPackages {
			row.Truncated = true
			break
		}
		seen[[2]string{name, version}] = len(row.Names)
		row.Names, row.Versions, row.Loaded = append(row.Names, name), append(row.Versions, version), append(row.Loaded, loaded)
	}
	// An empty list says that there is nothing any more; one of which nothing can be read says nothing and must not replace the last.
	if len(list) > 0 && len(row.Names) == 0 {
		r.Dropped["invalid_app_packages"]++
		return
	}
	r.ServicePackages = append(r.ServicePackages, row)
}
