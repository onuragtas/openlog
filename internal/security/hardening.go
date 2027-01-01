package security

import (
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// The settings by which the sensor measures how hard a host is to break (docs/contracts/security-sensor.md §10, D-186). The sensor sends what it found; the words are here,
// so that the two consoles and every version of the sensor say the same.

// HardeningText describes a setting. Fix is what to write where.
type HardeningText struct {
	Title Text
	Fix   string
}

type hardeningText struct {
	id string
	HardeningText
}

// hardeningTexts are in the order they are shown.
var hardeningTexts = []hardeningText{
	{"firewall", HardeningText{Text{"A firewall is set up on the host", "Sunucuda güvenlik duvarı kurulu"}, "ufw allow ssh && ufw enable"}},
	{"automatic_updates", HardeningText{Text{"Security updates are installed by themselves", "Güvenlik güncellemeleri kendiliğinden kuruluyor"}, "apt install unattended-upgrades && dpkg-reconfigure unattended-upgrades"}},
	{"mandatory_access", HardeningText{Text{"AppArmor or SELinux is on", "AppArmor ya da SELinux açık"}, "systemctl enable --now apparmor"}},
	{"perm_shadow", HardeningText{Text{"Only root can read /etc/shadow", "/etc/shadow dosyasını yalnız root okuyabiliyor"}, "chown root:shadow /etc/shadow && chmod 640 /etc/shadow"}},
	{"perm_gshadow", HardeningText{Text{"Only root can read /etc/gshadow", "/etc/gshadow dosyasını yalnız root okuyabiliyor"}, "chown root:shadow /etc/gshadow && chmod 640 /etc/gshadow"}},
	{"perm_passwd", HardeningText{Text{"Only root can change /etc/passwd", "/etc/passwd dosyasını yalnız root değiştirebiliyor"}, "chown root /etc/passwd && chmod 644 /etc/passwd"}},
	{"perm_group", HardeningText{Text{"Only root can change /etc/group", "/etc/group dosyasını yalnız root değiştirebiliyor"}, "chown root /etc/group && chmod 644 /etc/group"}},
	{"perm_sudoers", HardeningText{Text{"Only root can read /etc/sudoers", "/etc/sudoers dosyasını yalnız root okuyabiliyor"}, "chown root /etc/sudoers && chmod 440 /etc/sudoers"}},
	{"perm_sshd", HardeningText{Text{"Only root can change the configuration of sshd", "sshd ayarını yalnız root değiştirebiliyor"}, "chown root /etc/ssh/sshd_config && chmod 600 /etc/ssh/sshd_config"}},
	{"perm_cron", HardeningText{Text{"Only root can change /etc/crontab", "/etc/crontab dosyasını yalnız root değiştirebiliyor"}, "chown root /etc/crontab && chmod 600 /etc/crontab"}},
	{"ssh_empty_password", HardeningText{Text{"SSH lets nobody in with an empty password", "SSH boş parolayla kimseyi almıyor"}, "sshd_config: PermitEmptyPasswords no"}},
	{"ssh_host_based", HardeningText{Text{"SSH does not trust other hosts", "SSH başka sunuculara güvenmiyor"}, "sshd_config: HostbasedAuthentication no"}},
	{"ssh_user_environment", HardeningText{Text{"Users cannot set variables of their SSH session in a file", "Kullanıcı, SSH oturumunun değişkenlerini dosyadan veremiyor"}, "sshd_config: PermitUserEnvironment no"}},
	{"ssh_forwarding", HardeningText{Text{"SSH does not forward X11", "SSH X11 yönlendirmiyor"}, "sshd_config: X11Forwarding no"}},
	{"aslr", HardeningText{Text{"Addresses in memory are random (ASLR)", "Bellek adresleri rastgele (ASLR)"}, "sysctl: kernel.randomize_va_space=2"}},
	{"ptrace", HardeningText{Text{"Processes cannot look into each other", "Süreçler birbirinin içine bakamıyor"}, "sysctl: kernel.yama.ptrace_scope=1"}},
	{"bpf", HardeningText{Text{"Only root can load eBPF programs", "eBPF programını yalnız root yükleyebiliyor"}, "sysctl: kernel.unprivileged_bpf_disabled=1"}},
	{"protected_links", HardeningText{Text{"Links of other users are not followed in shared directories", "Ortak dizinlerde başkasının linki izlenmiyor"}, "sysctl: fs.protected_hardlinks=1, fs.protected_symlinks=1"}},
	{"suid_dump", HardeningText{Text{"Setuid programs leave no memory dump to everybody", "Setuid programları herkese açık bellek dökümü bırakmıyor"}, "sysctl: fs.suid_dumpable=0"}},
	{"kernel_addresses", HardeningText{Text{"Addresses of the kernel are hidden", "Kernel adresleri gizli"}, "sysctl: kernel.kptr_restrict=1"}},
	{"kernel_log", HardeningText{Text{"Only root can read the kernel's log", "Kernel logunu yalnız root okuyabiliyor"}, "sysctl: kernel.dmesg_restrict=1"}},
	{"source_route", HardeningText{Text{"Packets that choose their own route are refused", "Yolunu kendi seçen paketler reddediliyor"}, "sysctl: net.ipv4.conf.all.accept_source_route=0"}},
	{"redirects", HardeningText{Text{"Nobody on the network can change the host's routes (ICMP redirects)", "Ağdaki biri sunucunun yollarını değiştiremiyor (ICMP redirect)"}, "sysctl: net.ipv4.conf.all.accept_redirects=0"}},
	{"syn_cookies", HardeningText{Text{"A flood of half-open connections does not block the host (SYN cookies)", "Yarım bağlantı seli sunucuyu tıkamıyor (SYN cookies)"}, "sysctl: net.ipv4.tcp_syncookies=1"}},
	{"time", HardeningText{Text{"The clock is kept right", "Saat eşitleniyor"}, "timedatectl set-ntp true"}},
	{"logs_kept", HardeningText{Text{"Logs survive a restart", "Loglar yeniden başlatmada kalıyor"}, "mkdir -p /var/log/journal && systemctl restart systemd-journald"}},
	{"docker_privileges", HardeningText{Text{"Programs in containers cannot gain privileges", "Container'daki programlar yetki kazanamıyor"}, "/etc/docker/daemon.json: \"no-new-privileges\": true"}},
	{"docker_network", HardeningText{Text{"Containers of the default network cannot reach each other", "Varsayılan ağdaki container'lar birbirine ulaşamıyor"}, "/etc/docker/daemon.json: \"icc\": false"}},
	{"docker_users", HardeningText{Text{"root in a container is not root of the host", "Container içindeki root, sunucunun root'u değil"}, "/etc/docker/daemon.json: \"userns-remap\": \"default\""}},
}

// HardeningTextOf returns the words for a setting, and its place in the list. A newer sensor may send one without words; its id is all there is then.
func HardeningTextOf(id string) HardeningText {
	if i := slices.IndexFunc(hardeningTexts, func(t hardeningText) bool { return t.id == id }); i >= 0 {
		return hardeningTexts[i].HardeningText
	}
	return HardeningText{Title: Text{id, id}}
}

// cleanControls keeps what can be stored and sorts it: what is missing first.
func cleanControls(in []sensorevent.HardeningControl) []sensorevent.HardeningControl {
	out := []sensorevent.HardeningControl{}
	for _, c := range in[:min(len(in), 200)] {
		if c.ID = Clean(c.ID, 60); c.ID != "" {
			c.Value = Clean(Mask(c.Value), 200)
			out = append(out, c)
		}
	}
	place := func(id string) int {
		if i := slices.IndexFunc(hardeningTexts, func(t hardeningText) bool { return t.id == id }); i >= 0 {
			return i
		}
		return len(hardeningTexts)
	}
	slices.SortStableFunc(out, func(a, b sensorevent.HardeningControl) int {
		if a.OK != b.OK {
			if a.OK {
				return 1
			}
			return -1
		}
		if d := place(a.ID) - place(b.ID); d != 0 {
			return d
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}
