# Sözleşme: Güvenlik bulguları (D-161)

openlog, zaten sakladığı loglar üzerinde güvenlik kurallarını çalıştırır, dış tarayıcıların sonuçlarını içeri alır ve ikisini de durumu, sahibi ve
düzeltme hedefi olan **bulgular** olarak tutar.

Bu dosya `security_*` tabloları (`migrations/postgres/0112_security_findings.sql`, `0113_security_notifications.sql`), `internal/security` paketi ve
`/api/v1/security/*` API'si ([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)) için bağlayıcıdır.
Yalnızca PostgreSQL auth modunda çalışır.

## 1. Bulgular {#_1-findings}

| Parça | Anlamı |
|---|---|
| `source` | `rules` (log kuralları, §4), `openlog` (taramanın kendisi hakkında, §7), `openlog-checks` (organizasyonun bir sorgusu, [custom-checks.md](custom-checks.md)) veya bir tarayıcının adı |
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
edilmiş olur. openlog'un bir şeyi artık görmediğini söyleyen bulgu (sensör susuyor ya da olay kaybediyor, loglar kesildi, veritabanının denetim kaydı durdu, özel kontrol bildirmiyor, yedek denenmiyor) en çok 7 gün kabul edilebilir: kabul edilmişi bunu sessiz tutardı.

**Düzeltme hedefi** critical, high, medium ve low için 1, 7, 30 ve 90 gündür ve bulgunun son açıldığı andan sayılır. Organizasyon değiştirebilir. `info`
için hedef yoktur.

Çözülmüş bulgular 400 gün sonra silinir.

## 3. Yetkiler {#_3-permissions}

| Yetki | Ne | Kim |
|---|---|---|
| `security.read` | bulgular, istisnalar, kurallar, taramalar, ayarlar | admin, owner ve `security_reader` rolündeki API anahtarları |
| `security.write` | onaylama, çözme, yeniden açma, atama, not, kabul, kurallar, ayarlar | admin, owner |
| `security.review.manage` | AI ile incelemenin ayarları, anahtarı ve notları ([security-review.md](/tr/contracts/security-review)); inceleme istemek `security.write`'tır | oturum açmış admin, owner; cihazda yeniden doğrulamayla |
| `security.block` | bir adresin güvenlik duvarında engellenmesini onaylamak, güvenlik duvarı tanımlamak ([blocking.md](/tr/contracts/blocking)) | admin, owner; cihazda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device) |
| `security.checks.manage` | özel kontrol yazmak ve sorgusunu denemek ([custom-checks.md](custom-checks.md) §7) | admin, owner; cihazda yeniden doğrulamayla |
| `security.ingest` | `POST /security/results` ve `/security/results/sarif` | admin, owner ve `findings_writer` rolündeki API anahtarları; elindeki tarama için `scanner` rolü |
| `security.reports.ingest` | `POST /security/dmarc/reports` ([dmarc.md](/tr/contracts/dmarc)) | admin, owner ve `findings_writer` rolündeki API anahtarları |
| `security.builds.ingest` | `POST /security/builds` ([program-origin.md](/tr/contracts/program-origin)) | admin, owner ve `build_writer` rolündeki API anahtarları |

Bulgular bir organizasyonun zayıf yerlerini söyler; bu yüzden member ve viewer görmez. Yetkiler `internal/auth/roles.go` içindeki matrisin satırlarıdır;
tek bir üyeye ayrıca verilemez.

`findings_writer` yalnızca API anahtarları için bir roldür. Böyle bir anahtar sonuç ve DMARC raporu gönderir, başka hiçbir şey yapamaz, okuyamaz da; kendi tarayıcılarında bunu kullan. openlog'un kendi tarayıcısının ayrı rolü ve yetkileri vardır ([scanner.md](/tr/contracts/scanner) §1).

`build_writer` da yalnızca API anahtarları için bir roldür. Böyle bir anahtar bir CI'ın ne ürettiğini bildirir, başka hiçbir şey yapamaz, okuyamaz da. `findings_writer`'dan ayrıdır, çünkü gönderdiği şey bulguların kaybolmasına yol açar.

`security_reader` da yalnızca API anahtarları için bir roldür. Böyle bir anahtar `viewer` anahtarının okuduklarını okur, ayrıca `security.read` yetkisi vardır ve hiçbir şeyi değiştirmez. Bulguları inceleyen
araçlarda ([`openlog-mcp`](/tr/operations/mcp) gibi) bunu kullan: bulgu metninin bir kısmını saldırgan seçer ve onu okuyan aracın anahtarı bulgu kapatamamalıdır. Oluşturmak admin veya owner ister.

Audit log: `security.finding.view` (ayrıntının her okunuşu), `security.finding.timeline` (§9), `security.finding.evidence` (sensörün yazdıkları, [security-sensor.md](security-sensor.md) §11), `.acknowledge`, `.reopen`, `.resolve`, `.assign`, `.note`,
`security.exception.create`, `.revoke`, `security.rule.create`, `.update`, `.enable`, `.disable`, `.strict`, `.delete`, `security.learning.end`, `security.learned.remove`, `security.expected.add`, `.remove` (§4.1), `security.settings.update`,
`security.results.ingest`. Özel kontrollerinkiler [custom-checks.md](custom-checks.md) §7'dedir.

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
| `logsource` | `product: linux`; `service`: `sshd`, `sudo`, `su`, `cron`, `auditd`, `journald`, `auth` ve `syslog` (herhangi bir program) ya da bir programın adı. Bunun yerine `category` verilebilir: `process_creation`, `network_connection`, `file_event`; [güvenlik sensörünün](security-sensor.md) olayları üzerindedir, §6. `database_activity` izlenen bir veritabanının logu üzerindedir ([custom-checks.md](custom-checks.md) §5) |
| alanlar | `message`, `program`, `pid`, `unit`, `command`, `source`, `file.path`, `host.name`, `syslog.host` ve `openlog.extract`'in buldukları |
| modifier | `contains`, `startswith`, `endswith`, `re` (RE2), `re\|i`, `all`. `re` dışında büyük/küçük harf fark etmez. `*` ve `?` joker karakterleri yok |
| `condition` | `and`, `or`, `not`, parantez, `1 of x*`, `all of x*`, `1 of them`, `all of them`. `timeframe` ve toplama yok; `correlate`'e bak |

Her eşleşme yolunun, mesajda geçen en az 4 karakterlik bir metne ihtiyacı vardır. ClickHouse bununla süzer; böyle bir metni olmayan kural her log satırını
okumak zorunda kalırdı.

`openlog` bloğu, Sigma'da karşılığı olmayan şeyleri taşır:

| Anahtar | Anlamı |
|---|---|
| `extract` | mesaj üzerinde adlandırılmış gruplu RE2 kalıpları. Verildiyse biri eşleşmek zorundadır. `src_ip` ayrıca `src_net` (adresin kendisi ya da IPv6 adresinin /64'ü) ve `src_listed` üretir: adres herkese açık bir listedeyse (§13) `c2`, `hijacked` ya da `tor`, değilse boş. Örnekte `listed` ile yazılır |
| `finding`, `item` | `{alan}` ile başlık ve item. `{pid}` ve `{message}` reddedilir: her olay yeni bulgu olurdu |
| `learn` | `{value, days}`: yalnızca o host'ta daha önce görülmemiş değerleri bildirir. Öğrenme `days` gün sürer (varsayılan 7) ve şunların geç olanından başlar: host'un sistem logu ilk göründü, kural açıldı |
| `expected` | `{kind, finding}`, yalnızca yerleşik kurallarda: bu türdeki beklenen kayıtlar kurala uygulanır ve kuralın kendi başlığı olan bir katı kipi vardır (§4.1) |
| `correlate` | `{selection, extract, same, count, within}`: yalnızca aynı host'ta, `same` alanları eşit en az `count` adet `selection` olayı en çok 1 sa önce geldiyse bildirir |
| `tests` | `match` olması ya da `clean` kalması gereken örnekler. Örnekleri farklı sonuçlanan kural kaydedilemez |

Bir organizasyonun 100 kendi kuralı olabilir. Öğrenilen ya da bir kez bildirilen değer bilinir kalır: oradan sonraki girişler açık bulguyu günceller, kapalı olanı
yeniden açmaz. Kuralı açmak öğrenmeyi yeniden başlatır. Bunun görülebilen ve değiştirilebilen kısmı §4.1'dedir.

**Yerleşik kurallar** (`internal/security/rules`); her birinin Debian, Ubuntu ve RHEL örnekleri vardır. Kurallar, bulgular ve bildirimler İngilizcedir; konsollar
openlog'un kendi yazdığı metinleri kural id'siyle Türkçe de gösterir (`web/src/i18n/rules.tr.json`):

| Kural | Önem |
|---|---|
| `openlog.ssh-login-new-source` host için yeni bir adresten SSH girişi; katı kipte beklenmeyen her giriş | high |
| `openlog.ssh-success-after-failures` 30 dk içinde aynı adresten 5 başarısız denemeden sonra parolayla giriş | critical |
| `openlog.ssh-guessing-inside` özel bir adresten (10/8, 172.16/12, 192.168/16, 100.64/10, fc00::/7) 10 dk içinde 20'den fazla başarısız SSH girişi; internetten gelen gürültüdür, bildirilmez | high |
| `openlog.ssh-password-login` parolayla SSH girişi | medium |
| `openlog.ssh-login-listed` zararlı yazılım yöneten sunucular ya da suç ağları listesindeki (§13) bir adresten SSH girişi | critical |
| `openlog.ssh-login-tor` Tor üzerinden SSH girişi; hesap başına tek bulgu | high |
| `openlog.ssh-decoy-account` yem SSH hesabı denendi ([security-operations.md](security-operations.md) §1); ad yazılana kadar kapalı | critical |
| `openlog.sudo-new-user` bir kullanıcının ilk sudo kullanımı; katı kipte beklenmeyen her kullanım | medium |
| `openlog.sudo-refused` sudo reddedildi ya da 3 yanlış parola | high |
| `openlog.su-refused` su bir kullanıcı için 10 dk içinde 3 kez reddedildi | high |
| `openlog.account-created` login shell'i olan hesap oluşturuldu | high |
| `openlog.account-root-id` kullanıcı id'si 0 olan ikinci hesap | critical |
| `openlog.privileged-group` sudo, wheel, docker… grubuna üye eklendi | high |
| `openlog.password-changed` parola değişti | medium |
| `openlog.account-shell` girişe kapalı bir hesaba kabuk verildi | high |
| `openlog.account-changed` hesap silindi, kilidi açıldı ya da kullanıcı kimliği veya kabuğu değişti | medium |
| `openlog.log-tampering` sistem logu sudo ya da cron ile silindi, boşaltıldı veya kapatıldı | critical |
| `openlog.journal-reset` journal istek üzerine döndürüldü ya da bozulup yenilendi | medium |
| `openlog.no-security-channel` ciddi bir bulgu hiçbir kanala gitmiyor ([security-operations.md](security-operations.md) §13) | high |
| `openlog.journal-lost` journal'ın en yeni kayıtları silindi ([security-operations.md](security-operations.md) §3) | high |
| `openlog.suspicious-command` shell'e aktarılan indirme, ağa bağlı shell, gizlenmiş içerik, /tmp'den çalışan cron işi | critical |

Dört kural da openlog'un kendi girişi hakkındadır (`logsource: {product: openlog, category: sign_in}`, yalnızca yerleşik kurallar). API'nin organizasyon üyeleri için saydığı başarısız girişleri okur ([postgres.md](/tr/contracts/postgres)),
log ya da host istemez ve dakikada bir değerlendirilirler. Konu hesaptır (`account`, adı e-posta adresidir) ya da adrestir (`address`).

| Kural | Önem |
|---|---|
| `openlog.signin-failures` bir hesap için saatte 10 ya da günde 20 başarısız giriş; saat başına bir olay | medium |
| `openlog.signin-after-failures` önceki saat içinde oradan 5 ya da her yerden 10 başarısız denemeden sonra, hesabın hiç kullanmadığı bir yerden giriş | high |
| `openlog.signin-code-failures` doğru parola ve yanlış ikinci adım, saatte 5 kez | high |
| `openlog.signin-many-accounts` bir adresten bir saatte organizasyonun 5 hesabı için başarısız giriş | medium |

Güvenlik sensörünün olayları ve host'ların kendisi hakkındaki kurallar (`openlog.sensor-*`, `openlog.host-*`) ve sunucunun ayarları hakkındakiler (`openlog.posture-*`) [security-sensor.md](security-sensor.md) §6 ve §10'dadır; veritabanları ve özel kontroller hakkındakiler (`openlog.database-*`, `openlog.check-*`) [custom-checks.md](custom-checks.md) §5 ve §6'dadır. DMARC raporlarıyla ilgili olanlar
(`openlog.dmarc-*`, `logsource: {product: openlog, category: dmarc}`) [dmarc.md](/tr/contracts/dmarc) §3'te, openlog'un kendi yedekleriyle ilgili olanlar (`openlog.installation-*`, kategori `installation`, openlog'un sorunları bildirilen organizasyonda) [server-health.md](/tr/operations/server-health#the-weekly-restore-test)'de, programların kaynağıyla ilgili olanlar (`openlog.program-*`, `openlog.image-unknown-origin`, kategori `program_origin`)
[program-origin.md](/tr/contracts/program-origin) §5'tedir. Bu kategoriler yalnızca yerleşik kurallar içindir.

### 4.1 Öğrenme, beklenen kayıtlar ve katı kip {#_4-1-learning-expected-entries-and-strict-mode}

Öğrenen bir kural, işi bitene kadar yeni olan hakkında bir şey söylemez ve o sırada zaten içeride olan biri normal sayılır. Bu yüzden iki konsol da hangi kuralların öğrendiğini, bunun host başına ne zamana kadar sürdüğünü,
hangi kuralların baştan beri bildirdiğini ve agent'ı olduğu halde hangi host'ların hiç sistem logu göndermediğini söyler; log göndermeyen host'ta log kuralları hiçbir şey göremez (`GET /security/learning`). Günlük özet ve bulguların
gittiği bir kanalın deneme mesajı da bunu söyler.

**Öğrenilenler** (`GET /security/learned`): SSH girişlerinde kullanıcı ve kaynak, sudo'da kullanıcı ve hedef kullanıcı, giden bağlantılarda [security-sensor.md](/tr/contracts/security-sensor) §6'daki bağlantılar, bir kişinin ilk programında (`openlog.sensor-new-program`) kişi ve program; her biri host başına, ilk ve son
zamanı ve sayısıyla. SSH hâlâ kaynağa göre karşılaştırılır: bilinen bir adresten gelen ikinci kullanıcı yeni sayılmaz, ama listelenir. Sayı bir alt sınırdır: aynı kaydın daha yeni bir satırından sonra gelen eski satır sayılmaz.
Bu sürümden önce öğrenilenlerin kullanıcısı ve sayısı yoktur.

- Bir kaydı **kaldırmak**, bir sonraki görülmeyi yeni yapar; host hâlâ öğreniyorken de. Arkasında başka bir kullanıcı durdukça kaynak bilinir kalır. Kaldırılan bir bağlantı yalnızca alarmlar açıksa, host öğrenmesini bitirdiyse ve hiçbir kural izin vermiyorsa bildirilir.
- **Öğrenmeyi bitirmek** (`POST /security/learning/end`), her şey, bir kural, bir host ya da ikisi birden için yapılabilir ve o andan önce öğrenmeye başlamış olanlar için geçerlidir. Sonradan gelen bir host kendi 7 gününü (kişilerin programlarında 14) yine öğrenerek geçirir. Her
  bitiş saklanır ve olay, gerçekleştiği zamana göre değerlendirilir: bitişten önceye ait olup sonra gelen bir log öğrenilir, bildirilmez.

**Beklenen kayıtlar** (`security_expected`), neyin normal olduğunu öğrenmeye gerek kalmadan söyler:

| `kind` | Neyi karşılaştırır | Ne gerekir |
|---|---|---|
| `ssh_login` | kullanıcı, adres ya da ağ, host | kullanıcı ya da ağ |
| `sudo` | kullanıcı, hedef kullanıcı, komut, host | kullanıcı |

Boş alan hepsi demektir. `command`, tam yoluyla birlikte komut satırının tamamıdır ve içindeki `*` herhangi bir metindir; düzenli ifade değildir. Yalnızca ad yazılırsa reddedilir, çünkü herkesin yazabildiği bir dizindeki aynı adlı programı da
kapsardı. İçinde iki kez `USER=` ya da `COMMAND=` geçen bir sudo satırını yalnızca hedef kullanıcısı ve komutu olmayan bir kayıt kapsar: dizini ve argümanları kullanıcı seçer.

Bir kaydın kapsadığı şeyi kural bildirmez ve ondan bir şey öğrenmez. Diğer kurallar onu yine görür: parolayla, listedeki bir adresten ya da başarısız denemelerden sonra yapılan giriş eskisi gibi bildirilir. Kaydın bir gerekçesi vardır ve bitişi olabilir;
istisnadan farklı olarak bitiş zorunlu değildir. Bitişten ya da bir kişi kaydı kaldırdıktan sonra, daha önce ne öğrenilmiş olursa olsun bir sonraki görülme yenidir. Kayıt eklemek, tamamen kapsadığı açık bulguları ve eklendiği bulguyu ("Bu bekleniyor") kapatır.
`POST /security/expected/import` kullanıcı, ağ ve host satırlarını okur; tek bir satırda hata varsa hiçbir şey saklanmaz. Bir organizasyonun 2000 kaydı olabilir.

**Katı kip** (`PUT /security/rules/{id}/mode`) varsayılan olarak kapalıdır; `openlog.ssh-login-new-source` ve `openlog.sudo-new-user` için vardır. Açıldığı andan itibaren, öğrenilmiş olsun olmasın, beklenmeyen her şey bildirilir; seçilirse kendi önem
derecesiyle. Kullanıcı, kaynak ya da hedef kullanıcı, host ve gün (UTC) başına tek bulgu olur; günün sonraki olayları ona eklenir ve biri kapattıysa onu yeniden açmaz. Gün, `item`'ın parçasıdır; bu, §1'in tek istisnasıdır: yarınki giriş aynı
sorun değil, başka bir olaydır. Öğrenme arka planda sürer, böylece katı kipi kapatmak sıfırdan başlatmaz.

`scan_change` kategorisindekiler bir GitHub hesabında, alan adında ya da ağda son taramadan bu yana neyin yeni olduğunu söyler ([scanner.md](/tr/contracts/scanner) §4.4). Taramanın hedefi hakkında olaylardır:

| Kural | Önem |
|---|---|
| `openlog.github-access-key` GitHub hesabında yeni SSH anahtarı | high |
| `openlog.github-signing-key` commit imzalamak için yeni anahtar | high |
| `openlog.github-email` GitHub hesabında yeni e-posta adresi | high |
| `openlog.github-app` GitHub organizasyonunda yeni uygulama | high |
| `openlog.github-member` GitHub organizasyonunda yeni üye | medium |
| `openlog.github-collaborator` dışarıdan biri repoya erişim aldı ya da yetkisi arttı | high |
| `openlog.github-deploy-key` yeni deploy key | high |
| `openlog.github-webhook` yeni webhook ya da başka bir alıcı | high |
| `openlog.github-repository-public` gizli bir repo herkese açıldı | critical |
| `openlog.github-repository-new-public` yeni herkese açık repo | medium |
| `openlog.github-repository-gone` repo silindi ya da taşındı | high |
| `openlog.github-workflow-changed` workflow pull request olmadan değişti | medium |
| `openlog.github-workflow-stranger` aynısı; bir bot, GitHub'ın tanımadığı biri ya da repoda yeni biri yaptı | high |
| `openlog.github-clone-spike` gizli repo alışılmadık sıklıkta klonlandı | high |
| `openlog.domain-name-servers` alan adının isim sunucuları değişti | high |
| `openlog.domain-mail-servers` alan adının posta sunucuları değişti | high |
| `openlog.domain-certificate-name` daha önce hiçbir sertifikada olmayan bir ada sertifika | medium |
| `openlog.domain-lookalike-active` benzer bir alan adı e-posta almaya başladı | high |
| `openlog.domain-lookalike-registered` benzer bir alan adı kaydedildi | medium |
| `openlog.machine-port-new` agent'ı olmayan makinede yeni açık port ([discovery.md](/tr/contracts/discovery) §5) | medium |

Container image'larının içindekiler ve internetten erişilenler (`container_image`, `exposure`) §15 ve §16'dadır.

### 4.2 Form olarak kural {#_4-2-a-rule-as-a-form}

İki konsol da kuralı formla yazar; saklanan yine yukarıdaki YAML'dır (D-197). Dönüşüm sunucudadır, yani tektir: `POST /security/rules/form` YAML alıp formu, form alıp YAML'ı, log satırı alıp başlanacak bir formu döner. `GET /security/rules/templates` başlangıç kurallarını, `GET /security/rules/lines` sistem logunun en yeni satırlarını, her biçimden
birer tane olacak şekilde verir.

- **Koşullar**, hepsinin sağlanması gereken gruplardır: `all` (birlikte doğru olan satırlar), `any` (satır kümelerinden biri), `except` (hiçbiri). Satırın bir alanı, bir karşılaştırması ve değerleri vardır; değerlerden birinin uyması yeter. Selection adları saklanmaz; formun yazdığı kuralda `selection`, `one_of` ve `except` olurlar.
- **Formun gösteremediği** hiçbir zaman tahmin edilmez. `form` o zaman null'dur, `form_reason` nedenini söyler: `nested` (alternatifin içinde başka alternatifler), `expected` ve `builtin_source` (yalnız yerleşik kurallar), `broken` (derlenmiyor), `other`. Form ancak yazılıp yeniden okunduğunda aynı form çıkıyorsa döner. `status`, `author`, `date`, `modified`, `license` ve
  `logsource.definition` formda yer almaz, `other` altında saklanır.
- **YAML'daki yorumlar ve düzen**, kural formla değiştirilmediği sürece kalır. Formdaki değişiklik YAML'ı yeniden yazar.
- **Satırdaki değerler:** istek, desen yerine bir satır ve `marks` (ad, başlangıç, bitiş; UTF-16 birimiyle) gönderebilir. Desen, doğru yeri bulmaya yetecek kadar az metin alır; çevresindeki sayıların ve bilinen diğer değerlerin değişmesine izin verir. İşaretleneni tam olarak bulamayacaksa reddedilir (`mark_unclear`).
- **Yerleşik kuralı kopyalamak** (`copy: true`), kimliğini ve `expected` bloğunu dışarıda bırakır.

Organizasyonun kullanabildiği kaynaklara bakan bütün yerleşik kurallar forma sığar.

### 4.3 Kuralı denemek {#_4-3-trying-a-rule}

`POST /security/rules/preview`, YAML ya da form olarak verilen kuralı dener ve hiçbir şey saklamaz. Kural kaydetmek gibi `security.write` ister. Yanıtta şunlar vardır:

- **problems:** her birinin kodu, YAML'daki anahtarı, mesajı ve koşulsa formdaki yeri;
- **lines:** gönderilen her satır için eşleşip eşleşmediği, koşulların ve değerlerin metnin neresinde bulunduğu, başlık ve item; eşleşmiyorsa sağlanmayan her koşul;
- **tests:** kuralın kendi örnekleri için aynısı. Kural derleniyor ve örneklerin hepsi doğru çıkıyorsa `valid` true'dur;
- **run:** son saat, gün ya da 7 günde saklananlarla ne yapacağı: eşleşen olaylar, bulgular, zamana dağılımı, en çok 20 örnek, eşleşmeyen en çok 5 olay, sohbet kanalına gidecek mesaj ve kuralın taşıyabileceği örnekler.

Çalışan, değerlendirmenin (§5) kodudur: ClickHouse'ta aynı filtre, aynı eşleştirme, aynı correlate ve aynı bulgu kimliği; gizli bilgiler de aynı şekilde maskelenir. Gösteremediğini `notes` söyler: öğrenen kural önce susar, bulgular öğreneceği değerlerdir (`learning`); istisnalar
`correlate`'in saydığı olaylara uygulanmaz (`repeat_except`); openlog'un kendi taraması sayılmadı (`scans`); dosyanın dönemden önceki hali bilinmiyor (`files_unknown`); `NewProgram`'ı yalnız değerlendirme bilir (`new_program`). İstisnalara ve kabul edilen risklere bakılmaz, çünkü onlar var olan bulgulara aittir.

Sınırlar: 12 saniye, filtreden geçen 50 000 olay, 20 satır; organizasyon ve API süreci başına aynı anda tek deneme (ikincisi 4 saniye bekler, sonra 429 alır). Daha fazlasını içeren dönem en yeni ucundan okunur; `covered_from` nereye kadar, `limit` neden olduğunu söyler. Dosyalar en eski rapordan başlayarak oynatılır, orada `covered_to` daha erken olabilir.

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

- **Ciddi olanlar:** critical ve high `event` bulguları (ayarlardaki `notify_severity`: yalnızca critical, ya da high, medium veya low ve üstü) ile `openlog.sensor-silent`, `openlog.host-key-pending`, `openlog.host-exploited-package`, `openlog.program-changed`, özel kontrol ve veritabanı denetimi durumları ile sunucu ayarlarının kritik bulguları (`openlog.posture-*`), açıldıklarında ya da yeniden açıldıklarında; ayrıca bir saldırıyı (§14) high ya da
  critical yapan daha hafif bir olay. Organizasyon ve saat başına en çok 30; kalanı özeti bekler ve son mesaj bunu söyler.
- **Host ve dakika başına tek mesaj.** Critical bulgu hemen gider. High bulgu, aynı host'un diğer bulgularını en çok bir dakika bekler ve hepsi tek mesajda gelir; critical bulgu bekleyenleri de yanına alır. Telegram, Slack, Teams ve e-posta
  bulguları birlikte alır. Webhook, PagerDuty ve Opsgenie bulgu başına bir mesaj alır, çünkü alıcıları bulgu bazında sayar. O dakika içinde üstlenilen ya da kapatılan bulgu gönderilmez.
- **Günlük özet:** açılan diğer her şey, `digest_timezone` diliminde `digest_hour` saatinde (varsayılan 08:00 UTC). Yalnızca yeni bir şey varsa gönderilir;
  PagerDuty ve Opsgenie'ye gitmez. Kurallar öğrenirken hangilerinin ne zamana kadar öğrendiğini de söyler (§4.1).
- Açık bir bulgu hiçbir zaman tekrar hatırlatılmaz.

Routing kuralları `security_finding` ve `security_digest` kural türlerini, önemi (`critical` → `critical`, `high` → `warning`, diğerleri → `info`) ve
`host.id`, `host.name`, `security.severity`, `security.source`, `security.rule`, `security.kind`, `security.subject` label'larını görür. Hiçbir kural eşleşmezse
güvenlik ayarlarındaki kanallar kullanılır; kanal seçilmemişse bir şey gönderilmez ve bulgular özeti bekler. `rule_ids` içermeyen ve label'larla
eşleşen bir mute, mesajı bitişine kadar erteler.

**Mesajda ne yazar.** Nerede, ne kadar ciddi ve ne olduğu; ardından komut ya da log satırı, adres ve hakkında bilinenler (§13), kullanıcı ve nasıl giriş yaptığı, program ve onu neyin başlattığı, container ya da systemd birimi ve
`digest_timezone` diliminde zaman. Hepsi bağlamdan (§12) gelir, düz metindir ve uzunluğu sınırlıdır. Mesaj bunları öğrenmek için en çok 1,5 saniye bekler; o ana kadar bilinmeyen mesajda yer almaz, sonradan sayfada görünür. Bildirilmiş bir
saldırının yeni bulgusu "Added to an attack" mesajıyla ve saldırının önemiyle gelir; critical bulgu her zaman tam gönderilir.

Webhook'lar `security.finding` ve `security.digest` olaylarını bilinen payload ile, bulgu `incident` alanlarında olacak şekilde alır. `security.finding` ayrıca `findings` (`id`, `rule_id`, `severity`, `title`, `subject`, `facts`, `context`, ilk ve son
zaman, `occurrences`) ve saldırı varsa `attack` (`id`, `severity`, `findings`, `hosts`, `reason`) taşır. PagerDuty ya da
Opsgenie'ye bildirilen bulgu orada elle kapatılır.

Otomatik bir [AI incelemesinin](/tr/contracts/security-review) kararı bulgunun ardından `security.review` olayı olarak gider.

**Açığı olan paketler.** Kurulu paketlerdeki açıkların çoğu bulgu üretmez: bir host'ta yüzlercesi olur ve onları ele alacağın yer açık listesidir. Biri üretir,
`openlog.host-exploited-package` (yüksek): CISA'nın kullanılan açıklar kataloğunda olan bir açığı taşıyan paket; düzeltmesi olsun olmasın. Host ve paket başına tek
bulgu vardır; aynı pakette kullanılan yeni bir açık ikinci bulgu açmaz. Çalışmadığı bilinen paketler, örneğin eski bir kernel, dışarıda kalır. Eşleştiricinin
sonucuna beş dakikada bir bakılır ve paket güncellenince bulgu kapanır. Uygulamaların kütüphaneleri için de
aynısı geçerlidir: `openlog.app-exploited-library` (yüksek), servis ve kütüphane başına tek bulgudur ([apm.md](/tr/contracts/apm) §14), hemen gönderilir ve açığı olan sürümü çalıştıran host kalmayınca kapanır.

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
| `not_judged` | bu çalışmanın bakamadığı kuralların id'leri, en çok 200. Tam bir çalışma onların bulgularını olduğu gibi bırakır |

**Bulguyu yalnızca tam bir çalışma çözer:** aynı tarayıcının, çalışmanın kapsamlarındaki, bu çalışmanın ve daha yenisinin bildirmediği durum bulguları.
`complete` değerini yalnızca kapsamın tamamına bakıldıysa gönder: boş ve tam bir çalışma kapsamdaki her şeyi kapatır.

`partial` ya da `failed` olan, son isteği gelmeyen (6 saat) veya `next_within_seconds` içinde gelmeyen çalışma `openlog.scan-failed` ya da
`openlog.scan-overdue` bulgusunu açar; sonraki tam çalışma kapatır.

**SARIF.** Kimlik kural, dosya ve fingerprint'tir, hiçbir zaman satır değildir; bir kuralın bir dosyadaki fingerprint'siz sonuçları, satırlarını listeleyen tek
bulgudur. Önem `security-severity` değerinden (9, 7, 4), yoksa `level`'dan gelir. Bastırılmış, geçmiş ve artık olmayan sonuçlar alınmaz. Aracının başarısız
olduğunu söyleyen ya da `results` içermeyen dosya, `status` ne derse desin `partial` kaydedilir.

**Go: açığa gerçekten ulaşılıyor mu?** [govulncheck](https://go.dev/doc/security/vuln/), kodunuz açığı olan fonksiyonu çağırıyorsa SARIF'e `error`, paketi yalnızca import ediyorsa `warning`, modülü yalnızca istiyorsa `note` yazar.
Burada ilki yüksek, diğer ikisi düşüktür. Aşağıdaki script bunu reponun her modülü için yapar.

Sır arayan bir aracın (gitleaks, TruffleHog) sonucu, önem söylemiyorsa yüksek sayılır. CI için hazır script [operations/repository-scans.md](/tr/operations/repository-scans) sayfasındadır.

[openlog-scanner](/tr/contracts/scanner) kendi taramaları için aynı biçimi kullanır.

**Saldırganların kullandıkları.** Kim göndermiş olursa olsun çalışmanın her bulgusu; kural id'si, başlığı, öğesi ve kanıttaki `cve` alanında geçen CVE'lerle [CISA'nın istismar edildiği bilinen açıklar kataloğuyla](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) karşılaştırılır. `references` içindeki bağlantılar sayılmaz, çünkü
duyurular orada başka açıkları da anar. Katalogda olanın bağlamına `known_exploited` yazılır (§12), önemi yüksekse kritiğe, daha düşükse yükseğe çıkar ve hemen gönderilir. Katalog büyüyünce sonraki çalışma açık bulguları da işaretler.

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
| `security_scan_fact_sets`, `security_scan_facts` | neyin yeni olduğunu söylemek için son taramanın gördükleri ([scanner.md](/tr/contracts/scanner) §4.4) |
| `container_images` | çalışan image'lar ve açığı olan paketleri (§15); her eşleştirmede yenilenir |
| `security_exposure_settings`, `security_exposure` | organizasyonun public adresleriyle ilgili seçimi ve her birinin son cevabı (§16) |
| `security_findings`, `security_finding_history`, `security_finding_events` | bulgular, geçmişleri ve sayılmış olayların anahtarları (16 gün) |
| `security_exceptions` | istisnalar, bitenler dahil |
| `security_settings`, `security_rules` | ayarlar; organizasyonun kuralları ve kapatılan yerleşik kurallar |
| `security_runs`, `security_scan_scopes` | çalışmalar (90 gün) ve tarayıcı ile kapsam başına sonuncusu |
| `security_rule_streams`, `security_scan_buckets`, `security_learning`, `security_baselines` | değerlendirmenin durumu (§5); öğrenilen değer 180 gün kullanılmazsa unutulur |
| `security_learned_items`, `security_learning_ends` | öğrenilen bir değerin arkasında kimin olduğu (180 gün kullanılmazsa silinir) ve bir kişinin öğrenmeyi nerede bitirdiği (60 gün) (§4.1) |
| `security_expected` | beklenen kayıtlar; biten kayıt 190 gün saklanır, çünkü kapsadığı şey ondan sonra yenidir (§4.1) |
| `security_notices` | gönderilmeyi bekleyen ciddi bulgular (§6) |
| `security_address_lists`, `security_address_list_entries` | herkese açık kötü adres listeleri, bütün kurulum için (§13) |
| `security_address_info` | genel adreslerin ters DNS kaydı ve ağı, bütün kurulum için (7 gün sonra yeniden sorulur, 30 gün sonra silinir) |
| `security_address_settings`, `security_address_reports` | organizasyonun seçimi ve şifreli AbuseIPDB anahtarı ile aldığı cevaplar (30 gün) |
| `security_attacks`, `security_attack_findings` | saldırılar ve bulguları (§14) |

Bulgular, saldırılar, istisnalar, kurallar, öğrenilen ve beklenen kayıtlar ve bağlı Telegram hesapları organizasyonun veri dışa aktarımına dahildir. ClickHouse'a bir şey yazılmaz.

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

`GET /api/v1/security/compliance`, **CIS Controls v8** ve **ISO/IEC 27001:2022 Ek A** maddelerini numarasıyla, **KVKK**'nın teknik tedbirlerini de (Kişisel Veri Güvenliği Rehberi, Tablo 4.1) satır sırasıyla listeler: openlog'da her birinin bir kısmını neyin izlediğini ve ne
bulduğunu gösterir (D-164). Yönetici ya da sahip ister.

**Bu bir haritadır, denetim değildir.** Maddeler, hiçbir telemetride olmayan süreçleri ve kanıtları da ister. openlog hiçbir zaman bir maddenin karşılandığını söylemez; buradaki hiçbir
durum sertifika değildir. Kısa açıklamalar openlog'un kendi ifadesidir; maddelerin kendisi belgelerdedir.

| `status` | Anlamı |
|---|---|
| `no_open_findings` | şu anda en az bir kontrol izliyor ve açık bulgu yok |
| `open_findings` | açık ya da onaylanmış bulgu var; onu bulan kontrol sonradan durmuş olsa da |
| `not_monitored` | şu anda hiçbir kontrol izlemiyor |

Kabul edilen riskler `accepted` içinde sayılır ve maddeyi açık yapmaz. Her madde kontrollerini listeler; üç kontrolünden biri izleyen madde, eksik olan ikisini gösterir.
`total` belgedeki madde sayısıdır: 153 ve 93. Listede olmayanlar izlenmiyor.

| Kontrol | Ne zaman izler |
|---|---|
| `rule:<id>`, her yerleşik kural için bir tane (§4) | kural açık, kurallar son bir saatte hatasız çalışmış ve son 24 saatte sistem logu gelmiş; `openlog.database-*` için log yerine: bir veritabanı izlemesi açık, `openlog.check-*` için: bir özel kontrol açık |
| `rule:openlog.machine-new` | aynı kurallar çalışıyor, açılmış ([discovery.md](/tr/contracts/discovery) §5) ve son 24 saatte bir host komşularını bildirmiş |
| `rule:openlog.github-*`, `rule:openlog.domain-*` | açıklarsa ve son 48 saatte bir hesabın ya da alan adının taraması listelerini gönderdiyse |
| `rule:openlog.app-*`, `rule:openlog.image-*` (§15), `rule:openlog.exposure-*` (§16) | açıklarsa ve kütüphane duyuruları son 7 günde alındıysa, son 26 saatte bir image eşleştirildiyse ya da dizin son 48 saatte bir adres için cevap verdiyse |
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

## 12. Bağlam {#_12-context}

Log ya da sensör kuralının bulgusu `context` taşır: açıldığı anda openlog'un bildikleri (D-174). Sabit bir sözlüğü olan metin eşlemesidir; iki konsolda kanıtın üstünde gösterilir ve mesajda (§6) kullanılır.

| Anahtarlar | Nereden |
|---|---|
| `process`, `command_line`, `parent`, `pid`, `parent_pid`, `user`, `login_user`, `remote_address`, `remote_port`, `file`, `file_owner`, `package`, `sha256` | [güvenlik sensörünün](/tr/contracts/security-sensor) olayı |
| `user`, `target_user`, `command_line`, `directory`, `login_method`, `remote_address`, `remote_port` | sshd ya da sudo satırı |
| `process_chain` | her biri bir sonrakinin başlattığı en çok 6 program; sensörün önceki 24 saatteki olaylarından |
| `systemd_unit`, `container`, `image` | host'un 3 saat içindeki envanteri; yalnızca süreç orada görünüyorsa ya da program tek bir yerde çalışıyorsa |
| `known_exploited` | bulgunun CISA kataloğundaki CVE'leri (§7). Tarayıcı, image ve kütüphane bulgularında da vardır |
| `login_address`, `login_method`, `login_at`, `login_other_addresses` | oturumdaki kullanıcının önceki 12 saat içindeki son SSH girişi. Linux bir oturumun hangi girişe ait olduğunu söylemez, bu yüzden aynı kullanıcının diğer adresleri de yazılır |

- **Bunun için host'tan başka bir şey toplanmaz.** Host'a bir şey sorulmaz.
- **Kimliğin parçası değildir** (§2): süreç numarası ya da adres değişse de bulgu aynıdır. Bulgu açıldığı andaki hâliyle kalır, yeniden açılınca yenilenir.
- Değerler kanıt gibi maskelenir, tek satırdır ve en çok 300 bayttır (`command_line` 1024).
- Tarayıcı bulgularında yalnızca `known_exploited` vardır; bu özellikten önce açılmış bulgularda hiçbiri yoktur. Tablonun son iki satırına ne zaman bakıldığını `security_findings.context_at` söyler.

## 13. Adresler {#_13-addresses}

Bulgunun andığı en çok 5 adres için sayfası ve mesajı, adresin kime ait olduğunu söyler:

| Bilgi | Nasıl | Kime gider |
|---|---|---|
| Organizasyonun kendi host'u | host'ların son 24 saatteki envanteri | kimseye |
| `openlog-scanner` | tarayıcı için girilen adresler | kimseye |
| Herkese açık bir listede | aşağıdaki listeler; sunucuya indirilir ve orada karşılaştırılır | kimseye |
| Adı (ters DNS) | sunucunun DNS çözümleyicisi | DNS |
| Ağı, sahibi ve kayıtlı olduğu ülke | [Team Cymru'nun IP'den ASN'e eşlemesi](https://www.team-cymru.com/ip-asn-mapping), ücretsiz bir DNS servisi | DNS |
| Başkalarının bildirimleri | [AbuseIPDB](https://www.abuseipdb.com/), yalnızca organizasyonun anahtarı varsa | AbuseIPDB |

**Yalnızca adres gönderilir;** host adı, kullanıcı ya da metin gönderilmez. Özel, dokümantasyon, paylaşılan ve ayrılmış aralıklar hiç gönderilmez. Cevaplar saklanır: ad ve ağ 7 gün, AbuseIPDB 24 saat, başarısızlık bir saat. Süreç başına dakikada en çok 60 adrese
bakılır, organizasyon başına AbuseIPDB'ye günde en çok 800 kez sorulur (ücretsiz hesabın sınırı 1000). Adresin adını sahibi seçer, yani ad bir şey kanıtlamaz.

**Kapatmak.** Organizasyon için Güvenlik → Ayarlar → Bulgulardaki adresler. `OPENLOG_SECURITY_ADDRESS_LOOKUPS=false` bütün sunucuda kimseye sormaz. AbuseIPDB anahtarı `OPENLOG_SECRETS_KEY` ile şifreli saklanır ve geri verilmez.

**Listeler.** Her kurulum kendisi indirir; openlog hiçbirini içermez ve dağıtmaz. Her birinin URL'sini, aynasını ya da `off` değerini alan bir ayarı vardır ([config.md](/tr/contracts/config)). Yarım kalan ya da başka bir şey çıkan indirmede kayıtlı liste kullanılmaya devam eder.

| Liste | Türü | Koşullar |
|---|---|---|
| [abuse.ch Feodo Tracker](https://feodotracker.abuse.ch/) | `c2`: zararlı yazılım yöneten sunucular. Çoğu zaman birkaç kayıt | [CC0](https://abuse.ch/terms-of-use/) (§3.4) |
| [Spamhaus DROP ve DROPv6](https://www.spamhaus.org/blocklists/do-not-route-or-peer/) | `hijacked`: suçluların işlettiği ya da ele geçirdiği ağların tamamı | her kullanım için ücretsiz; kaynağın adı yazılır. © The Spamhaus Project. İstedikleri gibi günde bir indirilir |
| [Tor çıkışları](https://check.torproject.org/torbulkexitlist) | `tor`: trafiğin Tor ağından çıktığı yerler | Tor Project bu amaçla yayınlar; sayfada lisans belirtilmez |

`c2` ya da `hijacked` bir adresten giriş (`openlog.ssh-login-listed`) ve böyle bir adrese bağlantı (`openlog.sensor-listed-connection`), aynı olay için diğer kuralların söylediklerinin yanında kendi başına critical bulgudur. **Tor** yalnızca girişi bulgu yapar
(`openlog.ssh-login-tor`, high): çıkışları onu kullanan herkes paylaşır ve adresleri başka hizmetler de verir, bu yüzden oraya bir bağlantı az şey söyler. Paylaşılan ve el değiştiren adresleri de içeren daha geniş listeler aynı nedenle alınmadı.
openlog'un kendi girişi listelerle karşılaştırılmaz.

## 14. Saldırılar {#_14-attacks}

Biri yeni bir adresten giriş yapar, bir program başlatır ve program bir yere bağlanır: tek hikâyenin üç bulgusu. openlog bunları tek bir **saldırı** olarak gösterir (D-174); tek önem derecesi ve tek zaman çizelgesi vardır.

**Kimler katılır.** Log ve sensör olayları üzerindeki kuralların ve giriş kurallarının bulduğu olaylar. Durumlar, zafiyetler ve tarayıcı sonuçları hiç katılmaz: yüz açık zafiyetin ortak yanı host'tur.

**Ne bağlar:** herhangi bir host'ta aynı genel adres (IPv6'da /64'ü) ya da aynı dosya özeti; tek host üzerinde aynı kullanıcı ya da aynı program. Her biri saldırının bir olayına en çok **iki saat** uzak olmalıdır, yani süren bir saldırı tek kalır.
Biliniyorsa kullanıcı, giriş yapan kişidir; girişi olmayan root ve `sshd`, `sudo`, `systemd` gibi her yerde çalışan programlar bir şey bağlamaz.

- **Tek bulgu saldırı değildir.** Bağlantılı ikinci bulgu onu saldırı yapar.
- **Önem** en ciddi bulgununkidir; saldırı birden çok host'taysa ya da erişim (giriş, hesap, anahtar), çalıştırma (program, servis) ve ağ (bağlantı) adımlarından en az ikisini birleştiriyorsa bir seviye üstüdür. Nedenini `raised_by` söyler.
- **Durum** bulgulardan çıkar: biri açıkken açık, kalanlar üstlenilmişse üstlenilmiş, hiçbiri kalmadıysa çözülmüş. Saldırıyı üstlenmek ya da çözmek bunu her bulgusu için yapar; her birinin kendi geçmişi ve denetim kaydı olur.
- Üstlenilmiş saldırıya yeni bir şey eklenirse yeniden açılır. Çözülmüş saldırıya bir şey eklenmez: sonradan gelen yeni bir saldırı başlatır.
- Bağ kanıt değildir. Aynı kullanıcıyla çalışan iki yönetici de tek "saldırı" olur.

Zaman çizelgesi bulguların sakladığı örneklerdir (§1), bulgu başına en çok 10; yani olan her şey değildir. Bir bulgunun çevresinde daha fazlasını §9 gösterir.

### 14.1 openlog içindeki kod için {#_14-1-for-code-inside-openlog}

Bir `Observation`, `Links` alanı doluysa katılır; onları bağlamdan `eventLinks` üretir. `security.Store.AddMessageButton` Telegram'da bulguların altına bir düğme daha koyar, basılınca ne olacağını `telegrambot.Bots.Handle` söyler.

## 15. Container image'ları {#_15-container-images}

Infra agent, çalışan **Docker** container'larının image'ında ne olduğunu okur; openlog bunu host paketleriyle aynı duyurularla karşılaştırır (D-187).

**Nasıl okunur.** Image başına bir kez, container'larından birinden, agent'ın zaten kullandığı Docker API'siyle (`GET /containers/{id}/archive`): dpkg, apk ya da rpm veritabanı, `os-release` ve Go sürümü için container'ın kendi programının başı. Container'da hiçbir şey çalıştırılmaz, hiçbir şey yazılmaz ve hiçbir registry'ye sorulmaz; bu yüzden
gizli image'lar parola istemez. Ortam değişkenlerinden yalnızca resmî image'ların sürüm değişkenleri saklanır, `PG_VERSION` gibi ([semantic-conventions.md](/tr/contracts/semantic-conventions) §3). Güvenlik sensörünün bunda payı ve Docker'a erişimi yoktur. Agent ayarında `containers.images: false` bunu kapatır.

**Image başına tek bulgu:** adıyla (`postgres:16`), kaç container ve host çalıştırırsa çalıştırsın; kanıtta bunlar ve en kötü sekiz paket yazar.

| Kural | Önem |
|---|---|
| `openlog.image-exploited-package` saldırganların kullandığı açığı olan paket | high, hemen gönderilir |
| `openlog.image-critical-packages` düzeltmesi yayınlanmış kritik açıklar | high |
| `openlog.image-outdated-packages` düzeltmesi yayınlanmış yüksek önemde açıklar | medium |
| `openlog.image-unsupported` PostgreSQL, Redis, Node.js… sürümünün desteği bitmiş | high |
| `openlog.image-os-unsupported` içindeki dağıtım artık ücretsiz güncelleme almıyor | medium |
| `openlog.image-go-unsupported` program, yarım yıldır güncelleme almayan bir Go sürümüyle derlenmiş | low |

Bir image'da ilk üçünden en çok biri olur. Bilerek dışarıda kalanlar: saldırganlar kullanmadıkça düzeltmesi olmayan açıklar, çünkü kimsenin yapabileceği bir şey yoktur; container'ın getirmediği kernel'in açıkları; programın kendisi desteklenmiyorsa içindeki sistem. Birkaç ayda bir sürüm dalı bitiren projeler (nginx, Traefik, Grafana, Kafka,
Elasticsearch, Keycloak) bitişten bir yıl, RabbitMQ ve HAProxy yarım yıl sonra sayılır.

**Ne kadar bulgu beklenir.** 2027-01-01'de, aynı gün ya da birkaç hafta önce çekilmiş sekiz Docker Hub image'ıyla ölçüldü: Debian tabanlı üç image'da düzeltmesi olan ciddi bir açık yoktu, Ubuntu ve Alpine tabanlı beşinde vardı; çünkü projeler image'larını dağıtımın düzeltmesinden haftalar sonra yeniden derler. Bu, image başına en çok bir bulgudur ve yalnızca günlük özette gelir.

**Ne zaman.** Eşleştirici saatte bir çalışır, bulgular 10 dakikada bir güncellenir ve eski image'ı çalıştıran container kalmayınca kapanır. Eşleştirici 26 saattir çalışmadıysa ya da image okunamadıysa hiçbir şey kapanmaz. Sürüm tarihleri koddadır (`internal/security/eol_products.go`), kaynağı [endoflife.date](https://endoflife.date); kimseye
sorulmaz.

**Sınırlar.** Kubernetes container'ları (containerd, CRI-O), 2020'den eski rpm veritabanları (RHEL 8 ve öncesi) ve paket yöneticisi olmayan image'lar okunmaz. Image'daki bir dilin kütüphaneleri yalnızca uygulamasında openlog agent'ı çalışıyorsa görünür ([apm.md](/tr/contracts/apm) §14). Container'ın kendi kurduğu paketler, okunan container o ise
görünür.

## 16. İnternetten erişilenler {#_16-what-the-internet-reaches}

Bir host neyi dinlediğini bilir, önündeki güvenlik duvarlarının neyi geçirdiğini bilmez. [Shodan](https://www.shodan.io) internetteki bütün adreslere bakar ve bulduğunu [InternetDB](https://internetdb.shodan.io) olarak ücretsiz ve anahtarsız yayınlar. openlog ona kendi public adreslerinizi sorar (D-187). Admin **Güvenlik → Ayarlar**'dan açana kadar kapalıdır, çünkü adresler başkasına gider.

| Ne gönderilir | Kime | Ne zaman |
|---|---|---|
| istek başına bir public IP adresi, yolda; user agent `openlog` | `internetdb.shodan.io` | adres başına günde bir kez, başarısız olsa da; saniyede en çok bir |

**Başka hiçbir şey gönderilmez:** host adı, organizasyon, sürüm, port yoktur. Özel, paylaşılan, dokümantasyon ve ayrılmış adresler hiç gönderilmez. Her istekte olduğu gibi Shodan, openlog sunucusunun bağlandığı adresi görür. openlog kendisi portların hiçbirine bağlanmaz.

**Hangi adresler.** Host'ların ağ arayüzlerinde bildirdikleri ve yöneticinin girdiği en çok 50 adres, örneğin bir router'ınki. Organizasyon başına en çok 200. Alan adlarının adresleri alınmaz, çünkü çoğu zaman bir CDN'e ya da barındırma şirketine aittir.

| Kural | Önem |
|---|---|
| `openlog.exposure-sensitive-port` veritabanı, Docker ya da Kubernetes API'si, uzak masaüstü… | high |
| `openlog.exposure-port` izinli olmayan başka bir port | medium |
| `openlog.exposure-vulnerability` servislerin gösterdiği sürümlerden tahmin edilen bilinen açıklar; saldırganlar birini kullanıyorsa yüksek | medium |

**Sıradan bir sunucuda sessizdir:** 22, 80 ve 443 baştan izinlidir ve liste değiştirilebilir. Shodan'ın CDN'e ait dediği adresler dışarıda kalır.

- Shodan dizinini yaklaşık haftada bir günceller. Kapatılan port o zamana kadar bulgu olarak kalabilir.
- **Sessizlik hiçbir şeyi kapatmaz.** Dizin cevap vermezse son cevap 7 gün geçerlidir, sonra bulgular olduğu gibi kalır. Art arda üç hatadan sonra bir saat rahat bırakılır. Adres, host'u onsuz yeniden bildirince gider; susan host'un adresi 30 gün kalır.

**Kapatmak.** Güvenlik → Ayarlar → İnternetten erişilen portlar, organizasyon başına (`PUT /security/exposure`, denetim olayı `security.exposure.settings.update`). Bütün sunucu için `OPENLOG_SECURITY_EXPOSURE_URL=off` ya da `OPENLOG_SECURITY_ADDRESS_LOOKUPS=false`.

## 17. Rapor ve düzeltme süreleri {#_17-report-and-fix-times}

`GET /api/v1/security/report?days=30|90|365` (`security.read`), bir dönemi denetçi ya da yönetici için tek sayfada toplar (D-195): en önemlileriyle açık bulgular, gecikenler, düzeltme süreleri, saldırılar, nedeni, sorumlusu ve bitişiyle kabul edilen riskler, engelli adresler, neyin izlendiği ([security-operations.md](security-operations.md) §13), çerçeve başına madde sayıları (§11) ve openlog'un kendi yedeğinin en son ne zaman deneme olarak geri yüklendiği. Konsolda **Güvenlik → Genel durum → Rapor** altındadır; tarayıcıyla yazdırılır ya da PDF olarak kaydedilir. Mobil uygulama aynısını gösterir, yazdırmak için web sayfasını açar.

Rapor istendiği anda hazırlanır, saklanmaz. Denetim kaydına yazılmaz, çünkü oluştuğu listeler de yazılmaz; rapordan tek bir bulguyu açmak yazılır.

**Ne neye sayılır.** Bulgu şu anki haliyle ve son açılışından (`opened_at`) itibaren sayılır; yani her bulgu bir kez sayılır.

| Sayı | Neyi sayar |
|---|---|
| `opened` | son açılışı dönem içinde olan bulgular |
| `fixed` | dönem içinde openlog'un kendisinin kapattığı durum bulguları: baktı ve sorun artık yoktu. `fixed_median_seconds`, son açılıştan o ana kadar geçen sürenin medyanıdır |
| `fixed_with_target` içinde `fixed_in_time` | düzeltme hedefi (§2) olan düzeltilmiş bulgular ve hedeften önce düzeltilenleri |
| `handled` | bir kişinin kapattığı olay ve durum bulguları. openlog bir şeyin değiştiğini denetlemediği için düzeltme sayılmaz. Beklenen diye işaretlenenler de buradadır |
| `closed` | `fixed`, `handled` ve openlog'un ne gördüğüyle ilgili bulgular |
| `open`, `overdue` | dönem ne olursa olsun şu anki sayılar |

- **Kabul edilen risk düzeltilmiş değildir.** Sonradan düzeltilirse kabul edildiği süre de sayılır: sorun o sırada da vardı.
- **Geri gelen bulgu düzeltilmiş değildir.** Açık sayılır; yeniden düzeltilirse süre son açılışından başlar.
- **openlog'un ne gördüğüyle ilgili bulgular düzeltme sayılmaz:** susan ya da yarım çalışan sensör, duran host ya da log, başarısız ya da gecikmiş tarama, susan posta kutusu ya da CI ve en çok 7 gün kabul edilebilen diğer her şey (§2). Bunlar bir host unutulunca da biter. Liste `internal/security/report.go` içindeki `notAFix`'tir.
- **Tarama hedefini silmek hiçbir şeyi düzeltmez.** Bulguları açık kalır; elle kapatan kişi onları düzeltmiş değil, kapatmış olur.
- Ortadan kalkan her şey çözülmüş değildir: artık çalışmayan bir image düzeltilmiş sayılır. Düzeltme de bir sonraki bakışta fark edilir; süreye sonraki taramayı beklemek de dahildir.
- Önem dereceleri ve hedefler bugünküdür. Çözülen bulgular 400 gün sonra silinir, yani bir yıl eksiksizdir.

Her liste sınırlıdır (15 bulgu, geciken ve saldırı; 50 kabul edilen risk, desen ve engel) ve toplamıyla gelir. openlog yedek almıyorsa ya da okuyan kişi kurulum ayarlarını göremiyorsa `backup` `null` olur; API anahtarı bunları hiçbir zaman göremez. Bir bölüm okunamazsa isteğin tamamı hata verir: rapor, söylemeden bir şeyi dışarıda bırakmamalıdır.
