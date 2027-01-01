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

func TestWatchAndGuard(t *testing.T) {
	load := func(name, v string) (Config, error) {
		return Load(func(n string) string {
			return map[string]string{"OPENLOG_LICENSE_KEY": "k", "OPENLOG_ENDPOINT": "https://openlog.example.com", name: v}[n]
		})
	}
	c, err := load("OPENLOG_SECURITY_GUARD", "jenkins, /srv/key.pem=nginx|/usr/bin/restic, jenkins:/data/jenkins=restic")
	if err != nil || len(c.Guarded) != 3 {
		t.Fatalf("%+v %v", c.Guarded, err)
	}
	if g := c.Guarded[0]; g.Preset != PresetJenkins || g.Path != "" || !slices.Equal(g.Programs, []string{"java"}) {
		t.Errorf("%+v", g)
	}
	if g := c.Guarded[1]; g.Preset != "" || g.Path != "/srv/key.pem" || !slices.Equal(g.Programs, []string{"nginx", "/usr/bin/restic"}) {
		t.Errorf("%+v", g)
	}
	if g := c.Guarded[2]; g.Path != "/data/jenkins" || !slices.Equal(g.Programs, []string{"restic", "java"}) {
		t.Errorf("%+v", g)
	}
	if c, err = load("OPENLOG_SECURITY_WATCH", "/etc/hosts,/srv/app"); err != nil || len(c.Watched) != 2 {
		t.Errorf("%+v %v", c.Watched, err)
	}
	if c, err = load("OPENLOG_SECURITY_BACKUP_HOURS", "26"); err != nil || c.BackupHours != 26 {
		t.Errorf("%d %v", c.BackupHours, err)
	}
	for name, bad := range map[string][]string{"OPENLOG_SECURITY_GUARD": {"/srv/key.pem", "gitlab", "key.pem=nginx", "/srv/x=bin/cat"}, "OPENLOG_SECURITY_WATCH": {"/etc/shadow", "/", "hosts", "/proc/1/mem"},
		"OPENLOG_SECURITY_BACKUP_HOURS": {"0", "x"}} {
		for _, v := range bad {
			if _, err := load(name, v); err == nil {
				t.Errorf("%s=%s was taken", name, v)
			}
		}
	}
}
