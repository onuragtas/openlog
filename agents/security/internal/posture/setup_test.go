package posture

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

func TestOpenServices(t *testing.T) {
	const open, local = "00000000:0947", "0100007F:0947" // 2375
	for name, tc := range map[string]struct {
		comm   string
		args   []string
		listen string
		answer answer
		want   []string
	}{
		"Docker on a socket only":   {"dockerd", []string{"/usr/bin/dockerd", "-H", "fd://"}, "", lets, nil},
		"Docker for this host":      {"dockerd", []string{"/usr/bin/dockerd"}, local, lets, nil},
		"Docker for everybody":      {"dockerd", []string{"/usr/bin/dockerd"}, open, lets, []string{"service_control Docker API"}},
		"Docker with a certificate": {"dockerd", []string{"/usr/bin/dockerd"}, open, asks, nil},
		"Prometheus":                {"prometheus", []string{"/bin/prometheus"}, open, lets, []string{"service_open Prometheus"}},
		"Jupyter":                   {"python3", []string{"/usr/bin/python3", "/usr/local/bin/jupyter-lab"}, open, lets, []string{"service_control Jupyter"}},
		"Kafka UI":                  {"java", []string{"java", "-jar", "kafka-ui-api.jar"}, open, lets, []string{"service_control Kafka UI"}},
		"somebody looks for it":     {"grep", []string{"grep", "kafka-ui"}, open, lets, nil},
		"something else":            {"nginx", []string{"nginx: master"}, open, lets, nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, nil)
			f.Ask = func(context.Context, string, string) answer { return tc.answer }
			if tc.listen == "" {
				f.proc("", tc.comm, tc.args)
			} else {
				f.proc("", tc.comm, tc.args, tc.listen)
			}
			f.want(sensorevent.CheckOpenServices, tc.want...)
		})
	}
	f := newFake(t, nil)
	f.Ask = func(context.Context, string, string) answer { return lets }
	f.docker("metrics", `{"2375/tcp":[{"HostIp":"0.0.0.0","HostPort":"9090"}]}`)
	f.proc(ctr, "prometheus", []string{"/bin/prometheus"}, open)
	f.want(sensorevent.CheckOpenServices, "service_open Prometheus in container metrics")
}

func TestContainerRights(t *testing.T) {
	for name, tc := range map[string]struct {
		mounts, host string
		want         []string
	}{
		"an ordinary one":    {`{"/data":{"Source":"","Name":"shop","Destination":"/data","RW":true}}`, `{"NetworkMode":"bridge"}`, nil},
		"its own directory":  {`{"/c":{"Source":"/etc/shop","Destination":"/c","RW":true},"/d":{"Source":"/root/shop/data","Destination":"/d","RW":true},"/t":{"Source":"/etc/localtime","Destination":"/etc/localtime"}}`, `{}`, nil},
		"privileged":         {`{}`, `{"Privileged":true,"CapAdd":["SYS_ADMIN"],"NetworkMode":"host"}`, []string{"container_escape shop privileged"}},
		"the socket":         {`{"/s":{"Source":"/var/run/docker.sock","Destination":"/var/run/docker.sock","RW":false}}`, `{}`, []string{"container_escape shop container runtime socket"}},
		"jobs of the host":   {`{"/s":{"Source":"/etc/cron.d","Destination":"/x","RW":true}}`, `{}`, []string{"container_escape shop host directory /etc/cron.d"}},
		"the host, to read":  {`{"/host":{"Source":"/","Destination":"/host","RW":false}}`, `{"PidMode":"host","NetworkMode":"host"}`, []string{"container_wide shop network", "container_wide shop processes", "container_wide shop reads /"}},
		"capabilities":       {`{}`, `{"CapAdd":["CAP_SYS_ADMIN","NET_ADMIN","net_bind_service"]}`, []string{"container_escape shop capability SYS_ADMIN"}},
		"a disk of the host": {`{}`, `{"Devices":[{"PathOnHost":"/dev/sda"},{"PathOnHost":"/dev/dri/card0"}]}`, []string{"container_escape shop device /dev/sda"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, nil)
			f.now = time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC)
			dir := "/var/lib/docker/containers/" + ctr
			f.put(dir+"/config.v2.json", `{"Name":"/shop","Created":"2027-01-01T00:00:00Z","State":{"StartedAt":"2027-01-01T00:00:00Z"},"Config":{"Image":"shop:1"},"MountPoints":`+tc.mounts+`}`)
			f.put(dir+"/hostconfig.json", tc.host)
			f.proc(ctr, "app", []string{"app"})
			_, p := f.check(sensorevent.CheckContainers)
			var got []string
			for _, i := range p.Items {
				got = append(got, i.State+" "+i.Object+" "+i.Reason)
			}
			if !slices.Equal(got, tc.want) || !p.Complete {
				t.Errorf("got %q, want %q (%s)", got, tc.want, p.Error)
			}
			f.now = f.now.Add(-55 * time.Minute) // it has just been started
			f.want(sensorevent.CheckContainers)
		})
	}
	// openlog's own images have what the documentation gives them, and nothing more.
	const sock, root = `{"/s":{"Source":"/var/run/docker.sock","Destination":"/var/run/docker.sock","RW":true}}`, `{"/host":{"Source":"/","Destination":"/host","RW":false}}`
	for _, tc := range []struct {
		image, mounts, host string
		want                []string
	}{
		{"ghcr.io/onuragtas/openlog:0.1.170", sock, `{}`, nil},
		{"ghcr.io/onuragtas/openlog@sha256:" + ctr, sock, `{}`, nil},
		{"ghcr.io/onuragtas/openlog:0.1.170", sock, `{"Privileged":true}`, []string{"container_escape x"}},
		{"ghcr.io/onuragtas/openlog-infra-agent:0.1.170", root, `{"PidMode":"host","NetworkMode":"host","CapAdd":["SYS_PTRACE","DAC_READ_SEARCH"]}`, nil},
		{"ghcr.io/onuragtas/openlog-infra-agent:0.1.170", sock, `{}`, []string{"container_escape x"}},
		{"ghcr.io/onuragtas/openlog-tools:1", sock, `{}`, []string{"container_escape x"}},
		{"example.com/ghcr.io/onuragtas/openlog:1", sock, `{}`, []string{"container_escape x"}},
	} {
		f := newFake(t, nil)
		dir := "/var/lib/docker/containers/" + ctr
		f.put(dir+"/config.v2.json", `{"Name":"/x","State":{"StartedAt":"2026-01-01T00:00:00Z"},"Config":{"Image":"`+tc.image+`"},"MountPoints":`+tc.mounts+`}`)
		f.put(dir+"/hostconfig.json", tc.host)
		f.proc(ctr, "app", []string{"app"})
		f.want(sensorevent.CheckContainers, tc.want...)
	}
	f := newFake(t, nil)
	dir := "/var/lib/docker/containers/" + ctr
	f.put(dir+"/config.v2.json", `{"Name":"/eager_curie","State":{"StartedAt":"2026-01-01T00:00:00Z"},"Config":{"Image":"ci:1"},"MountPoints":{"/var/jenkins_home":{"Name":"jenkins_home","Destination":"/var/jenkins_home","RW":true}}}`)
	f.put(dir+"/hostconfig.json", `{"Privileged":true}`)
	f.proc(ctr, "java", []string{"java"})
	f.want(sensorevent.CheckContainers, "container_escape container of ci:1")
	if got := f.MountSources("/var/jenkins_home"); !slices.Equal(got, []string{"/var/lib/docker/volumes/jenkins_home/_data"}) {
		t.Errorf("%q", got)
	}
}

func TestAccounts(t *testing.T) {
	f := newFake(t, map[string]string{"/etc/passwd": "root:x:0:0:root:/root:/bin/bash\nsync:x:4:65534:sync:/bin:/bin/sync\nnobody::65534:65534::/:/usr/sbin/nologin\nalice:x:1000:1000::/home/alice:/bin/bash\n"})
	f.want(sensorevent.CheckAccounts)
	f.put("/etc/passwd", "root:x:0:0:root:/root:/bin/bash\nx:x:0:0::/root:/bin/bash\nbob::1001:1001::/home/bob:/bin/bash\n")
	f.want(sensorevent.CheckAccounts, "account_no_password bob", "account_uid0 x")
	if err := os.Remove(f.abs("/etc/passwd")); err != nil {
		t.Fatal(err)
	}
	if _, p := f.check(sensorevent.CheckAccounts); p.Complete {
		t.Error("complete without the file")
	}
}

func TestPreload(t *testing.T) {
	owned := fakePackages{owners: map[string]string{"/usr/lib/libshipped.so": "shipped", "/usr/sbin/mount-home": "mounts"}}
	f := newFake(t, map[string]string{"/etc/pam.d/common-auth": "auth [success=1 default=ignore] pam_unix.so nullok\nsession optional pam_exec.so quiet /usr/sbin/mount-home\n",
		"/usr/lib/libshipped.so": "", "/usr/sbin/mount-home": "", "/opt/x/hook.so": ""})
	f.Packages = func() packages { return owned }
	run := func(container, env string) {
		f.put(fmt.Sprintf("/proc/%d/environ", f.proc(container, "app", []string{"/opt/app/server"})), env)
	}
	run("", "PATH=/bin\x00LD_PRELOAD=/usr/lib/x86_64-linux-gnu/libjemalloc.so.2\x00")
	run("", "LD_PRELOAD=/usr/lib/libshipped.so\x00")
	f.want(sensorevent.CheckPreload) // what packages do

	run("", "TOKEN=hunter2\x00LD_PRELOAD=/opt/x/hook.so\x00")
	f.put("/etc/ld.so.preload", "# nothing\n/usr/local/lib/libhide.so\n")
	f.put("/etc/pam.d/sshd", "auth optional pam_exec.so expose_authtok /tmp/.x --key=hunter2\n")
	p := f.want(sensorevent.CheckPreload, "pam_exec /etc/pam.d/sshd", "preload_env server", "preload_file /usr/local/lib/libhide.so")
	if strings.Contains(fmt.Sprint(p), "hunter2") {
		t.Fatal(p)
	}
	for _, x := range []string{"/etc/ld.so.preload", "/etc/pam.d/sshd"} {
		if err := os.Remove(f.abs(x)); err != nil {
			t.Fatal(err)
		}
	}

	// In a container: part of the image, and written since.
	g := newFake(t, nil)
	g.docker("shop", "{}")
	pid := g.proc(ctr, "app", []string{"/app/server"})
	g.put(fmt.Sprintf("/proc/%d/environ", pid), "LD_PRELOAD=/app/hook.so\x00")
	g.put(fmt.Sprintf("/proc/%d/root/app/hook.so", pid), "")
	g.put(fmt.Sprintf("/proc/%d/mountinfo", pid), "1 2 0:1 / / rw - overlay overlay rw,lowerdir=/l,upperdir=/upper,workdir=/w\n")
	g.put("/upper/x", "")
	g.want(sensorevent.CheckPreload)
	g.put("/upper/app/hook.so", "")
	g.want(sensorevent.CheckPreload, "preload_env server in container shop")
}

func TestHardening(t *testing.T) {
	good := map[string]string{"/proc/sys/kernel/randomize_va_space": "2\n", "/proc/sys/net/ipv4/conf/all/accept_source_route": "0\n", "/proc/sys/fs/protected_hardlinks": "1\n",
		"/proc/sys/fs/protected_symlinks": "1\n", "/proc/sys/kernel/kptr_restrict": "0\n", "/etc/passwd": "root:x:0:0::/root:/bin/bash\n", "/etc/shadow": "root:*:1::::::\n",
		"/etc/ssh/sshd_config": "UsePAM yes\n", "/usr/sbin/sshd": "", "/etc/apt/apt.conf.d/20auto-upgrades": `APT::Periodic::Unattended-Upgrade "1";` + "\n", "/usr/bin/unattended-upgrade": ""}
	f := newFake(t, good)
	f.Systemctl = func(context.Context, ...string) (string, error) { return "Id=x\nActiveState=active\n", nil }
	if err := os.Chmod(f.abs("/etc/shadow"), 0o640); err != nil {
		t.Fatal(err)
	}
	p := f.want(sensorevent.CheckHardening) // what is only advice is no finding
	state := map[string]bool{}
	for _, c := range p.Controls {
		if state[c.ID] = c.OK; !slices.Contains(sensorevent.HardeningControls, c.ID) {
			t.Errorf("openlog has no words for %s", c.ID)
		}
	}
	for id, want := range map[string]bool{"aslr": true, "kernel_addresses": false, "firewall": false, "automatic_updates": true, "perm_shadow": true, "ssh_empty_password": true, "time": true} {
		if got, ok := state[id]; !ok || got != want {
			t.Errorf("%s: %t %t, want %t", id, got, ok, want)
		}
	}
	if _, ok := state["ptrace"]; ok {
		t.Error("what cannot be read counts")
	}

	f.put("/proc/sys/kernel/randomize_va_space", "0\n")
	f.put("/etc/ssh/sshd_config", "Match User x\n  PermitEmptyPasswords yes\n")
	if err := os.Chmod(f.abs("/etc/shadow"), 0o644); err != nil {
		t.Fatal(err)
	}
	p = f.want(sensorevent.CheckHardening, "hardening host") // one, whatever number is wrong
	if d := p.Items[0].Detail; !strings.Contains(d, "aslr (0)") || !strings.Contains(d, "perm_shadow") || !strings.Contains(d, "ssh_empty_password") || strings.Contains(d, "firewall") {
		t.Error(d)
	}
}

func TestBackupLimitAndSwitchedOff(t *testing.T) {
	f := newFake(t, nil)
	for i := range 4 {
		p := fmt.Sprintf("/backup/db-%d.gz", i)
		f.put(p, "x")
		f.age(p, time.Duration(30+24*i)*time.Hour)
	}
	if err := os.Chmod(f.abs("/backup"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.want(sensorevent.CheckBackups)
	f.BackupHours = 26
	f.want(sensorevent.CheckBackups, "backup_stale /backup")

	f = newFake(t, nil)
	on := "ActiveState=active\nUnitFileState=enabled"
	f.Systemctl = func(_ context.Context, args ...string) (string, error) {
		return systemd("Id=db-backup.timer\nUnit=db-backup.service\n"+on+"\nLastTriggerUSec=Fri 2027-01-15 01:00:00 UTC\n",
			"Id=db-backup.service\nResult=success\nExecStart={ path=/usr/bin/restic ; argv[]=/usr/bin/restic backup /srv ; ignore_errors=no }\n")(context.Background(), args...)
	}
	f.now = time.Date(2027, 1, 16, 1, 0, 0, 0, time.UTC)
	f.BackupHours = 26
	f.want(sensorevent.CheckBackups)
	f.now = f.now.Add(3 * time.Hour)
	f.want(sensorevent.CheckBackups, "backup_stale db-backup.timer")
	f.now, on = f.now.Add(-3*time.Hour), "ActiveState=inactive\nUnitFileState=disabled"
	f.want(sensorevent.CheckBackups, "backup_stale db-backup.timer")
	f.want(sensorevent.CheckBackups, "backup_stale db-backup.timer") // and stays so
}

func TestBackupsThatStay(t *testing.T) {
	for script, want := range map[string][]string{
		"#!/bin/sh\nmysqldump shop >/srv/x.sql\n":                                        {"backup_local_only host"},
		"#!/bin/sh\nmysqldump shop >/srv/x.sql\nrsync -a /srv/x.sql /mnt/disk2/\n":       {"backup_local_only host"},
		"#!/bin/sh\nmysqldump shop >/srv/x.sql\nrsync -a /srv/x.sql backup@nas:/b/\n":    nil,
		"#!/bin/sh\nmysqldump shop | aws s3 cp - s3://x/y\n":                             nil,
		"#!/bin/sh\ncurl -s --upload-file /srv/x.sql https://files.example.com/backup\n": nil,
		"\x7fELF program": nil, // nobody can tell
	} {
		f := newFake(t, map[string]string{"/opt/db-backup": script, "/etc/cron.d/b": "0 3 * * * root /opt/db-backup\n"})
		f.want(sensorevent.CheckBackups, want...)
	}
	nas := newFake(t, map[string]string{"/opt/db-backup": "#!/bin/sh\nmysqldump shop >/mnt/nas/x.sql\n", "/etc/cron.d/b": "0 3 * * * root /opt/db-backup\n", "/proc/1/mountinfo": "36 25 0:52 / /mnt/nas rw,relatime shared:1 - nfs4 nas:/b rw\n"})
	nas.want(sensorevent.CheckBackups)
	// Another job carries them away.
	f := newFake(t, map[string]string{"/opt/db-backup": "#!/bin/sh\n", "/etc/cron.d/b": "0 3 * * * root /opt/db-backup\n0 5 * * * root rclone sync /srv remote:x\n"})
	f.want(sensorevent.CheckBackups)
}
