package templates

import (
	"strings"
	"testing"
	"time"
)

func TestDeviceChange(t *testing.T) {
	at := time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)
	for action := range deviceChanges {
		for _, lang := range Supported {
			for _, d := range []DeviceChangeData{{Device: "Phone <b>", At: at}, {Device: "Phone <b>", OrgName: "Acme <b>", IP: "192.0.2.1", At: at, Link: "https://o.test/settings/security"}} {
				m, ok := DeviceChange(lang, action, d)
				if !ok || !strings.Contains(m.Text, deviceChanges[action][lang]) || deviceChanges[action][lang] == "" || !strings.Contains(m.Subject, "Phone") {
					t.Errorf("%s.%s: %v %+v", action, lang, ok, m)
				}
				if strings.Contains(m.Text, "<no value>") || strings.Contains(m.HTML, "<no value>") || strings.Contains(m.HTML, "<b>") {
					t.Errorf("%s.%s: %q / %q", action, lang, m.Text, m.HTML)
				}
			}
		}
	}
	if _, ok := DeviceChange("en", "api_key.revoke", DeviceChangeData{}); ok {
		t.Error("an e-mail about an action nobody is told about")
	}
}
