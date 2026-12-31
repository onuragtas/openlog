package inventory

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// items builds the input of Diff from two snapshots written as category, key, data.
func items(old, new [][3]string) []RawItem {
	m := map[[2]string]*RawItem{}
	var order [][2]string
	at := func(i [3]string) *RawItem {
		k := [2]string{i[0], i[1]}
		if m[k] == nil {
			m[k] = &RawItem{Category: i[0], Key: i[1]}
			order = append(order, k)
		}
		return m[k]
	}
	for _, i := range old {
		r := at(i)
		r.Old, r.InOld = i[2], true
	}
	for _, i := range new {
		r := at(i)
		r.New, r.InNew = i[2], true
	}
	out := make([]RawItem, 0, len(order))
	for _, k := range order {
		out = append(out, *m[k])
	}
	return out
}

func summary(changes []Change) []string {
	out := []string{}
	for _, c := range changes {
		s := c.Kind + " " + c.Category + " " + c.Key
		if c.ExplainedBy != "" && c.Category != "package" {
			s += " by " + c.ExplainedBy
		}
		for _, r := range c.Related {
			s += " + " + r.Kind + " " + r.Category + " " + r.Key
		}
		out = append(out, s)
	}
	return out
}

func pkg(name, version string) [3]string {
	return [3]string{"package", "dpkg:" + name, fmt.Sprintf(`{"manager":"dpkg","name":%q,"version":%q,"arch":"amd64"}`, name, version)}
}

func port(proto, addr string, n int, exe string, pid int) [3]string {
	return [3]string{"listening_port", fmt.Sprintf("%s:%s:%d", proto, addr, n),
		fmt.Sprintf(`{"protocol":%q,"family":4,"address":%q,"port":%d,"pid":%d,"process_name":"x","process_exe":%q}`, proto, addr, n, pid, exe)}
}

func unit(name, path, exec, enabled, runtime string) [3]string {
	return [3]string{"systemd_unit", name, fmt.Sprintf(`{"name":%q,"type":"service","path":%q,"enabled_state":%q,"exec_start":%q%s}`, name, path, enabled, exec, runtime)}
}

func user(name string, uid int, shell string) [3]string {
	return [3]string{"user", name, fmt.Sprintf(`{"name":%q,"uid":%d,"gid":%d,"home":"/","shell":%q}`, name, uid, uid, shell)}
}

func container(id, name, image, imageID, extra string) [3]string {
	return [3]string{"container", id, fmt.Sprintf(`{"id":%q,"name":%q,"image":%q,"image_id":%q,"state":"running"%s}`, id, name, image, imageID, extra)}
}

func service(rule, instance, version string, pkgs ...string) [3]string {
	b, _ := json.Marshal(pkgs)
	return [3]string{"discovered_service", rule + ":" + instance, fmt.Sprintf(`{"rule_id":%q,"instance":%q,"version":%q,"pids":[1],"packages":%s}`, rule, instance, version, b)}
}

func TestDiff(t *testing.T) {
	const vendor = "/usr/lib/systemd/system/"
	cases := []struct {
		name     string
		old, new [][3]string
		want     []string
	}{
		{name: "an ordinary hour is no change",
			old: [][3]string{
				{"os", "os", `{"id":"debian","version_id":"12","kernel_release":"6.1","hostname":"a","boot_time":"2026-01-01T00:00:00Z"}`},
				{"hardware", "cpu", `{"vendor":"x","logical_cores":4,"mhz":2100.5}`},
				{"hardware", "memory", `{"total_bytes":100}`},
				{"process", "/usr/bin/find", `{"count":1}`},
				{"kernel_module", "nf_nat", `{"name":"nf_nat","size_bytes":1,"state":"live"}`},
				port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 10),
				unit("nginx.service", vendor+"nginx.service", "/usr/sbin/nginx", "enabled", `,"active_state":"active","restarts":1,"memory_bytes":5,"cpu_usage_ns":9`),
				unit("user@1000.service", vendor+"user@.service", "x", "static", ""),
				unit("run-r1.service", "", "", "transient", ""),
				{"network_interface", "eth0", `{"name":"eth0","mac":"m","mtu":1500,"operstate":"up","addresses":["192.0.2.4/24","2001:db8::a1/64","fe80::1/64"]}`},
				{"network_interface", "veth12ab", `{"name":"veth12ab"}`},
				{"mount", "/run/user/1000", `{"mountpoint":"/run/user/1000","fs_type":"tmpfs"}`},
				{"mount", "/", `{"mountpoint":"/","device":"/dev/sda1","fs_type":"ext4","options":"rw,relatime"}`},
				container("c1", "web", "shop:1", "sha:1", `,"restart_count":0,"health":"healthy"`),
			},
			new: [][3]string{
				{"os", "os", `{"id":"debian","version_id":"12","kernel_release":"6.1","hostname":"a","boot_time":"2026-01-01T00:00:01Z"}`},
				{"hardware", "cpu", `{"vendor":"x","logical_cores":4,"mhz":3400.1}`},
				{"hardware", "memory", `{"total_bytes":90}`},
				{"process", "/usr/bin/sleep", `{"count":1}`},
				{"kernel_module", "nf_nat", `{"name":"nf_nat","size_bytes":2,"state":"live"}`},
				port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 99),
				unit("nginx.service", vendor+"nginx.service", "/usr/sbin/nginx", "enabled", `,"active_state":"failed","restarts":7,"memory_bytes":6,"cpu_usage_ns":10`),
				unit("user@1001.service", vendor+"user@.service", "x", "static", ""),
				unit("run-r2.service", "", "", "transient", ""),
				{"network_interface", "eth0", `{"name":"eth0","mac":"m","mtu":1500,"operstate":"down","addresses":["192.0.2.4/24","2001:db8::b7/64"]}`},
				{"network_interface", "veth99ff", `{"name":"veth99ff"}`},
				{"mount", "/run/user/1001", `{"mountpoint":"/run/user/1001","fs_type":"tmpfs"}`},
				{"mount", "/", `{"mountpoint":"/","device":"/dev/sda1","fs_type":"ext4","options":"rw,relatime,errors=remount-ro"}`},
				container("c2", "web", "shop:1", "sha:1", `,"restart_count":3,"health":"starting"`),
			}, want: []string{}},
		{name: "new port, user and unit",
			old:  [][3]string{port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1)},
			new:  [][3]string{port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1), port("tcp", "0.0.0.0", 4444, "/tmp/x", 2), user("eve", 1005, "/bin/bash"), unit("x.service", "/etc/systemd/system/x.service", "/tmp/x", "enabled", "")},
			want: []string{"added listening_port tcp:0.0.0.0:4444", "added systemd_unit x.service", "added user eve"}},
		{name: "another program on a known port",
			old: [][3]string{port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1)}, new: [][3]string{port("tcp", "0.0.0.0", 22, "/tmp/sshd", 1)},
			want: []string{"changed listening_port tcp:0.0.0.0:22"}},
		{name: "a port whose owner could not be read has not changed",
			old: [][3]string{port("tcp", "0.0.0.0", 22, "/usr/sbin/sshd", 1)}, new: [][3]string{port("tcp", "0.0.0.0", 22, "", 0)}, want: []string{}},
		{name: "a random port moves with a restart, a second one is new",
			old:  [][3]string{port("tcp", "127.0.0.1", 41001, "/usr/bin/containerd", 1), port("udp", "0.0.0.0", 40001, "/usr/sbin/unbound", 2)},
			new:  [][3]string{port("tcp", "127.0.0.1", 35555, "/usr/bin/containerd", 1), port("tcp", "127.0.0.1", 36666, "/usr/bin/containerd", 1), port("udp", "0.0.0.0", 40001, "/usr/sbin/unbound", 2), port("udp", "0.0.0.0", 40002, "/usr/sbin/unbound", 2)},
			want: []string{"added listening_port tcp:127.0.0.1:36666"}},
		{name: "a user that became root", old: [][3]string{user("app", 1001, "/bin/sh")}, new: [][3]string{user("app", 0, "/bin/sh")}, want: []string{"changed user app"}},
		{name: "an upgrade is one row",
			old: [][3]string{pkg("nginx", "1.22-9"), unit("nginx.service", vendor+"nginx.service", "/usr/sbin/nginx -g a", "enabled", ""),
				service("nginx", "/usr/sbin/nginx", "1.22", "nginx")},
			new: [][3]string{pkg("nginx", "1.22-10"), unit("nginx.service", vendor+"nginx.service", "/usr/sbin/nginx -g b", "enabled", ""),
				unit("nginx-debug.service", vendor+"nginx-debug.service", "/usr/sbin/nginx-debug", "disabled", ""), service("nginx", "/usr/sbin/nginx", "1.22.1", "nginx")},
			want: []string{"changed package dpkg:nginx + changed discovered_service nginx:/usr/sbin/nginx + changed systemd_unit nginx.service", "added systemd_unit nginx-debug.service"}},
		{name: "an upgrade does not hide a unit written to /etc, a port or a user",
			old:  [][3]string{pkg("nginx", "1")},
			new:  [][3]string{pkg("nginx", "2"), unit("nginx.service", "/etc/systemd/system/nginx.service", "/usr/sbin/nginx", "enabled", ""), port("tcp", "0.0.0.0", 81, "/usr/sbin/nginx", 3), user("nginx", 0, "/bin/sh")},
			want: []string{"added listening_port tcp:0.0.0.0:81 by dpkg:nginx", "changed package dpkg:nginx", "added systemd_unit nginx.service", "added user nginx"}},
		{name: "a first installation keeps its parts visible",
			new: [][3]string{pkg("postgresql-16", "16.1"), pkg("postgresql-common", "250"), unit("postgresql.service", vendor+"postgresql.service", "/bin/true", "enabled", ""),
				user("postgres", 110, "/bin/bash"), port("tcp", "127.0.0.1", 5432, "/usr/lib/postgresql/16/bin/postgres", 3)},
			want: []string{"added listening_port tcp:127.0.0.1:5432 by dpkg:postgresql-16", "added package dpkg:postgresql-16", "added package dpkg:postgresql-common",
				"added systemd_unit postgresql.service by dpkg:postgresql-common", "added user postgres by dpkg:postgresql-common"}},
		{name: "a point release belongs to base-files",
			old:  [][3]string{pkg("base-files", "12.4"), {"os", "os", `{"id":"debian","pretty_name":"12.4","hostname":"a"}`}},
			new:  [][3]string{pkg("base-files", "12.5"), {"os", "os", `{"id":"debian","pretty_name":"12.5","hostname":"a"}`}},
			want: []string{"changed package dpkg:base-files + changed os os"}},
		{name: "a new host name does not",
			old:  [][3]string{pkg("base-files", "12.4"), {"os", "os", `{"id":"debian","hostname":"a"}`}},
			new:  [][3]string{pkg("base-files", "12.5"), {"os", "os", `{"id":"debian","hostname":"b"}`}},
			want: []string{"changed os os", "changed package dpkg:base-files"}},
		{name: "a redeploy with a new image is one change, one replica more is none",
			old: [][3]string{container("a", "x_1", "shop:1", "sha:1", `,"labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web"}`), container("w1", "w-1", "w:1", "1", `,"labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"worker"}`)},
			new: [][3]string{container("b", "x_1", "shop:2", "sha:2", `,"labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web"}`), container("w1", "w-1", "w:1", "1", `,"labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"worker"}`),
				container("w2", "w-2", "w:1", "1", `,"labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"worker"}`)},
			want: []string{"changed container shop/web"}},
		{name: "autofs takes turns with the disk it mounts",
			old:  [][3]string{{"mount", "/data", `{"mountpoint":"/data","device":"systemd-1","fs_type":"autofs"}`}},
			new:  [][3]string{{"mount", "/data", `{"mountpoint":"/data","device":"/dev/sdb1","fs_type":"ext4","options":"rw"}`}},
			want: []string{}},
		{name: "a restarted service has another instance name",
			old: [][3]string{service("redis", "/usr/bin/redis-server", "7", "redis-server")}, new: [][3]string{service("redis", "package", "7", "redis-server")}, want: []string{}},
		{name: "broken data and unknown categories are left out",
			old: [][3]string{{"user", "a", `{`}}, new: [][3]string{{"cron", "x", `{"a":1}`}}, want: []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := items(c.old, c.new)
			got := Diff(in)
			if s := summary(got); !reflect.DeepEqual(s, c.want) {
				t.Errorf("got  %q\nwant %q", s, c.want)
			}
			slices.Reverse(in)
			if again := Diff(in); !reflect.DeepEqual(got, again) {
				t.Errorf("the order of the input matters:\n%+v\n%+v", got, again)
			}
		})
	}
}

// Only the compared fields are stored: a change lives 90 days, thirteen times as long as the snapshot it came from.
func TestDiffStoresComparedFieldsOnly(t *testing.T) {
	got := Diff(items(nil, [][3]string{container("c", "web", "shop:1", "s", `,"labels":{"token":"hunter2"}`)}))
	if len(got) != 1 || strings.Contains(got[0].New, "hunter2") {
		t.Fatalf("%+v", got)
	}
}

func TestPackageRunsExe(t *testing.T) {
	for _, c := range []struct {
		pkg, exe string
		want     bool
	}{
		{"nginx", "/usr/sbin/nginx", true},
		{"openssh-server", "/usr/sbin/sshd", true},
		{"openssh-client", "/usr/sbin/sshd", false},
		{"openssh", "/usr/sbin/sshd", true},
		{"mysql-server-core-8.0", "/usr/sbin/mysqld", true},
		{"mysql-client-8.0", "/usr/sbin/mysqld", false},
		{"postgresql-16", "/usr/lib/postgresql/16/bin/postgres", true},
		{"postgresql-15", "/usr/lib/postgresql/16/bin/postgres", false},
		{"php8.2-fpm", "/usr/sbin/php-fpm8.2", true},
		{"php8.1-fpm", "/usr/sbin/php-fpm8.2", false},
		{"python2.7", "/usr/bin/python3.11", false},
		{"python3", "/usr/bin/python3.11", true},
		{"libssl3", "/usr/sbin/nginx", false},
		{"nginx", "/usr/local/nginx/sbin/nginx", false},
		{"nginx", "/opt/nginx", false},
		{"nginx", "", false},
	} {
		if got := PackageRunsExe(c.pkg, c.exe); got != c.want {
			t.Errorf("%s %s = %v", c.pkg, c.exe, got)
		}
	}
}
