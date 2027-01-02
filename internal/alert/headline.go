package alert

import (
	"regexp"
	"strings"
)

// Headline is what an incident is about, in parts, so that a console can say it in the reader's language: "web-1: CPU 94%
// (limit 90%)". It is read from what the incident stores, and so older incidents have one too.
type Headline struct {
	// Subject is the thing it happened on: a host, a service, a mount point of a host. "" for a rule over everything.
	Subject string
	// Measure is nil when the rule does not compare a value with a limit.
	Measure *Measure
}

// Measure is the compared value.
type Measure struct {
	Metric      string
	Aggregation string // "" for an APM metric, which has it in its name
	Operator    string // gt, gte, lt or lte
	Unit        string // percent (the value is a ratio), ms or ""
}

// measured takes apart what MetricCondition.Summary and APMCondition.Summary write.
var measured = regexp.MustCompile(`^(?:service .* )?(\S+?)(?: (avg|min|max|sum|last|count|rate|p50|p95|p99))? over \S+ is .+? \(([>≥<≤]) `)

var operators = map[string]string{">": "gt", "≥": "gte", "<": "lt", "≤": "lte"}

// ratioMetric matches the metrics that are a share of one.
var ratioMetric = regexp.MustCompile(`(^|[._])(utilization|ratio|error_rate)$`)

// HeadlineOf describes an incident.
func HeadlineOf(i *Incident) Headline {
	h := Headline{Subject: incidentSubject(i)}
	if i.Change != nil {
		h.Subject = i.Change.Subject
		return h
	}
	if i.RuleType != TypeMetricThreshold && i.RuleType != TypeAPM {
		return h
	}
	m := measured.FindStringSubmatch(i.Summary)
	if m == nil {
		return h
	}
	h.Measure = &Measure{Metric: m[1], Aggregation: m[2], Operator: operators[m[3]]}
	switch {
	case ratioMetric.MatchString(m[1]) && m[2] != "rate" && m[2] != "count" && m[2] != "sum":
		h.Measure.Unit = "percent"
	case i.RuleType == TypeAPM && strings.HasSuffix(m[1], "_ms"):
		h.Measure.Unit = "ms"
	}
	return h
}

// maxSubjectParts keeps a headline a line.
const maxSubjectParts = 3

// incidentSubject names the series by its own labels; those of the rule, such as a team, say nothing about it.
func incidentSubject(i *Incident) string {
	var parts []string
	add := func(v string) {
		if v != "" && len(parts) < maxSubjectParts {
			parts = append(parts, v)
		}
	}
	for _, dim := range splitSeriesKey(i.SeriesKey) {
		label, value, ok := strings.Cut(dim, "=")
		if !ok {
			continue
		}
		name, known := map[string]string{"host.id": "host.name", "slo.id": "slo.name", "error.group_id": "service.name"}[label]
		switch {
		case known && i.Labels[name] != "":
			add(i.Labels[name])
		case known && label == "error.group_id":
		default:
			add(value)
		}
	}
	if len(parts) == 0 {
		add(i.Labels["host.name"])
	}
	if len(parts) == 0 {
		add(i.Labels["service.name"])
	}
	return strings.Join(parts, " · ")
}

// splitSeriesKey undoes seriesKey.
func splitSeriesKey(key string) []string {
	var out []string
	var b strings.Builder
	escaped := false
	for _, r := range key {
		switch {
		case escaped:
			b.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '|':
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteRune(r)
		}
	}
	return append(out, b.String())
}
