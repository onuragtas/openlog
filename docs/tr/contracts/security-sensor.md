# Sözleşme: Güvenlik sensörü (D-163)

`openlog-security-agent` (`agents/security`, Apache-2.0) Linux sunucular için isteğe bağlı bir programdır. Kimin içeri girebileceğini belirleyen dosyalardan hangilerinin değiştiğini, hangi programların
başlatıldığını ve hangi bağlantıların açıldığını bildirir. Karşılaştıran, kuralları uygulayan ve [bulgu](security.md) açan openlog'dur. Kurulumu [rehberdedir](../guide/security-sensor.md).

Bu dosya `openlog.security.*` olayları, `security_sensors`, `security_sensor_streams`, `security_file_*`, `security_outbound_*`,
`ingest_liveness` (`0115_security_sensor.sql`), `security_posture` (`0130_security_posture.sql`, `0158_security_host_watch.sql`), `0163_security_outbound_udp.sql` ve `security_events` (`0107_security_sensor.sql`) tabloları ile `/api/v1/security/sensors`, `/events`, `/inbound` ve
`/outbound` API'si için bağlayıcıdır. Agent ve backend olay tiplerini paylaşır: `libs/release/sensorevent` Go paketi.

## 1. Ne içindir, ne değildir {#_1-what-it-is-for-and-what-it-is-not}

- **Yalnız okur.** Port dinlemez, komut almaz, hiçbir şeyi engellemez. openlog ona bir şey yaptıramaz.
- **İçerik göndermez:** dosyanın hash'ini, sahibini ve iznini, SSH anahtarının parmak izini ve seçeneklerini, sunucunun ayarlarında neyin yanlış olduğunu (§10) gönderir. Komut satırları sunucuda, infra agent ile aynı kodla (`libs/release/mask`) maskelenir; bu kod sırrın biçimini arar,
  sıradan bir kelimeye benzeyeni bulamaz.
- Dinlenen portların, hesapların ve paketlerin listesi infra agent'tan gelir ([envanter değişiklikleri](api.md)). Sensör hesaplar hakkında yalnız kimin root olabileceğini belirleyen şeyleri bildirir (§4).
- Yalnız Linux. Aynı sunucuda `openlog-infra-agent` gerekir; onun host id'sini, anahtarını, lisans anahtarını ve endpoint'ini kullanır.

## 2. Yetkiler {#_2-privileges}

Kendi kullanıcısı (`openlog-security`), kendi systemd birimi ve dört yetkisi vardır, çünkü infra agent'ın sandbox'ı bu işi yasaklar ve bunun için gevşetilmez (D-148):

| Yetki | Neden |
|---|---|
| `CAP_DAC_READ_SEARCH` | Sahibi kim olursa olsun `sudoers`, crontab ve `authorized_keys` okumak; infra agent'ın anahtarı |
| `CAP_SYS_PTRACE` | Başka kullanıcının sürecinin hangi programı çalıştırdığı ve girişinin ağ bağlantısı olup olmadığı |
| `CAP_BPF`, `CAP_PERFMON` | §5'teki programları yüklemek |

Kendi state dizini dışında her şey salt okunur bağlanır; sandbox `/etc/shadow` ve `/etc/gshadow` yerine okunabilir bir şey koymaz, program da bu dosyaları açmaz (§4); systemd destekliyorsa (249 ve sonrası) port açması reddedilir. Ele geçirilmesi **zararsız değildir**: onu kontrol eden, sunucunun geri kalan her
dosyasını okuyabilir. Başlattığı programlar (`rpm`, `systemctl show`) bu yetkilerin hiçbirini almaz.

`PrivateTmp` bilerek kapalıdır: setuid'li shell kopyası sunucunun `/tmp` ve `/dev/shm` dizinlerine konur.

## 3. Olaylar ve teslimat {#_3-events-and-delivery}

Olaylar `POST /v1/logs` ile giden OTLP log kayıtlarıdır; `event.name` `openlog.security.<tür>`, ayrıca `openlog.security.event_id` ve gövdede JSON olarak olayın kendisi.

| Tür | Ne zaman |
|---|---|
| `status` | 60 saniyede bir ve sensörle ilgili bir şey değişince: sürüm, neyi izlediği, kaybolan olaylar, kuyruk, CPU ve bellek. Kuyruğu beklemez |
| `files` | başlangıçta ve 6 saatte bir her kategorinin tam raporu; değişiklikler hemen |
| `process`, `connection`, `datagram` | `datagram`, UDP üzerinden bir `connection`'dır (`protocol` değeri `udp`; yoksa TCP). Eşit olanların ilki hemen; sonraki 5 dakikadakiler `count` ile tek olay |
| `attach` | bir süreç başka birine bağlandı ya da belleğine erişti (§5). Üstteki satır gibi birleştirilir |
| `posture` | §10'daki bir denetimin sonucu: değişince ve 6 saatte bir |
| `decoy` | bir yem dosya açıldı (§10); dosya başına dakikada en çok bir |
| `notice` | sensörün kendisinin değerlendirebildiği bir olay: korunan bir dosya açıldı, bir log küçüldü, dışarıdan bir kernel modülü yüklendi (§10) |
| `inbound` | internetten kimin bağlandığı; program ve port başına 5 dakikada bir toplanmış (§5) |
| `evidence` | kritik bir anda sunucunun hâli (§11) |
| `programs` | host'un servislerinin hangi programları çalıştırdığı ve hash'leri ([program-origin.md](/tr/contracts/program-origin) §3): değişince ve her saat |

**Her istek** [host-identity.md](host-identity.md) §2'deki gibi host'un anahtarıyla **imzalanır**. Ingest bu olayları her modda yalnız kimliği kanıtlanmış host'tan alır: imzasızlar
`403` ile reddedilir, neden `Openlog-Host-Identity-Refused` header'ındadır. Host kimliği `off` ise neden `identity_off` olur; sensör olaylarını saklar ve yeniden dener. Processor kanıtı bir kez daha kontrol eder ve böyle bir olayı asla log satırına çevirmez.

**Yolda bir şey kaybolmaz.** Olaylar gönderilmeden önce diske yazılıp sync edilir (`/var/lib/openlog-security-agent/queue`, 64 MiB), ingest `200` dönünce silinir; ingest bunu Kafka aldıktan sonra döner.
Olay ile disk arasında en fazla bir saniye kadar vardır. Kuyruk dolunca önce en eski süreç ve bağlantı olayları, en son dosya raporları bırakılır; bırakılan sayılır, bildirilir ve
`openlog.sensor-events-lost` bulgusudur.

## 4. Dosyalar {#_4-files}

| Kategori | Okunan |
|---|---|
| `sshd` | `/etc/ssh/sshd_config`, `sshd_config.d`, `sshrc` |
| `pam` | `/etc/pam.conf`, `/etc/pam.d`, PAM modülleri |
| `sudoers` | `/etc/sudoers`, `sudoers.d`, `sudo.conf`, `doas.conf` |
| `cron` | `/etc/crontab`, `anacrontab`, `/etc/cron.*`, `/var/spool/cron` |
| `systemd` | `/etc`, `/usr/lib` ve `/usr/local/lib` altındaki birim ve generator'lar, kullanıcı birimleri. `/run` hariç: her açılışta yeniden yazılır |
| `preload` | `/etc/ld.so.preload`, `ld.so.conf`, `ld.so.conf.d` |
| `authorized_keys` | her kullanıcınınki ve `AuthorizedKeysFile` nereyi gösteriyorsa |
| `suid` | setuid ya da setgid bitli programlar |
| `accounts` | `/etc/passwd` ve `/etc/group`: adlar, kimlikler, giriş kabuğu olup olmadığı, parola alanının boş olup olmadığı ve üyeleri root olabilen grupların üyeleri. `/etc/shadow` ve `/etc/gshadow` için sahip, izin ve yazılmış olduğu |
| `profile` | `/etc/profile`, `profile.d`, bash, zsh ve csh'nin `/etc` altındaki ve root'un başlangıç dosyaları, `/etc/environment`, `rc.local`, `init.d`, `update-motd.d` |
| `watched` | `OPENLOG_SECURITY_WATCH` içindeki dosya ve dizinler (§8) |
| `programs` | `/usr/bin`, `/usr/sbin`, `/usr/local/bin`, `/usr/local/sbin` (ve `/bin`, `/sbin`) altında hiçbir paketin olmayan programlar |

- **Doğru olan, her şeyi yeniden okumaktır.** Her dosya dakikada bir (setuid programlar 30 saniyede bir) yeniden okunup hash'lenir; zaman ve boyuta güvenilmez. Değişiklik bildirimi (inotify) yalnız bir sonraki
  taramayı öne alır; kaçırılan bildirim değişikliği geciktirir, kaybettirmez.
- **Karşılaştıran openlog'dur, host değil.** Her host'un dosyaları hakkında bildiğini saklar. Sensörün hafızası silinirse sensör tam rapor gönderir ve farklı olan her şey raporlanır.
- **İlk tam rapor temeldir**, ne kadar şüpheli olursa olsun bulgu açmaz. Sensörü güvendiğiniz bir sunucuya kurun.
- **Setuid programlar** 30 saniyede bir program dizinlerinde ve `/tmp`, `/var/tmp`, `/dev/shm`, `/opt`, `/srv`, `/var/www`, `/root`, `/home` altında (bu sırayla 30 000 girdi), saatte bir bütün yerel
  dosya sistemlerinde aranır: bu gezi sensörün geri kalanının bütçeden bıraktığı kadarını, bir CPU'nun en fazla %0,7'sini kullanır, yani milyonlarca dosyası olan host'ta uzun
  sürer; yalnızca başlangıç durumu için gereken ilki tek seferde ve yaklaşık %8 ile biter. Arada başka yerde oluşturulan, çalıştırıldığı anda bildirilir (`openlog.sensor-setuid-run`). Container dosya sistemleri ve `nosuid` bağlananlar dışarıdadır.
- **Paketin getirdiği bulgu değildir.** İçeriği `dpkg` ya da `rpm` kaydıyla aynı olan dosya sessizce saklanır. `rpm` sahip ve izni de kaydeder. `dpkg` kaydetmez: orada setuid biti ancak kurulumdan
  sonraki iki dakika içinde konduysa paketten sayılır; shell, yorumlayıcı ve benzeri araçlarda hiçbir zaman sayılmaz. Açılmış bir servis, gösterdiği birim kadar güvenilirdir. Paket yöneticisi çalışırken açıklayamadığı değişiklik
  en fazla 3 dakika bekletilir, çünkü veritabanı dosyalardan sonra yazılır.

- **Hesapları kim değiştirdi.** Parola hash'leri sunucudan çıkmaz, çünkü sensör onları hiç okumaz: `/etc/shadow` için process 1'in gördüğü inode'a bakar. Önceki 10 dakikada sunucuda hesap araçlarından (`useradd`, `usermod`, `passwd`, `gpasswd`, `vipw`, `systemd-sysusers`…) hiçbiri başlatılmadıysa
  değişiklik elle yapılmıştır (`vipw` için 2 saat). Sensör başlarken olan değişiklik `unknown` sayılır ve yalnız gruplar için bildirilir. Bu yüzden bir hesabın parolasının **`/etc/shadow` içinde** boş olduğu bilinmez; yalnız `/etc/passwd` içindeki boş alan bilinir.
- **Paketsiz programlar.** İlk bakışta orada olanlar, bir kez bakılmak üzere, listesiyle birlikte düşük önemde tek bulgudur: `openlog.sensor-program-baseline`. Yenileri bulgudur. Yalnız değişen bulgu değildir: `/usr/local/bin` altında bir sürüm bunu yapar. `update-alternatives` linkleri ve paketteki bir programa
  giden linkler dışarıda bırakılır. `dpkg` ya da `rpm` yoksa hiçbir şey bildirilmez. Dosyanın hash'i her dakika değil, inode'u değişince yeniden alınır; `watched` için de öyledir. İkisine 30 saniyede bir bakılır.

Göremedikleri: `packages` denetiminin (§10) kapsamadığı bir paketin değiştirilen programı; iki tarama arasında bildirim düşmeden yapılıp geri alınan değişiklik; paket veritabanını da değiştirip kendi dosyasını paketten gelmiş gösteren root.

## 5. Süreçler ve bağlantılar {#_5-processes-and-connections}

`sched_process_exec` ve `inet_sock_set_state` tracepoint'lerindeki eBPF programları, başlatılan her programı ve dışarı açılan her TCP bağlantı denemesini bildirir; `udp_sendmsg` noktasındakiler giden UDP'yi bildirir. Bu programlar clang olmadan Go içinde yazılır; kernel yapılarını, çalışan kernel'in
kendi tip tanımından alınan konumlarda okurlar.

**Neden audit değil eBPF:** audit'in makine başına tek kural kümesi ve tek okuyucusu vardır. Kendi kurallarımız, zaten kurulu bir `auditd`'nin ne kaydettiğini değiştirirdi; execve kuralı ise her sürecin her sistem çağrısına maliyet ekler. Sensör
audit kurallarını okumaz ve değiştirmez; `auditd` çalışsa da çalışmasa da aynı davranır.

- BTF'li (`/sys/kernel/btf/vmlinux`), lockdown'sız kernel 5.8 ya da yenisi gerekir. Yoksa dosyalar yine izlenir ve sensör nedeniyle birlikte kısıtlı görünür (`openlog.sensor-degraded`).
- Süreç için: program, maskeli komut satırı, üst süreç, kullanıcı, oturumu kimin açtığı, setuid biti, dosyasının olup olmadığı, giriş ya da çıkışının ağa bağlı olup olmadığı, yolu yokken root olup olmadığı, container içinde olup olmadığı, hangi dizinde başlatıldığı (komut satırı gibi maskeli, en çok 512 bayt) ve bir oturumdaysa onu neyin başlattığı: bir kişi, bir cron işi ya da paket yöneticisi.
  Sonuncusu, üst süreçlerinde yukarı çıkarken ilk rastlanandır: `sshd`, `login` ya da `tmux`; `cron` ya da `systemd`; `apt`, `dpkg` ya da `dnf`. Yol kopuksa boştur.
- Bir milisaniye kadar yaşayan süreç, kernel'in söylediğiyle bildirilir; üst sürecinin yolu, soketleri ve dizini eksik olabilir.
- Bir script'in `Image` değeri, kernel'in gördüğü gibi, yorumlayıcısıdır; script'in kendisi komut satırındadır.
- Sunucunun kendisine açılan bağlantılar dışarıdadır.
- **Giden UDP**, bir datagram gönderilmek üzere verildiğinde bildirilir, yalnız `connect()` için asla: Go ve glibc, bir adın bütün adreslerinin 53. ya da 9. portuna sırf yolu öğrenmek için UDP soketi bağlar ve kapatır. Multicast ve broadcast dışarıdadır.
  Neyin bildirildiğini kernel hatırlar; sonraki her datagram orada bir map'e tek bakış, sensörde ise hiçbir şey tutar. Hâlâ kullanılan hedef bir saat sonra yeniden bildirilir; bu yüzden `count`, datagram sayısı değildir.
  - **Cevap, bağlantı değildir.** Programın kendi seçtiği bir porta (DNS, NTP, oyun sunucusu) datagram gelirse, aynı sürecin o adres ve porta gönderdikleri cevaptır ve bildirilmez.
  - **Kernel'ler.** BTF izlemesiyle (`fentry`: amd64'te 5.8'den, arm64'te yaklaşık 6.4'ten itibaren) anlatıldığı gibidir. Diğerlerinde gönderileni bir kprobe görür, alınanı kimse görmez; bu yüzden programın kendi seçtiği porttan giden UDP dışarıda kalır ve durum bunu söyler
    (`udp_reason`). İkisi de çalışmazsa durumda `udp` yoktur, nedeni yazar; TCP sürer ve sensör kısıtlı sayılmaz.
  - **Görülmeyenler:** kendi seçtiği portta dışarıdan bir adresin önce konuştuğu ve verisini oraya gönderen program; bir sürecin 5 dakikada 60'tan sonraki yeni hedefleri; ham soketler ve paketi kernel'i atlayarak yazan programlar. Sensör başladığında cevap vermekte olan ya da
    sorulduğundan başka bir süreçten veya porttan cevap veren sunucu (TFTP) bir kez bildirilebilir.
- **Başka bir sürece bağlanmak** (`PTRACE_ATTACH`, `PTRACE_SEIZE`, `process_vm_readv`, `process_vm_writev`), kernel'in buna karar verdiği yerde, `security_ptrace_access_check` noktasında görülür ve izin verildiyse bildirilir. Kernel içindeki program şunları kendisi dışarıda bırakır: dört kuşak altına kadar kendi başlattığını
  izleyen süreç (`strace prog`, `gdb prog`), `ps` gibi yalnız `/proc` okuyanlar ve bellek değil açık bir dosya alan `pidfd_getfd`. Aynı iki süreç bir saat sonra yeniden bildirilir. `/proc` okumak, bakış başına yaklaşık 0,07 µs daha pahalı olur.
  - **Kernel'ler.** `fexit` ile anlatıldığı gibidir. Diğerlerinde bir kprobe soruyu görür, cevabı görmez; bu yüzden reddedilen denemeler de bildirilir ve durum bunu söyler (`attach_reason`). İkisi de çalışmazsa durumda `attach` yoktur, nedeni yazar; gerisi sürer ve sensör kısıtlı sayılmaz.
  - **Görülmeyenler:** `/proc/PID/mem`'i dosya olarak okumak (kernel bunu `/proc`'un zararsız dosyalarından ayırmaz); baştan bir izleyicinin altında başlatılan program; root'un kernel'e yaptıkları.
- **İnternetten gelen bağlantılar**, TCP bağlantısı kabul edildiğinde kernel içinde adres ve porta göre sayılır; hiçbir pakete ve içeriğe bakılmaz. 5 dakikada bir, her program ve port için en çok 500 adresli (IPv6'da /64) tek olay olur. Daha fazlaysa en seyrek gelenler tutulur: proxy sürekli gelir, etrafından
  dolaşan gelmez. Kernel'de iki bakış (20 saniye) arasında 8192 adres ve port çifti için yer vardır. Özel adresler dışarıda bırakılır. Container için port, içerideki porttur.
- **Kernel modülleri:** imzasız ya da kernel'in parçası olmayan modül, bir paket ya da paketten DKMS getirmediyse yüklendiği anda bildirilir.
- **Korunan dosyalar** (§8) `security_file_open` noktasında izlenir. Bu program yalnız dosya yazıldığında yüklenir. Kernel izin vermiyorsa (6.0 öncesi arm64) yalnız komut satırında dosyanın adı geçen programlar fark edilir.
- **Programın sorduğu alan adı bildirilmez.** Kernel adı yalnız DNS sorgusunun paketinde ya da belleğinde görür; bu başkasının içeriğidir. Çözücünün kendi kaydı (`resolvectl monitor`, systemd-resolved önbelleği) yalnız root'a açıktır ve sensör root değildir.

**Bütçe.** Bir CPU'nun %2'si (bir dakikalık ortalama) ve 100 MB altı. Aşınca önce aynı programın komut satırlarını ayırmayı bırakır, eBPF programlarını ise ancak sınırın iki katını ya da belleği aşınca 5 dakika kapatır: az bir aşım körleşmek için sebep değildir. Dosyalardan hiçbir zaman vazgeçmez. İkisi de
`openlog.sensor-degraded` bulgusudur. Dakikada en fazla 1200 farklı olay gönderilir, kalanı sayılır (`shed`) ve aynı bulguyu açar, çünkü gürültüye saklanan biri olabilir. En çok şey söyleyen olaylar (§6: dosyasız, ağdan girişli, root olan, setuid) hiç atılmaz.

## 6. openlog bunlarla ne yapar {#_6-what-openlog-does-with-it}

`openlog-alert` bir organizasyonun olaylarını 10 saniyede bir, **saklandıkları** zamana göre okur; kuyrukta günlerce bekleyen olay da diğerleri gibi bulunur. İki kez okumak bir şeyi değiştirmez. Metrik: `openlog_security_sensor_runs_total`.

Kurallar `logsource.category` taşıyan [Sigma kurallarıdır](security.md#_4-rules):

| Kategori | Alanlar |
|---|---|
| `process_creation` | `Image`, `CommandLine`, `ParentImage`, `User`, `LogonUser`, `Tool` (`shell`, `interpreter`, `download`), `Root`, `Setuid`, `SetuidKnown`, `Deleted`, `Socket`, `Gained`, `Container`, `CurrentDirectory`, `StartedBy` (`person`, `job`, `package`; oturum yoksa ya da bilinmiyorsa boş), `NewProgram`, `BuildAccount` (hesabın ait olduğu CI), `OutsideWorkspace` |
| `network_connection` | `Image`, `User`, `DestinationIp`, `DestinationPort`, `Protocol` (`tcp`, `udp`), `DestinationService` (`443`, `443/udp`), `DestinationScope` (`internal`, `external`), `Destination`, `Tool`, `Container`, `Allowed`, `Listed` (herkese açık bir listedeki adres için `c2`, `hijacked`, `tor`; [security.md](/tr/contracts/security) §13) |
| `file_event` | `TargetFilename`, `FileCategory`, `Change` (`added`, `modified`, `removed`, `key_added`, `key_changed`, `key_removed`, `account_shell`, `account_group`, `baseline`, `many`), `Detail` (`account_group` için grup), `Package`, `Owner`, `Mode`, `User`, `Account`, `Tool` (`accounts` için: çalışan araç, `none` ya da `unknown`) |
| `process_access` | `SourceImage`, `TargetImage`, `SourceUser`, `TargetUser`, `LogonUser`, `CommandLine`, `SameImage`, `SameUser`, `SameSession`, `Container`, `TargetContainer`; yalnız yerleşik kurallar |
| `inbound_connection` | `Image`, `Port`, `Container`; yalnız yerleşik kurallar |
| `host_state` | `State`, `Reason`, `Detail`; yalnız yerleşik kurallar |
| `posture` | `Check`, `State`, `Object`, `Reason`; yalnız yerleşik kurallar (§10) |

Kendi `network_connection` kurallarınız UDP'yi yalnız `Protocol` alanına bakarsa görür; diğerleri eskisi gibi TCP demektir.

Evet ve hayır `'true'` ve `'false'` yazılır. `extract`, `learn` ve `correlate` yoktur, 4 karakterlik metin şartı aranmaz, örnekler `event: {Image: /bin/sh, …}` biçimindedir.

| Yerleşik kural | ATT&CK | Önem |
|---|---|---|
| `openlog.sensor-ssh-key` anahtar eklendi ya da seçenekleri değişti | T1098.004 | yüksek |
| `openlog.sensor-sudoers`, `openlog.sensor-sshd-config` | T1548.003, T1556 | yüksek |
| `openlog.sensor-pam` | T1556.003 | kritik |
| `openlog.sensor-cron`, `openlog.sensor-systemd-unit` | T1053.003, T1543.002 | yüksek |
| `openlog.sensor-preload` | T1574.006 | kritik |
| `openlog.sensor-setuid-file`, `openlog.sensor-setuid-run` | T1548.001 | kritik |
| `openlog.sensor-reverse-shell` girişi ağ bağlantısı olan shell | T1059.004 | kritik |
| `openlog.sensor-suspicious-command` | T1059.004, T1105, T1027 | kritik |
| `openlog.sensor-web-account-shell` web sunucusunun hesabı, oturum olmadan kabuk, indirme aracı ya da yorumlayıcı başlattı | T1505.003, T1059.004 | kritik |
| `openlog.sensor-database-shell` veritabanı sunucusunun kendisi kabuk başlattı | T1059.004, T1190 | kritik |
| `openlog.sensor-log-tampering` bir program sistem logunu siliyor ya da loglamayı veya bir agent'ı durduruyor; kimin çalıştırdığı fark etmez | T1070.002, T1562.001 | kritik |
| `openlog.sensor-crypto-miner` kripto madenci | T1496 | kritik |
| `openlog.sensor-defences-off` güvenlik duvarı, SELinux ya da AppArmor kapatıldı | T1562.004 | yüksek |
| `openlog.sensor-history-cleared` kabuk geçmişi silindi ya da kapatıldı | T1070.003 | yüksek |
| `openlog.sensor-service-download` bir kişi ya da cron değil, bir servis sunucuda curl, wget ya da netcat başlatıyor | T1105 | orta |
| `openlog.sensor-ptrace` bir program, kendisinin başlatmadığı bir sürece bağlandı | T1003.007, T1055.008 | yüksek |
| `openlog.sensor-ci-account-command` bir CI'ın hesabı çalışma alanının dışında curl, wget, netcat, Python, Perl ya da etkileşimli kabuk çalıştırıyor | T1059.004, T1105, T1677 | yüksek |
| `openlog.sensor-new-program` biri bu sunucuda hiç çalıştırmadığı bir program çalıştırdı | T1078, T1059 | düşük |
| `openlog.sensor-fileless` dosyası olmayan program | T1620 | kritik |
| `openlog.sensor-privilege-gain` sudo, su ya da setuid olmadan root | T1068 | kritik |
| `openlog.sensor-temp-program` `/tmp`, `/dev/shm` içinden program | T1059, T1036.005 | orta |
| `openlog.sensor-shell-connection` shell'in kendisi internete bağlanıyor | T1059.004, T1095 | kritik |
| `openlog.sensor-outbound` izin listesinde yok ve öğrenilmemiş | T1071, T1041 | yüksek |
| `openlog.sensor-listed-connection` zararlı yazılım yöneten bir sunucuya ya da suç ağına bağlantı (ikincisinde UDP üzerinden DNS sayılmaz: çözümleyici, sorması istenene sorar) | T1071 | kritik |
| `openlog.sensor-account-file` hesaplar elle yazıldı | T1136.001, T1098 | yüksek |
| `openlog.sensor-account-group`, `openlog.sensor-account-shell` root olabilen bir grupta üye ve kabuğu olmayan hesaba kabuk, ikisi de araçsız: araçla yapılan logdadır (`openlog.privileged-group`, `openlog.account-shell`) | T1098 | yüksek |
| `openlog.sensor-profile` | T1546.004, T1037.004 | orta |
| `openlog.sensor-watched-file` | T1565.001 | yüksek |
| `openlog.sensor-program-system`, `-program-local`, `-program-baseline` | T1036.005, T1554 | yüksek, orta, düşük |
| `openlog.sensor-log-shrunk` giriş kaydı, sistem logu ya da root'un geçmişi rotasyon olmadan içerik kaybetti | T1070.002 | yüksek |
| `openlog.sensor-module-loaded` | T1547.006 | yüksek |
| `openlog.sensor-inbound` açılana kadar kapalı | T1190 | orta |
| `openlog.sensor-silent` | T1562.001 | yüksek, hemen gönderilir |
| `openlog.sensor-degraded`, `openlog.sensor-events-lost` | T1562.001, T1562.006 | orta |
| `openlog.host-silent`, `openlog.host-identity-mismatch`, `openlog.host-key-pending` | T1562.001, T1565.002, T1036 | orta (sensörü olmayan ve bir haftadır tanınan sunucuda yüksek ve hemen), orta, yüksek (hemen gönderilir) |
| `openlog.host-no-system-log` sensör bildiriyor ama sistem logu gelmiyor ([security-operations.md](security-operations.md) §2) | T1562.006 | yüksek, hemen bildirilir |
| `openlog.host-new-port` bir program başka makinelerin erişebildiği yerde dinliyor ([security-operations.md](security-operations.md) §7) | T1571 | yüksek, hemen bildirilir |
| `openlog.machine-new` bilinen bir ağda agent'ı olmayan makine; açılana kadar kapalı ([discovery.md](/tr/contracts/discovery) §5) | T1200 | orta |

Tek raporda bir kategoride 50'den fazla açıklanamayan değişiklik varsa 50 bulgu ve kaç tane olduğunu söyleyen bir bulgu açılır.

**Susma.** Ingest, sensörden ne zaman haber aldığını ve ne zamandır dinlediğini (`ingest_liveness`) doğrudan PostgreSQL'e yazar; böylece yavaş bir hat susan host sanılmaz. Sensör 3,5 dakika, imzalayan host
15 dakika sonra, bu süre boyunca bir ingest dinliyorsa susmuş sayılır. Yeniden haber gelince bulgu kendiliğinden kapanır. Root olan biri sensörü durdurabilir; bunu gizleyemez.

**Dış bağlantı izin listesi.** Sensör bağlantıları ilk bildirdikten sonra 7 gün boyunca host'un hedefleri yalnız toplanır. Sonra izinli sayılır ve gözden geçirilmek üzere gösterilir ([security-operations.md](security-operations.md) §8); `learned_counts: false` ile yalnız önerilir ve yönetici söylemeden hiçbirine izin verilmez. Shell'ler, yorumlayıcılar (Python, PHP, Node.js, Java…) ve indirme araçları (curl, wget, nc,
ssh…) kendilerine ne söylenirse oraya bağlanır: tek tek karar için listelenir, hiçbir zaman önerilmez. İç adresler (RFC 1918, 100.64.0.0/10, link-local, ULA) tek hedeftir, `internal`, ve bu kuralın bulgusu olmaz. Bir portta 5'ten fazla adrese giden program
o portta her adres için önerilir. IPv6 adresi kendi /64'ünü temsil eder. `openlog.sensor-outbound` yalnız öğrenmesi biten host'larda ateşlenir. Bir kişi öğrenmeyi daha erken bitirebilir ([security.md](/tr/contracts/security) §4.1); bağlantı, açıldığı zamana göre değerlendirilir, yani bitişten öncekiler sonra gelse de bildirilmez.

**UDP** ayrı bir hedeftir: aynı porttaki TCP'nin yanında `203.0.113.7:443/udp`. Host onu, daha önce ne öğrenmiş olursa olsun, sensörü UDP'yi ilk gördükten sonra 7 gün öğrenir; bu yüzden güncelleme bulgu açmaz. İzin listesinde `protocol` yazmayan kayıt, eski kayıtların hepsi gibi TCP ve UDP'yi kapsar;
`protocol: udp` yalnız UDP'yi kapsar ve ikisi de bir şey söylüyorsa önce gelir. Karşı taraflar portlarını rastgele seçtiği için:

- 32768 ve üstündeki portlar tek sayılır; öğrenirken 5'ten çok port kullanmış program her yere gönderebilir;
- bir programın yeni hedeflerinden (adres ve port) 30 günde 5'i kendi bulgusunu açar; kalanı "many addresses:any/udp" temsil eder;
- bir host'taki program başına 200 hedef saklanır. Sonrakiler tek kayıttır: her adres, her port.

`datagram` türünü tanımayan bir openlog bu olayları saklar ve onlardan bir şey çıkarmaz.

**Sürece bağlanmak.** Sensörün dışarıda bıraktıklarına (§5) ek olarak `openlog.sensor-ptrace` şunları bildirmez: yalnız kurulu programların dizinlerinden çalışıyorlarsa `systemd-coredump` ve diğer çökme yakalayıcılar, container çalıştırıcıları, CRIU ve openlog'un kendi programları; aynı programın aynı kullanıcıyla çalışan başka bir
sürecine bağlanan program; aynı oturumdaki bir şeyde kullanılan hata ayıklayıcı (gdb, strace, dlv, py-spy…). Sonuncusu, hedef `sshd`, `sudo` ya da `ssh-agent` gibi parola veya anahtar tutuyorsa yine bulgudur. Çalışan bir servise strace ile bakan yönetici de bulgudur: onu başkasından ayıran bir şey yoktur.

**Bir kişinin ilk programı.** Host, sensörü programı kimin başlattığını ilk söylediği andan itibaren 14 gün öğrenir; bu yüzden güncelleme bulgu açmaz. Sonrasında, oturumu açan kişinin bu sunucuda hiç çalıştırmadığı program yenidir; `sudo` ile çalıştırmış olsa da.

- Bir kişinin bir sunucudaki bütün yeni programları düşük önemde **tek bulgudur** ve günlük özetle gelir. Bir saldırının parçası olmaz ([security.md](/tr/contracts/security) §14), çünkü o kişi hakkındaki her bulguyla birleşirdi.
- Program, yolunun sayısız, hash'siz ve UUID'siz hâlidir; yeni sürüm aynı programdır. cron işleri, paket yöneticisinin başlattıkları, container'lar, CI hesapları, `/run` altındaki programlar ve `openlog.sensor-temp-program`'ın bildirdiği `/tmp`, `/var/tmp`, `/dev/shm` altındakiler dışarıdadır.
- Host'taki kişi başına 500 program saklanır. Daha fazlasını çalıştıran kişi için "her program" yazılır ve artık bildirilmez. 180 gün çalıştırılmayan unutulur.
- Bilinenler öğrenme sayfasındadır ve oradan kaldırılabilir ([security.md](/tr/contracts/security) §4.1). Birkaç kişinin paylaştığı hesap tek kişi sayılır.

**CI hesapları** adından tanınır: `jenkins`, `gitlab-runner`, `actions-runner`, `github-runner`, `buildkite-agent`, `teamcity` ve yakın yazılışları. Dizinin hiçbir parçası o CI'ın build yaptığı bir dizin değilse `OutsideWorkspace` doğrudur: Jenkins için `workspace`, GitLab için `builds`, GitHub için `_work` ya da `actions-runner`,
Buildkite için `builds` ya da `buildkite-agent`, TeamCity için `work` ya da `buildAgent`. Jenkins'in ev dizini bilerek dışarıda sayılır: script konsolundan çalıştırılan orada başlar. Komutuna böyle bir dizin veren (önce bir workspace'e `cd` yapan) görülmez; dizini okunamadan biten program ve hesaplarını host'un bilmediği, container içinde çalışan CI da görülmez.

Eski bir sensör bunların hiçbirini göndermez: üç kural orada susar ve kapsam sayfasında izlemiyor görünür. Eski bir sunucu `attach` türündeki olayları saklar ve onlardan bir şey çıkarmaz.

**Gelen bağlantılar.** Yönetici bildirimi açana (Güvenlik → Ayarlar) ve kimin beklendiğini, örneğin bir CDN'in ağlarını, yazana kadar hiçbir şey bulgu değildir: hangi sunucunun herkese açık olması gerektiğini openlog bilemez. Satır `ADRES [PORT] [HOST]` biçimindedir; her adres için `any`; en çok 500 satır.
Bir program ve portun bütün beklenmeyen adresleri tek bulgudur. Ayar sayfası son 24 saatte neyin bağlandığını ve hangilerinin beklenmediğini gösterir.

## 7. API {#_7-api}

Yetkiler ve denetim [bulgularınkidir](security.md#_3-permissions). Denetim kaydı: `security.sensor.forget`, `.reset_baseline`, `security.outbound.allow`, `.reject`, `.delete`, `.alerts`, `security.inbound.update`, `security.finding.evidence`.

| Endpoint | Ne |
|---|---|
| `GET /security/sensors`, `GET /security/sensors/{host_id}` | sensörler; biri, dosyaları ve `checks` ile, §10'un sonuçları |
| `DELETE /security/sensors/{host_id}` | bilerek kaldırılan sensörü unut; yoksa sonsuza dek susmuş görünür |
| `POST /security/sensors/{host_id}/baseline` | sonraki tam rapor yeni durumdur; yeniden kurulan host için |
| `GET /security/events?host_id=` | süreçler ve bağlantılar, 30 gün saklanır |
| `GET /security/outbound`, `POST …/rules`, `DELETE …/rules/{id}`, `PUT …/alerts` | izin listesi |
| `GET`, `PUT /security/inbound` | internetten kimin bağlanmasının beklendiği, başkasının bulgu olup olmadığı ve son 24 saatte bağlananlar |
| `GET /security/findings/{id}/evidence` | §11'in, bulgunun görüldüğü anlarda alınmış paketleri |

## 8. Kurulum, güncelleme ve ayarlar {#_8-installation-updates-and-settings}

`.deb`, `.rpm` ve tarball üretilir, imzalı release manifest'inde (`security-agent` bileşeni) listelenir ve eBPF profilleyicininkiler gibi doğrulanır ([ebpf-profiler.md](ebpf-profiler.md)):

- `install.sh --with-security-agent` paketi kurar. Bu bayrak olmadan asla kurulmaz. Infra agent için systemd journal'ını da açar; girişler ve sudo hakkındaki kurallar onu okur. `--no-system-log` bunu istemediğinizi söyler ([security-operations.md](security-operations.md) §2).
- **Kendini günceller.** Sensör nasıl kurulmuş olursa olsun, infra agent onu kendi sürümünde tutar: imzalı sürümü indirir; bir sonraki açılışının yetkili adımı onu yeniden doğrular, ona geçer ve sensörü yeniden başlatır. Yeni sürümün kuralları ve kontrolleri hemen etkindir.
  Paketin dosyalarına dokunulmaz; yeni sürümler yanlarına (`versions/<v>`), en yenisinin systemd birimi `/etc/systemd/system`'a konur. Açılmayan ya da `health_check_after` (2 dakika) boyunca ayakta kalmayan sürümün yerine öncekine, o yoksa paketteki sürüme dönülür ve o sürüm bir daha denenmez.
- Infra agent yapılandırmasında `security_agent.mode`: `update` (varsayılan) bunu yapar ve sensörü asla kendiliğinden kurmaz; `auto` olmayan yere de kurar; `manual` dokunmaz; `off` paketteki sürüme döner ya da agent'ın kurduğunu kaldırır. Bunu henüz filo sayfası yönetmez.

| Değişken (`/etc/openlog-security-agent/openlog-security-agent.env`) | Varsayılan |
|---|---|
| `OPENLOG_ENDPOINT`, `OPENLOG_LICENSE_KEY` | `/etc/openlog-infra-agent/config.yaml` içindekiler (`OPENLOG_INFRA_CONFIG`) |
| `OPENLOG_SECURITY_PROCESSES`, `OPENLOG_SECURITY_CONNECTIONS` (TCP ve UDP) | `true` |
| `OPENLOG_SECURITY_CHECKS` §10'daki denetimler | `true` |
| `OPENLOG_SECURITY_DECOYS` yem dosyalar (§10), virgülle ayrılmış mutlak yollar, en çok 50 | yok |
| `OPENLOG_SECURITY_WATCH` her değişikliği bulgu olan dosya ve dizinler, virgülle ayrılmış, en çok 100 | yok |
| `OPENLOG_SECURITY_GUARD` yalnız bazı programların açabileceği dosyalar, virgülle ayrılmış, en çok 100: `/dosya=program\|program`; program bir ad ya da yoldur. Ya da hazır `jenkins` (`master.key`, `hudson.util.Secret` ve `credentials.xml`, yalnız `java` için; paketlerin, image'ın ve Docker volume'larının koyduğu yerlerde), `jenkins:/dizin`, `jenkins=restic` | yok |
| `OPENLOG_SECURITY_BACKUP_HOURS` en yeni yedeğin yaşı en çok bu kadar saat olabilir | yok: yedeklerin geliş sıklığına göre değerlendirilir |
| `OPENLOG_SECURITY_PROGRAMS` | `true`; `false`: servislerin hangi programları çalıştırdığı bildirilmez |
| `OPENLOG_SECURITY_QUEUE_MB` | `64` |
| `OPENLOG_SECURITY_CPU_PERCENT` | `2` |
| `OPENLOG_STATE_DIR`, `OPENLOG_IDENTITY_DIR`, `OPENLOG_INFRA_RUNTIME_DIR`, `OPENLOG_LOG_LEVEL` | `/var/lib/openlog-security-agent`, `/var/lib/openlog-infra-agent/identity`, `/run/openlog-infra-agent`, `info` |

`openlog-security-agent -self-test` hangi anahtarla imzaladığını ve bu kernel'in neye izin verdiğini söyler. `-checks` §10'daki denetimleri bir kez çalıştırıp neyin bildirileceğini yazar; hiçbir şey göndermez.

## 9. Ne test edildi, ne edilmedi {#_9-what-was-tested-and-what-was-not}

`agents/security/test/run.sh` hepsini geçici container'larda, gerçek PostgreSQL, Kafka, ClickHouse ve openlog ile tekrarlar. Son çalıştırma 2027-01-01 (arm64, kernel 7.3):

| Test | Debian 12 | Ubuntu 24.04 | Rocky Linux 9 |
|---|---|---|---|
| 21 zararsız saldırı, her biri 60 sn içinde bulgu | 8–54 sn | 9–31 sn | 9–36 sn |
| elle ve `useradd` ile eklenen hesap | biri bulgu, diğeri değil | aynı | aynı |
| bağlantıdaki kabuğun kanıtı | geldi | geldi | geldi |
| dosya eklenirken sensörün hafızası silindi | bulundu | bulundu | bulundu |
| sensör durduruldu → `openlog.sensor-silent` (sınır 5 dk) | 205 sn | 211 sn | 211 sn |
| sıradan güncelleme, yeniden kurulum ve yeni paketler | bulgu yok | bulgu yok | bulgu yok |
| openlog'a ulaşılamıyor, arada sensör öldürüldü | kayıp yok | | |
| 5 dakika boyunca saniyede 280 program | bir CPU'nun %1,1'i, 43 MB | | |
| bu sensör, saldırıların 13'ünü bilen eski bir sunucuyla | her biri 60 sn içinde bulgu | | |
| systemd altında paket, §2'deki sandbox ile | çalışıyor, iki türü de görüyor | | çalışıyor, iki türü de görüyor |

**Dolu bir sunucuda bütçe.** Paketteki servis olarak, her şey açıkken 73 dakika; Docker, 9 container, üç veritabanı, 530 000 dosya, hiçbir paketin olmayan 41 MB'lık 40 program ve saniyede 10 program başlatma olan bir sunucuda: ilk 3 dakikadan sonra ortalama bir CPU'nun %1,25'i, en yüksek dakikada %1,7,
saatlik gezi sırasında %1,4 ve en çok 33 MB. İlk 2 dakika %9 kullandı; ilk geziye izin verilen budur (§4). Daha önceki bir çalıştırmada başlangıçtan sonraki dakika %2,1'di ve sensör bunu bildirdi; programların ilk hash'lenmesi o zamandan beri başlangıçtan sayılır.

**UDP** (`run.sh udp` ve `COST=1` ile `run.sh kernel`, 2027-01-02, Debian 12, arm64, kernel 7.3). Yeni bir hedef 7 sn sonra bulguydu, tek başına `connect()` bildirilmedi, TCP'yi çoktan öğrenmiş bir host hiçbir şey açmadı. Tek bir yere saniyede 585 000 datagram, sürekli yeni istemcilere saniyede 89 000 cevap veren
bir sunucu ve saniyede 1000 yeni adrese gönderen bir program, hepsi 5 dakika boyunca: sensör bir CPU'nun %0,1'ini ve 27 MB kullandı, hiçbir şey kaybetmedi ya da atmadı ve 64 olay gönderdi. Bedeli kernel içinde gönderen program öder: datagram başına yaklaşık 0,1 µs, soru ve cevabı için 0,45 µs; aynısı
sensörsüz 0,75 ve 2,4 µs sürüyordu. Kprobe ile datagram başına 0,2-0,25 µs. İki bağlanma yolu da denendi; yalnız §2'deki yetkilerle de.

**Sürece bağlanmak, kişiler ve CI** (`run.sh people` ve `run.sh kernel`, 2027-01-02, arm64, kernel 7.3): Debian 12 ve Rocky Linux 9'da sshd'ye bağlanan bir program, `jenkins` hesabının ev dizinindeki bir komutu ve bir kişinin üç yeni programı 4 ile 10 sn sonra birer bulguydu. Bir programın `strace -f` ile izlenmesi, `ps`, aynı komutun
workspace'teki hâli, bir cron işi ve bilinen bir program bulgu olmadı. Kernel'de `PTRACE_ATTACH`, `PTRACE_SEIZE` ve 1000 kez `process_vm_readv` birer olaydı; kendi çocuğu, `pidfd_getfd` ve `/proc` okumak hiç olay üretmedi; kprobe ile de aynısı. Oturum, gerçek bir SSH girişiyle değil, giriş kimliği yazılarak açıldı.
Saniyede 280 programda sensör, önceki %1,0 yerine bir CPU'nun %1,7'sini kullandı. Bunun 0,7'si, bu container'lardaki gibi kendi PID namespace'inde her program için uyandırılmasıdır; eskiden bir saniyeye kadar geç okurdu. Sıradan bir sunucuda zaten hep uyandırılıyordu. Yeni alanların maliyeti 0,1'in altındadır.

**Bunun kanıtlamadıkları:** başka kernel'ler, özellikle 5.8 ile 6.x arası ve dağıtımların kendi kernel'leri (container'lar çalıştıkları makinenin kernel'ini paylaşır) ve derlenen ama çalıştırılmayan amd64; kuralları yüklü bir `auditd`'nin yanında çalışmak; gerçek bir açılış; milyonlarca
dosyalı büyük bir sunucu; `security_agent.mode: auto` ile ilk kurulum (güncelleme, systemd altında `agents/infra/test/update/component.sh` ile denenir). `openlog.sensor-privilege-gain` arkasındaki exploit yalnız birim testinde canlandırıldı.

### §10'daki denetimler {#the-checks-of-§10}

`agents/security/test/checks.sh` onları systemd ve Docker olan container'larda, paketteki servis gibi (kullanıcısı, yetkileri ve sandbox'ıyla) çalıştırır; `run.sh posture` gerçek bir backend'den geçirir. Son çalıştırma 2027-01-01 (arm64, kernel 7.3):

| Test | Ubuntu 22.04 | Ubuntu 24.04 | Debian 12 |
|---|---|---|---|
| Dağıtımın OpenSSH, sudo, cron, PostgreSQL, Redis, MariaDB ve Docker paketleri, 7 resmi image | hiçbir şey bildirilmedi, her denetim çalıştı | aynı | aynı |
| yanlış olan 38 şey | her biri bildirildi | her biri bildirildi | her biri bildirildi |
| hepsi düzeltildi | geriye bir şey kalmadı | geriye bir şey kalmadı | geriye bir şey kalmadı |

Rocky Linux 9'da paketlerle karşılaştırma iki yönde de, systemd olmadan denendi. **Gerçek bir kurulumda denenmeyenler:** kernel modülleri (onları bildiren program gerçek bir kernel'e yüklendi, yabancı bir modül yüklenmedi), korunan dosyalar ve internetten bağlantılar amd64'te ya da 7.3 dışındaki bir kernel'de, kubelet, etcd, Consul, Jupyter, Kafka UI, Solr, CouchDB, Ollama, Netdata, Alertmanager, Grafana, cAdvisor ve InfluxDB (Prometheus ve Docker API'ye soruldu), Elasticsearch, OpenSearch ve Memcached (cevapları birim testinde yazılıdır), Docker dışındaki runtime'lar, milyonlarca dosyalı bir sunucu ve işletim sistemi bitiş listesinin
her sürümün gerçek host'uyla karşılaştırılması.

## 10. Sunucunun ayarları (D-172) {#_10-how-the-host-is-set-up-d-172}

§4 ve §5 ne olduğunu bildirir. Bu denetimler şu anda neyin güvensiz olduğunu bildirir. Yanlış olan şey bir **durum bulgusudur**: aynı denetimin sonraki sonucunda yoksa kendiliğinden kapanır ve diğerleri gibi kabul
edilebilir.

| Denetim | Bulgu | Önem |
|---|---|---|
| `databases` saatte bir | `openlog.posture-database-reachable`, düşük: başka makinelerin ulaşabildiği ve parola soran veritabanı · `openlog.posture-database-exposed`: başka makinelerin ulaşabildiği (Docker'ın yayınladığı portlar dahil) ve parola sormayan Redis, Valkey, MongoDB, PostgreSQL, MySQL, MariaDB, Elasticsearch, OpenSearch, ClickHouse ya da Memcached | kritik |
| `ssh` saatte bir | `openlog.posture-ssh-root` PermitRootLogin yes · `-ssh-password` parola kabul ediliyor · `-ssh-partly` bunlardan biri bir `Match` bloğunda | yüksek, orta, düşük |
| `sudo` saatte bir | `openlog.posture-sudo-nopasswd`: root olarak `NOPASSWD: ALL` ya da `!authenticate` | yüksek |
| `secrets` saatte bir | `openlog.posture-secret-arguments`: 10 dakikadır çalışan bir programın argümanlarında parola ya da token var | yüksek |
| `packages` 6 saatte bir | `openlog.posture-package-file`: sshd, sudo, PAM, libc, coreutils, procps, systemd… programı ya da kütüphanesi paketinin kurduğu değil · `-pam-unowned`: hiçbir paketin kurmadığı PAM modülü | kritik |
| `kernel` saatte bir | `openlog.posture-kernel-module`: kernel'in dışından ve hiçbir paketten gelmeyen modül · `-kernel-hidden`: böyle birinin izi var, kendisi görünmüyor | yüksek; gizlisi kritik, hemen bildirilir |
| `container_code` 6 saatte bir | `openlog.posture-container-code`: başladıktan sonra çalışan bir container'a yazılan kod | yüksek |
| `webshells` 6 saatte bir | `openlog.posture-webshell`: web dizinlerinde webshell; `/tmp`, `/var/tmp`, `/dev/shm` içinde bunlar ve ters kabuklar; sunucuda ve container'larda, volume'lar dahil | kritik |
| `backups` saatte bir | `openlog.posture-backup-failed`, `-backup-stale`, `-backup-readable` · `-backup-missing`: 7 günden uzun süredir veri tutan veritabanı var, yedeğe benzeyen bir şey yok · `-backup-local`: işlerde yedekleri başka bir makineye kopyalayan bir şey yok | yüksek · orta |
| `services` saatte bir | `openlog.posture-service-restarts`: son bakıştan beri systemd'nin 10 kez yeniden başlattığı ya da vazgeçtiği servis | orta |
| `reboot` saatte bir | `openlog.posture-reboot`: kurulu bir güncelleme yeniden başlatmayı bekliyor. Eksik güncellemeler zafiyet listesindedir | düşük |
| `open_services` saatte bir | `openlog.posture-service-control`: başka makinelerin ulaşabildiği Docker API, kubelet, etcd, Consul, Jupyter, Kafka UI, Solr ya da CouchDB soran herkesi içeri alıyor · `-service-open`: Prometheus, Alertmanager, Grafana, Netdata, cAdvisor, InfluxDB ya da Ollama alıyor | kritik · yüksek |
| `containers` saatte bir | `openlog.posture-container-escape`: privileged, container runtime soketi, sunucunun yaşadığı yazılabilir bir dizin, `SYS_ADMIN` ve benzerleri, bir disk · `-container-wide`: sunucunun ağı ya da süreçleri, okunabilen `/`, `/etc`, `/root` ya da `/home`. openlog'un kendi image'larına dokümanının verdiği yetkiler (updater'a Docker soketi, infra agent'a okunabilen sunucu) bulgu değil, kontrolün notudur | yüksek · orta |
| `accounts` saatte bir ve değişince | `openlog.posture-account-root`: root dışında kimliği 0 olan hesap · `-account-no-password`: `/etc/passwd` içinde boş parola alanı | kritik |
| `preload` saatte bir ve değişince | `openlog.posture-preload-file`: `/etc/ld.so.preload` içinde kütüphane · `-pam-exec`: PAM, hiçbir paketin kurmadığı bir program başlatıyor · `-preload-env`: çalışan programda, hiçbir paketin kurmadığı ve image'ının parçası olmayan bir `LD_PRELOAD` kütüphanesi | kritik · yüksek · yüksek |
| `hardening` saatte bir | `openlog.posture-hardening`: her dağıtımla gelen bir koruma kapatılmış; host başına tek bulgu | orta |
| `guarded` anında | `openlog.posture-guarded-read`, bir olay | kritik |
| `decoys` anında | `openlog.posture-decoy-read`, bir olay · `-decoy-missing` | kritik, orta |

Üç bulgu daha envanterden gelir ve sensör istemez: `openlog.host-os-unsupported` (yüksek), güvenlik güncellemesi almayan sürüm; `openlog.host-os-extended` (orta), yalnız abonelikle alan sürüm; `openlog.host-os-ending` (orta), ücretsiz güncellemeleri 90 gün içinde biten sürüm. Tarihler
`internal/security/eol.go` dosyasındadır, endoflife.date'ten alındı ve okundukları gün yazılıdır; openlog kimseye sormaz. Listede olmayan sürüm değerlendirilmez. Son 26 saatte envanter gönderen host'lar için saatte bir bakılır.

Kritik olanlar hemen gönderilir ([security.md](security.md#_6-notifications)).

### Nasıl doğru kalır {#how-it-stays-true}

- **Çalışmayan denetim hiçbir şeyi kapatmaz**, susan sensör de. Bir sonuç yalnız her şeye bakıldıysa `complete` taşır. Yoksa `error` taşır; host sayfası bunu "Çalışmadı" diye gösterir. Cevap vermeyen tek bir veritabanı
  önceki durumunu korur. Paket yöneticisi çalışırken `packages` bekler.
- **Sonuçlar saklandıkları sırayla uygulanır.** Geç gelen ya da yeniden okunan eski bir sonuç bir şey değiştirmez.
- **Farklı sürümler:** eski sunucu olayları saklar, bir şey yapmaz. Yeni sensörün, sunucunun tanımadığı denetimi ya da durumu yok sayılır. Eski sensörden sonuç gelmeyen sunucu, sonuç olmadığını gösterir.
- **Sunucudan sır çıkmaz.** Sırrın yalnız programı ve seçeneğinin adı gönderilir; yapılandırma dosyasından hiçbir satır gönderilmez.
- **İstisnalar** her bulgununkiyle aynıdır. Öğe, şeyin adını söyler; değişen bir yaş, sayı ya da adres taşımaz.

### Sıradan bir kurulum ne bildirir {#what-an-ordinary-installation-reports}

Hiçbir şey. Ubuntu 22.04, 24.04 ve Debian 12'nin; dağıtımın OpenSSH, sudo, cron, PostgreSQL, Redis, MariaDB ve Docker paketleri ve container'daki resmi image'larla temiz olduğu test edilir (§9). Denetim denetim nedenleri:

| Denetim | Neden temiz |
|---|---|
| `databases` | Paketler `127.0.0.1`'de dinler. Resmi image'lar parola sorar ya da portları yayınlanmaz. Yalnız sunucunun ve container'larının ulaştığı veritabanı bulgu değil nottur |
| `ssh` | Hiçbiri PermitRootLogin yazmaz; varsayılan yalnız anahtardır. **Parola, sshd'nin kendi varsayılanıyla kabul edilir.** Buna kimse karar vermediği için nottur; `yes` yazan yapılandırma bulgudur. Ubuntu kurulumu, parolayla giriş işaretlendiyse `yes` yazar |
| `sudo` | `sudo` grubundakilere parolası sorulur. cloud-init'in açtığı hesabın (`90-cloud-init-users`) sorulacak parolası yoktur ve nottur |
| `secrets` | Dağıtımın hiçbir servisi sırrı böyle almaz. Dosya, değişken ve anahtarlar değerden ayrılır |
| `packages` | Eksik ya da başka yere alınmış (divert) dosyalar ve yapılandırma dosyaları bulgu değildir |
| `kernel` | Yalnız imzasız ya da kernel'in parçası olmayan modüller sayılır; paketten gelen ya da DKMS'in paketten derlediği modül nottur |
| `container_code` | Image'ın başlangıç betiğinin, container oluşturulduktan ya da başladıktan sonraki 5 dakikada yazdıkları sayılmaz. Cache'ler, derlenmiş şablonlar, geçici dizinler ve volume'lar da sayılmaz |
| `webshells` | Kalıplar, istekten gelen bir komut ya da iki kez paketlenmiş kod ister |
| `backups` | Dağıtımın kendi veritabanının kopyaları (`dpkg-db-backup`) dışarıda bırakılır. Yeni veritabanının 7 günü vardır. Elle alınmış yedeğin ritmi yoktur ve eskimez |
| `services`, `reboot`, `decoys`, `guarded` | Yeniden başlayan, bekleyen ya da adı yazılan bir şey yoktur |
| `open_services` | Bunların hiçbiri dağıtım kurulumunun parçası değildir, Docker da bir sokette dinler |
| `containers` | Birisi istemedikçe bir image bunların hiçbiri olmadan çalışır. Yalnız Docker'ın kendisinin başlattığı ve 10 dakikadır çalışan container'lar değerlendirilir; CI işleri böylece dışarıda kalır. `/etc/localtime` gibi bağlanan dosyalar ve bir uygulamanın `/etc` ya da `/root` altındaki dizini sayılmaz |
| `accounts`, `preload` | Kimliği 0 olan tek hesap vardır; `ld.so.preload` ve `pam_exec` yoktur. Paketin program ve kütüphaneleri nottur; bellek ayırıcıları ve test araçlarının yardımcıları dışarıda bırakılır |
| `hardening` | Yalnız Debian ve Ubuntu'nun kendisinin ayarladıkları bulgudur: rastgele adresler, korunan linkler, kaynak yönlendirmenin kapalı olması, hesap dosyalarının izinleri ve sshd'nin varsayılan olarak reddettikleri. Kalanı (güvenlik duvarı, otomatik güncelleme, kernel adresleri, Docker ayarları…) yalnız puana girer |
| `databases`, ulaşılabilir | Paketler `127.0.0.1`'de dinler. Container'ın portunu yayınlamak bir karardır ve düşük önemdedir |
| `backups`, sunucuda kalan | İş yoksa söylenecek bir şey de yoktur. İşler ve başlattıkları betikler, bir düzey derinliğe kadar, başka bir makine demek olan araç ya da hedef için aranır. Başka bir makinenin dizini bağlıysa (NFS, CIFS, sshfs…) bir şey söylenmez |
| §4'ün `accounts`, `profile`, `programs` sınıfları | Paketler hesapları araçlarla ekler, diğer dosyaları kendi dosyası olarak değiştirir ve programlarının sahibidir |

### Sunucuda ne yapar {#what-it-does-on-the-host}

- Dosyaları, `/proc` ve `/sys`'i okur; `systemctl show` ve RPM sistemlerinde `rpm -q` çalıştırır. Yeni yetki gerekmez.
- **Redis, Valkey, Memcached, Elasticsearch, OpenSearch ve ClickHouse'a sorulur**, çünkü parola isteyip istemedikleri dışarıdan yapılandırmalarında görünmez: örneğin Redis kendi komut satırının üzerine yazar. Soru, kimlik bilgisi olmadan `PING`, `version`, `GET /` ya da `SELECT 1`'dir
  ve yalnız başka makinelerin ulaşabildiği bir adreste sorulur. Diğerleri yapılandırmalarından değerlendirilir.
- Container'ların yazılabilir katmanları `/proc` ve Docker'ın kendi dosyalarıyla bulunur. Docker soketine dokunulmaz.
- Bütün denetimler tek thread'de art arda çalışır; bu thread, sensörün geri kalanının bıraktığı kadar, bir CPU'nun %0,1'i ile %0,3'ü arasını alır. En uzunu `packages`'tır: birkaç dakika ile yarım saat arası.

### Sertleştirme ve puanı {#hardening-and-its-score}

Denetim, Center for Internet Security ölçütlerinden yaklaşık 30 ayarı karşılaştırır ve doğru olanlar dahil hepsini gönderir (`controls`). Host sayfası kaçının doğru olduğunu ve, katlanmış olarak, eksikleri düzelten satırla birlikte gösterir. Ölçütün tamamı değildir, sertifika da değildir. Bir host'ta okunamayan ayar
sayılmaz. Güvenlik duvarı yapılandırmasından bulunur (ufw, firewalld, nftables, iptables-persistent, csf), çünkü kernel'deki kurallar yalnız onları değiştirebilene gösterilir; sunucunun önündeki görülmez.

### Küçülen loglar {#logs-that-got-smaller}

`wtmp`, `btmp`, `lastlog`, `auth.log`, `secure`, `syslog`, `messages`, `audit.log` ve root'un geçmişinin boyutu 30 saniyede bir önceki bakışla karşılaştırılır. Rotasyon eski dosyayı başka yere alır ya da önce kopyalar; yani yanında kalanı tutan bir dosya vardır. Yoksa bulgudur. Geçmişte yalnız onda dokuzu kaybolan
sayılır, çünkü kabuk onu kendisi kısaltır.

### Yem dosyalar {#decoy-files}

Yem, kimsenin açmak için nedeni olmayan, sızan birinin bakacağı yerde duran bir dosyadır: eski parolalar, bir anahtarın kopyası. Açılması kritik bulgudur. **Adlarını sunucuda**, `OPENLOG_SECURITY_DECOYS` içinde yazın ve dosyaları kendiniz oluşturun. Konsolda ayarı yoktur, çünkü
sensör openlog'dan talimat almaz (§1); sunucudaki bir liste talimat olurdu.

- Yemleri her dosyayı açan yedeklerin ve virüs tarayıcılarının dışında bırakın. Sensör hiçbirini açmaz.
- Kernel dosyanın açıldığını söyler, kimin açtığını söylemez. Kanıt, önceki 10 saniyede başlatılan ve komut satırında dosyanın adı geçen programları gösterir. Bununla ve sunucunun süreçleriyle (§5) çoğu zaman anlaşılır.
- Sensörün kendisinin okuduğu bir dizindeki dosya (örneğin `/etc/sudoers.d`) yem olamaz; denetim bunu söyler.

### Neyi göremez {#what-it-cannot-see}

- Güvenlik duvarını: her adreste dinleyen veritabanı, sunucunun önünde bir şey portu kapatsa da bildirilir.
- Resmi image'ın boş parolayla kurmadığı bir MySQL ya da MariaDB'deki parolasız hesapları; bunun için hesap gerekirdi. Docker dışındaki bir runtime'ın yayınladığı portları.
- Paket veritabanını, sensörü ya da sonuçlarını da değiştiren bir root kullanıcıyı.
- Depolaması overlayfs olmayan container'ların yazdıklarını; o zaman denetim çalışmamıştır. Alpine'da `dpkg` de `rpm` de olmadığı için `packages` çalışmaz.
- Başka bir makinenin ya da sağlayıcının aldığı yedeği ve bir yedeğin geri yüklenip yüklenemediğini.
- Sıradan koda benzeyen bir webshell'i. Kalıplar bilerek azdır.
- İnternetten bağlanan bir adrese bir güvenlik duvarının bilerek izin verip vermediğini.
- Docker dışındaki bir runtime'ın (containerd, CRI-O, Podman) başlattığı container'ların yetkilerini.
- Bir hesabın parolasının `/etc/shadow` içinde boş olduğunu (§4).

## 11. Kritik anın kanıtı (D-186) {#_11-evidence-of-a-critical-moment-d-186}

Sızan, ortalığı toplar. Bu yüzden sensör aşağıdakilerden birini gördüğü anda, kimse istemeden sunucunun hâlini yazar: ağ bağlantısına bağlı kabuk ya da yorumlayıcı, dosyası olmayan program, root olan süreç, kabuk ya da indirme aracı başlatan web sunucusu, internete bağlanan kabuk, kabuğa aktarılan indirme, açılan yem ya da korunan dosya ve `ld.so.preload` ya da PAM'in
açıklanamayan değişikliği. openlog bunu isteyemez: bu bir komut olurdu (§1).

- **İçinde ne var:** süreç (program, komut, dizin, kullanıcı, üst süreçler, açık dosyalar, yetkiler), ağaç hâlinde bütün süreçler, programlarıyla ağ bağlantıları, son girişler, son bir saatte `/tmp`, `/var/tmp`, `/dev/shm` ve web dizinlerinde değişen dosyaların adları ve container'lar.
- **Ne yok:** dosyaların içeriği ve sır taşımayan birkaçı dışında (`PATH`, `LD_PRELOAD`, `SSH_CONNECTION`…) ortam değişkenlerinin değerleri. Komut satırları sunucuda, gösterilirken bir kez daha maskelenir.
- **Sınırlar:** 200 KB; aynı neden ve program için günde bir paket, 10 dakikada en çok 5 paket. Böylece kimse kuyruğu bunlarla dolduramaz.
- Host'un, paketten en çok 3 dakika önce ve 1 dakika sonra görülen bulgularıyla birlikte gösterilir, 30 gün saklanır ve her okunuşu denetim kaydına yazılır.
- Milisaniyeler içinde biten süreç, paket hazırlanırken bitmiştir; kalanı yine oradadır.
