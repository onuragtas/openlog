package alert

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestInventoryChangeParse(t *testing.T) {
	c := mustParse(t, TypeInventoryChange, `{"category":"user"}`).(InventoryChangeCondition)
	if !reflect.DeepEqual(c.Kinds, []string{"added", "removed", "changed"}) || c.WindowSeconds != 900 || c.Missing() != "expire" || !c.IgnoresFor() {
		t.Errorf("defaults: %+v", c)
	}
	c = mustParse(t, TypeInventoryChange, `{"category":"user","kinds":["changed","added","added"]}`).(InventoryChangeCondition)
	if !reflect.DeepEqual(c.Kinds, []string{"added", "changed"}) {
		t.Errorf("kinds: %v", c.Kinds)
	}
	for _, bad := range []string{`{}`, `{"category":"process"}`, `{"category":"user","kinds":["x"]}`, `{"category":"user","window_seconds":60}`,
		`{"category":"user","filters":[{"field":"attr.x","op":"eq","values":["a"]}]}`, `{"category":"user","match":"x"}`} {
		if _, err := ruleTypes[TypeInventoryChange].Parse(json.RawMessage(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestInventoryChangePattern(t *testing.T) {
	for pattern, want := range map[string]string{"ssh": `%ssh%`, "tcp:*:22": `tcp:%:22`, "a_b%c": `%a\_b\%c%`, `x\y*`: `x\\y%`} {
		if got := (InventoryChangeCondition{KeyPattern: pattern}).like(); got != want {
			t.Errorf("%s: %s, want %s", pattern, got, want)
		}
	}
}

func TestInventoryChangeSummaryAndGrouping(t *testing.T) {
	c := InventoryChangeCondition{Category: "listening_port"}
	names := map[string]string{"h1": "web-1"}
	_, labels := c.labels(changeKey{"h1", "tcp:0.0.0.0:22", "added"}, names)
	if got := c.Summary(Sample{Labels: labels, Value: 1}, ""); got != "listening port tcp:0.0.0.0:22 added on web-1" {
		t.Error(got)
	}
	many := map[changeKey][]float64{{"h1", "a", "added"}: {1, 0}, {"h1", "b", "added"}: {1, 1}, {"h2", "a", "removed"}: {0, 1}}
	if got := grouped(many, 3); len(got) != 3 {
		t.Errorf("grouped below the limit: %v", got)
	}
	got := grouped(many, 2)
	if !reflect.DeepEqual(got, map[changeKey][]float64{{host: "h1"}: {2, 1}, {host: "h2"}: {0, 1}}) {
		t.Errorf("%v", got)
	}
	_, labels = c.labels(changeKey{host: "h1"}, names)
	if got := c.Summary(Sample{Labels: labels, Value: 2}, ""); got != "2 listening port changes on web-1" {
		t.Error(got)
	}
}
