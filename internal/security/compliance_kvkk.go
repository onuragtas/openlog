package security

import (
	"slices"
	"sync"
)

// The technical measures of the Turkish data protection authority (D-188): Table 4.1 of its guide on the security of personal data. The table has no numbers; the ids are its rows.
// A measure is put together from the controls of ISO/IEC 27001 that are about the same, so that a new rule that is placed there is here too.
var kvkkMeasures = []struct {
	row      string
	title    Text
	controls []string // of iso-27001-2022
	checks   []string
}{
	{"2", Text{"Control who may do what", "Kimin neye yetkili olduğunu denetle"}, []string{"A.5.18", "A.8.2"}, nil},
	{"3", Text{"Log access", "Erişimi logla"}, []string{"A.8.5"}, append([]string{CheckSystemLogs}, rules("database-write", "database-decoy", "database-client", "database-audit-off", "database-audit-setup", "database-audit-silent")...)},
	{"4", Text{"Manage user accounts", "Kullanıcı hesaplarını yönet"}, []string{"A.5.16", "A.5.17"}, nil},
	{"5", Text{"Protect the network", "Ağı koru"}, []string{"A.5.9", "A.8.9"}, []string{CheckScanNetwork}},
	{"6", Text{"Protect applications", "Uygulamaları koru"}, []string{"A.8.19", "A.8.28", "A.8.29"}, []string{CheckAppLibraries}},
	{"8", Text{"Look for weaknesses", "Zayıflıkları ara"}, []string{"A.8.8"}, nil},
	{"9", Text{"Detect attacks", "Saldırıları tespit et"}, []string{"A.8.16"}, nil},
	{"10", Text{"Keep log records", "Log kayıtlarını tut"}, []string{"A.8.15"}, nil},
	{"13", Text{"Make backups", "Yedek al"}, []string{"A.8.13"}, nil},
	{"15", Text{"Protect against malware", "Zararlı yazılıma karşı koru"}, []string{"A.8.7"}, nil},
	{"17", Text{"Look after keys", "Anahtarları koru"}, nil, rules("sensor-ssh-key", "posture-secret-arguments", "installation-backup-exposed")},
}

const kvkkTotal = 17

// kvkkControls is built at the first use, when every file has put its rules into the controls.
var kvkkControls = sync.OnceValue(func() []controlSpec {
	iso := map[string][]string{}
	for _, f := range frameworks {
		if f.id == "iso-27001-2022" {
			for _, c := range f.controls {
				iso[c.id] = c.checks
			}
		}
	}
	out := make([]controlSpec, 0, len(kvkkMeasures))
	for _, m := range kvkkMeasures {
		c := controlSpec{id: m.row, title: m.title}
		for _, id := range m.controls {
			c.checks = append(c.checks, iso[id]...)
		}
		c.checks = append(c.checks, m.checks...)
		seen := map[string]bool{}
		c.checks = slices.DeleteFunc(c.checks, func(id string) bool {
			was := seen[id]
			seen[id] = true
			return was
		})
		out = append(out, c)
	}
	return out
})
