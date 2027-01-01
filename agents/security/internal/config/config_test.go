package config

import (
	"slices"
	"testing"
)

func TestDecoys(t *testing.T) {
	load := func(v string) (Config, error) {
		return Load(func(name string) string {
			return map[string]string{"OPENLOG_LICENSE_KEY": "k", "OPENLOG_ENDPOINT": "https://openlog.example.com", "OPENLOG_SECURITY_DECOYS": v}[name]
		})
	}
	c, err := load(" /root/a b.txt, /srv/id_rsa,")
	if err != nil || !slices.Equal(c.Decoys, []string{"/root/a b.txt", "/srv/id_rsa"}) || !c.Checks {
		t.Fatalf("%q %v %v", c.Decoys, c.Checks, err)
	}
	for _, bad := range []string{"passwords.txt", "/root/../etc/passwd", "/root/"} {
		if _, err := load(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}
