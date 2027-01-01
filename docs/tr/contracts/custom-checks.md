# Sözleşme: Özel kontroller (D-175)

Bir organizasyon kendi işi ve veritabanları hakkında kontroller tanımlar ve bunlardan [güvenlik bulgusu](security.md) alır: bir sunucunun kendi veritabanında çalıştırdığı bir
**sorgu** ve bir veritabanının denetim logunu izleyen bir **izleme**. Tanımlar organizasyonun verisidir. openlog'un kendisi hiçbir iş hakkında bir şey bilmez.

Bu dosya `security_check*` ve `security_database_streams` tabloları (`migrations/postgres/0141_security_custom_checks.sql`), `libs/release/customcheck`,
`internal/security` (`check*.go`, `database_watch.go`), `internal/checksync` ve `agents/infra/internal/customcheck` paketleri ile `/api/v1/security/checks` API'si için
bağlayıcıdır. Yalnız PostgreSQL auth modunda vardır. Kurulumu [rehberde](../guide/custom-checks.md).

## 1. İlkeler {#_1-principles}

- **Kararı sunucunun sahibi verir.** openlog bir sorgu önerir; çalışıp çalışmayacağı sunucunun ayarındadır ve openlog'dan değiştirilemez. Varsayılan kapalıdır, veritabanı başınadır ve
  kendi veritabanı hesabıyla çalışır.
- **openlog hiçbir veritabanını değiştirmez.** Sorgu salt okunur transaction'da çalışır. Bir izlemenin veritabanında istediğini bir insan, rehberden kopyalayarak kurar.
- **Sunucudan yalnız adı yazılan kolonlar çıkar**, orada maskelenmiş olarak.
- **Çalışmayan kontrol temiz değildir.** Hata, zaman aşımı, sessizlik ve kapalı denetim birer bulgudur ve hiçbiri başka bir bulguyu kapatmaz.

## 2. Sunucunun ayarı {#_2-configuration-of-the-host}

Infra agent'ın ayarındaki `custom_checks`. Veritabanı yoksa hiçbir şey çalışmaz ve hiçbir şey gönderilmez.

| Anahtar | Anlamı |
|---|---|
| `databases[].name` | tanımların kullandığı ad, `a-z0-9_.-` |
| `databases[].engine`, `endpoint`, `database`, `username`, `password`, `tls` | `sql_checks`'teki gibi; `engine: mysql` MariaDB için de kullanılır |
| `databases[].sql_from_openlog` | `true`, openlog'da yazılan sorguların burada çalışmasına izin verir. Varsayılan `false` |
| `databases[].values` | `shown` (varsayılan): adı yazılan kolonlar, tanımın maskelediği gibi. `masked`: en çok son dört karakter. `none`: yalnız kaç satır olduğu |
| `databases[].max_timeout` | deyim zaman aşımının üst sınırı, en çok ve varsayılan 30 sn |
| `definitions` | bu sunucuda tanımlanan kontrollerin dosyası, mutlak yol. SQL'leri hiçbir zaman gönderilmez |

Ayar agent başlarken okunur. Yanlış bir ayar, bu dosyanın geri kalanında olduğu gibi agent'ın başlamasını engeller.

## 3. Sorgular {#_3-queries}

| Tür | Sorgunun döndürdüğü | Bulgu |
|---|---|---|
| `rows` | olmaması gereken satırlar; `allowed_rows`'tan fazlası bildirilir | tek durum; sorgu temizlenince kapanır |
| `number` | tek satır; ilk kolonu karşılaştırılır: `sayı operator threshold` doğru olduğu sürece bildirilir | tek durum; doğru olmaktan çıkınca kapanır |
| `events` | olmuş şeyler. `{since}` içermelidir | satır başına bir olay, ilk kolonla ayrılır; bir insan kapatır |

`{since}`, sonucunu openlog'un aldığı son çalışmanın başlangıcından 15 dakika öncesidir ve UTC olarak `2027-01-05 10:00:00` biçiminde yazılır; ilk çalışmada bir saat öncesidir ve hiçbir zaman 7 günden geriye gitmez.
Yeniden görülen satır bir şeyi değiştirmez.

**Nasıl çalışır** (PostgreSQL, MySQL 8, MariaDB): tek bağlantı, tek deyim, saat dilimi UTC olan salt okunur bir transaction, deyim ve kilit zaman aşımı (`timeout_seconds`, varsayılan 5, en çok 30).
Sorgu, `SELECT <adı yazılan kolonlar> … LIMIT` deyiminin alt sorgusudur: her değer 200 karakterde kesilir, okuma 1000 satırda durur (`events` için 100) ve başka kolonlar veritabanından
hiç çıkmaz. PostgreSQL superuser'ı, dosya okuyan ya da oturum kapatan rollerin üyesi ve `SUPER`, `FILE` ya da bir yönetim yetkisi olan MySQL kullanıcısı reddedilir. Bir
sunucuda aynı anda en çok iki sorgu çalışır. `interval_seconds` 60 ile 86400 arasındadır, varsayılan 300.

**Sunucudan çıkanlar:** kaç satır olduğu ve en çok 7 satırın (`events` için 100) adı yazılan en çok 8 kolonu. Bir kolonun `mask` değeri boş, `partial` (en az sekiz karakterlik bir değerin son
dört karakteri) ya da `hash` (anahtarı sunucuda kalan bir HMAC) olur. Maskesi olmayan kolonda da e-posta adresleri, IBAN'lar ve ödeme kartı numaraları yine
maskelenir. Her satırla birlikte ilk kolonunun HMAC'i de gider. Veritabanı hatasının metni bir değeri alıntılayabilir; bu yüzden yalnız kodu gönderilir.

Kolonun adı onu korumaz: sorguyu yazan `SELECT password AS id` yazabilir. Bir sorguyu sınırlayan, veritabanı hesabının yetkileridir.

## 4. Sunucuyla alışveriş {#_4-exchange-with-the-host}

Ingest'te `POST /v1/openlog/agent/checks`, OTLP'deki gibi lisans anahtarıyla. İsteği, adını verdiği sunucunun imzalamış olması ([host-identity.md](host-identity.md)) ve bir yöneticinin o sunucuyu
onaylamış olması gerekir; yoksa her kimlik modunda cevap `403`'tür (`host_identity`, `host_not_approved`). Tipler: `libs/release/customcheck`.

- Sunucu, sunduğu veritabanlarını, kendi dosyasındaki kontrolleri (SQL'siz) ve sonuçları gönderir. Revizyonu değiştiyse kendi kontrollerini ve denenecek sorguları alır.
- Bir veritabanı openlog'dan gelen sorgulara izin veriyorsa 15 saniyede bir (bir denemeden sonra on dakika boyunca 5 saniyede bir), vermiyorsa 60 saniyede bir, ayrıca her çalışmadan hemen sonra sorar.
- İzin vermeyen bir veritabanına ait sorgu gönderilmez; sunucu onun yerine bir yer tutucu alır ve reddeder, böylece konsol nedenini söyleyebilir.
- Sonuç, openlog alana kadar sunucuda tutulur. openlog; sonuncudan eski, başka bir sürüme ait ya da kapalı bir kontrolün sonucunu yok sayar.

## 5. Veritabanı izlemeleri {#_5-database-watches}

İzleme, bir veritabanında neyin normal olduğunu söyler: hassas `tables`, `rol@istemci` olarak `writers` ve `clients`, `decoy_roles` ve beklenen okuyucularıyla `decoy_tables`. `openlog-alert`, infra agent'ın diğerleri gibi topladığı
veritabanı logunu okur ([security.md](security.md) §5: aynı imleç, örtüşme ve geç gelen satır araması) ve `database_activity` kategorisinde olaylara çevirir.
Kararı [kurallar](security.md) verir; yani hazır bir kural kapatılabilir ve organizasyon kendi kuralını yazabilir:

| Alan | Değerler |
|---|---|
| `Operation` | `write`, `read` (yalnız yemler), `schema`, `privilege`, `connect`, `refused` (yalnız yemler), `settings` |
| `Sensitive`, `Allowed` | `true`, `false` |
| `Decoy` | `role`, `table` ya da boş |
| `Role`, `Client`, `Database`, `Table`, `Object`, `Command`, `Engine`, `Watch` | kim, nereden, ne |

| Kural | Önem | Bildirilen |
|---|---|---|
| `openlog.database-write` | kritik | hassas tabloya writer olmayan birinin yazması |
| `openlog.database-change` | kritik | writer olmayan birinin şemayı, yetkileri ya da hesapları değiştirmesi |
| `openlog.database-client` | kritik | writer ya da client olmayan birinin bağlanması; replikasyon dahil |
| `openlog.database-decoy` | kritik | yem hesabın her kullanımı (reddedilenler dahil) ve yem tabloya okuyucuları dışında her erişim |
| `openlog.database-audit-changed` | kritik | denetimin bir ayarı değişti |

**Ne okunur.** PostgreSQL: pgaudit satırları, `connection authorized`, yem hesabın `FATAL` satırları ve değişen `log_*` ile `pgaudit.*` parametreleri; journal'dan, bir dosyadan ya da adı verilen container'dan. Satır
`%m [%p] %q%u@%d %h ` ile başlamalı ya da `user=%u,db=%d,client=%h ` içermelidir. Başka biçimler tahmin edilmez: istemcinin seçtiği bir program adı (`%a`) bu alanları taklit edebilirdi. MariaDB: `server_audit`
eklentisinin satırları, `CONNECT` ve `TABLE` olaylarıyla. MySQL'in openlog'un okuduğu ücretsiz bir denetim logu yoktur.

İstemci bir adres, bir ağ, bir host adı, `local` (unix socket) ya da `*` olur. Bulgunun kanıtı yukarıdaki parçalardan yeniden kurulur; logda bir sorgu metni ya da değer varsa oraya kopyalanmaz. İzleme oluşturulmadan ya da açılmadan
önceki satırlar değerlendirilmez.

## 6. Denetim kapalıyken {#_6-when-the-audit-is-off}

`inspect` verilirse agent, `custom_checks.databases`'in bir kaydı üzerinden beş dakikada bir veritabanına bakar. Deyimler agent'ın içindedir, yani `sql_from_openlog` olmadan da çalışır.

| Kod | Anlamı | Kural |
|---|---|---|
| `audit_missing`, `audit_off` | pgaudit ya da server_audit yüklü değil veya kapalı | `openlog.database-audit-off` (kritik) |
| `audit_classes`, `connections_off` | şema ve yetki değişiklikleri, tablo erişimi ya da bağlantılar logda yok | aynı |
| `audit_role`, `table_not_audited`, `decoy_table_not_audited` | `pgaudit.role` ya da bir tablodaki izinleri eksik | aynı |
| `audit_override` | bir rolün ya da veritabanının kendi denetim ayarı var; adı konusudur | aynı |
| `line_prefix` | log kimin, nerede, nereden yaptığını söylemiyor; `inspect` olmadan satırların kendisinden de anlaşılır | aynı |
| `table_missing`, `decoy_table_missing`, `decoy_role_missing`, `decoy_role_nologin` | izleme, olmayan bir şeyin adını veriyor | `openlog.database-audit-setup` (orta) |
| `decoy_role_privileged` | yem bir yeri açıyor: bir yetki, bir üyelik, bir yönetici özelliği | aynı |
| `values_in_log` | denetim logunda sorgu metinleri var | aynı |

MariaDB'de yalnız eklentinin ayarlarına bakılır. `quiet_minutes`, o kadar süre susan logu bildirir (`openlog.database-audit-silent`, yüksek); `inspect` varsa agent'ın kendi bağlantısı beş dakikada bir satır oluşturur.

İki bulgu daha, her iki türden kontrol içindir: `openlog.check-failed` (yüksek; art arda iki başarısız çalışma, aralık 30 dakika ya da daha uzunsa bir tane, ya da bir çalışmada 100'den fazla yeni olay) ve
`openlog.check-silent` (yüksek; ingest dinlerken iki aralık artı on dakika, en az 15 dakika sonuç gelmemesi). İkisi de kendiliğinden kapanır. `error` bir SQLSTATE, bir MySQL hata numarası ya da `timeout`, `connection`, `not_allowed`,
`unknown_database`, `password_unavailable`, `superuser_refused`, `privileged_role_refused`, `not_one_row`, `no_value`, `not_a_number`, `too_many_rows` olur.

**Sınır.** Bir superuser kendi oturumunda denetimi kapatabilir (`SET pgaudit.role = ''`) ve sonra yazdıkları logda olmaz. Bağlantısı ise logdadır, sorguların sonuçları da öyle. Bu çıtayı yükseltir; garanti
değildir.

## 7. API ve yetkiler {#_7-api-and-permissions}

Biçimler [openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml) içinde, `/api/v1/security/checks` altında.

| Uç nokta | Yetki |
|---|---|
| `GET /security/checks`, `/{id}` (sürümler ve geçmişle), `/hosts`, `/templates` | `security.read` |
| `POST /security/checks`, `PUT`, `DELETE /{id}`, `POST /{id}/restore` | `security.checks.manage` |
| `POST /security/checks/tests`, `GET /tests/{test_id}` | `security.checks.manage`; satırları yalnız isteyen okuyabilir |
| `PUT /security/checks/{id}/enabled` | kapatmak: `security.write`. Açmak: `security.checks.manage` |

`security.checks.manage` oturum açmış admin ve owner içindir; cihazda [yeniden doğrulama](/tr/contracts/api#step-up-on-a-device) ister (D-181), API anahtarı ise kullanamaz. Yani Terraform kontrol oluşturamaz; kontrolleri sürüm denetiminde tutmak için onları sunucudaki dosyada tanımlayın (§2).

- `PUT`, düzenlenen sürümü söyler; başkası `409` ile reddedilir. 50 sürüm saklanır ve eskisi geri alınabilir.
- Dosyadan gelen kontrollerin kimliği `host.` ile başlar ve orada değiştirilir. Buradan kapatılabilirler; bu, sorguyu değil bulguları durdurur. Dosyadan çıkarılan bir kontrol susar ve burada bir insan tarafından silinir.
- Deneme bir kez, saniyeler içinde çalışır, bulgu açmaz ve bir saat sonra unutulur. Aynı anda en çok beşi bekler; iki dakika içinde hiçbir sunucunun almadığı deneme düşer.
- Bir organizasyonun 200 kontrolü olabilir.

Denetim kaydı: `security.check.create`, `.update`, `.restore`, `.enable`, `.disable`, `.delete` ve `.test` (sorguyla birlikte).

## 8. Çalınan bir yönetici hesabı neyi okuyabilir {#_8-what-a-stolen-administrator-account-can-read}

openlog'da bir yöneticinin oturumunu ya da openlog'un kendisini ele geçiren, istediği `SELECT`'i yazıp sonucunu "Şimdi dene" ile okuyabilir: **`sql_from_openlog: true` olan bir kaydın veritabanı hesabı neyi okuyabiliyorsa hepsini**,
her seferinde sekiz kolonluk yedi satır. Bunun için tarayıcı oturumu, ya da bir cihaz ile parola gerekir ve her deneme sorgusuyla birlikte denetim kaydındadır. Yazamaz, ikinci bir deyim çalıştıramaz, başka bir hesap ya da veritabanı kullanamaz, yukarıdaki sınırları
yükseltemez, kaydı izin vermeyen bir veritabanına ulaşamaz. openlog'un kendisini ele geçirene karşı denetim kaydı bir koruma değildir.

Bu yüzden hesaba yalnız kontrollerin ihtiyacı olan kolonlarda `SELECT` verin, başka hiçbir şey vermeyin. Bu bile fazlaysa `sql_from_openlog` kapalı kalsın ve tanımlar dosyada dursun, ya da `values: none` verin.

## 9. Saklama ve şablonlar {#_9-storage-and-templates}

| Tablo | Tuttuğu |
|---|---|
| `security_checks`, `security_check_versions` | tanımlar |
| `security_check_state`, `security_check_runs` | en yeni sonuç; sonuçlar, art arda aynı olanlar tek satır (90 gün) |
| `security_check_tests`, `security_check_hosts` | denemeler (bir saat); sunucuların sunduğu (son sorularından sonra 30 gün) |
| `security_database_streams` | veritabanı loglarının nereye kadar okunduğu |

Tanımlar organizasyonun veri dışa aktarımındadır. `internal/security/check_templates` içindeki şablonlar uydurma bir mağazanın tablolarını kullanır. Her birinin bildirilmesi ve bildirilmemesi gereken satırlarla bir örneği vardır; bu örnek PostgreSQL ve MariaDB'de çalıştırılır.

Ingest metriği: `openlog_custom_check_requests_total`.

PostgreSQL 17 ve pgaudit 17 ile, MariaDB 11.4 ve server_audit 1.4 ile denendi. Yönetilen bir veritabanı servisiyle denenmedi.
