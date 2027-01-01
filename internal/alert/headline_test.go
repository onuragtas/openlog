package alert

import (
	"encoding/json"
	"reflect"
	"testing"
)

// The summaries are made by the conditions themselves: when one of them writes another sentence, this fails.
func TestHeadline(t *testing.T) {
	for _, c := range []struct {
		name, typ, condition, key string
		labels                    map[string]string
		value                     float64
		want                      Headline
	}{
		{"a host and its mount point", TypeMetricThreshold, `{"metric":"system.filesystem.utilization","aggregation":"max","operator":"gte","threshold":0.9,"group_by":["host","attr.system.filesystem.mountpoint"]}`,
			`host.id=h1|system.filesystem.mountpoint=/var/a\|b`, map[string]string{"host.id": "h1", "host.name": "db-1", "team": "infra"}, 0.94,
			Headline{"db-1 · /var/a|b", &Measure{"system.filesystem.utilization", "max", "gte", "percent"}}},
		{"over everything", TypeMetricThreshold, `{"metric":"queue.depth","aggregation":"sum","operator":"gt","threshold":10}`, "*", nil, 11,
			Headline{"", &Measure{"queue.depth", "sum", "gt", ""}}},
		{"a rate of a ratio is not a share", TypeMetricThreshold, `{"metric":"cache.hit.ratio","aggregation":"rate","operator":"lt","threshold":10}`, "*", nil, 1,
			Headline{"", &Measure{"cache.hit.ratio", "rate", "lt", ""}}},
		{"a service", TypeAPM, `{"service_name":"check out (new)","metric":"error_rate","operator":"gt","threshold":0.05}`, "service.name=check out (new)", map[string]string{"service.name": "check out (new)"}, 0.2,
			Headline{"check out (new)", &Measure{"error_rate", "", "gt", "percent"}}},
		{"a transaction", TypeAPM, `{"service_name":"api","metric":"p95_ms","operator":"gt","threshold":500,"group_by":["transaction"]}`, "service.name=api|transaction.type=web|transaction.name=GET /a over b",
			map[string]string{"service.name": "api", "transaction.name": "GET /a over b"}, 700, Headline{"api · web · GET /a over b", &Measure{"p95_ms", "", "gt", "ms"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			cond, err := ruleTypes[c.typ].Parse(json.RawMessage(c.condition))
			if err != nil {
				t.Fatal(err)
			}
			i := &Incident{RuleType: c.typ, SeriesKey: c.key, Labels: c.labels, Summary: cond.Summary(Sample{Value: c.value, Labels: c.labels}, "")}
			if got := HeadlineOf(i); !reflect.DeepEqual(got, c.want) {
				t.Errorf("%s\ngot  %+v %+v\nwant %+v %+v", i.Summary, got.Subject, got.Measure, c.want.Subject, c.want.Measure)
			}
		})
	}
	if h := HeadlineOf(&Incident{RuleType: TypeNoData, SeriesKey: "host.id=h1", Labels: map[string]string{"host.name": "web-1"}, Summary: "no data for 5m"}); h.Subject != "web-1" || h.Measure != nil {
		t.Errorf("%+v", h)
	}
}
