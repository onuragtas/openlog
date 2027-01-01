package processor

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cespare/xxhash/v2"
	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"

	"github.com/onuragtas/openlog/internal/apm"
	"github.com/onuragtas/openlog/internal/logpattern"
	"github.com/onuragtas/openlog/internal/otlputil"
	"github.com/onuragtas/openlog/internal/profiles"
)

// Inventory event names and attributes (semantic-conventions.md §3).
const (
	EventInventoryItem     = "openlog.inventory.item"
	EventInventorySnapshot = "openlog.inventory.snapshot"

	attrEventName          = "event.name"
	attrEntityType         = "openlog.entity.type"
	entityTypeHost         = "host"
	attrInventorySnapshot  = "openlog.inventory.snapshot_id"
	attrInventoryCategory  = "openlog.inventory.category"
	attrInventoryKey       = "openlog.inventory.key"
	attrInventoryItemCount = "openlog.inventory.item_count"
)

// Rows accumulates table rows derived from OTLP requests. Hosts are
// deduplicated per (tenant, host) and keep the most recent resource.
type Rows struct {
	Metrics []MetricRow
	// Exemplars are the trace links of metric data points (exemplars.go, D-130), capped per series and minute.
	Exemplars []ExemplarRow
	Logs      []LogRow
	Spans     []SpanRow
	// Profiles are continuous profiling samples (0095_profiles), expanded by internal/profiles.
	Profiles           []ProfileRow
	InventoryItems     []InventoryItemRow
	InventorySnapshots []InventorySnapshotRow
	// Database monitoring records of the infra agent's database integrations (dbmon.go, D-138).
	DBQueryStats     []DBQueryStatRow
	DBSessionSamples []DBSessionSampleRow
	DBQueryPlans     []DBQueryPlanRow
	ServicePackages  []ServicePackagesRow // packages.go
	// RelinkQueue is filled by the processor after conversion (relink.go), not by the Add* methods.
	RelinkQueue []RelinkQueueRow
	hosts       map[[2]string]*HostRow
	// usageIngest accumulates ingested bytes per (tenant, hour, signal) (usage.go).
	usageIngest map[usageIngestKey]*UsageIngestRow
	// Dropped counts individual items that could not be stored, by reason.
	Dropped map[string]int
	// exemplarCounts caps exemplars per (tenant, metric, series, minute) within this chunk (exemplars.go).
	exemplarCounts map[exemplarKey]int
	// patterns derives the log pattern of every log body (D-128); nil leaves the pattern columns empty.
	patterns *logpattern.Store
	// verifiedHost is the host the current Kafka record proved to come from, "" = none (security.go).
	verifiedHost string
	// SecurityEvents are what openlog-security-agent saw (security.go).
	SecurityEvents []SecurityEventRow
}

// SetPatterns makes AddLogs derive log patterns with s, the processor's store (its LRU spans chunks).
func (r *Rows) SetPatterns(s *logpattern.Store) { r.patterns = s }

// NewRows returns an empty accumulator.
func NewRows() *Rows {
	return &Rows{hosts: map[[2]string]*HostRow{}, Dropped: map[string]int{}}
}

// Len returns the number of rows for table.
func (r *Rows) Len(table string) int {
	switch table {
	case TableMetrics:
		return len(r.Metrics)
	case TableMetricExemplars:
		return len(r.Exemplars)
	case TableLogs:
		return len(r.Logs)
	case TableSpans:
		return len(r.Spans)
	case TableInventoryItems:
		return len(r.InventoryItems)
	case TableInventorySnapshots:
		return len(r.InventorySnapshots)
	case TableDBQueryStats:
		return len(r.DBQueryStats)
	case TableDBSessionSamples:
		return len(r.DBSessionSamples)
	case TableDBQueryPlans:
		return len(r.DBQueryPlans)
	case TableServicePackages:
		return len(r.ServicePackages)
	case TableSecurityEvents:
		return len(r.SecurityEvents)
	case TableRelinkQueue:
		return len(r.RelinkQueue)
	case TableProfiles:
		return len(r.Profiles)
	case TableHosts:
		return len(r.hosts)
	case TableUsageIngest:
		return len(r.usageIngest)
	}
	return 0
}

// Total returns the number of rows over all tables.
func (r *Rows) Total() int {
	n := 0
	for _, t := range Tables {
		n += r.Len(t)
	}
	return n
}

// Hosts returns host rows sorted by (tenant, host).
func (r *Rows) Hosts() []HostRow {
	out := make([]HostRow, 0, len(r.hosts))
	for _, h := range r.hosts {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TenantID != out[j].TenantID {
			return out[i].TenantID < out[j].TenantID
		}
		return out[i].HostID < out[j].HostID
	})
	return out
}

// Values returns the insert values for table.
func (r *Rows) Values(table string) [][]any {
	var out [][]any
	switch table {
	case TableMetrics:
		out = make([][]any, len(r.Metrics))
		for i := range r.Metrics {
			out[i] = r.Metrics[i].Values()
		}
	case TableMetricExemplars:
		out = make([][]any, len(r.Exemplars))
		for i := range r.Exemplars {
			out[i] = r.Exemplars[i].Values()
		}
	case TableLogs:
		out = make([][]any, len(r.Logs))
		for i := range r.Logs {
			out[i] = r.Logs[i].Values()
		}
	case TableSpans:
		out = make([][]any, len(r.Spans))
		for i := range r.Spans {
			out[i] = r.Spans[i].Values()
		}
	case TableInventoryItems:
		out = make([][]any, len(r.InventoryItems))
		for i := range r.InventoryItems {
			out[i] = r.InventoryItems[i].Values()
		}
	case TableInventorySnapshots:
		out = make([][]any, len(r.InventorySnapshots))
		for i := range r.InventorySnapshots {
			out[i] = r.InventorySnapshots[i].Values()
		}
	case TableDBQueryStats:
		out = make([][]any, len(r.DBQueryStats))
		for i := range r.DBQueryStats {
			out[i] = r.DBQueryStats[i].Values()
		}
	case TableDBSessionSamples:
		out = make([][]any, len(r.DBSessionSamples))
		for i := range r.DBSessionSamples {
			out[i] = r.DBSessionSamples[i].Values()
		}
	case TableDBQueryPlans:
		out = make([][]any, len(r.DBQueryPlans))
		for i := range r.DBQueryPlans {
			out[i] = r.DBQueryPlans[i].Values()
		}
	case TableServicePackages:
		out = make([][]any, len(r.ServicePackages))
		for i := range r.ServicePackages {
			out[i] = r.ServicePackages[i].Values()
		}
	case TableSecurityEvents:
		out = make([][]any, len(r.SecurityEvents))
		for i := range r.SecurityEvents {
			out[i] = r.SecurityEvents[i].Values()
		}
	case TableRelinkQueue:
		out = make([][]any, len(r.RelinkQueue))
		for i := range r.RelinkQueue {
			out[i] = r.RelinkQueue[i].Values()
		}
	case TableProfiles:
		out = make([][]any, len(r.Profiles))
		for i := range r.Profiles {
			out[i] = r.Profiles[i].Values()
		}
	case TableHosts:
		hosts := r.Hosts()
		out = make([][]any, len(hosts))
		for i := range hosts {
			out[i] = hosts[i].Values()
		}
	case TableUsageIngest:
		usage := r.UsageIngest()
		out = make([][]any, len(usage))
		for i := range usage {
			out[i] = usage[i].Values()
		}
	}
	return out
}

// resourceInfo holds columns extracted from resource attributes.
type resourceInfo struct {
	attrs       map[string]string
	hostID      string
	hostName    string
	serviceName string
	// sortedAttrs is the canonical encoding used for series ids.
	seriesPrefix []byte
}

func newResourceInfo(res *resourcepb.Resource) resourceInfo {
	attrs := otlputil.AttrsToMap(res.GetAttributes())
	return resourceInfo{
		attrs:        attrs,
		hostID:       attrs[otlputil.AttrHostID],
		hostName:     attrs[otlputil.AttrHostName],
		serviceName:  attrs[otlputil.AttrServiceName],
		seriesPrefix: canonicalMap(nil, attrs),
	}
}

// upsertHost records the host of a resource once per (tenant, host). Only host entity
// resources (openlog.entity.type=host, the infra agent) write host rows: application
// resources (OTel SDKs, APM) also carry host.id but lack the agent/OS attributes and
// would overwrite them in the ReplacingMergeTree. Their host <-> service link is kept in
// apm_service_hosts (docs/contracts/apm.md §1).
func (r *Rows) upsertHost(tenant string, ri resourceInfo, seen time.Time) {
	if ri.hostID == "" || ri.attrs[attrEntityType] != entityTypeHost {
		return
	}
	k := [2]string{tenant, ri.hostID}
	if h, ok := r.hosts[k]; ok && !seen.After(h.LastSeen) {
		return
	}
	r.hosts[k] = &HostRow{
		TenantID:           tenant,
		HostID:             ri.hostID,
		HostName:           ri.hostName,
		OSType:             ri.attrs[otlputil.AttrOSType],
		OSDescription:      ri.attrs[otlputil.AttrOSDescription],
		Arch:               ri.attrs[otlputil.AttrHostArch],
		AgentName:          ri.attrs[otlputil.AttrAgentName],
		AgentVersion:       ri.attrs[otlputil.AttrAgentVersion],
		ResourceAttributes: ri.attrs,
		LastSeen:           seen.UTC().Truncate(time.Millisecond),
	}
}

func tsOr(nanos uint64, fallback time.Time) time.Time {
	if nanos == 0 {
		return fallback.UTC()
	}
	if nanos > math.MaxInt64 {
		nanos = math.MaxInt64
	}
	return time.Unix(0, int64(nanos)).UTC()
}

// canonicalMap appends a deterministic encoding of m (sorted keys) to b.
func canonicalMap(b []byte, m map[string]string) []byte {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b = append(b, k...)
		b = append(b, 0xfe)
		b = append(b, m[k]...)
		b = append(b, 0xff)
	}
	return b
}

// SeriesID is a stable 64-bit hash of (tenant, metric name, resource attributes, attributes).
func SeriesID(tenant, metric string, resourceAttrs, attrs map[string]string) uint64 {
	return seriesID(tenant, metric, canonicalMap(nil, resourceAttrs), attrs)
}

func seriesID(tenant, metric string, resEncoded []byte, attrs map[string]string) uint64 {
	b := make([]byte, 0, 256)
	b = append(b, tenant...)
	b = append(b, 0)
	b = append(b, metric...)
	b = append(b, 0)
	b = append(b, resEncoded...)
	b = append(b, 0)
	b = canonicalMap(b, attrs)
	return xxhash.Sum64(b)
}

var temporalityNames = map[metricspb.AggregationTemporality]string{
	metricspb.AggregationTemporality_AGGREGATION_TEMPORALITY_UNSPECIFIED: "unspecified",
	metricspb.AggregationTemporality_AGGREGATION_TEMPORALITY_DELTA:       "delta",
	metricspb.AggregationTemporality_AGGREGATION_TEMPORALITY_CUMULATIVE:  "cumulative",
}

func temporality(t metricspb.AggregationTemporality) string {
	if s, ok := temporalityNames[t]; ok {
		return s
	}
	return "unspecified"
}

func numberValue(dp *metricspb.NumberDataPoint) float64 {
	switch v := dp.Value.(type) {
	case *metricspb.NumberDataPoint_AsDouble:
		return v.AsDouble
	case *metricspb.NumberDataPoint_AsInt:
		return float64(v.AsInt)
	}
	return 0
}

func mean(sum float64, count uint64) float64 {
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// AddMetrics converts a metrics export request.
func (r *Rows) AddMetrics(tenant string, receivedAt time.Time, req *colmetrics.ExportMetricsServiceRequest) {
	for _, rm := range req.GetResourceMetrics() {
		ri := newResourceInfo(rm.GetResource())
		r.upsertHost(tenant, ri, receivedAt)
		for _, sm := range rm.GetScopeMetrics() {
			scope := sm.GetScope().GetName()
			for _, m := range sm.GetMetrics() {
				if m.GetName() == "" {
					r.Dropped["empty_metric_name"]++
					continue
				}
				base := MetricRow{
					TenantID: tenant, MetricName: m.GetName(), Unit: m.GetUnit(), Description: m.GetDescription(),
					ServiceName: ri.serviceName, HostID: ri.hostID, HostName: ri.hostName,
					ResourceAttributes: ri.attrs, ScopeName: scope, Temporality: "unspecified",
				}
				// exemplars are the data point's trace links (exemplars.go, D-130); summaries carry none in OTLP.
				add := func(row MetricRow, attrs []*commonpb.KeyValue, start, ts uint64, flags uint32, exemplars []*metricspb.Exemplar) {
					if flags&uint32(metricspb.DataPointFlags_DATA_POINT_FLAGS_NO_RECORDED_VALUE_MASK) != 0 {
						// Staleness marker without a value: storing it would read as a 0 data point.
						r.Dropped["no_recorded_value"]++
						return
					}
					row.Attributes = otlputil.AttrsToMap(attrs)
					row.SeriesID = seriesID(tenant, row.MetricName, ri.seriesPrefix, row.Attributes)
					row.StartTimestamp = tsOr(start, time.Unix(0, 0))
					row.Timestamp = tsOr(ts, receivedAt)
					row.Flags = flags
					r.Metrics = append(r.Metrics, row)
					r.addExemplars(&row, exemplars, row.Timestamp)
				}
				switch d := m.Data.(type) {
				case *metricspb.Metric_Gauge:
					for _, dp := range d.Gauge.GetDataPoints() {
						row := base
						row.MetricType = "gauge"
						row.Value = numberValue(dp)
						add(row, dp.GetAttributes(), dp.GetStartTimeUnixNano(), dp.GetTimeUnixNano(), dp.GetFlags(), dp.GetExemplars())
					}
				case *metricspb.Metric_Sum:
					for _, dp := range d.Sum.GetDataPoints() {
						row := base
						row.MetricType = "sum"
						row.Temporality = temporality(d.Sum.GetAggregationTemporality())
						row.IsMonotonic = d.Sum.GetIsMonotonic()
						row.Value = numberValue(dp)
						add(row, dp.GetAttributes(), dp.GetStartTimeUnixNano(), dp.GetTimeUnixNano(), dp.GetFlags(), dp.GetExemplars())
					}
				case *metricspb.Metric_Histogram:
					for _, dp := range d.Histogram.GetDataPoints() {
						row := base
						row.MetricType = "histogram"
						row.Temporality = temporality(d.Histogram.GetAggregationTemporality())
						row.Count = dp.GetCount()
						row.Sum = dp.GetSum()
						// value holds the mean so generic aggregations are meaningful.
						row.Value = mean(row.Sum, row.Count)
						row.BucketCounts = dp.GetBucketCounts()
						row.ExplicitBounds = dp.GetExplicitBounds()
						add(row, dp.GetAttributes(), dp.GetStartTimeUnixNano(), dp.GetTimeUnixNano(), dp.GetFlags(), dp.GetExemplars())
					}
				case *metricspb.Metric_ExponentialHistogram:
					// Stored like explicit histograms: the negative, zero and positive buckets become explicit bounds
					// (exponentialBuckets), so quantiles are computed the same way.
					for _, dp := range d.ExponentialHistogram.GetDataPoints() {
						row := base
						row.MetricType = "exponential_histogram"
						row.Temporality = temporality(d.ExponentialHistogram.GetAggregationTemporality())
						row.Count = dp.GetCount()
						row.Sum = dp.GetSum()
						row.Value = mean(row.Sum, row.Count)
						row.ExplicitBounds, row.BucketCounts = exponentialBuckets(dp)
						add(row, dp.GetAttributes(), dp.GetStartTimeUnixNano(), dp.GetTimeUnixNano(), dp.GetFlags(), dp.GetExemplars())
					}
				case *metricspb.Metric_Summary:
					for _, dp := range d.Summary.GetDataPoints() {
						row := base
						row.MetricType = "summary"
						// Summary count and sum are cumulative (OTLP metrics data model).
						row.Temporality = "cumulative"
						row.Count = dp.GetCount()
						row.Sum = dp.GetSum()
						row.Value = mean(row.Sum, row.Count)
						for _, qv := range dp.GetQuantileValues() {
							row.Quantiles = append(row.Quantiles, qv.GetQuantile())
							row.QuantileValues = append(row.QuantileValues, qv.GetValue())
						}
						add(row, dp.GetAttributes(), dp.GetStartTimeUnixNano(), dp.GetTimeUnixNano(), dp.GetFlags(), nil)
					}
				default:
					r.Dropped["unsupported_metric_type"]++
				}
			}
		}
	}
}

// AddLogs converts a logs export request, routing inventory events to the
// inventory tables and database monitoring events to the db_* tables instead of logs.
func (r *Rows) AddLogs(tenant string, receivedAt time.Time, req *collogs.ExportLogsServiceRequest) {
	for _, rl := range req.GetResourceLogs() {
		ri := newResourceInfo(rl.GetResource())
		r.upsertHost(tenant, ri, receivedAt)
		for _, sl := range rl.GetScopeLogs() {
			scope := sl.GetScope().GetName()
			for _, lr := range sl.GetLogRecords() {
				event := otlputil.AttrString(lr.GetAttributes(), attrEventName)
				if event == "" {
					event = lr.GetEventName()
				}
				ts := tsOr(lr.GetTimeUnixNano(), tsOr(lr.GetObservedTimeUnixNano(), receivedAt))
				switch event {
				case EventInventoryItem:
					r.addInventoryItem(tenant, ri, ts, lr.GetAttributes(), otlputil.AnyValueString(lr.GetBody()))
					continue
				case EventInventorySnapshot:
					r.addInventorySnapshot(tenant, ri, ts, lr.GetAttributes())
					continue
				case EventDBQueryStats:
					r.addDBQueryStats(tenant, ri, ts, lr.GetAttributes())
					continue
				case EventDBSessionSample:
					r.addDBSessionSample(tenant, ri, ts, lr.GetAttributes())
					continue
				case EventDBQueryPlan:
					r.addDBQueryPlan(tenant, ri, ts, lr.GetAttributes(), otlputil.AnyValueString(lr.GetBody()))
					continue
				case EventAppPackages:
					r.addAppPackages(tenant, ri, ts, receivedAt, lr.GetAttributes(), otlputil.AnyValueString(lr.GetBody()))
					continue
				}
				if strings.HasPrefix(event, SecurityEventPrefix) {
					r.addSecurityEvent(tenant, ri, ts, event, lr.GetAttributes(), otlputil.AnyValueString(lr.GetBody()))
					continue
				}
				sev := lr.GetSeverityNumber()
				if sev < 0 || sev > 255 {
					sev = 0
				}
				body := otlputil.AnyValueString(lr.GetBody())
				patternID, patternTemplate := r.patterns.Pattern(tenant, body)
				r.Logs = append(r.Logs, LogRow{
					TenantID:           tenant,
					Timestamp:          ts,
					ObservedTimestamp:  tsOr(lr.GetObservedTimeUnixNano(), receivedAt),
					ServiceName:        ri.serviceName,
					HostID:             ri.hostID,
					HostName:           ri.hostName,
					HostVerified:       r.proof(ri.hostID),
					SeverityText:       lr.GetSeverityText(),
					SeverityNumber:     uint8(sev),
					TraceID:            otlputil.HexID(lr.GetTraceId()),
					SpanID:             otlputil.HexID(lr.GetSpanId()),
					TraceFlags:         uint8(lr.GetFlags() & 0xff),
					EventName:          event,
					Body:               body,
					PatternID:          patternID,
					PatternTemplate:    patternTemplate,
					ResourceAttributes: ri.attrs,
					ScopeName:          scope,
					Attributes:         otlputil.AttrsToMap(lr.GetAttributes()),
				})
			}
		}
	}
}

func (r *Rows) addInventoryItem(tenant string, ri resourceInfo, ts time.Time, attrs []*commonpb.KeyValue, body string) {
	snap := otlputil.AttrString(attrs, attrInventorySnapshot)
	cat := otlputil.AttrString(attrs, attrInventoryCategory)
	key := otlputil.AttrString(attrs, attrInventoryKey)
	if ri.hostID == "" || snap == "" || cat == "" || key == "" {
		r.Dropped["invalid_inventory_item"]++
		return
	}
	r.InventoryItems = append(r.InventoryItems, InventoryItemRow{
		TenantID: tenant, HostID: ri.hostID, SnapshotID: snap, SnapshotTime: ts, Category: cat, ItemKey: key, Data: body,
	})
}

func (r *Rows) addInventorySnapshot(tenant string, ri resourceInfo, ts time.Time, attrs []*commonpb.KeyValue) {
	snap := otlputil.AttrString(attrs, attrInventorySnapshot)
	if ri.hostID == "" || snap == "" {
		r.Dropped["invalid_inventory_snapshot"]++
		return
	}
	var count uint32
	if v := otlputil.FindAttr(attrs, attrInventoryItemCount); v != nil {
		switch x := v.Value.(type) {
		case *commonpb.AnyValue_IntValue:
			if x.IntValue > 0 && x.IntValue <= math.MaxUint32 {
				count = uint32(x.IntValue)
			}
		case *commonpb.AnyValue_StringValue:
			if n, err := strconv.ParseUint(x.StringValue, 10, 32); err == nil {
				count = uint32(n)
			}
		}
	}
	r.InventorySnapshots = append(r.InventorySnapshots, InventorySnapshotRow{
		TenantID: tenant, HostID: ri.hostID, SnapshotID: snap, SnapshotTime: ts, ItemCount: count,
	})
}

var spanKinds = map[tracepb.Span_SpanKind]string{
	tracepb.Span_SPAN_KIND_UNSPECIFIED: "unspecified",
	tracepb.Span_SPAN_KIND_INTERNAL:    "internal",
	tracepb.Span_SPAN_KIND_SERVER:      "server",
	tracepb.Span_SPAN_KIND_CLIENT:      "client",
	tracepb.Span_SPAN_KIND_PRODUCER:    "producer",
	tracepb.Span_SPAN_KIND_CONSUMER:    "consumer",
}

var statusCodes = map[tracepb.Status_StatusCode]string{
	tracepb.Status_STATUS_CODE_UNSET: "unset",
	tracepb.Status_STATUS_CODE_OK:    "ok",
	tracepb.Status_STATUS_CODE_ERROR: "error",
}

// AddProfiles converts a continuous profiling payload (0095_profiles). The wire is a dictionary plus indices
// (sample → stack → location → line → function → string); internal/profiles expands it into one row per
// sample here, once, so a flame graph is a GROUP BY rather than five joins at read time.
//
// A payload that cannot be expanded is dropped whole rather than partially: a profile is one measurement of
// one process over one window, and half of it is not a smaller truth — it is a wrong one, because the
// percentages a flame graph shows are of the samples it holds.
func (r *Rows) AddProfiles(tenant string, receivedAt time.Time, pd profiles.Payload) {
	rows, err := profiles.FromOTLP(pd, tenant, receivedAt)
	if err != nil {
		r.Dropped["invalid_profile"]++
		return
	}
	for i := range rows {
		p := &rows[i]
		r.Profiles = append(r.Profiles, ProfileRow{
			TenantID: p.TenantID, Timestamp: p.Timestamp,
			ServiceName: p.ServiceName, ServiceNamespace: p.ServiceNamespace,
			Environment: p.Environment, HostID: p.HostID,
			ProfileType: p.ProfileType, Unit: p.Unit,
			Stack: p.Stack, Leaf: p.Leaf(), Value: p.Value, DurationNs: p.DurationNs,
			ResourceAttributes: p.ResourceAttributes, Attributes: p.Attributes,
		})
	}
}

// localSpanKey identifies a span within one export request.
type localSpanKey struct{ trace, span string }

// AddTraces converts a trace export request. APM columns are derived per span
// (docs/contracts/apm.md); the parent lookup for entry-span detection is limited
// to this request, so conversion stays a function of the Kafka record.
func (r *Rows) AddTraces(tenant string, receivedAt time.Time, req *coltrace.ExportTraceServiceRequest) {
	services := map[localSpanKey]string{}
	for _, rs := range req.GetResourceSpans() {
		svc := otlputil.AttrString(rs.GetResource().GetAttributes(), otlputil.AttrServiceName)
		for _, ss := range rs.GetScopeSpans() {
			for _, sp := range ss.GetSpans() {
				services[localSpanKey{string(sp.GetTraceId()), string(sp.GetSpanId())}] = svc
			}
		}
	}
	for _, rs := range req.GetResourceSpans() {
		ri := newResourceInfo(rs.GetResource())
		r.upsertHost(tenant, ri, receivedAt)
		for _, ss := range rs.GetScopeSpans() {
			scope := ss.GetScope().GetName()
			for _, sp := range ss.GetSpans() {
				traceID := otlputil.HexID(sp.GetTraceId())
				spanID := otlputil.HexID(sp.GetSpanId())
				if traceID == "" || spanID == "" {
					r.Dropped["invalid_span_id"]++
					continue
				}
				start := tsOr(sp.GetStartTimeUnixNano(), receivedAt)
				var dur uint64
				if e, s := sp.GetEndTimeUnixNano(), sp.GetStartTimeUnixNano(); s > 0 && e > s {
					dur = e - s
				}
				kind, ok := spanKinds[sp.GetKind()]
				if !ok {
					kind = "unspecified"
				}
				code, ok := statusCodes[sp.GetStatus().GetCode()]
				if !ok {
					code = "unset"
				}
				row := SpanRow{
					TenantID: tenant, Timestamp: start, DurationNs: dur, TraceID: traceID, SpanID: spanID,
					ParentSpanID: otlputil.HexID(sp.GetParentSpanId()), TraceState: sp.GetTraceState(),
					Name: sp.GetName(), Kind: kind, StatusCode: code, StatusMessage: sp.GetStatus().GetMessage(),
					ServiceName: ri.serviceName, HostID: ri.hostID, ResourceAttributes: ri.attrs, ScopeName: scope,
					Attributes: otlputil.AttrsToMap(sp.GetAttributes()),
				}
				for _, ev := range sp.GetEvents() {
					row.EventsTimestamp = append(row.EventsTimestamp, tsOr(ev.GetTimeUnixNano(), start))
					row.EventsName = append(row.EventsName, ev.GetName())
					row.EventsAttributes = append(row.EventsAttributes, otlputil.AttrsToMap(ev.GetAttributes()))
				}
				for _, l := range sp.GetLinks() {
					row.LinksTraceID = append(row.LinksTraceID, otlputil.HexID(l.GetTraceId()))
					row.LinksSpanID = append(row.LinksSpanID, otlputil.HexID(l.GetSpanId()))
				}
				parentSvc, parentLocal := services[localSpanKey{string(sp.GetTraceId()), string(sp.GetParentSpanId())}]
				row.APM = apm.Derive(&apm.Input{
					Resource: ri.attrs, Attributes: row.Attributes, Kind: kind, StatusCode: code,
					StatusMessage: row.StatusMessage, Name: row.Name, TraceState: row.TraceState, Flags: sp.GetFlags(),
					ParentSpanID:           row.ParentSpanID,
					ParentLocalSameService: parentLocal && len(sp.GetParentSpanId()) > 0 && parentSvc == ri.serviceName,
					EventsName:             row.EventsName, EventsAttributes: row.EventsAttributes,
				})
				r.Spans = append(r.Spans, row)
			}
		}
	}
}
