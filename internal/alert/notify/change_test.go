package notify

import (
	"encoding/json"
	"strings"
	"testing"
)

func changeEvent(kind, lang string) Event {
	v := 820.0
	reason := "recovered"
	ev := Event{Event: kind, Language: lang, Organization: Org{Name: "Acme"}, Rule: RuleInfo{Name: "Sudden change", Type: "sudden_change", Severity: "warning"},
		Incident: IncidentInfo{ID: "i", State: "open", Summary: "stored", Value: &v, URL: "https://o.example/anomalies/a1", OpenedAt: "2027-01-02T14:10:00Z", Labels: map[string]string{"service.name": "checkout"}},
		Change: &Change{AnomalyID: "a1", ChangeItem: ChangeItem{Area: "service", Subject: "checkout", Environment: "prod", Signal: "response_time", Direction: "up", Unit: "ms", Value: 820, NormalHigh: 320, StartedAt: "2027-01-02T14:05:00Z"},
			Others:     []ChangeItem{{Area: "host", Subject: "web-1", Signal: "cpu", Direction: "up", Unit: "percent", Value: 93}},
			Deployment: &ChangeDeployment{Service: "checkout", Version: "1.4.2", PreviousVersion: "1.4.1", At: "2027-01-02T14:02:00Z"}}}
	if kind == EventResolved {
		ev.Incident.ResolveReason, ev.Incident.ResolvedAt = &reason, &ev.Incident.OpenedAt
	}
	return ev
}

func TestChangeText(t *testing.T) {
	for lang, want := range map[string][]string{
		"":   {"📈 [openlog] SUDDEN CHANGE: checkout (prod): response time went up", "Now 820 ms, normally at most 320 ms. Since 14:05 UTC.", "at 14:02 UTC, checkout was deployed: 1.4.2, before that 1.4.1.", "- web-1: CPU went up, now 93%", "See the curve: https://o.example/anomalies/a1"},
		"tr": {"📈 [openlog] ANİ DEĞİŞİM: checkout (prod): cevap süresi arttı", "Şu an 820 ms, normalde en çok 320 ms.", "- web-1: CPU arttı, şu an %93", "Grafiğe bak: "},
	} {
		text := TelegramText(changeEvent(EventOpened, lang).rendered(true))
		for _, w := range want {
			if !strings.Contains(text, w) {
				t.Errorf("%q is missing in\n%s", w, text)
			}
		}
		for _, no := range []string{"threshold", "eşik", "service.name", "stored"} {
			if strings.Contains(text, no) {
				t.Errorf("%q is in\n%s", no, text)
			}
		}
	}
	if text := TelegramText(changeEvent(EventResolved, "tr").rendered(true)); !strings.Contains(text, "✅") || !strings.Contains(text, "Normale döndü: 820 ms.") {
		t.Error(text)
	}
	ev := changeEvent(EventOpened, "tr")
	ev.Change.Explain = true
	if text := TelegramText(ev.rendered(true)); !strings.Contains(text, "Alarmlar > Ani değişimler > Ayarlar") {
		t.Error(text)
	}
}

func TestChangeButtons(t *testing.T) {
	ev := changeEvent(EventOpened, "tr").rendered(true)
	raw, _ := json.Marshal(TelegramMessage(ev, &TelegramConfig{ChatID: "1", Buttons: true}))
	if !strings.Contains(string(raw), `"text":"Bu normal","callback_data":"v1:chg-ok:a1"`) || !strings.Contains(string(raw), "chg-mute") {
		t.Errorf("%s", raw)
	}
	if ev := changeEvent(EventResolved, "").rendered(true); len(ev.Buttons) != 0 {
		t.Error("buttons under what is over")
	}
}

func TestChangeValues(t *testing.T) {
	for _, c := range []struct {
		v          float64
		unit, want string
	}{{820.4, "ms", "820 ms"}, {12_400, "ms", "12.4 s"}, {12, "percent", "12%"}, {3.25, "percent", "3.2%"}, {0, "per_minute", "0 a minute"}, {45, "count", "45"}, {3.2 * (1 << 20), "bytes_per_second", "3.2 MB/s"}} {
		if got := Lang("").changeValue(c.v, c.unit); got != c.want {
			t.Errorf("%v %s: %q", c.v, c.unit, got)
		}
	}
	if got := Lang("tr").changeValue(23.4, "percent"); got != "%23,4" {
		t.Error(got)
	}
}
