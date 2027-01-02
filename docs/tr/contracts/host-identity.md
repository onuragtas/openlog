# Sözleşme: Host kimliği (v1) {#contract-host-identity-v1}

Lisans anahtarı bir isteğin hangi organizasyona ait olduğunu söyler, hangi makineden geldiğini söylemez: `host.id` gönderenin
beyanıdır ve anahtarı elinde tutan herkes istediği host adına konuşabilir. Bu sözleşme her infra agent'a kendi anahtarını verir ve onu
`(organizasyon, host.id)` çiftine bağlar; ingest ikisini böyle ayırt eder (D-160). Nasıl açılacağı
[rehberde](/tr/operations/host-identity).

Agent'ın da ingest'in de kullandığı ortak biçim kodu: Go paketi
`github.com/onuragtas/openlog/libs/release/hostidentity` (Apache-2.0). Backend: `internal/hostidentity`.

## 1. Anahtar {#_1-the-key}

- Ed25519'dur ve agent'ın ilk açılışında `<state_dir>/identity/<16 hex>.key` dosyasında üretilir (dizin `0700`, dosya `0600`). Geçici bir
  dosyaya yazılır, diske işlenir ve yerine bağlanır: dosya ya tam olarak ortaya çıkar ya da hiç çıkmaz, aynı anda başlayan iki
  süreçten biri kazanır. Güncellemeler `state_dir`'i, dolayısıyla anahtarı korur.
- Dosya adı host id'den türetilir. Kendi machine id'si verilmiş bir klon, yeni id'siyle anahtar bulamaz ve yenisini üretir; imajın
  anahtarını yeni kimliğine taşımaz.
- Özel anahtar makineden çıkmaz ve loglanmaz. Agent'ın logladığı ve yazdırdığı şey **parmak izidir**: açık anahtarın SHA-256'sı,
  64 hex basamak. `openlog-infra-agent -identity` onu yazdırır.
- Anahtar saklanamıyorsa ya da `host.id` yeniden başlatmada değişiyorsa agent imzasız gönderir ve bunu loguna yazar. Bir sonraki
  açılışta kaybolacak bir anahtar host'u dışarıda bırakırdı.
- Bozuk bir dosyanın adı `*.corrupt` yapılır ve yerine yenisi üretilir; yeni anahtar onay ister (§4).
- Agent yapılandırmasında `host.identity: off` imzalamayı kapatır.
- Infra agent'ın yanında çalışan ve aynı host olarak imzalaması gereken bir bileşen bu dosyayı okur (`hostidentity.Load`). Bir host'un
  tek anahtarı vardır.

## 2. İmza {#_2-the-signature}

`POST /v1/metrics`, `/v1/logs`, `/v1/traces`, `/v1/openlog/agent/sync` ve `/v1/openlog/agent/checks` ([custom-checks.md](custom-checks.md) §4) isteklerinde tek bir header:

```
Openlog-Host-Identity: v1.<host id>.<public key>.<unix ms>.<nonce>.<signature>
```

Host id, açık anahtar (32 bayt), nonce (16 rastgele bayt) ve imza (64 bayt) dolgusuz base64url'dir. İmza, aralarına `\n` konmuş ve sonda
`\n` olmayan şu satırları kapsar:

```
openlog-host-identity-v1
<method>
<path>
<sha256 of the license key, hex>
<host id, base64url>
<public key, base64url>
<unix ms>
<nonce, base64url>
<sha256 of the body, hex>
```

- **Özet, sıkıştırılmamış gövdenindir.** Gateway ve proxy'ler `Content-Encoding`'i kaldırabilir ya da yeniden yapabilir; iki ucun üzerinde
  anlaştığı ve ingest'in işlediği şey açılmış baytlardır. Ingest açılmış boyutu imzalı imzasız her istekte zaten sınırlar.
- **Path, yapılandırılan endpoint'in altındaki yoldur** (`/v1/logs`); proxy ingest'i bir önek altında sunabilir.
- Çevresindeki boşluklar olmadan özeti alınan **lisans anahtarı** isteği tek bir organizasyona bağlar: aynı istek başka bir organizasyona verilemez.
- **Gönderilirken imzalanır**, her denemede yeniden. Disk buffer'ı imzasız payload tutar; iki günlük kesintiden kalan bir paket de
  gönderildiği andaki zamanı taşır.
- mTLS seçilmedi, çünkü TLS bağlantısını genellikle bir proxy sonlandırır. Açılmış gövdeyi değiştiren bir proxy imzayı bozar
  (`bad_signature`).
- gRPC istekleri hiç doğrulanmaz: gRPC handler'ı gönderilen baytları görmez. Infra agent yalnızca OTLP/HTTP kullanır.
  Profiller de imzalanmaz.

## 3. Ingest neyi denetler {#_3-what-ingest-checks}

Header taşıyan bir istek için, `observe` ve `enforce` modlarında, bu sırayla:

| Denetim | Geçemezse neden |
|---|---|
| Okunabilen tam bir header var | `malformed` |
| Zaman, ingest'in saatinden iki yönde de en fazla 5 dakika uzak | `clock_skew` |
| İmza istekle eşleşiyor | `bad_signature` |
| Host id bu anahtara bağlı; bağlı olmayan host id şimdi bağlanır (§4) | `key_mismatch`, `host_limit` (organizasyon başına 100 000 host) |
| Anahtar iptal edilmemiş | `revoked` |
| Nonce yeni | `replay` |
| Payload'daki her `host.id`, ya da sync'in `host_id`'si, imzalanan host | `payload_mismatch` |

İmzası doğrulanmadan hiçbir istek host bağlamaz, yeniden yüklemeye yol açmaz ve nonce tüketmez.

**Tekrar gönderim.** Her ingest replikası kabul ettiği nonce'ları zamanları geçerli olduğu sürece hatırlar ve ikincisini reddeder.
Replikalar bu belleği paylaşmaz. **Bu yüzden N replika varken yakalanmış bir istek, diğer replikaların her birinde bir kez, yeniden
başlayan bir replikada da bir kez daha kabul edilebilir; ta ki imzalandığı zamanın üzerinden 5 dakika geçene kadar** (saat toleransı;
saati ileri olan bir host'ta 10 dakikaya kadar). Ondan sonra hiçbir replika kabul etmez. Böyle bir tekrar yalnızca host'un gerçekten
gönderdiği veriyi yineleyebilir. Ortak bir depo reddedildi: saldırganın bir paketi çoğaltmaktan başka bir şey yapamadığı bir pencere
için her isteğe bir veritabanı yazması eklerdi. Bellek sınırlıdır (2 milyon istek); dolduğunda eski yarısı erken bırakılır ve
`openlog_host_identity_replay_evictions_total` artar.

**Maliyet.** Ingest organizasyonun modunu ve tüm bağlarını 30 saniye cache'ler; organizasyon ve replika başına tek sorgudur, uydurma
host id'ler sorgu üretmez. Cache'teki bağa uymayan bir anahtar en fazla 5 saniyede bir yeniden yükleme yapar; onay böylece cache süresi
dolmadan işler. Doğrulanan host'lar, diğer anahtarlar ve geçemeyen denetimler 10 saniyede bir toplu yazılır.

**PostgreSQL kapalıyken.** Cache'teki durum, zorunlu mod dahil, son başarılı yüklemeden sonra `OPENLOG_AUTH_CACHE_MAX_STALE` (15 dakika)
boyunca kullanılır. Sonrasında ya da cache boşken imzalı istekler ve imzasız host verisi her modda `Retry-After` ile `503` alır,
bilinmeyen bir lisans anahtarı gibi; agent'lar veriyi saklar. Henüz bağlanmamış bir host `enforce`'ta `503` alır, `observe`'da
doğrulanmadan kabul edilir. İmzası ve host verisi olmayan istekler bu duruma ihtiyaç duymaz ve etkilenmez.

## 4. Bağlama ve sonrası {#_4-binding-and-what-happens-to-it}

Bağlı olmayan bir host id için ilk geçerli imza anahtarı bağlar (ilk kullanımda güven). O andan sonra aynı host id için başka bir
anahtar kabul edilmez: host başına en fazla 20 karar bekleyen anahtar kaydedilir ve yöneticiyi bekler.

| Durum | Sonuç |
|---|---|
| Aynı anda, farklı anahtarlarla, herhangi replikalarda iki ilk istek | `host_identities` birincil anahtarı karar verir. Biri bağlanır, diğeri bekler |
| Yeniden kurulan host, aynı machine id, `state_dir` yok | Yeni anahtar bekler. Agent verisini disk buffer'ında tutar ve onaydan sonra gönderir |
| Yeni machine id ile yeniden kurulan host | Yeni anahtarlı yeni bir host. Eskisi unutulana kadar bağlı kalır |
| Aynı makinenin `state_dir` içeren yedekten dönüşü | Aynı anahtar, yapılacak bir şey yok |
| İlk açılıştan önceki bir yedekten dönüş | Yeni anahtar bekler |
| Kendi machine id'si olan klon | Yeni host id, yeni anahtar: yeni bir host |
| Aynı machine id'li klon, imaj agent'ın ilk açılışından önce alınmış | Tek host id için iki anahtar: ikincisi bekler, kopya böyle görünür |
| Aynı machine id **ve** `state_dir` ile klon | **Ayırt edilemez**: iki makine de aynı anahtarı taşır ve aynı host olarak doğrulanır. İmajlardan `/etc/machine-id` ve `state_dir`'i sil |
| Tek makinede hem node agent'ı hem host agent'ı | Aynı host id, iki state dizini: ikincisi bekler. Birini çalıştır ya da birinde `host.identity`'yi kapat |
| Bağlı bir host'ta bu sözleşmeden eski bir agent ya da ona geri dönüş | İmzasız host verisi: `observe`'da sayılır, `enforce`'ta reddedilir. Host'u unut ya da `observe`'a dön |

Kararları oturum açmış bir admin ya da owner verir (telefonda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device)); her biri denetim kaydına yazılır:

- Başka bir anahtarı **onayla**: host'un anahtarı olur, önceki `replaced` olarak saklanır ve reddedilir.
- Başka bir anahtarı **reddet**: artık dikkat istemez. Öncesinde de kabul edilmiyordu.
- Bağlı anahtarı **iptal et**: o andan sonra reddedilir. Host id bağlı kalır, yani onaysız kimse yeniden bağlayamaz.
- Host'u **unut**: bağ ve kayıtları silinir, imzalayan ilk anahtar bağlanır. Artık olmayan makineler ve eski bir agent'a dönüş içindir.

Bir anahtar hakkındaki her karar parmak izini içerir; biri baktıktan sonra ortaya çıkan bir anahtar yanlışlıkla onaylanamaz.

## 5. Modlar ve host verisi sayılanlar {#_5-modes-and-what-counts-as-host-data}

Organizasyon başınadır (`organizations.host_identity_mode`), Fleet sayfasından ya da `PUT /api/v1/host-identity` ile değişir:

| Mod | İmzalı istek | Bağlı bir host'un imzasız host verisi |
|---|---|---|
| `off` | denetlenmez, hiçbir şey bağlanmaz | kabul |
| `observe` (varsayılan, yükseltmeden sonra da) | denetlenir, bağlanır, sayılır; her zaman kabul | kabul ve sayılır (`unsigned`) |
| `enforce` | bir denetim geçilemezse reddedilir | reddedilir (`unsigned`) |

`host.id` tek başına telemetriyi host verisi yapmaz: dil agent'ları onu uygulamanın nerede çalıştığını söylemek için gönderir. İmzasız bir
gönderen için, HTTP'de de gRPC'de de, **host verisi** şudur:

- `openlog.entity.type` taşıyan bir resource'un tamamı (host kaydı oluşturur ya da günceller);
- `service.name`'i olmayan bir resource'un metrikleri ve logları;
- kim gönderirse göndersin `system.*`, `container.*` ya da `k8s.*` adlı metrikler;
- event adı `openlog.` ile başlayan log kayıtları (envanter, veritabanı izleme);
- agent sync'i: host'un fleet kaydını değiştirir ve cevabı host'un entegrasyon ayarlarını taşır (parolaları yalnızca §8'deki gibi).

Geri kalan her şey her modda geçer: span'ler, profiller ve servis adını söyleyen bir uygulamanın metrikleri ile logları, `host.id` olsun
olmasın. Bağlı olmayan bir host id'nin host verisi ve `host.id`'siz veri de geçer. Infra agent'ın da çalıştığı bir makinenin `host.id`'siyle
`system.*` gönderen bir OpenTelemetry Collector `enforce`'ta reddedilir; bu sözleşme tam da bunun için vardır.

`enforce`'ta red:

- Bir denetimi geçemeyen imzalı istek bütünüyle reddedilir: `403`, `ErrorInfo`'da (sync'te `error.code`) `host_identity` nedeni ve
  `Openlog-Host-Identity-Refused: <reason>` header'ı.
- İmzasız istekten yalnızca host verisi çıkarılır; kalanı kabul edilir, çıkarılanlar OTLP partial success olarak bildirilir. Geriye bir şey
  kalmazsa cevap aynı `403`'tür, nedeni `unsigned`.
- Agent reddedilen veriyi disk buffer'ında tutar ve `Retry-After`'dan sonra (60 saniye; `replay`'de hemen, yeni bir imzayla) yeniden dener.
  İstisnası, asla kabul edilemeyecek olan `payload_mismatch`'tir. Buffer dolunca önce en eski veri gider.

## 6. Backend'in geri kalanı için {#_6-for-the-rest-of-the-backend}

```go
// internal/hostidentity
func VerifiedHost(ctx context.Context) (hostID string, ok bool)
```

`ok` yalnızca istek `hostID`'nin etkin anahtarından geçerli ve taze bir imza taşıyorsa ve başka host adlandırmıyorsa doğrudur; `observe`'da da
`enforce`'ta da. `false` "kanıtlanmadı" demektir, "sahte" demek değildir. Ingest aynı cevabı Kafka kaydının `openlog-verified-host` header'ına
yazar ([kafka.md](/tr/contracts/kafka)); tüketiciler `queue.HeaderValue` ile okur. **Veriyi bir makine hakkında kanıt sayan her şey**,
organizasyonun modu ne olursa olsun, **bunu şart koşmalıdır.**

`openlog-processor` bunu her log kaydı için yazar (`logs.host_verified`: 1 kanıtlandı, 2 kanıtlanmadı, 0 eski sürüm yazdı); önce kaydın `host.id`'sini header ile bir kez
daha karşılaştırır. Güvenlik bulguları cevabı oradan alır ([security.md](/tr/contracts/security) §1).

**Güvenlik verisi** (`openlog.security.*`, [security-sensor.md](/tr/contracts/security-sensor)) kanıtlanmış host olmadan **her** modda reddedilir: `403` ve başarısız denetimin
nedeni, `unsigned`, ya da organizasyonun modu `off` ise `identity_off`. Böyle bir istekteki diğer kayıtlar §5'e göre kabul edilir.

Bekleyen başka anahtar, başarısız denetimler ve imzalarken susan host'lar bulgudur (`openlog.host-key-pending`, `openlog.host-identity-mismatch`,
`openlog.host-silent`).

`openlog-ingest` metrikleri:

| Metrik | Anlamı |
|---|---|
| `openlog_host_identity_requests_total{mode,result}` | Denetlenen istekler: `verified`, `enrolled` ya da neden |
| `openlog_host_identity_cache_total{result}` | `hit`, `miss`, `stale`, `unavailable` |
| `openlog_host_identity_replay_entries`, `openlog_host_identity_replay_evictions_total` | Tekrar belleği ve erken bırakmalar |
| `openlog_host_identity_observations_dropped_total` | Bekleyen çok olduğu için kaybolan kayıtlar |

Tablolar: `host_identities`, `host_identity_candidates`, `host_identity_failures` ([postgres.md](/tr/contracts/postgres#host-identity-0111-host-identity)).
API: [api.md](/tr/contracts/api#host-identity).

## 7. Tehdit modeli {#_7-threat-model}

| Saldırganın elinde | Yapabildiği | `enforce`'ta yapamadığı |
|---|---|---|
| Lisans anahtarı | Uygulama telemetrisi, kimsenin bağlamadığı host id'ler için host verisi göndermek ve o host id'leri bağlamak | Bağlı bir host adına host verisi, envanter ya da sync göndermek; sync ile o host'un entegrasyon ayarlarını okumak. Entegrasyon parolalarını hiçbir modda (§8) |
| Gerçek host'un agent'ı bir kez imzalamadan önce lisans anahtarı | Host id'yi önce bağlamak | Bunu fark ettirmeden yapmak: gerçek agent'ın anahtarı bekliyor görünür ve parmak izi makinedekidir |
| Kaydedilmiş bir istek | §3'teki pencere içinde olduğu gibi tekrarlamak | Değiştirmek, sonra göndermek, başka bir yola ya da organizasyona göndermek |
| TLS'siz, agent ile openlog arasındaki ağ | Yukarıdakiler ve istekleri düşürmek | İmzayı çıkarmak: istek o zaman imzasız host verisidir |
| Host'ta root | Host'un yapabildiği her şey: anahtarı okuyup imzalamak | Başka bir host adına konuşmak. Makine temizlenince anahtarı iptal et ve yenisini onayla |
| openlog veritabanının bir kopyası | Açık anahtarları okumak | İmzalamak: yalnızca açık anahtarlar saklanır |
| Bir yöneticinin oturumu | Anahtar onaylamak, modu değiştirmek | Bunu denetim kaydı olmadan yapmak |

Kapsamadıkları:

- **Göndereni kanıtlar, içeriği değil.** Ele geçirilmiş bir makine yanlış veriyi doğru imzalar.
- **Host verisi olmayan veri kanıtsız kalır**: bağlı bir host'u ve bir `service.name`'i adlandıran uygulama logları ile `process.*` metrikleri
  buna dahildir. `host.name` hiç denetlenmez. Önemli olduğu yerde §6'yı kullan.
- **`enforce`'ta bağlı olmayan bir host id için sync cevaplanır**, organizasyon geneli entegrasyon ayarlarıyla birlikte; parolası olanlar hariç
  (§8). Lisans anahtarını tutan kalanını, yani endpoint'leri ve kullanıcı adlarını hâlâ okuyabilir.
- **Bir host bağlandıktan ya da mod değiştikten sonra en fazla 30 saniye** diğer replikalar önceki duruma göre davranabilir.
- **`observe` hiçbir şeyi korumaz.** `enforce`'un neyi reddedeceğini gösterir.

## 8. Parolalar {#_8-passwords}

Parolası olan ayarlar openlog'dan yalnızca **kanıtlanmış** (§6) ve **bir yöneticinin onayladığı** bir host'un sync cevabında çıkar; bu her modda
böyledir. Bağlı bir anahtar yetmez: lisans anahtarı olan biri, kimsenin kullanmadığı bir host id'yi bağlayabilir (D-166).

- Bu kuraldan önce bağlanmış host'lar onaylı sayılır (`host_identities.secrets_allowed`, migration 0119). Filo sayfasında bir kez gözden geçir ve
  tanımadıklarını unut.
- Onay, §4'teki kararın aynısıdır; yürürlükteki anahtarın parmak iziyle verilir. Başka bir anahtarı onaylamak bunu da kapsar. İptal etmek ve
  unutmak onayı bitirir; sonra yeniden bağlanan host yeni bir onay ister.
- Diğer host'lar ayarlarını parolası olanlar çıkarılmış olarak alır. Kapatılmış bir ayar parolasız gönderilir, çünkü göndermemek
  entegrasyonu açardı.
- Tam ayarları uyguladığını bildiren bir agent, durumu ne olursa olsun onları korur: bir şey gönderilmez, bir şey geri alınmaz.
- Mod `off` ise ya da agent'ta `host.identity: off` varsa hiçbir şey kanıtlanamaz, bu yüzden parola gönderilmez. Parolayı agent'ın
  `config.yaml` dosyasına yaz.
- `GET /api/v1/integrations/settings?host_id=` nedenini `host.passwords_withheld` alanında söyler. Metrik:
  `openlog_agent_sync_integrations_config_total{result="withheld"}`.

Parola, değişen bir adresi de izlemez. Ayarın endpoint'i, host'u, entegrasyonu ya da match'i değişince openlog parolayı yeniden ister. Agent,
openlog'da girilen bir endpoint ile bir parolayı yalnızca ikisi aynı ayardaysa kullanır; endpoint host'un kendisindeyse (loopback ya da unix
socket) ya da `config.yaml`'daki ile aynıysa bu şart aranmaz.
