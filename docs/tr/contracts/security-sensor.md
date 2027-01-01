# Sözleşme: Güvenlik sensörü (D-163)

`openlog-security-agent` (`agents/security`, Apache-2.0) Linux sunucular için isteğe bağlı bir programdır. Kimin içeri girebileceğini belirleyen dosyalardan hangilerinin değiştiğini, hangi programların
başlatıldığını ve hangi bağlantıların açıldığını bildirir. Karşılaştıran, kuralları uygulayan ve [bulgu](security.md) açan openlog'dur. Kurulumu [rehberdedir](../guide/security-sensor.md).

Bu dosya `openlog.security.*` olayları, `security_sensors`, `security_sensor_streams`, `security_file_*`, `security_outbound_*`,
`ingest_liveness` (`0115_security_sensor.sql`) ve `security_events` (`0107_security_sensor.sql`) tabloları ile `/api/v1/security/sensors`, `/events` ve
`/outbound` API'si için bağlayıcıdır. Agent ve backend olay tiplerini paylaşır: `libs/release/sensorevent` Go paketi.

## 1. Ne içindir, ne değildir {#_1-what-it-is-for-and-what-it-is-not}

- **Yalnız okur.** Port dinlemez, komut almaz, hiçbir şeyi engellemez. openlog ona bir şey yaptıramaz.
- **İçerik göndermez:** dosyanın hash'ini, sahibini ve iznini, SSH anahtarının parmak izini ve seçeneklerini gönderir. Komut satırları sunucuda, infra agent ile aynı kodla (`libs/release/mask`) maskelenir; bu kod sırrın biçimini arar,
  sıradan bir kelimeye benzeyeni bulamaz.
- Dinlenen portlar, hesaplar ve paketler infra agent'tan gelir ([envanter değişiklikleri](api.md)), ikinci kez toplanmaz.
- Yalnız Linux. Aynı sunucuda `openlog-infra-agent` gerekir; onun host id'sini, anahtarını, lisans anahtarını ve endpoint'ini kullanır.

## 2. Yetkiler {#_2-privileges}

Kendi kullanıcısı (`openlog-security`), kendi systemd birimi ve dört yetkisi vardır, çünkü infra agent'ın sandbox'ı bu işi yasaklar ve bunun için gevşetilmez (D-148):

| Yetki | Neden |
|---|---|
| `CAP_DAC_READ_SEARCH` | Sahibi kim olursa olsun `sudoers`, crontab ve `authorized_keys` okumak; infra agent'ın anahtarı |
| `CAP_SYS_PTRACE` | Başka kullanıcının sürecinin hangi programı çalıştırdığı ve girişinin ağ bağlantısı olup olmadığı |
| `CAP_BPF`, `CAP_PERFMON` | §5'teki iki programı yüklemek |

Kendi state dizini dışında her şey salt okunur bağlanır; `/etc/shadow` okunamaz; systemd destekliyorsa (249 ve sonrası) port açması reddedilir. Ele geçirilmesi **zararsız değildir**: onu kontrol eden, sunucunun geri kalan her
dosyasını okuyabilir. Başlattığı program (`rpm`) bu yetkilerin hiçbirini almaz.

`PrivateTmp` bilerek kapalıdır: setuid'li shell kopyası sunucunun `/tmp` ve `/dev/shm` dizinlerine konur.

## 3. Olaylar ve teslimat {#_3-events-and-delivery}

Olaylar `POST /v1/logs` ile giden OTLP log kayıtlarıdır; `event.name` `openlog.security.<tür>`, ayrıca `openlog.security.event_id` ve gövdede JSON olarak olayın kendisi.

| Tür | Ne zaman |
|---|---|
| `status` | 60 saniyede bir ve sensörle ilgili bir şey değişince: sürüm, neyi izlediği, kaybolan olaylar, kuyruk, CPU ve bellek. Kuyruğu beklemez |
| `files` | başlangıçta ve 6 saatte bir her kategorinin tam raporu; değişiklikler hemen |
| `process`, `connection` | eşit olanların ilki hemen; sonraki 5 dakikadakiler `count` ile tek olay |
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

Göremedikleri: iki tarama arasında bildirim düşmeden yapılıp geri alınan değişiklik; paket veritabanını da değiştirip kendi dosyasını paketten gelmiş gösteren root.

## 5. Süreçler ve bağlantılar {#_5-processes-and-connections}

`sched_process_exec` ve `inet_sock_set_state` tracepoint'lerindeki iki eBPF programı, başlatılan her programı ve dışarı açılan her TCP bağlantı denemesini bildirir. clang olmadan Go içinde yazılır; kernel yapılarını, çalışan kernel'in
kendi tip tanımından alınan konumlarda okurlar.

**Neden audit değil eBPF:** audit'in makine başına tek kural kümesi ve tek okuyucusu vardır. Kendi kurallarımız, zaten kurulu bir `auditd`'nin ne kaydettiğini değiştirirdi; execve kuralı ise her sürecin her sistem çağrısına maliyet ekler. Sensör
audit kurallarını okumaz ve değiştirmez; `auditd` çalışsa da çalışmasa da aynı davranır.

- BTF'li (`/sys/kernel/btf/vmlinux`), lockdown'sız kernel 5.8 ya da yenisi gerekir. Yoksa dosyalar yine izlenir ve sensör nedeniyle birlikte kısıtlı görünür (`openlog.sensor-degraded`).
- Süreç için: program, maskeli komut satırı, üst süreç, kullanıcı, oturumu kimin açtığı, setuid biti, dosyasının olup olmadığı, giriş ya da çıkışının ağa bağlı olup olmadığı, yolu yokken root olup olmadığı, container içinde olup olmadığı.
- Bir milisaniye kadar yaşayan süreç, kernel'in söylediğiyle bildirilir; üst sürecinin yolu ve soketleri eksik olabilir.
- Bir script'in `Image` değeri, kernel'in gördüğü gibi, yorumlayıcısıdır; script'in kendisi komut satırındadır.
- Sunucunun kendisine açılan bağlantılar dışarıdadır. UDP bildirilmez.

**Bütçe.** Bir CPU'nun %2'si (bir dakikalık ortalama) ve 100 MB altı. Aşınca önce aynı programın komut satırlarını ayırmayı bırakır, sonra eBPF programlarını 5 dakika kapatır. Dosyalardan hiçbir zaman vazgeçmez. İkisi de
`openlog.sensor-degraded` bulgusudur. Dakikada en fazla 1200 farklı olay gönderilir, kalanı sayılır (`shed`) ve aynı bulguyu açar, çünkü gürültüye saklanan biri olabilir. En çok şey söyleyen olaylar (§6: dosyasız, ağdan girişli, root olan, setuid) hiç atılmaz.

## 6. openlog bunlarla ne yapar {#_6-what-openlog-does-with-it}

`openlog-alert` bir organizasyonun olaylarını 10 saniyede bir, **saklandıkları** zamana göre okur; kuyrukta günlerce bekleyen olay da diğerleri gibi bulunur. İki kez okumak bir şeyi değiştirmez. Metrik: `openlog_security_sensor_runs_total`.

Kurallar `logsource.category` taşıyan [Sigma kurallarıdır](security.md#_4-rules):

| Kategori | Alanlar |
|---|---|
| `process_creation` | `Image`, `CommandLine`, `ParentImage`, `User`, `LogonUser`, `Tool` (`shell`, `interpreter`, `download`), `Root`, `Setuid`, `SetuidKnown`, `Deleted`, `Socket`, `Gained`, `Container` |
| `network_connection` | `Image`, `User`, `DestinationIp`, `DestinationPort`, `DestinationScope` (`internal`, `external`), `Destination`, `Tool`, `Container`, `Allowed`, `Listed` (herkese açık bir listedeki adres için `c2`, `hijacked`, `tor`; [security.md](/tr/contracts/security) §13) |
| `file_event` | `TargetFilename`, `FileCategory`, `Change` (`added`, `modified`, `removed`, `key_added`, `key_changed`, `key_removed`, `many`), `Detail`, `Package`, `Owner`, `Mode`, `User` |
| `host_state` | `State`, `Reason`, `Detail`; yalnız yerleşik kurallar |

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
| `openlog.sensor-fileless` dosyası olmayan program | T1620 | kritik |
| `openlog.sensor-privilege-gain` sudo, su ya da setuid olmadan root | T1068 | kritik |
| `openlog.sensor-temp-program` `/tmp`, `/dev/shm` içinden program | T1059, T1036.005 | orta |
| `openlog.sensor-shell-connection` shell'in kendisi internete bağlanıyor | T1059.004, T1095 | kritik |
| `openlog.sensor-outbound` izin listesinde yok | T1071, T1041 | yüksek |
| `openlog.sensor-listed-connection` zararlı yazılım yöneten bir sunucuya ya da suç ağına bağlantı | T1071 | kritik |
| `openlog.sensor-silent` | T1562.001 | yüksek, hemen gönderilir |
| `openlog.sensor-degraded`, `openlog.sensor-events-lost` | T1562.001, T1562.006 | orta |
| `openlog.host-silent`, `openlog.host-identity-mismatch`, `openlog.host-key-pending` | T1562.001, T1565.002, T1036 | orta, orta, yüksek (hemen gönderilir) |

Tek raporda bir kategoride 50'den fazla açıklanamayan değişiklik varsa 50 bulgu ve kaç tane olduğunu söyleyen bir bulgu açılır.

**Susma.** Ingest, sensörden ne zaman haber aldığını ve ne zamandır dinlediğini (`ingest_liveness`) doğrudan PostgreSQL'e yazar; böylece yavaş bir hat susan host sanılmaz. Sensör 3,5 dakika, imzalayan host
15 dakika sonra, bu süre boyunca bir ingest dinliyorsa susmuş sayılır. Yeniden haber gelince bulgu kendiliğinden kapanır. Root olan biri sensörü durdurabilir; bunu gizleyemez.

**Dış bağlantı izin listesi.** Sensör bağlantıları ilk bildirdikten sonra 7 gün boyunca host'un hedefleri yalnız toplanır. Sonra **önerilir**; yönetici söylemeden hiçbirine izin verilmez. Shell'ler, yorumlayıcılar (Python, PHP, Node.js, Java…) ve indirme araçları (curl, wget, nc,
ssh…) kendilerine ne söylenirse oraya bağlanır: tek tek karar için listelenir, hiçbir zaman önerilmez. İç adresler (RFC 1918, 100.64.0.0/10, link-local, ULA) tek hedeftir, `internal`, ve bu kuralın bulgusu olmaz. Bir portta 5'ten fazla adrese giden program
o portta her adres için önerilir. IPv6 adresi kendi /64'ünü temsil eder. `openlog.sensor-outbound` yalnız alarmlar açıldıktan sonra ve yalnız öğrenmesi biten host'larda ateşlenir.

## 7. API {#_7-api}

Yetkiler ve denetim [bulgularınkidir](security.md#_3-permissions). Denetim kaydı: `security.sensor.forget`, `.reset_baseline`, `security.outbound.allow`, `.reject`, `.delete`, `.alerts`.

| Endpoint | Ne |
|---|---|
| `GET /security/sensors`, `GET /security/sensors/{host_id}` | sensörler; biri, dosyalarıyla |
| `DELETE /security/sensors/{host_id}` | bilerek kaldırılan sensörü unut; yoksa sonsuza dek susmuş görünür |
| `POST /security/sensors/{host_id}/baseline` | sonraki tam rapor yeni durumdur; yeniden kurulan host için |
| `GET /security/events?host_id=` | süreçler ve bağlantılar, 30 gün saklanır |
| `GET /security/outbound`, `POST …/rules`, `DELETE …/rules/{id}`, `PUT …/alerts` | izin listesi |

## 8. Kurulum, güncelleme ve ayarlar {#_8-installation-updates-and-settings}

`.deb`, `.rpm` ve tarball üretilir, imzalı release manifest'inde (`security-agent` bileşeni) listelenir ve eBPF profilleyicininkiler gibi doğrulanır ([ebpf-profiler.md](ebpf-profiler.md)):

- `install.sh --with-security-agent` paketi kurar. Bu bayrak olmadan asla kurulmaz.
- **Kendini günceller.** Sensör nasıl kurulmuş olursa olsun, infra agent onu kendi sürümünde tutar: imzalı sürümü indirir; bir sonraki açılışının yetkili adımı onu yeniden doğrular, ona geçer ve sensörü yeniden başlatır. Yeni sürümün kuralları ve kontrolleri hemen etkindir.
  Paketin dosyalarına dokunulmaz; yeni sürümler yanlarına (`versions/<v>`), en yenisinin systemd birimi `/etc/systemd/system`'a konur. Açılmayan ya da `health_check_after` (2 dakika) boyunca ayakta kalmayan sürümün yerine öncekine, o yoksa paketteki sürüme dönülür ve o sürüm bir daha denenmez.
- Infra agent yapılandırmasında `security_agent.mode`: `update` (varsayılan) bunu yapar ve sensörü asla kendiliğinden kurmaz; `auto` olmayan yere de kurar; `manual` dokunmaz; `off` paketteki sürüme döner ya da agent'ın kurduğunu kaldırır. Bunu henüz filo sayfası yönetmez.

| Değişken (`/etc/openlog-security-agent/openlog-security-agent.env`) | Varsayılan |
|---|---|
| `OPENLOG_ENDPOINT`, `OPENLOG_LICENSE_KEY` | `/etc/openlog-infra-agent/config.yaml` içindekiler (`OPENLOG_INFRA_CONFIG`) |
| `OPENLOG_SECURITY_PROCESSES`, `OPENLOG_SECURITY_CONNECTIONS` | `true` |
| `OPENLOG_SECURITY_PROGRAMS` | `true`; `false`: servislerin hangi programları çalıştırdığı bildirilmez |
| `OPENLOG_SECURITY_QUEUE_MB` | `64` |
| `OPENLOG_SECURITY_CPU_PERCENT` | `2` |
| `OPENLOG_STATE_DIR`, `OPENLOG_IDENTITY_DIR`, `OPENLOG_INFRA_RUNTIME_DIR`, `OPENLOG_LOG_LEVEL` | `/var/lib/openlog-security-agent`, `/var/lib/openlog-infra-agent/identity`, `/run/openlog-infra-agent`, `info` |

`openlog-security-agent -self-test` hangi anahtarla imzaladığını ve bu kernel'in neye izin verdiğini söyler.

## 9. Ne test edildi, ne edilmedi {#_9-what-was-tested-and-what-was-not}

`agents/security/test/run.sh` hepsini geçici container'larda, gerçek PostgreSQL, Kafka, ClickHouse ve openlog ile tekrarlar. Son çalıştırma 2027-01-01 (arm64, kernel 7.2):

| Test | Debian 12 | Ubuntu 24.04 | Rocky Linux 9 |
|---|---|---|---|
| 13 zararsız saldırı, her biri 60 sn içinde bulgu | 9–21 sn | 9–20 sn | 9–21 sn |
| dosya eklenirken sensörün hafızası silindi | bulundu | bulundu | bulundu |
| sensör durduruldu → `openlog.sensor-silent` (sınır 5 dk) | 205 sn | 211 sn | 211 sn |
| sıradan güncelleme, yeniden kurulum ve yeni paketler | bulgu yok | bulgu yok | bulgu yok |
| openlog'a ulaşılamıyor, arada sensör öldürüldü | kayıp yok | | |
| 8 dakika boyunca saniyede 280 program | bir CPU'nun %1,5'i, 30 MB | | |
| systemd altında paket, §2'deki sandbox ile | çalışıyor, iki türü de görüyor | | çalışıyor, iki türü de görüyor |

Bu çalıştırmaların birinde sensör bütçesini bir dakika aştı (bir CPU'nun %2,1'i) ve bunu bildirdi (`openlog.sensor-degraded`, orta). Hangi testin yol açtığı kaydedilmedi; güncelleme testi yalnız dosya ve süreç
bulgularına bakar.

**Bunun kanıtlamadıkları:** başka kernel'ler, özellikle 5.8 ile 6.x arası ve dağıtımların kendi kernel'leri (container'lar çalıştıkları makinenin kernel'ini paylaşır) ve derlenen ama çalıştırılmayan amd64; kuralları yüklü bir `auditd`'nin yanında çalışmak; gerçek bir açılış; milyonlarca
dosyalı büyük bir sunucu; `security_agent.mode: auto` ile ilk kurulum (güncelleme, systemd altında `agents/infra/test/update/component.sh` ile denenir). `openlog.sensor-privilege-gain` arkasındaki exploit yalnız birim testinde canlandırıldı.
