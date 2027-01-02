package security

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/scantarget"
	"github.com/onuragtas/openlog/internal/store/postgres"
)

// The compliance view (docs/contracts/security.md §11, D-164): which controls of CIS Controls v8 and ISO/IEC 27001:2022 Annex A
// something in openlog watches, and whether it has an open finding.
//
// It is a map and not an assessment. A control asks for processes and proof that no telemetry has, so the best it can say is that
// what openlog watches of a control has no open finding, and it says "not monitored" wherever nothing watches at the moment. The
// numbers identify the controls; the words are openlog's own, because the texts of both documents are copyrighted.

// Text is a text in the languages of the consoles.
type Text struct {
	EN string `json:"en"`
	TR string `json:"tr"`
}

// Status of a control.
const (
	ControlOpen         = "open_findings"
	ControlCovered      = "no_open_findings"
	ControlNotMonitored = "not_monitored"
)

// Why a check does not watch.
const (
	IdleDisabled = "disabled" // switched off
	IdleNoData   = "no_data"  // what it reads does not arrive
	IdleFailing  = "failing"  // it does not run, or runs into errors
	IdleOutdated = "outdated" // it ran, but not recently enough to rely on
)

// Checks that are not detection rules. A rule's check is "rule:" and its id.
const (
	CheckSystemLogs = "system_logs"
	CheckInventory  = "host_inventory"
	CheckHostVulns  = "host_vulnerabilities"
	// CheckExploited is the rule that reads the same data as CheckHostVulns.
	CheckExploited    = "rule:openlog.host-exploited-package"
	CheckAppLibraries = "app_libraries"
	CheckScanNetwork  = "scan_network"
	CheckScanWeb      = "scan_web"
	CheckScanCode     = "scan_code"
	CheckScanImage    = "scan_image"
	rulePrefix        = "rule:openlog."
)

// CheckState is what a check says now.
type CheckState struct {
	ID     string `json:"id"`
	Title  Text   `json:"title"`
	Active bool   `json:"active"`
	// Reason is why it is not active, "" when it is.
	Reason   string `json:"reason"`
	Open     int    `json:"open"`
	Accepted int    `json:"accepted"`
	// Sources are the scanners its open findings are from, which is how a console finds them. Empty for a rule.
	Sources []string `json:"sources,omitempty"`
}

// Control is a control of a framework with the checks that watch a part of it.
type Control struct {
	ID       string       `json:"id"`
	Title    Text         `json:"title"`
	Status   string       `json:"status"`
	Open     int          `json:"open"`
	Accepted int          `json:"accepted"`
	Checks   []CheckState `json:"checks"`
}

// Framework is a list of controls. Total is how many the document has; openlog watches nothing of those that are not listed.
type Framework struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Total    int       `json:"total"`
	Controls []Control `json:"controls"`
}

var checkTitles = map[string]Text{
	CheckSystemLogs:                             {"System logs arrive from hosts", "Sunuculardan sistem logu geliyor"},
	CheckInventory:                              {"Host inventory and its changes", "Sunucu envanteri ve değişiklikleri"},
	CheckHostVulns:                              {"Known vulnerabilities in host packages", "Sunucu paketlerindeki bilinen açıklar"},
	CheckAppLibraries:                           {"Known vulnerabilities in application libraries", "Uygulama kütüphanelerindeki bilinen açıklar"},
	CheckScanNetwork:                            {"Scans of hosts and networks", "Sunucu ve ağ taramaları"},
	CheckScanWeb:                                {"Scans of domains and web pages", "Alan adı ve web taramaları"},
	CheckScanCode:                               {"Scans of repositories", "Repo taramaları"},
	CheckScanImage:                              {"Scans of container images", "Container image taramaları"},
	rulePrefix + "ssh-login-new-source":         {"SSH login from a new address", "Yeni adresten SSH girişi"},
	rulePrefix + "ssh-login-listed":             {"SSH login from a known bad address", "Kötü bilinen adresten SSH girişi"},
	rulePrefix + "ssh-login-tor":                {"SSH login through Tor", "Tor üzerinden SSH girişi"},
	rulePrefix + "sensor-listed-connection":     {"Connection to a known bad address", "Kötü bilinen adrese bağlantı"},
	rulePrefix + "ssh-success-after-failures":   {"SSH login after repeated failures", "Art arda hatadan sonra SSH girişi"},
	rulePrefix + "ssh-password-login":           {"SSH login with a password", "Parolayla SSH girişi"},
	rulePrefix + "sudo-new-user":                {"First use of sudo by a user", "Bir kullanıcının ilk sudo kullanımı"},
	rulePrefix + "sudo-refused":                 {"sudo refused", "Reddedilen sudo"},
	rulePrefix + "su-refused":                   {"su refused several times", "Art arda reddedilen su"},
	rulePrefix + "ssh-guessing-inside":          {"SSH password guessing from inside", "İç ağdan SSH parola denemesi"},
	rulePrefix + "account-created":              {"Account created", "Hesap açıldı"},
	rulePrefix + "account-root-id":              {"Second account with root's id", "root kimlikli ikinci hesap"},
	rulePrefix + "privileged-group":             {"Member added to a privileged group", "Yetkili gruba üye eklendi"},
	rulePrefix + "password-changed":             {"Password changed", "Parola değişti"},
	rulePrefix + "log-tampering":                {"System log cleared or turned off", "Sistem logu silindi ya da kapatıldı"},
	rulePrefix + "journal-reset":                {"Journal rotated on request or replaced", "Journal istekle döndürüldü ya da değişti"},
	rulePrefix + "suspicious-command":           {"Suspicious command", "Şüpheli komut"},
	rulePrefix + "sensor-sshd-config":           {"SSH server configuration changed", "SSH sunucusunun ayarı değişti"},
	rulePrefix + "sensor-pam":                   {"Sign-in modules (PAM) changed", "Oturum açma modülleri (PAM) değişti"},
	rulePrefix + "sensor-sudoers":               {"sudo rules changed", "sudo kuralları değişti"},
	rulePrefix + "sensor-cron":                  {"Scheduled job changed", "Zamanlanmış iş değişti"},
	rulePrefix + "sensor-systemd-unit":          {"Service unit changed", "Servis birimi değişti"},
	rulePrefix + "sensor-preload":               {"Library preloaded into every program", "Her programa yüklenen kütüphane"},
	rulePrefix + "sensor-ssh-key":               {"SSH key added or changed", "SSH anahtarı eklendi ya da değişti"},
	rulePrefix + "sensor-setuid-file":           {"New setuid program", "Yeni setuid programı"},
	rulePrefix + "sensor-setuid-run":            {"Unknown setuid program was run", "Bilinmeyen setuid programı çalıştı"},
	rulePrefix + "sensor-privilege-gain":        {"Process became root", "Süreç root oldu"},
	rulePrefix + "sensor-fileless":              {"Program without a file", "Diskte dosyası olmayan program"},
	rulePrefix + "sensor-temp-program":          {"Program run from a temporary directory", "Geçici dizinden çalışan program"},
	rulePrefix + "sensor-reverse-shell":         {"Reverse shell", "Ters kabuk bağlantısı"},
	rulePrefix + "sensor-shell-connection":      {"Shell connected to the internet", "Kabuk internete bağlandı"},
	rulePrefix + "sensor-suspicious-command":    {"Suspicious command seen by the sensor", "Sensörün gördüğü şüpheli komut"},
	rulePrefix + "sensor-outbound":              {"Connection not on the allowlist", "İzin listesinde olmayan bağlantı"},
	rulePrefix + "sensor-silent":                {"Security sensor stopped reporting", "Güvenlik sensöründen veri gelmiyor"},
	rulePrefix + "sensor-degraded":              {"Security sensor sees only a part", "Güvenlik sensörü eksik görüyor"},
	rulePrefix + "sensor-events-lost":           {"Security sensor lost events", "Güvenlik sensörü olay kaybetti"},
	rulePrefix + "host-silent":                  {"Host stopped reporting", "Sunucu veri göndermeyi bıraktı"},
	rulePrefix + "host-identity-mismatch":       {"Data that does not come from the host it names", "Adını taşıdığı sunucudan gelmeyen veri"},
	rulePrefix + "host-exploited-package":       {"Package with a vulnerability that attackers use", "Saldırganların kullandığı açığı olan paket"},
	rulePrefix + "machine-new":                  {"New machine on the network", "Ağda yeni makine"},
	rulePrefix + "host-key-pending":             {"New host key waits for approval", "Yeni sunucu anahtarı onay bekliyor"},
	rulePrefix + "posture-database-exposed":     {"Database open to the network without a password", "Veritabanı ağa parolasız açık"},
	rulePrefix + "posture-ssh-root":             {"root may log in over SSH", "root SSH ile girebiliyor"},
	rulePrefix + "posture-ssh-password":         {"SSH accepts passwords", "SSH parola kabul ediyor"},
	rulePrefix + "posture-ssh-partly":           {"SSH is more open for some connections", "SSH bazı bağlantılara daha açık"},
	rulePrefix + "posture-sudo-nopasswd":        {"root without a password through sudo", "sudo ile parolasız root"},
	rulePrefix + "posture-secret-arguments":     {"Secret in the arguments of a program", "Programın argümanlarında sır var"},
	rulePrefix + "posture-package-file":         {"System program is not the one its package installed", "Sistem programı paketinin kurduğu dosya değil"},
	rulePrefix + "posture-pam-unowned":          {"Sign-in module no package installed", "Hiçbir paketin kurmadığı oturum açma modülü"},
	rulePrefix + "posture-kernel-module":        {"Kernel module from outside", "Dışarıdan gelen kernel modülü"},
	rulePrefix + "posture-kernel-hidden":        {"Trace of a kernel module that is not to be seen", "Görünmeyen bir kernel modülünün izi"},
	rulePrefix + "posture-container-code":       {"Code written into a running container", "Çalışan container'a kod yazıldı"},
	rulePrefix + "posture-webshell":             {"Web shell", "Webshell"},
	rulePrefix + "posture-backup-failed":        {"Backup fails", "Yedek alınamıyor"},
	rulePrefix + "posture-backup-stale":         {"Backups stopped", "Yedekler durdu"},
	rulePrefix + "posture-backup-readable":      {"Backups everybody can read", "Yedekleri herkes okuyabiliyor"},
	rulePrefix + "posture-backup-missing":       {"Database without a backup", "Yedeği olmayan veritabanı"},
	rulePrefix + "build-reports-stopped":        {"Builds that the CI reports", "CI'ın bildirdiği derlemeler"},
	rulePrefix + "installation-backup-untested": {"Restore test of openlog's own backup", "openlog'un kendi yedeğinin geri yükleme denemesi"},
	rulePrefix + "installation-backup-exposed":  {"Encryption of openlog's own backup", "openlog'un kendi yedeğinin şifrelenmesi"},
	rulePrefix + "posture-service-restarts":     {"Service that keeps restarting", "Sürekli yeniden başlayan servis"},
	rulePrefix + "posture-reboot":               {"Updates wait for a restart", "Güncellemeler yeniden başlatmayı bekliyor"},
	rulePrefix + "posture-decoy-missing":        {"Decoy file is gone", "Yem dosya yok"},
	rulePrefix + "posture-decoy-read":           {"Decoy file was opened", "Yem dosya açıldı"},

	// What the sensor sees of accounts, programs, services and containers (D-186).
	rulePrefix + "sensor-account-file":         {"Accounts changed by hand", "Hesaplar elle değişti"},
	rulePrefix + "sensor-account-group":        {"Member added to a privileged group by hand", "Yetkili gruba elle üye eklendi"},
	rulePrefix + "sensor-account-shell":        {"System account got a shell by hand", "Sistem hesabına elle kabuk verildi"},
	rulePrefix + "sensor-profile":              {"Login or boot script changed", "Giriş ya da açılış betiği değişti"},
	rulePrefix + "sensor-watched-file":         {"Watched file changed", "İzlenen dosya değişti"},
	rulePrefix + "sensor-program-system":       {"Program without a package in a system directory", "Sistem dizininde paketsiz program"},
	rulePrefix + "sensor-program-local":        {"New program in /usr/local", "/usr/local altında yeni program"},
	rulePrefix + "sensor-program-baseline":     {"Programs without a package from before", "Önceden kalan paketsiz programlar"},
	rulePrefix + "posture-service-control":     {"Service gives control to everybody", "Servis herkese denetim veriyor"},
	rulePrefix + "posture-service-open":        {"Service answers everybody", "Servis herkese cevap veriyor"},
	rulePrefix + "posture-database-reachable":  {"Database open to the network", "Veritabanı ağa açık"},
	rulePrefix + "posture-container-escape":    {"Container that leads to the host", "Host'a yol açan container"},
	rulePrefix + "posture-container-wide":      {"Container shares parts of the host", "Sunucuyu paylaşan container"},
	rulePrefix + "posture-account-root":        {"Second root account", "İkinci root hesabı"},
	rulePrefix + "posture-account-no-password": {"Account without a password", "Parolasız hesap"},
	rulePrefix + "posture-preload-file":        {"Library in every program", "Her programda bir kütüphane"},
	rulePrefix + "posture-pam-exec":            {"Program runs at every sign-in", "Her girişte çalışan program"},
	rulePrefix + "posture-preload-env":         {"Library pushed into a running program", "Çalışan programa sokulan kütüphane"},
	rulePrefix + "posture-backup-local":        {"Backups stay on the host", "Yedekler sunucuda kalıyor"},
	rulePrefix + "posture-hardening":           {"Protection of the system weakened", "Sistemin koruması zayıflatılmış"},
	rulePrefix + "posture-guarded-read":        {"Secret file read by another program", "Gizli dosyayı başka bir program okudu"},
	rulePrefix + "sensor-log-shrunk":           {"Log made shorter", "Log kısaltıldı"},
	rulePrefix + "sensor-module-loaded":        {"Kernel module loaded from outside", "Dışarıdan kernel modülü yüklendi"},
	rulePrefix + "sensor-inbound":              {"Direct connection from the internet", "İnternetten doğrudan bağlantı"},
	rulePrefix + "host-os-ending":              {"Security updates end soon", "Güvenlik güncellemeleri yakında bitiyor"},

	rulePrefix + "host-os-unsupported":       {"Operating system without security updates", "Güvenlik güncellemesi almayan işletim sistemi"},
	rulePrefix + "host-os-extended":          {"Operating system with paid updates only", "Yalnız ücretli güncelleme alan işletim sistemi"},
	rulePrefix + "dmarc-unauthorized-source": {"Unknown sender uses a domain", "Bilinmeyen gönderici alan adını kullanıyor"},
	rulePrefix + "dmarc-ready-for-reject":    {"DMARC policy can be stricter", "DMARC politikası sıkılaştırılabilir"},
	rulePrefix + "dmarc-mailbox-unreadable":  {"Mailbox with DMARC reports", "DMARC raporlarının posta kutusu"},
	rulePrefix + "program-unknown-origin":    {"Program that no build produced", "Hiçbir build'den çıkmamış program"},
	rulePrefix + "image-unknown-origin":      {"Container image that no build produced", "Hiçbir build'den çıkmamış container image"},
	rulePrefix + "program-changed":           {"Program changed without a build", "Build olmadan değişen program"},
	rulePrefix + "signin-failures":           {"Many failed sign-ins to openlog", "openlog'a çok sayıda başarısız giriş"},
	rulePrefix + "signin-after-failures":     {"Sign-in to openlog after many failures", "Çok sayıda başarısız denemeden sonra openlog'a giriş"},
	rulePrefix + "signin-code-failures":      {"Wrong second factor for openlog", "openlog girişinde yanlış ikinci adım"},
	rulePrefix + "database-write":            {"Sensitive database table written by somebody else", "Hassas veritabanı tablosuna başkası yazdı"},
	rulePrefix + "database-change":           {"Database schema or privileges changed", "Veritabanı şeması ya da yetkileri değişti"},
	rulePrefix + "database-client":           {"Unexpected database client", "Beklenmeyen veritabanı istemcisi"},
	rulePrefix + "database-decoy":            {"Database decoy touched", "Veritabanındaki yeme dokunuldu"},
	rulePrefix + "database-audit-changed":    {"Audit settings of a database changed", "Veritabanının denetim ayarı değişti"},
	rulePrefix + "database-audit-off":        {"Database audit is off", "Veritabanı denetimi kapalı"},
	rulePrefix + "database-audit-setup":      {"Database watch is not complete", "Veritabanı izlemesi eksik"},
	rulePrefix + "database-audit-silent":     {"Database log went silent", "Veritabanı logu sustu"},
	rulePrefix + "check-failed":              {"Custom check does not run", "Özel kontrol çalışmıyor"},
	rulePrefix + "check-silent":              {"Custom check went silent", "Özel kontrol sustu"},
	rulePrefix + "sensor-web-account-shell":  {"Web server account started a shell", "Web sunucusu hesabı kabuk başlattı"},
	rulePrefix + "sensor-database-shell":     {"Database server started a shell", "Veritabanı sunucusu kabuk başlattı"},
	rulePrefix + "sensor-log-tampering":      {"Log deleted or agent stopped by a program", "Bir program logu sildi ya da agentı durdurdu"},
	rulePrefix + "sensor-crypto-miner":       {"Crypto miner", "Kripto madenci"},
	rulePrefix + "sensor-service-download":   {"Download by a service", "Bir servisin indirmesi"},
	rulePrefix + "sensor-ptrace":             {"Process attached to another one", "Bir süreç başka birine bağlandı"},
	rulePrefix + "sensor-new-program":        {"First program of a person", "Bir kişinin ilk kez çalıştırdığı program"},
	rulePrefix + "sensor-ci-account-command": {"CI account outside its workspace", "Çalışma alanının dışındaki CI hesabı"},
	rulePrefix + "sensor-defences-off":       {"Firewall or access control turned off", "Güvenlik duvarı ya da erişim denetimi kapatıldı"},
	rulePrefix + "sensor-history-cleared":    {"Shell history cleared", "Kabuk geçmişi silindi"},
	rulePrefix + "account-shell":             {"Closed account was given a shell", "Kapalı hesaba kabuk verildi"},
	rulePrefix + "account-changed":           {"Account deleted, unlocked or changed", "Hesap silindi, açıldı ya da değişti"},
	rulePrefix + "ssh-decoy-account":         {"Decoy SSH account tried", "Yem SSH hesabı denendi"},
	rulePrefix + "host-no-system-log":        {"No system log arrives", "Sistem logu gelmiyor"},
	rulePrefix + "journal-lost":              {"Journal entries disappeared", "Journal kayıtları yok oldu"},
	rulePrefix + "host-new-port":             {"New listening port", "Yeni dinleyen port"},
	rulePrefix + "no-security-channel":       {"Nobody is told about security findings", "Güvenlik bulgularını kimse duymuyor"},
	rulePrefix + "signin-many-accounts":      {"One address tries many openlog accounts", "Tek adresten çok sayıda openlog hesabı deneniyor"},
}

type controlSpec struct {
	id     string
	title  Text
	checks []string
}

func rules(names ...string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = rulePrefix + n
	}
	return out
}

type frameworkSpec struct {
	id, name string
	total    int
	controls []controlSpec
}

var frameworks = []frameworkSpec{
	{"cis-v8", "CIS Controls v8", 153, []controlSpec{
		{"1.1", Text{"Know every server", "Her sunucuyu bil"}, append([]string{CheckInventory}, rules("machine-new")...)},
		{"2.1", Text{"Know the installed software", "Kurulu yazılımı bil"}, []string{CheckInventory}},
		{"3.14", Text{"Log access to sensitive data", "Hassas veriye erişimi logla"}, rules("database-write", "database-decoy", "database-audit-off", "database-audit-setup")},
		{"2.2", Text{"Only supported software runs", "Yalnız desteklenen yazılım çalışıyor"}, rules("host-os-unsupported", "host-os-extended")},
		{"4.1", Text{"Servers are set up securely", "Sunucular güvenli kuruluyor"}, rules("sensor-inbound", "posture-hardening", "posture-container-wide", "posture-container-escape", "posture-database-reachable", "posture-service-open", "posture-service-control", "host-new-port", "sensor-defences-off", "posture-database-exposed", "posture-ssh-root", "posture-ssh-password", "posture-ssh-partly", "posture-sudo-nopasswd", "posture-secret-arguments", "posture-service-restarts")},
		{"2.5", Text{"Only software that is allowed runs", "Yalnız izin verilen yazılım çalışıyor"}, rules("program-unknown-origin", "image-unknown-origin", "program-changed")},
		{"5.1", Text{"Know every account", "Her hesabı bil"}, rules("account-changed", "account-shell", "account-created")},
		{"5.4", Text{"Keep admin rights to few, separate accounts", "Yönetici yetkisini az ve ayrı hesapta tut"}, rules("posture-account-no-password", "posture-account-root", "sensor-account-shell", "sensor-account-group", "sensor-account-file", "account-shell", "account-root-id", "privileged-group", "sudo-new-user", "sudo-refused", "su-refused", "sensor-sudoers", "sensor-setuid-file", "sensor-privilege-gain", "posture-sudo-nopasswd", "posture-ssh-root")},
		{"6.4", Text{"Remote access needs more than a password", "Uzaktan erişim paroladan fazlasını ister"}, rules("ssh-password-login", "posture-ssh-password", "posture-ssh-partly")},
		{"7.5", Text{"Scan internal systems for vulnerabilities", "İç sistemlerde açık tara"}, []string{CheckHostVulns, CheckScanNetwork, CheckScanImage}},
		{"7.6", Text{"Scan what the internet can reach", "İnternetten erişilebileni tara"}, []string{CheckScanWeb}},
		{"7.7", Text{"Fix the vulnerabilities that were found", "Bulunan açıkları kapat"}, append([]string{CheckHostVulns, CheckAppLibraries, CheckScanNetwork, CheckScanWeb, CheckScanImage}, rules("host-os-ending", "host-exploited-package", "posture-reboot", "host-os-unsupported", "host-os-extended")...)},
		{"8.2", Text{"Logging is on and stays on", "Loglama açık ve açık kalıyor"}, append([]string{CheckSystemLogs}, rules("journal-lost", "host-no-system-log", "sensor-log-tampering", "log-tampering", "journal-reset", "sensor-silent", "sensor-degraded", "sensor-events-lost", "host-silent", "host-identity-mismatch",
			"database-audit-off", "database-audit-changed", "database-audit-silent", "check-failed", "check-silent")...)},
		{"8.9", Text{"Logs are kept in one place", "Loglar tek yerde toplanıyor"}, []string{CheckSystemLogs}},
		{"8.11", Text{"Logs are reviewed", "Loglar inceleniyor"}, rules("no-security-channel", "journal-lost", "host-no-system-log", "ssh-decoy-account", "sensor-log-tampering", "ssh-login-new-source", "ssh-login-listed", "ssh-login-tor", "ssh-success-after-failures", "ssh-guessing-inside", "sudo-refused", "su-refused", "suspicious-command", "log-tampering")},
		{"9.5", Text{"Protect your domains against forged e-mail", "Alan adlarını sahte e-postaya karşı koru"}, rules("dmarc-unauthorized-source", "dmarc-ready-for-reject", "dmarc-mailbox-unreadable")},
		{"11.2", Text{"Backups run by themselves", "Yedekler kendiliğinden alınıyor"}, rules("posture-backup-local", "posture-backup-failed", "posture-backup-stale", "posture-backup-missing")},
		{"11.3", Text{"Backups are protected", "Yedekler korunuyor"}, rules("posture-backup-local", "posture-backup-readable", "installation-backup-exposed")},
		{"11.5", Text{"A restore is tested", "Geri yükleme deneniyor"}, rules("installation-backup-untested")},
		{"13.2", Text{"Detect intrusions on servers", "Sunuculardaki sızmayı tespit et"}, rules("sensor-ptrace", "sensor-new-program", "sensor-ci-account-command", "sensor-inbound", "sensor-module-loaded", "sensor-log-shrunk", "posture-guarded-read", "posture-preload-env", "posture-pam-exec", "posture-preload-file", "sensor-program-baseline", "sensor-program-local", "sensor-program-system", "sensor-watched-file", "sensor-profile", "sensor-account-file", "host-new-port", "ssh-decoy-account", "sensor-history-cleared", "sensor-defences-off", "sensor-service-download", "sensor-crypto-miner", "sensor-database-shell", "sensor-web-account-shell", "ssh-login-new-source", "ssh-login-listed", "ssh-login-tor", "ssh-success-after-failures", "ssh-guessing-inside", "suspicious-command", "sensor-reverse-shell", "sensor-shell-connection", "sensor-suspicious-command", "sensor-fileless", "sensor-temp-program", "sensor-preload", "sensor-setuid-run", "sensor-privilege-gain", "sensor-outbound", "sensor-listed-connection", "sensor-ssh-key", "sensor-sshd-config", "sensor-pam", "sensor-sudoers", "sensor-cron", "sensor-systemd-unit", "sensor-setuid-file", "posture-package-file", "posture-pam-unowned", "posture-kernel-module", "posture-kernel-hidden", "posture-container-code", "posture-webshell", "posture-decoy-read", "posture-decoy-missing")},
		{"16.4", Text{"Know the third-party code in applications", "Uygulamalardaki üçüncü taraf kodu bil"}, []string{CheckAppLibraries}},
		{"16.5", Text{"Keep third-party code up to date", "Üçüncü taraf kodu güncel tut"}, []string{CheckAppLibraries}},
		{"16.12", Text{"Check source code for flaws", "Kaynak kodda hata ara"}, []string{CheckScanCode}},
	}},
	{"iso-27001-2022", "ISO/IEC 27001:2022 Annex A", 93, []controlSpec{
		{"A.5.9", Text{"Know the assets", "Varlıkları bil"}, append([]string{CheckInventory}, rules("machine-new")...)},
		{"A.5.14", Text{"Protect information that is sent", "Gönderilen bilgiyi koru"}, rules("dmarc-unauthorized-source", "dmarc-ready-for-reject", "dmarc-mailbox-unreadable")},
		{"A.5.16", Text{"Manage identities", "Kimlikleri yönet"}, rules("sensor-account-file", "account-changed", "account-shell", "account-created", "account-root-id", "host-key-pending", "host-identity-mismatch")},
		{"A.5.17", Text{"Protect passwords and keys", "Parola ve anahtarları koru"}, rules("sensor-ptrace", "posture-guarded-read", "posture-account-no-password", "password-changed", "ssh-password-login", "sensor-ssh-key", "posture-secret-arguments", "posture-ssh-password")},
		{"A.5.18", Text{"Give and review access rights", "Erişim yetkisini ver ve gözden geçir"}, rules("privileged-group")},
		{"A.8.2", Text{"Limit privileged access", "Ayrıcalıklı erişimi sınırla"}, rules("posture-account-root", "posture-container-escape", "sensor-account-shell", "sensor-account-group", "sensor-account-file", "account-shell", "account-root-id", "privileged-group", "sudo-new-user", "sudo-refused", "su-refused", "sensor-sudoers", "sensor-setuid-file", "sensor-setuid-run", "sensor-privilege-gain", "database-change", "posture-sudo-nopasswd", "posture-ssh-root")},
		{"A.8.5", Text{"Sign in securely", "Güvenli oturum aç"}, rules("posture-pam-exec", "posture-service-open", "posture-service-control", "ssh-decoy-account", "ssh-login-new-source", "ssh-login-listed", "ssh-login-tor", "ssh-success-after-failures", "ssh-guessing-inside", "ssh-password-login", "signin-failures", "signin-after-failures", "signin-code-failures", "signin-many-accounts", "posture-ssh-password", "posture-ssh-partly", "posture-database-exposed")},
		{"A.8.7", Text{"Protect against malware", "Zararlı yazılıma karşı koru"}, rules("sensor-ptrace", "sensor-module-loaded", "posture-preload-env", "posture-preload-file", "sensor-program-baseline", "sensor-program-local", "sensor-program-system", "sensor-crypto-miner", "sensor-web-account-shell", "suspicious-command", "sensor-suspicious-command", "sensor-fileless", "sensor-temp-program", "sensor-preload", "posture-webshell", "posture-container-code", "posture-package-file", "posture-pam-unowned", "posture-kernel-module", "posture-kernel-hidden")},
		{"A.8.8", Text{"Manage technical vulnerabilities", "Teknik açıkları yönet"}, append([]string{CheckHostVulns, CheckAppLibraries, CheckScanNetwork, CheckScanWeb, CheckScanImage}, rules("host-os-ending", "host-exploited-package", "posture-reboot", "host-os-unsupported", "host-os-extended")...)},
		{"A.8.9", Text{"Control configuration", "Yapılandırmayı denetle"}, append([]string{CheckInventory}, rules("posture-hardening", "posture-container-wide", "posture-container-escape", "posture-database-reachable", "posture-service-control", "sensor-watched-file", "sensor-profile", "host-new-port", "sensor-defences-off", "sensor-sshd-config", "sensor-pam", "sensor-sudoers", "sensor-cron", "sensor-systemd-unit", "sensor-preload", "posture-database-exposed", "posture-ssh-root", "posture-ssh-partly", "posture-service-restarts")...)},
		{"A.8.13", Text{"Make and check backups", "Yedek al ve kontrol et"}, rules("posture-backup-local", "posture-backup-failed", "posture-backup-stale", "posture-backup-missing", "posture-backup-readable", "installation-backup-untested", "installation-backup-exposed")},
		{"A.8.15", Text{"Keep logs and protect them", "Log tut ve koru"}, append([]string{CheckSystemLogs}, rules("sensor-log-shrunk", "journal-lost", "host-no-system-log", "sensor-log-tampering", "log-tampering", "journal-reset", "sensor-silent", "sensor-degraded", "sensor-events-lost", "host-silent", "host-identity-mismatch",
			"database-audit-off", "database-audit-changed", "database-audit-silent", "check-failed", "check-silent")...)},
		{"A.8.16", Text{"Watch for unusual activity", "Olağan dışı etkinliği izle"}, rules("sensor-ptrace", "sensor-new-program", "sensor-ci-account-command", "no-security-channel", "host-new-port", "ssh-decoy-account", "sensor-history-cleared", "sensor-service-download", "sensor-database-shell", "sensor-web-account-shell", "ssh-login-new-source", "ssh-login-listed", "ssh-login-tor", "ssh-success-after-failures", "ssh-guessing-inside", "sudo-new-user", "sudo-refused", "su-refused", "suspicious-command", "sensor-reverse-shell", "sensor-shell-connection", "sensor-suspicious-command", "sensor-fileless", "sensor-temp-program", "sensor-preload", "sensor-setuid-run", "sensor-privilege-gain", "sensor-outbound", "sensor-listed-connection", "sensor-ssh-key",
			"database-write", "database-change", "database-client", "database-decoy", "database-audit-setup", "posture-decoy-read", "posture-webshell", "posture-container-code")},
		{"A.8.19", Text{"Control software on live systems", "Canlı sistemdeki yazılımı denetle"}, append([]string{CheckInventory}, rules("sensor-program-system", "program-unknown-origin", "image-unknown-origin", "program-changed", "build-reports-stopped")...)},
		{"A.8.28", Text{"Write code securely", "Güvenli kod yaz"}, []string{CheckScanCode}},
		{"A.8.29", Text{"Test security before a release", "Güvenliği yayından önce test et"}, []string{CheckScanCode}},
	}},
}

// Compliance puts the state of the checks into the controls. A check without a state watches nothing.
func Compliance(states map[string]CheckState) []Framework {
	all := append(slices.Clone(frameworks), frameworkSpec{"kvkk", "KVKK", kvkkTotal, kvkkControls()}) // compliance_kvkk.go
	out := make([]Framework, 0, len(all))
	for _, f := range all {
		fw := Framework{ID: f.id, Name: f.name, Total: f.total, Controls: make([]Control, 0, len(f.controls))}
		for _, spec := range f.controls {
			c := Control{ID: spec.id, Title: spec.title, Status: ControlNotMonitored, Checks: make([]CheckState, 0, len(spec.checks))}
			for _, id := range spec.checks {
				st, ok := states[id]
				if !ok {
					st.Reason = IdleNoData
				}
				st.ID, st.Title = id, checkTitles[id]
				if st.Active {
					st.Reason = ""
					c.Status = ControlCovered
				}
				c.Open, c.Accepted = c.Open+st.Open, c.Accepted+st.Accepted
				c.Checks = append(c.Checks, st)
			}
			// What was found stays open when the check that found it stops.
			if c.Open > 0 {
				c.Status = ControlOpen
			}
			fw.Controls = append(fw.Controls, c)
		}
		out = append(out, fw)
	}
	return out
}

const (
	// rulesFresh is how long ago the rules may have been evaluated.
	rulesFresh = time.Hour
	// scanFresh is how old the last complete run of a scanner may be that does not announce its next one.
	scanFresh = 35 * 24 * time.Hour
)

// scanCheck says what a scope is, by its prefix and else by what the scanner is known for; "" when neither tells.
func scanCheck(scanner, scope string) string {
	// These look at mail and certificate records, at the settings of an account, and at who is on a network: none is a scan of a web
	// service, of code, or for vulnerabilities.
	if scanner == ScannerName(scantarget.ScanDomain) || scanner == ScannerName(scantarget.ScanDiscovery) || scanner == ScannerName(scantarget.ScanGitHub) {
		return ""
	}
	kind, _, _ := strings.Cut(strings.ToLower(scope), ":")
	switch kind {
	case "host", "network", "ip", "cidr":
		return CheckScanNetwork
	case "domain", "url", "web":
		return CheckScanWeb
	case "repository", "repo":
		return CheckScanCode
	case "image", "container":
		return CheckScanImage
	}
	switch scanner {
	case "openvas", "nessus", "nmap":
		return CheckScanNetwork
	case "nuclei", "zap":
		return CheckScanWeb
	case "semgrep", "codeql", "gosec", "gitleaks", "trufflehog":
		return CheckScanCode
	case "trivy", "grype":
		return CheckScanImage
	}
	return ""
}

// ComplianceStates reads what the rules and the scanners say; systemLogs tells whether hosts sent their system log lately. unmapped counts
// the open findings that belong to no check: of an organization's own rules, and of scans that openlog cannot place.
func (s *Store) ComplianceStates(ctx context.Context, orgID string, systemLogs bool) (states map[string]CheckState, unmapped int, err error) {
	now := s.clock()
	states = map[string]CheckState{}
	list, err := s.ListRules(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	streams, err := s.Streams(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	running := slices.ContainsFunc(streams, func(x StreamStatus) bool {
		return x.Stream == "builtin" && x.LastError == "" && x.LastRunAt != nil && now.Sub(*x.LastRunAt) < rulesFresh
	})
	// The rules of the sensor watch only where one reports, and only what it can see there; those of the host keys need a host that has one.
	var files, processes, connections, attach, sessions, sensor, keys, posture bool
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(bool_or((status->>'files')::boolean), false), coalesce(bool_or((status->>'processes')::boolean), false),
			coalesce(bool_or((status->>'connections')::boolean), false), coalesce(bool_or((status->>'attach')::boolean), false), coalesce(bool_or((status->>'sessions')::boolean), false), count(*) > 0,
			EXISTS (SELECT 1 FROM host_identities i WHERE i.org_id = $1 AND i.status = 'active'),
			EXISTS (SELECT 1 FROM security_posture p WHERE p.org_id = $1 AND p.complete_at > $3)
		FROM security_sensors WHERE org_id = $1 AND last_contact_at > $2`, orgID, now.Add(-sensorSilentAfter), now.Add(-24*time.Hour)).
		Scan(&files, &processes, &connections, &attach, &sessions, &sensor, &keys, &posture); err != nil {
		return nil, 0, err
	}
	// Database rules watch while a database watch is on, and what custom checks say about themselves while there is one.
	var watches, checks bool
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(bool_or(type = 'database_watch'), false), count(*) > 0 FROM security_checks
		WHERE org_id = $1 AND enabled`, orgID).Scan(&watches, &checks); err != nil {
		return nil, 0, err
	}
	users, err := s.decoyUsers(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	decoys := len(users) > 0
	var ports bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_port_hosts WHERE org_id = $1 AND snapshot_at > $2)`, orgID, now.Add(-24*time.Hour)).Scan(&ports); err != nil {
		return nil, 0, err
	}
	discovery, err := s.Discovery(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	var reports, origin bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_dmarc_reports WHERE org_id = $1 AND end_at > $2),
			EXISTS (SELECT 1 FROM security_origin_settings x WHERE x.org_id = $1 AND x.state = 'on')
			AND EXISTS (SELECT 1 FROM security_origin_hosts h WHERE h.org_id = $1 AND h.reported_at > $3)`, orgID, now.Add(-dmarcFresh), now.Add(-originFresh)).
		Scan(&reports, &origin); err != nil {
		return nil, 0, err
	}
	var owner installationOwner
	if _, _, err := postgres.GetSystemState(ctx, s.pool, installationKey, &owner); err != nil {
		return nil, 0, err
	}
	outside, err := s.outsideData(ctx, orgID, now)
	if err != nil {
		return nil, 0, err
	}
	hasData := func(r RuleView) bool {
		name, category := strings.TrimPrefix(r.ID, "openlog."), ""
		if r.Rule != nil {
			category = r.Rule.Category
		}
		switch {
		case name == "no-security-channel":
			return keys
		case name == "host-new-port":
			return ports
		case name == "host-no-system-log":
			return sensor
		case name == "ssh-decoy-account":
			return decoys && systemLogs
		case name == ruleMachineNew:
			return discovery.Observers > 0
		case category == CategorySignIn:
			return true // openlog counts its own sign-ins
		case category == CategoryInstallation:
			return owner.OrgID == orgID
		case strings.HasPrefix(name, "database-"):
			return watches
		case category == CategoryCheckState:
			return checks
		case category == CategoryDMARC:
			return reports
		case category == CategoryOrigin:
			return origin
		case category == CategoryScanChange, category == CategoryExposure, category == CategoryImage, strings.HasPrefix(name, "app-"):
			return outside(name, category)
		case category == CategoryFile:
			return files
		case category == CategoryPosture:
			return sensor && posture
		case category == CategoryAttach:
			return attach
		case r.ID == RuleNewProgram, name == "sensor-ci-account-command": // older sensors do not say who started a program, and where
			return processes && sessions
		case category == CategoryProcess:
			return processes
		case category == CategoryConnection:
			return connections
		case strings.HasPrefix(name, "sensor-"):
			return sensor
		case strings.HasPrefix(name, "host-"):
			return keys
		}
		return systemLogs
	}
	for _, r := range list {
		if !r.Builtin {
			continue
		}
		st := CheckState{}
		switch {
		case !r.Enabled, r.ID == "openlog."+ruleMachineNew && !discovery.AlertNew: // it has a switch of its own
			st.Reason = IdleDisabled
		case r.Error != "" || !running:
			st.Reason = IdleFailing
		case !hasData(r):
			st.Reason = IdleNoData
		default:
			st.Active = true
		}
		states["rule:"+r.ID] = st
	}

	scopes, err := s.ScanScopes(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	for _, x := range scopes {
		id := scanCheck(x.Scanner, x.Scope)
		if id == "" {
			continue
		}
		st, seen := states[id]
		// One scope that is scanned is enough to watch; the page of the scans names the others.
		if x.LastCompleteAt != nil && !x.Overdue && x.LastStatus == "complete" && (now.Sub(*x.LastCompleteAt) < scanFresh || (x.NextDueAt != nil && x.NextDueAt.After(now))) {
			st.Active = true
		} else if !seen {
			st.Reason = IdleOutdated
		}
		states[id] = st
	}

	rows, err := s.pool.Query(ctx, `SELECT f.source, f.rule_id, f.scope, count(*) FILTER (WHERE `+statusExpr+` IN ('open', 'acknowledged')),
			count(*) FILTER (WHERE `+statusExpr+` = 'accepted')
		FROM security_findings f WHERE f.org_id = $1 AND f.status <> 'resolved' GROUP BY 1, 2, 3`, orgID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var source, rule, scope string
		var open, accepted int
		if err := rows.Scan(&source, &rule, &scope, &open, &accepted); err != nil {
			return nil, 0, err
		}
		id := "rule:" + rule
		if source != SourceRules {
			id = scanCheck(source, scope)
		}
		if _, known := checkTitles[id]; !known {
			unmapped += open
			continue
		}
		st, ok := states[id]
		if !ok {
			st.Reason = IdleNoData
		}
		st.Open, st.Accepted = st.Open+open, st.Accepted+accepted
		if open > 0 && source != SourceRules && !slices.Contains(st.Sources, source) {
			st.Sources = append(st.Sources, source)
			slices.Sort(st.Sources)
		}
		states[id] = st
	}
	return states, unmapped, rows.Err()
}
