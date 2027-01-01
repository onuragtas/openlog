package posture

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Settings that make a host harder to break, after the benchmarks of the Center for Internet Security. Most are advice and only count towards the score of the host: an
// ordinary installation does not have them all. Those in weakened are right on an ordinary installation, so somebody changed them, and that is one finding for the host.

// weakened are the controls of which a failed one is reported.
var weakened = []string{"aslr", "source_route", "protected_links", "suid_dump", "perm_shadow", "perm_gshadow", "perm_passwd", "perm_group", "perm_sudoers", "perm_sshd", "perm_cron",
	"ssh_empty_password", "ssh_host_based", "ssh_user_environment"}

// hardening compares the settings. What cannot be read on a host is left out and does not count as failed.
func (h *Host) hardening(ctx context.Context, r *result) error {
	set := func(id string, ok bool, format string, args ...any) {
		r.controls = append(r.controls, sensorevent.HardeningControl{ID: id, OK: ok, Value: clean(fmt.Sprintf(format, args...), 100)})
	}
	sysctl := func(id, name string, good ...string) {
		if v, err := h.read("/proc/sys/" + name); err == nil {
			v = strings.Join(strings.Fields(v), " ")
			set(id, slices.Contains(good, v), "%s", v)
		}
	}
	sysctl("aslr", "kernel/randomize_va_space", "2")
	sysctl("ptrace", "kernel/yama/ptrace_scope", "1", "2", "3")
	sysctl("bpf", "kernel/unprivileged_bpf_disabled", "1", "2")
	sysctl("kernel_addresses", "kernel/kptr_restrict", "1", "2")
	sysctl("kernel_log", "kernel/dmesg_restrict", "1")
	sysctl("suid_dump", "fs/suid_dumpable", "0", "2")
	sysctl("source_route", "net/ipv4/conf/all/accept_source_route", "0")
	sysctl("redirects", "net/ipv4/conf/all/accept_redirects", "0")
	sysctl("syn_cookies", "net/ipv4/tcp_syncookies", "1")
	hard, err1 := h.read("/proc/sys/fs/protected_hardlinks")
	soft, err2 := h.read("/proc/sys/fs/protected_symlinks")
	if err1 == nil && err2 == nil {
		hard, soft = strings.TrimSpace(hard), strings.TrimSpace(soft)
		set("protected_links", hard == "1" && soft == "1", "hard %s, symbolic %s", hard, soft)
	}

	for _, f := range []struct {
		id, path string
		// most is the widest mode that is right.
		most fs.FileMode
	}{{"perm_shadow", "/etc/shadow", 0o640}, {"perm_gshadow", "/etc/gshadow", 0o640}, {"perm_passwd", "/etc/passwd", 0o644}, {"perm_group", "/etc/group", 0o644},
		{"perm_sudoers", "/etc/sudoers", 0o440}, {"perm_sshd", "/etc/ssh/sshd_config", 0o644}, {"perm_cron", "/etc/crontab", 0o644}} {
		fi, ok := (&files.Collector{Root: h.Root}).Unread(f.path)
		if !ok || !fi.Mode().IsRegular() {
			continue
		}
		owner := uint32(0)
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && h.Root == "" {
			owner = st.Uid
		}
		most := f.most
		if f.id == "perm_sudoers" { // visudo leaves 440; the owner may write anyway
			most = 0o640
		}
		set(f.id, owner == 0 && fi.Mode().Perm()&^most == 0, "mode %o, owner %d", fi.Mode().Perm(), owner)
	}

	c, err := h.sshd()
	if err != nil {
		return err
	}
	if c != nil {
		option := func(id, key, bad string) {
			v := ""
			for _, l := range c.lines { // in a block too: it opens the door for some
				if l.key == key {
					if x := first(l.args); v == "" || x == bad {
						v = x
					}
				}
			}
			set(id, v != bad, "%s", orDefault(v, "not set"))
		}
		option("ssh_empty_password", "permitemptypasswords", "yes")
		option("ssh_host_based", "hostbasedauthentication", "yes")
		option("ssh_user_environment", "permituserenvironment", "yes")
		option("ssh_forwarding", "x11forwarding", "yes")
	}

	firewall := h.firewall()
	set("firewall", firewall != "", "%s", orDefault(firewall, "none is set up on the host"))
	if v, err := h.read("/sys/module/apparmor/parameters/enabled"); err == nil {
		set("mandatory_access", strings.TrimSpace(v) == "Y", "AppArmor %s", strings.TrimSpace(v))
	} else if v, err := h.read("/sys/fs/selinux/enforce"); err == nil {
		set("mandatory_access", strings.TrimSpace(v) == "1", "SELinux enforce %s", strings.TrimSpace(v))
	} else if h.exists("/etc/selinux/config") {
		set("mandatory_access", false, "SELinux is off")
	}
	if on, known := h.automaticUpdates(ctx); known {
		set("automatic_updates", on, "%s", map[bool]string{true: "on", false: "off"}[on])
	}
	if active, err := h.active(ctx, "systemd-timesyncd.service", "chrony.service", "chronyd.service", "ntp.service", "ntpsec.service", "ntpd.service", "openntpd.service"); err == nil {
		set("time", active != "", "%s", orDefault(active, "nothing keeps the clock"))
	}
	if h.exists("/run/systemd/system") {
		set("logs_kept", h.exists("/var/log/journal") || h.exists("/usr/sbin/rsyslogd") || h.exists("/usr/sbin/syslog-ng"), "%s",
			map[bool]string{true: "on the disk", false: "only until the next start"}[h.exists("/var/log/journal") || h.exists("/usr/sbin/rsyslogd") || h.exists("/usr/sbin/syslog-ng")])
	}
	if h.exists(path.Join(h.dockerRoot(), "containers")) {
		var d struct {
			NoNewPrivileges bool   `json:"no-new-privileges"`
			ICC             *bool  `json:"icc"`
			Userns          string `json:"userns-remap"`
		}
		if s, err := h.read("/etc/docker/daemon.json"); err == nil {
			_ = json.Unmarshal([]byte(s), &d)
		}
		set("docker_privileges", d.NoNewPrivileges, "no-new-privileges %t", d.NoNewPrivileges)
		set("docker_network", d.ICC != nil && !*d.ICC, "icc %t", d.ICC == nil || *d.ICC)
		set("docker_users", d.Userns != "", "userns-remap %s", orDefault(d.Userns, "not set"))
	}

	var wrong []string
	for _, c := range r.controls {
		if !c.OK && slices.Contains(weakened, c.ID) {
			wrong = append(wrong, c.ID+" ("+c.Value+")")
		}
	}
	if len(wrong) > 0 {
		r.add(sensorevent.StateHardening, "host", "", "%s", strings.Join(wrong, ", "))
	}
	return nil
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

var (
	inputHook  = regexp.MustCompile(`(?m)^[^#\n]*\bhook\s+input\b`)
	inputRules = regexp.MustCompile(`(?m)^(?:-A INPUT\b|:INPUT (?:DROP|REJECT)\b)`)
)

// firewall names what filters connections to this host, as far as its configuration says. The rules themselves are only shown to who may change them.
func (h *Host) firewall() string {
	if s, err := h.read("/etc/ufw/ufw.conf"); err == nil && regexp.MustCompile(`(?m)^ENABLED=yes\b`).MatchString(s) {
		return "ufw"
	}
	on := func(unit string) bool {
		found, _ := filepath.Glob(h.abs("/etc/systemd/system/*.wants/" + unit))
		return len(found) > 0
	}
	if on("firewalld.service") {
		return "firewalld"
	}
	for _, f := range []string{"/etc/nftables.conf", "/etc/sysconfig/nftables.conf"} {
		if s, err := h.read(f); err == nil && on("nftables.service") && inputHook.MatchString(s) {
			return "nftables"
		}
	}
	for _, f := range []string{"/etc/iptables/rules.v4", "/etc/sysconfig/iptables"} {
		if s, err := h.read(f); err == nil && inputRules.MatchString(s) {
			return "iptables"
		}
	}
	if h.exists("/etc/csf/csf.conf") && !h.exists("/etc/csf/csf.disable") {
		return "csf"
	}
	return ""
}

var autoUpgrade = regexp.MustCompile(`(?m)^\s*APT::Periodic::Unattended-Upgrade\s+"([^"]*)"`)

// automaticUpdates reports whether security updates are installed by themselves; known is false where there is no such thing to look at.
func (h *Host) automaticUpdates(ctx context.Context) (on, known bool) {
	if h.exists("/etc/apt") {
		found, _ := filepath.Glob(h.abs("/etc/apt/apt.conf.d/*"))
		slices.Sort(found)
		value := ""
		for _, f := range found {
			if b, err := readPlain(f, maxConfig); err == nil {
				if m := autoUpgrade.FindAllSubmatch(b, -1); m != nil {
					value = string(m[len(m)-1][1]) // the last one counts
				}
			}
		}
		return value != "" && value != "0" && h.exists("/usr/bin/unattended-upgrade"), true
	}
	if h.exists("/etc/dnf") || h.exists("/etc/yum.conf") {
		active, err := h.active(ctx, "dnf-automatic-install.timer", "dnf-automatic.timer", "dnf5-automatic.timer", "yum-cron.service")
		return active != "", err == nil
	}
	return false, false
}

// active names the first of the units that runs.
func (h *Host) active(ctx context.Context, names ...string) (string, error) {
	for _, n := range names {
		list, err := h.units(ctx, n, "ActiveState")
		if err != nil {
			return "", err
		}
		for _, u := range list {
			if u["ActiveState"] == "active" {
				return n, nil
			}
		}
	}
	return "", nil
}
