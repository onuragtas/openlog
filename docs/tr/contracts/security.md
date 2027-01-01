# Sözleşme: Güvenlik bulguları (D-161)

openlog, zaten sakladığı loglar üzerinde güvenlik kurallarını çalıştırır, dış tarayıcıların sonuçlarını içeri alır ve ikisini de durumu, sahibi ve
düzeltme hedefi olan **bulgular** olarak tutar.

Bu dosya `security_*` tabloları (`migrations/postgres/0112_security_findings.sql`, `0113_security_notifications.sql`), `internal/security` paketi ve
`/api/v1/security/*` API'si ([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)) için bağlayıcıdır.
Yalnızca PostgreSQL auth modunda çalışır.

## 1. Bulgular {#_1-findings}

| Parça | Anlamı |
|---|---|
| `source` | `rules` (log kuralları, §4), `openlog` (taramanın kendisi hakkında, §7) veya bir tarayıcının adı |
| `rule_id` | kural ya da tarayıcının o kontrole verdiği id |
| `kind` | `event`: oldu. `state`: düzeltilene kadar böyle |
| `severity` | `critical`, `high`, `medium`, `low`, `info` |
| `subject` | neyle ilgili olduğu: `type` (`host.id` ile `host` ya da `image`, `repository`, `domain`…), `id`, `name` |
| `item` | aynı kuralın aynı konudaki bulgularını ayırır: kullanıcı ve adres, paket, port gibi |
| `evidence` | en çok 1 KiB'lık en çok 10 örnek: ilk ikisi ve en yenileri |

**Kimlik.** Bir organizasyon içinde `source`, `rule_id`, `subject.type`, `subject.id` ve `item` aynıysa iki gözlem aynı bulgudur
(`security_findings.fingerprint`, benzersiz). Hiçbiri, sorun aynı kalırken değişen bir değer içeremez: satır numarası, yaş, sayaç ya da zaman olmaz.
"26 saatlik" ile "27 saatlik" iki ayrı bulgu olurdu.

**Metin yabancıdır.** Başlık, item ve kanıt izlenen host'lardan ve tarayıcılardan gelir. Saklanmadan önce sınırlanır, kontrol karakterlerinden
arındırılır ve maskelenir (parola, token, anahtar, URL içindeki kimlik bilgisi); bütün konsollar ve kanallar düz metin olarak gösterir. Maskeleme sırrın
biçimini arar; sıradan bir kelimeye benzeyen sırrı bulamaz.

**Host kimliği.** `host_verified`, bulgunun en yeni gözleminin host'u kanıtlayan bir istekle gelip gelmediğini söyler
([host-identity.md](host-identity.md)): `true`; `false` = kanıtlanmadı, yani sahte demek değildir; `null` = kaydedilmedi (eski sürüm ya da tarayıcı). Her log satırı saklanırken
onunla birlikte kaydedilir (`logs.host_verified`), sonradan bakılmaz, çünkü "bu host'un anahtarı var" tek bir satırı kimin gönderdiğini söylemez. Kanıt örneklerinin her birinde de
vardır (`host.verified`). Anahtarı olan bir host'ta kanıtlanmamış satır yine raporlanır ama öğrenen kurallara bir şey öğretmez.

## 2. Bulgunun yaşam döngüsü {#_2-life-of-a-finding}

| Durum | Anlamı | Sonrası |
|---|---|---|
| `open` | kimse bir karar vermedi | onaylama, kabul, çözme |
| `acknowledged` | biri üzerinde çalışıyor | yeniden açma, kabul, çözme |
| `accepted` | risk bir tarihe kadar kabul edildi (istisna) | istisna bitince açılır |
| `resolved` | bir kişi (`manual`) ya da onu artık görmeyen tam bir tarama (`fixed`) kapattı | yeniden görülünce açılır |

Bu kurallar, yazan kim olursa olsun, satır kilitliyken depoda uygulanır:

- Bir olay kaç kez gelirse gelsin bir kez sayılır. 1000 olaydan sonra bulgunun sayacı durur, son görülme zamanı ilerler.
- Olay bulgusunu yalnızca bir kişi kapatır. Durum bulgusunu tam bir tarama da kapatır (§7).
- **Sessizlik hiçbir şeyi kapatmaz.** Veri göndermeyi bırakan host, hata veren tarama ve gelmeyen tarama bulguları olduğu gibi bırakır.
- Yeni bir olay ya da sorunu yeniden gören bir tarama, çözülmüş bulguyu yeniden açar. Onaylanmış olan onaylı kalır.

**İstisna** için gerekçe, organizasyon üyesi bir sahip ve en çok 90 gün sonrası bir bitiş tarihi gerekir; tablo daha uzununu reddeder. Kalıcı istisna yoktur.
Bitince bulgu yeniden açıktır: o andan itibaren açık görünür, bildirimi yaklaşık bir dakika içinde gider. İstisna sürerken düzelip geri gelen bulgu yine kabul
edilmiş olur.

**Düzeltme hedefi** critical, high, medium ve low için 1, 7, 30 ve 90 gündür ve bulgunun son açıldığı andan sayılır. Organizasyon değiştirebilir. `info`
için hedef yoktur.

Çözülmüş bulgular 400 gün sonra silinir.

## 3. Yetkiler {#_3-permissions}

| Yetki | Ne | Kim |
|---|---|---|
| `security.read` | bulgular, istisnalar, kurallar, taramalar, ayarlar | admin, owner ve `security_reader` rolündeki API anahtarları |
| `security.write` | onaylama, çözme, yeniden açma, atama, not, kabul, kurallar, ayarlar | admin, owner |
| `security.ingest` | `POST /security/results` ve `/security/results/sarif` | admin, owner ve `findings_writer` rolündeki API anahtarları; elindeki tarama için `scanner` rolü |
| `security.reports.ingest` | `POST /security/dmarc/reports` ([dmarc.md](/tr/contracts/dmarc)) | admin, owner ve `findings_writer` rolündeki API anahtarları |
| `security.builds.ingest` | `POST /security/builds` ([program-origin.md](/tr/contracts/program-origin)) | admin, owner ve `build_writer` rolündeki API anahtarları |

Bulgular bir organizasyonun zayıf yerlerini söyler; bu yüzden member ve viewer görmez. Yetkiler `internal/auth/roles.go` içindeki matrisin satırlarıdır;
tek bir üyeye ayrıca verilemez.

`findings_writer` yalnızca API anahtarları için bir roldür. Böyle bir anahtar sonuç ve DMARC raporu gönderir, başka hiçbir şey yapamaz, okuyamaz da; kendi tarayıcılarında bunu kullan. openlog'un kendi tarayıcısının ayrı rolü ve yetkileri vardır ([scanner.md](/tr/contracts/scanner) §1).

`build_writer` da yalnızca API anahtarları için bir roldür. Böyle bir anahtar bir CI'ın ne ürettiğini bildirir, başka hiçbir şey yapamaz, okuyamaz da. `findings_writer`'dan ayrıdır, çünkü gönderdiği şey bulguların kaybolmasına yol açar.

`security_reader` da yalnızca API anahtarları için bir roldür. Böyle bir anahtar `viewer` anahtarının okuduklarını okur, ayrıca `security.read` yetkisi vardır ve hiçbir şeyi değiştirmez. Bulguları inceleyen
araçlarda ([`openlog-mcp`](/tr/operations/mcp) gibi) bunu kullan: bulgu metninin bir kısmını saldırgan seçer ve onu okuyan aracın anahtarı bulgu kapatamamalıdır. Oluşturmak admin veya owner ister.

Audit log: `security.finding.view` (ayrıntının her okunuşu), `security.finding.timeline` (§9), `.acknowledge`, `.reopen`, `.resolve`, `.assign`, `.note`,
`security.exception.create`, `.revoke`, `security.rule.create`, `.update`, `.enable`, `.disable`, `.delete`, `security.settings.update`,
`security.results.ingest`.

## 4. Kurallar {#_4-rules}

Kural, YAML yazılmış bir [Sigma](https://sigmahq.io) kuralıdır. Desteklenmeyen bir şey varsa kural kaydedilirken gerekçesiyle reddedilir; hiçbir şey sessizce
yok sayılmaz.

```yaml
title: Backup removed
id: acme.backup-tampering
level: high
logsource: {product: linux, service: backup}
detection:
  selection:
    message|contains: 'backup removed by'
  test:
    user: ci
  condition: selection and not test
openlog:
  finding: 'Backup removed by {user}'
  item: '{user}'
  remediation: Restore the backup and ask the user.
  extract:
    - 'removed by (?P<user>\S+)$'
  tests:
    - {expect: match, program: backup, message: 'backup removed by mallory'}
    - {expect: clean, program: backup, message: 'backup removed by ci'}
```

| Anahtar | Desteklenen |
|---|---|
| `id` | `a-z0-9._-`, en çok 100. `openlog.` ayrılmıştır. Sonradan değişemez |
| `level` | `critical`, `high`, `medium`, `low`, `informational` |
| `logsource` | `product: linux`; `service`: `sshd`, `sudo`, `su`, `cron`, `auditd`, `journald`, `auth` ve `syslog` (herhangi bir program) ya da bir programın adı. Bunun yerine `category` verilebilir: `process_creation`, `network_connection`, `file_event`; [güvenlik sensörünün](security-sensor.md) olayları üzerindedir, §6 |
| alanlar | `message`, `program`, `pid`, `unit`, `command`, `source`, `file.path`, `host.name`, `syslog.host` ve `openlog.extract`'in buldukları |
| modifier | `contains`, `startswith`, `endswith`, `re` (RE2), `re\|i`, `all`. `re` dışında büyük/küçük harf fark etmez. `*` ve `?` joker karakterleri yok |
| `condition` | `and`, `or`, `not`, parantez, `1 of x*`, `all of x*`, `1 of them`, `all of them`. `timeframe` ve toplama yok; `correlate`'e bak |

Her eşleşme yolunun, mesajda geçen en az 4 karakterlik bir metne ihtiyacı vardır. ClickHouse bununla süzer; böyle bir metni olmayan kural her log satırını
okumak zorunda kalırdı.

`openlog` bloğu, Sigma'da karşılığı olmayan şeyleri taşır:

| Anahtar | Anlamı |
|---|---|
| `extract` | mesaj üzerinde adlandırılmış gruplu RE2 kalıpları. Verildiyse biri eşleşmek zorundadır. `src_ip` ayrıca `src_net` üretir: adresin kendisi ya da IPv6 adresinin /64'ü |
| `finding`, `item` | `{alan}` ile başlık ve item. `{pid}` ve `{message}` reddedilir: her olay yeni bulgu olurdu |
| `learn` | `{value, days}`: yalnızca o host'ta daha önce görülmemiş değerleri bildirir. Öğrenme `days` gün sürer (varsayılan 7) ve şunların geç olanından başlar: host'un sistem logu ilk göründü, kural açıldı |
| `correlate` | `{selection, extract, same, count, within}`: yalnızca aynı host'ta, `same` alanları eşit en az `count` adet `selection` olayı en çok 1 sa önce geldiyse bildirir |
| `tests` | `match` olması ya da `clean` kalması gereken örnekler. Örnekleri farklı sonuçlanan kural kaydedilemez |

Bir organizasyonun 100 kendi kuralı olabilir. Öğrenilen ya da bir kez bildirilen değer bilinir kalır: oradan sonraki girişler açık bulguyu günceller, kapalı olanı
yeniden açmaz. Kuralı açmak öğrenmeyi yeniden başlatır.

**Yerleşik kurallar** (`internal/security/rules`); her birinin Debian, Ubuntu ve RHEL örnekleri vardır. Kurallar, bulgular ve bildirimler İngilizcedir; konsollar
openlog'un kendi yazdığı metinleri kural id'siyle Türkçe de gösterir (`web/src/i18n/rules.tr.json`):

| Kural | Önem |
|---|---|
| `openlog.ssh-login-new-source` host için yeni bir adresten SSH girişi | high |
| `openlog.ssh-success-after-failures` 30 dk içinde aynı adresten 5 başarısız denemeden sonra parolayla giriş | critical |
| `openlog.ssh-password-login` parolayla SSH girişi | medium |
| `openlog.sudo-new-user` bir kullanıcının ilk sudo kullanımı | medium |
| `openlog.sudo-refused` sudo reddedildi ya da 3 yanlış parola | high |
| `openlog.account-created` login shell'i olan hesap oluşturuldu | high |
| `openlog.account-root-id` kullanıcı id'si 0 olan ikinci hesap | critical |
| `openlog.privileged-group` sudo, wheel, docker… grubuna üye eklendi | high |
| `openlog.password-changed` parola değişti | medium |
| `openlog.log-tampering` sistem logu sudo ya da cron ile silindi, boşaltıldı veya kapatıldı | critical |
| `openlog.journal-reset` journal istek üzerine döndürüldü ya da bozulup yenilendi | medium |
| `openlog.suspicious-command` shell'e aktarılan indirme, ağa bağlı shell, gizlenmiş içerik, /tmp'den çalışan cron işi | critical |

Dört kural da openlog'un kendi girişi hakkındadır (`logsource: {product: openlog, category: sign_in}`, yalnızca yerleşik kurallar). API'nin organizasyon üyeleri için saydığı başarısız girişleri okur ([postgres.md](/tr/contracts/postgres)),
log ya da host istemez ve dakikada bir değerlendirilirler. Konu hesaptır (`account`, adı e-posta adresidir) ya da adrestir (`address`).

| Kural | Önem |
|---|---|
| `openlog.signin-failures` bir hesap için saatte 10 ya da günde 20 başarısız giriş; saat başına bir olay | medium |
| `openlog.signin-after-failures` önceki saat içinde oradan 5 ya da her yerden 10 başarısız denemeden sonra, hesabın hiç kullanmadığı bir yerden giriş | high |
| `openlog.signin-code-failures` doğru parola ve yanlış ikinci adım, saatte 5 kez | high |
| `openlog.signin-many-accounts` bir adresten bir saatte organizasyonun 5 hesabı için başarısız giriş | medium |

Güvenlik sensörünün olayları ve host'ların kendisi hakkındaki kurallar (`openlog.sensor-*`, `openlog.host-*`) [security-sensor.md](security-sensor.md) §6'dadır. DMARC raporlarıyla ilgili olanlar
(`openlog.dmarc-*`, `logsource: {product: openlog, category: dmarc}`) [dmarc.md](/tr/contracts/dmarc) §3'te, programların kaynağıyla ilgili olanlar (`openlog.program-*`, `openlog.image-unknown-origin`, kategori `program_origin`)
[program-origin.md](/tr/contracts/program-origin) §5'tedir. Bu kategoriler yalnızca yerleşik kurallar içindir.

## 5. Değerlendirme {#_5-evaluation}

Kurallar işletim sisteminin loglarını okur: journald ve syslog'un yazdığı dosyalar (`auth.log`, `secure`, `syslog`, `messages`, `cron`…). Container'lar ve
uygulamalar dışarıda kalır, çünkü yazdıkları host hakkında bir şey kanıtlamaz. Infra agent bu logları yalnızca istenirse gönderir (`logs.journald.enabled` ya da
`logs.files`; ikisi de varsayılan olarak kapalı); **bunlar olmadan hiçbir kural eşleşemez**. Yerel bir kullanıcının başka bir program adıyla yazdığı satır
(`logger -t sshd`) journal'da tanınır, dosyada tanınmaz. Başkalarının loglarını syslog ile toplayan host, kendisi olarak raporlanır.

openlog'un kendi tarayıcısının tarama sırasında host logunda yol açtıkları dar koşullarla dışarıda bırakılır ve taramayla birlikte saklanır ([scanner.md](/tr/contracts/scanner) §6).

`openlog-alert` her organizasyonu dakikada bir, iki akışta (yerleşik ve kendi kuralları) değerlendirir; her akış lease ile tek pod'a aittir
(`security_rule_streams`). Hiçbir şey kaçmaz, hiçbir şey iki kez sayılmaz:

- akışın imleci ancak bulgular saklandıktan sonra ilerler; çökme işi tekrarlatır, kaybettirmez; tekrar zararsızdır (§2);
- her çalışma son 3 dakikayı yeniden okur, sınırına (50.000 aday satır) takılan çalışma kaldığı yerden sürer;
- son 2 saat için 5 dakikada bir, son 3 gün için saatte bir, her on dakikanın kayıt sayısı son değerlendirildiği andaki sayıyla karşılaştırılır ve değişen
  yeniden değerlendirilir. Agent'ın kesintiden sonra gönderdikleri böyle bulunur. 3 günden geç gelen loglar değerlendirilmez.

Kurallar açıldıkları andan itibaren geçerlidir, eski loglara uygulanmaz. Fazla büyük sorgu yarı zaman aralığıyla yeniden denenir, hiçbir zaman atlanmaz;
`GET /security/rules` her akışın nereye kadar okuduğunu ve son hatasını gösterir. Metrikler: `openlog_security_rule_runs_total`,
`openlog_security_findings_total`, `openlog_security_rule_lag_seconds`. `OPENLOG_SECURITY_RULES_ENABLED=false` kuralları durdurur
([config.md](/tr/contracts/config)).

## 6. Bildirimler {#_6-notifications}

Bulgular [alerting.md](/tr/contracts/alerting) §5'teki alarm kanallarını, routing kurallarını, mute'ları ve outbox'ı kullanır; ikinci bir yol yoktur.

- **Anında:** critical ve high `event` bulguları ile `openlog.sensor-silent`, `openlog.host-key-pending`, `openlog.host-exploited-package` ve `openlog.program-changed` durumları, açıldıklarında ya da yeniden açıldıklarında. Organizasyon ve saat başına en çok 30; kalanı özeti bekler ve son
  mesaj bunu söyler.
- **Günlük özet:** açılan diğer her şey, `digest_timezone` diliminde `digest_hour` saatinde (varsayılan 08:00 UTC). Yalnızca yeni bir şey varsa gönderilir;
  PagerDuty ve Opsgenie'ye gitmez.
- Açık bir bulgu hiçbir zaman tekrar hatırlatılmaz.

Routing kuralları `security_finding` ve `security_digest` kural türlerini, önemi (`critical` → `critical`, `high` → `warning`, diğerleri → `info`) ve
`host.id`, `host.name`, `security.severity`, `security.source`, `security.rule`, `security.kind`, `security.subject` label'larını görür. Hiçbir kural eşleşmezse
güvenlik ayarlarındaki kanallar kullanılır; kanal seçilmemişse bir şey gönderilmez ve bulgular özeti bekler. `rule_ids` içermeyen ve label'larla
eşleşen bir mute, mesajı bitişine kadar erteler.

Webhook'lar `security.finding` ve `security.digest` olaylarını bilinen payload ile, bulgu `incident` alanlarında olacak şekilde alır. PagerDuty ya da
Opsgenie'ye bildirilen bulgu orada elle kapatılır.

**Açığı olan paketler.** Kurulu paketlerdeki açıkların çoğu bulgu üretmez: bir host'ta yüzlercesi olur ve onları ele alacağın yer açık listesidir. Biri üretir,
`openlog.host-exploited-package` (yüksek): CISA'nın kullanılan açıklar kataloğunda olan bir açığı taşıyan paket; düzeltmesi olsun olmasın. Host ve paket başına tek
bulgu vardır; aynı pakette kullanılan yeni bir açık ikinci bulgu açmaz. Çalışmadığı bilinen paketler, örneğin eski bir kernel, dışarıda kalır. Eşleştiricinin
sonucuna beş dakikada bir bakılır ve paket güncellenince bulgu kapanır. Uygulamaların kütüphaneleri henüz bulgu üretmez.

## 7. Dış tarayıcı sonuçları {#_7-results-of-external-scanners}

`POST /api/v1/security/results` openlog'un kendi biçimini alır:

```sh
curl -fsS https://apm.resoft.org/api/v1/security/results \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" -H 'Content-Type: application/json' -d '{
  "run": {"id": "2027-01-05T02:00", "scanner": "nuclei", "scope": ["domain:example.com"], "status": "complete",
          "started_at": "2027-01-05T02:00:00Z", "next_within_seconds": 93600},
  "findings": [{"rule_id": "exposed-admin", "severity": "high", "title": "Admin page is public",
                "subject": {"type": "domain", "id": "example.com"}, "item": "443/tcp",
                "evidence": [{"text": "GET /admin 200"}]}]}'
```

`POST /api/v1/security/results/sarif` bir aracın yazdığı SARIF 2.1.0 dosyasını olduğu gibi alır; gerisi sorgudadır:

```sh
curl -fsS "https://apm.resoft.org/api/v1/security/results/sarif?scanner=semgrep&run_id=$CI_JOB_ID&scope=repository:acme/shop&status=complete&started_at=$STARTED&next_within=26h" \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" -H 'Content-Type: application/sarif+json' --data-binary @results.sarif
```

| `run` alanı | Anlamı |
|---|---|
| `scanner` | araç, `a-z0-9._-`; bulgularının `source` değeri. `rules`, `openlog` ve `openlog-` ile başlayan adlar ayrılmıştır |
| `id` | tarayıcının bu çalışmaya verdiği id. Bitmiş bir çalışmayı yeniden göndermek hiçbir şeyi değiştirmez (`duplicate: true`) |
| `scope` | nelere bakıldığını söyleyen 1–100 ad. Her bulgu bunlardan birindedir |
| `status` | `complete`: kapsamdaki her şeye bakıldı. `partial`: bir kısmına. `failed`: hiçbir sonuç çıkarılamaz |
| `started_at` | çalışmaları sıralar. Bir kapsamın son tam çalışmasından önce başlamış olan reddedilir (`409`) |
| `more` | aynı `id` ile başka istekler gelecek; çalışma bunu içermeyen ilk istekle biter. 5000'den çok bulgu ya da 16 MiB'tan büyük gövde için |
| `next_within_seconds` | sonraki çalışmanın ne kadar içinde beklendiği |

**Bulguyu yalnızca tam bir çalışma çözer:** aynı tarayıcının, çalışmanın kapsamlarındaki, bu çalışmanın ve daha yenisinin bildirmediği durum bulguları.
`complete` değerini yalnızca kapsamın tamamına bakıldıysa gönder: boş ve tam bir çalışma kapsamdaki her şeyi kapatır.

`partial` ya da `failed` olan, son isteği gelmeyen (6 saat) veya `next_within_seconds` içinde gelmeyen çalışma `openlog.scan-failed` ya da
`openlog.scan-overdue` bulgusunu açar; sonraki tam çalışma kapatır.

**SARIF.** Kimlik kural, dosya ve fingerprint'tir, hiçbir zaman satır değildir; bir kuralın bir dosyadaki fingerprint'siz sonuçları, satırlarını listeleyen tek
bulgudur. Önem `security-severity` değerinden (9, 7, 4), yoksa `level`'dan gelir. Bastırılmış, geçmiş ve artık olmayan sonuçlar alınmaz. Aracının başarısız
olduğunu söyleyen ya da `results` içermeyen dosya, `status` ne derse desin `partial` kaydedilir.

[openlog-scanner](/tr/contracts/scanner) kendi taramaları için aynı biçimi kullanır.

### 7.1 openlog içindeki kod için {#_7-1-for-code-inside-openlog}

`security.Store.Observe` olayları, `security.Store.ApplyRun` bir çalışmanın sonucunu yazar; ikisi de §2'deki garantileri korur. `Observe` bir `EventKey` ister;
bu, tek bir olayı tanımlar ve aynı olayı yeniden göndermeyi zararsız kılar. Host'un kanıtlanıp kanıtlanmadığını bilen kaynak
`Observation.HostVerified` alanını doldurur.

Host'taki bir değişikliği bildiren kaynak (örneğin eskisi gibi olmayan bir dosya) `Observation.Change` alanını ayarlar; o zaman yakınındaki
deployment'lar aranır (§10). Süreç, bağlantı ya da dosya değişikliği kaydeden kaynak `security.HostEventSource` arayüzünü uygular ve API'ye
`Server.SetHostEvents` ile verilir; zaman çizelgesi (§9) onları gösterir, böyle bir kaynak yokken `unavailable` der.

## 8. Saklama {#_8-storage}

| Tablo | İçeriği |
|---|---|
| `security_findings`, `security_finding_history`, `security_finding_events` | bulgular, geçmişleri ve sayılmış olayların anahtarları (16 gün) |
| `security_exceptions` | istisnalar, bitenler dahil |
| `security_settings`, `security_rules` | ayarlar; organizasyonun kuralları ve kapatılan yerleşik kurallar |
| `security_runs`, `security_scan_scopes` | çalışmalar (90 gün) ve tarayıcı ile kapsam başına sonuncusu |
| `security_rule_streams`, `security_scan_buckets`, `security_learning`, `security_baselines` | değerlendirmenin durumu (§5); öğrenilen değer 180 gün kullanılmazsa unutulur |

Bulgular, istisnalar ve kurallar organizasyonun veri dışa aktarımına dahildir. ClickHouse'a bir şey yazılmaz.

## 9. Bulgunun zaman çizelgesi {#_9-timeline-of-a-finding}

`GET /api/v1/security/findings/{id}/timeline`, bir bulgunun çevresinde aynı host, servis veya adres hakkında openlog'un bildiklerini zaman sırasıyla
listeler (D-164). Yönetici ya da sahip ister; her okuma `security.finding.timeline` olarak denetim kaydına yazılır.

**Gösterdiği korelasyondur, nedensellik değildir.** Olaylar zaman olarak yakındır; `relation`, bulguyla başka neyi paylaştıklarını söyler. Hiçbir şey birinin
diğerine neden olduğunu söylemez; hiçbir okuyan bunu kaçırmasın diye cevap `"basis": "correlation"` alanını taşır.

| Kaynak | Gösterdiği | Neye göre aranır |
|---|---|---|
| `findings` | bulgunun kendi kanıtı; o sırada görülen, açılan ya da kapanan başka bulgular | aynı konu ya da bulgunun adını verdiği adres |
| `requests` | `request_probe`: `/.env` ya da `/.git/` gibi yollara veya bilinen tarama araçlarından gelen istekler ve kaçının başarıyla yanıtlandığı. `status_burst`: bir dakikada en az 10 reddedilen (401, 403), 20 bulunamayan (404) ya da 10 başarısız (5xx) istek. `new_route`: önceki 7 günde kullanılmamış route. `address_requests`: bulgunun adını verdiği adresten herhangi bir servise gelen istekler | host, servis, adres |
| `errors` | hata grupları; daha önce hiç görülmemişse `new` işaretli | host, servis |
| `logins` | SSH girişleri, adrese ve on dakikaya göre gruplanmış başarısız girişler, `sudo` ve `su` | host |
| `changes` | aralığı pencereyle kesişen iki snapshot arasındaki envanter değişiklikleri | host |
| `deployments` | host'taki servislerin deployment'ları | host, servis |
| `host_events` | bir sensörün kaydettiği süreçler, bağlantılar ve dosya değişiklikleri | host |

`before` ve `after` (varsayılan `1h`, en çok `24h`) `at` anından sayılır: varsayılan olarak olay bulgusunun en yeni olayı, durum bulgusunun açıldığı an.
Her kaynak en çok 200 olay ekler; `at` anına en yakın `limit` (300) tanesi kalır.

**`sources`, listenin gösteremediğini söyler.** Başarısız olan, kesilen ya da burada bulunmayan kaynak durumuyla birlikte adlandırılır, çünkü boş liste
"hiçbir şey olmadı" diye okunmamalıdır. Saklama süresi dolan veri iz bırakmadan yoktur: varsayılan olarak trace'ler 7, loglar 14, değişiklikler 90 gün saklanır.

Sınırlar:

- İstekler saklanan trace'lerden sayılır. Örneklenen bir servisin eşiğe ulaşması için daha çok istek gerekir ve seyrek bir yoklama eksik olabilir.
- İstek adrese göre ancak span'de adres varsa bulunur: `client.address`, `http.client_ip`, `network.peer.address`, `net.sock.peer.addr` ya da `net.peer.ip`.
  openlog agent'larının azı bunu gönderir ve bir proxy'nin arkasında karşı taraf proxy'dir.
- Adres, bulgunun öğesinden ve `src_ip` gibi kanıt alanlarından gelir, en çok 5 tane. Girişler için host'un sistem logları gerekir (§5).
- Yollar sorgu kısmı olmadan gösterilir ve gizli bilgiler maskelenir. Tüm başlıklar ve ayrıntılar dışarıdan gelen metindir.

## 10. Değişikliğin yanındaki deployment'lar {#_10-deployments-next-to-a-change}

Bir sürümün dakikalarındaki değişiklik genellikle o sürümdür. openlog, host'taki servislerin deployment'larını ([apm.md](/tr/contracts/apm) §12) değişikliğin
yanında adlandırır ve değişikliği daha aşağıda sıralar. **Hiçbir zaman gizlemez.**

- **Pencere:** yeni sürümün ilk isteği değişiklikten en çok 30 dakika sonra ya da en çok 15 dakika önce gelir.
- **Envanter değişiklikleri** ([api.md](/tr/contracts/api#inventory-changes)): bir sürüm bu kategoriyi (paket, port, birim, servis, konteyner) genellikle
  değiştiriyorsa ve iki snapshot'ın arası en çok 3 saatse `during_deployment` true olur. Böyle bir değişiklik kendi snapshot'ı içinde en sonda listelenir;
  `sort=relevance` hepsini en sona koyar. Yeni bir kullanıcı ya da kernel modülü, ne deploy edilmiş olursa olsun yerinde kalır.
- Değişiklik bildiren **bulgular** (§7.1), saydıkları değişikliklerin *hepsi* bir pencerenin içindeyse `deployments` alır. Aynı önemdeki diğer bulgulardan
  sonra sıralanırlar. Motor son değişiklikten sonra 2 saat bakar; yeni bir değişiklik, o da aranana kadar etiketi kaldırır.

**Deployment'ın değiştirmediği şeyler:** önem, durum, düzeltme hedefi, bildirimler, alarm kuralları (`inventory_change` dahil), saklama süresi ve sayılar.

**Neden bu kadar az.** Deployment, trace'lerdeki yeni bir `service.version` değeridir ve trace göndermek için yalnızca her uygulama sunucusunda bulunan lisans
anahtarı yeter. İçeri giren biri deploy yapabilir ya da değişiklikten önce veya sonra yeni sürümlü tek bir span gönderebilir. Bunun kazandırdığı tek şey,
eşitler arasında daha aşağıda bir yer ve kontrol edilecek deployment'ı söyleyen bir etikettir. Etiket tek bir host'u değil servisi kapsar: yalnızca başka bir
host'a ulaşmış sürüm de sayılır.

## 11. Uyum görünümü {#_11-compliance-view}

`GET /api/v1/security/compliance`, **CIS Controls v8** ve **ISO/IEC 27001:2022 Ek A** maddelerini numarasıyla listeler: openlog'da her birinin bir kısmını neyin izlediğini ve ne
bulduğunu gösterir (D-164). Yönetici ya da sahip ister.

**Bu bir haritadır, denetim değildir.** Maddeler, hiçbir telemetride olmayan süreçleri ve kanıtları da ister. openlog hiçbir zaman bir maddenin karşılandığını söylemez; buradaki hiçbir
durum sertifika değildir. Kısa açıklamalar openlog'un kendi ifadesidir; maddelerin kendisi iki belgededir.

| `status` | Anlamı |
|---|---|
| `no_open_findings` | şu anda en az bir kontrol izliyor ve açık bulgu yok |
| `open_findings` | açık ya da onaylanmış bulgu var; onu bulan kontrol sonradan durmuş olsa da |
| `not_monitored` | şu anda hiçbir kontrol izlemiyor |

Kabul edilen riskler `accepted` içinde sayılır ve maddeyi açık yapmaz. Her madde kontrollerini listeler; üç kontrolünden biri izleyen madde, eksik olan ikisini gösterir.
`total` belgedeki madde sayısıdır: 153 ve 93. Listede olmayanlar izlenmiyor.

| Kontrol | Ne zaman izler |
|---|---|
| `rule:<id>`, her yerleşik kural için bir tane (§4) | kural açık, kurallar son bir saatte hatasız çalışmış ve son 24 saatte sistem logu gelmiş |
| `system_logs` | son 24 saatte bir host sistem logunu göndermiş |
| `host_inventory` | son 24 saatte bir host envanter göndermiş |
| `host_vulnerabilities`, `app_libraries` | duyurular son 7 günde eşitlenmiş; envanteri olan bir host ya da kütüphane listesi olan, çalışan bir servis var |
| `scan_network`, `scan_web`, `scan_code`, `scan_image` | böyle bir kapsam için tarayıcının son çalışması tam, gecikmemiş ve 35 günden eski değil |

Kontrol izlemiyorsa `reason` alanı `disabled`, `no_data`, `failing` ya da `outdated` olur. Bir kontrolün izlemesi için tek bir host, servis ya da kapsam yeter: görünüm *her* host'un
kapsandığını söylemez.

Taramanın neyi kapsadığı, kapsamının önekinden (`host:`, `network:`, `domain:`, `url:`, `repository:`, `image:`), yoksa openlog'un tanıdığı tarayıcının adından anlaşılır. Kendi
kurallarının ve yerleştirilemeyen taramaların bulguları hiçbir maddeye girmez; `unmapped_open` bunları sayar. Taramalara ait bir kontrol, açık
bulgularının `sources` listesini verir; konsollar açık olana bununla, bir kurala ise id'siyle bağlanır.

Harita `internal/security/compliance.go` dosyasındadır. Yeni bir yerleşik kural oraya yerleştirilmezse bir test hata verir.

Güvenlik sensörünün tabloları [security-sensor.md](security-sensor.md) içindedir. DMARC raporlarınınki [dmarc.md](/tr/contracts/dmarc), build'lerin ve çalışan programlarınki [program-origin.md](/tr/contracts/program-origin) içindedir.
