# Sözleşme: Güvenlik tarayıcısı (D-162, D-170) {#contract-security-scanner-d-162-d-170}

`openlog-scanner`; host'lara, alan adlarına, container image'larına, GitHub hesaplarına ve özel ağlara bakan, bulduğunu openlog'a
[güvenlik bulgusu](/tr/contracts/security) olarak gönderen isteğe bağlı bir container'dır. Neyin, ne zaman ve ne kadar süreyle taranacağına openlog karar verir; tarayıcı sırası gelen taramayı ister.

Bu dosya; `security_scan_*` ve `security_scanners` tabloları (`migrations/postgres/0114_security_scanner.sql`, `0126`, `0127`, `0160`), `internal/scanner` ve `internal/scantarget` paketleri,
`cmd/openlog-scanner` komutu ve `/api/v1/security/scanner/*` API'si için bağlayıcıdır. Nasıl kurulacağı
[operations/scanner.md](/tr/operations/scanner) sayfasındadır.

## 1. Parçalar ve güven {#_1-parts-and-trust}

| Parça | Sahip olduğu | Sahip olmadığı |
|---|---|---|
| openlog (api, alert) | hedefler, zamanlama, onay, işler, bulgular | |
| `openlog-scanner` | `scanner` rolünde API anahtarı (§9), isteğe bağlı salt okunur GitHub token'ı | port, veritabanı, Kafka, Docker soketi, host'lara giriş |
| `openvasd` (isteğe bağlı, Greenbone'un image'ı) | yalnızca tarayıcının ulaştığı bir API | openlog'un anahtarları |

**`scanner` rolü** yalnızca API anahtarları içindir. Sırası gelen taramayı alabilir, elinde tutabilir ve tam olarak o taramanın sonucunu gönderebilir. Yetkisi artırılmış bir `findings_writer` değildir; iki nedeni var:
bir build makinesinin anahtarı neyin tarandığını öğrenememeli ve §6'daki zaman penceresini açamamalı, tarayıcının anahtarı da başka araçların bulgularını kapatamamalıdır.
Başka hiç kimse tarama alamaz; admin rolündeki anahtar da.

Tarayıcı, düşman olabilecek makinelerin cevaplarını okur; bu yüzden openlog ona gereğinden fazla inanmaz. Tarayıcı adı, kapsam, başlangıç zamanı ve her bulgunun konusu istekten değil işten gelir.
`openlog-` ile başlayan adlar yalnızca openlog'un verdiği bir tarama için kullanılabilir. Ele geçirilmiş bir tarayıcı, elindeki tek hedef hakkında yalan söyleyebilir; başka hiçbir şey hakkında söyleyemez.

Başlattığı programlar (Trivy, Nuclei) onun ortam değişkenleri olmadan çalışır ve bunları `/proc` üzerinden okuyamaz. Anahtarının durduğu dizini de açamazlar: tarayıcı, programa dönüşmeden önce o dizinden Landlock ile
vazgeçer. Bunun için Linux 5.19 ve üstü gerekir; daha eski çekirdekte tarayıcı loga uyarı yazar ve geriye yalnızca dosyanın izinleri kalır, bunlar da aynı kullanıcının programlarını birbirinden ayırmaz.

## 2. Onay ve ayarlar {#_2-consent-and-settings}

Oturum açmış bir admin açıp şu metni onaylayana kadar tarama kapalıdır; metni konsol gösterir:

> Testler hedefte komut çalıştırabilir. Bir açığı kanıtlamak için test onu kullanır, örneğin `id` programını çalıştırır. Testler çoğu saldırıya
> benzeyen binlerce istek gönderir ve bütün portlara bağlanır. Zayıf ya da eski bir servis yavaşlayabilir veya durabilir. Servisi durdurmayı amaçlayan testler ve parola
> denemeleri kapalıdır. Hedefteki loglar ve başka güvenlik araçları taramayı gösterir.

Kimin, ne zaman ve metnin hangi sürümünü onayladığı saklanır ve audit log'a yazılır. Metin daha fazlasını söylemeye başladığında sürümü (`security.ConsentVersion`) artar
ve biri yeniden onaylayana kadar tarama durur.

| Ayar | Varsayılan | Anlamı |
|---|---|---|
| `window` | her gün 01:00–06:00 UTC | taramalar bunun içinde başlar ve biter; başlangıca eşit ya da ondan önceki bitiş ertesi gündür; aynı başlangıç ve bitiş bütün gün demektir |
| `max_minutes` | 120 | bir taramanın sürebileceği en uzun süre |
| `min_qod` | 70 | tespit kalitesi bunun altındaki OpenVAS sonuçları atılır (§4.3) |
| `source_addresses` | yok | host'ların tarayıcıyı gördüğü adresler (§6), en çok 4 tekil adres |

**Tarayıcının konsoldan aldıkları** (`PUT …/options`, organizasyonun bütün tarayıcıları için):

| Ayar | Varsayılan | Anlamı |
|---|---|---|
| `disabled_scans` | yok | verilmeyen taramalar. Motoru çalışırken OpenVAS da böyle kapatılır |
| `nuclei_rate` | 30 | Nuclei'nin saniyedeki isteği ve ağ keşfinin saniyedeki bağlantısı |
| `nuclei_updates` | açık | günde bir kez yeni, imzalı şablonları indir (§4.6) |
| `ct_url` | `https://crt.sh` | sertifika logu araması, yalnızca `https`; `off` = yok |
| `github_api_url` | `https://api.github.com` | yalnızca `https` |
| `github_token` | yok | yalnızca yazılır |

- **Tarayıcının ortam değişkenleri önce gelir.** Tarayıcı bunlardan hangilerini oradan aldığını değeriyle bildirir; sırların değerini bildirmez. Konsol bunu gösterir.
- **Token**, `OPENLOG_SECRETS_KEY` ile şifrelenip organizasyona ve `github_api_url`'e bağlı olarak saklanır. Kimse geri okuyamaz; cevaplar bir token olduğunu, kimin ne zaman kaydettiğini söyler. Token'ı yeniden göndermeden adresi değiştirmek
  reddedilir. Yalnızca `GET …/config` döndürür, o da yalnızca bu organizasyonun kodla kurulmuş (§9) bir tarayıcısına: bir insanın oluşturduğu anahtar her yerde olabilir. Tarayıcı onu bellekte tutar ve kendi ortamında başka bir GitHub adresi yazıyorsa kullanmaz.
- Tarayıcı, iş isteğinin cevabındaki `config_revision` değiştiğinde ayarları ister.

Başkalarına açık bir kurulumda **varsayılan kapalıdır**: SaaS modu (`OPENLOG_SAAS_MODE=true`) ya da herkese açık kayıt (`OPENLOG_SIGNUP_ENABLED=true`). Orada bir organizasyonun admin'i,
tarayıcının bulunduğu ağın işletmecisi olmayabilir; bu yüzden bir operatör (`OPENLOG_SUPERADMIN_EMAILS`) izni operatör konsolunda organizasyon başına verir ("Taramaya izin ver", D-171). Diğerleri için
`GET /security/scanner` `available: false`, diğer her şey `409` döner. İzin kalkınca organizasyonun tarayıcıları bir sonraki isteklerinde durur.

## 3. Hedefler {#_3-targets}

Yalnızca bir admin'in eklediği taranır, en çok 100 hedef. Her biri eklenirken **ve her verilişinde yeniden** kontrol edilir.

| Tür | Taramalar | Ne zaman izin var |
|---|---|---|
| `host` | `openvas` | bu adresi host son 24 saatin envanterinde kendisi bildirdiyse, başka hiçbir host bildirmediyse ve adres özel (private) ise |
| `domain` | `nuclei`, `domain` | kanıt bulunduysa ve adın çözüldüğü her adres genel (public) ise |
| `image` | `trivy` | tam bir referanssa ya da hub.docker.com'daki sayfasının adresiyse; registry'si genel ya da özel olabilir |
| `github` | `github` | bir hesap ya da repo; neyin görülebileceği token'a bağlıdır |
| `network` | `discovery` | en çok /22 büyüklüğünde, organizasyonun bir host'unun son 24 saatte içinde bir adres bildirdiği özel IPv4 ağı ([discovery.md](/tr/contracts/discovery) §3) |

- **Adresler izin listesidir** (`internal/scantarget`). Host'un adresi `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` ya da `fc00::/7` içindedir; alan adınınki genel unicast'tir. Her zaman reddedilenler:
  aralıklar, loopback, link-local, multicast, bulut metadata servisleri (`fd00:ec2::254` gibi izinli aralıkların içindekiler de), paylaşılan aralıklar ve dokümantasyon aralıkları,
  içinde IPv4 adresi taşıyan IPv6 adresleri. Bridge ve tünellerin adresleri (`docker0`, `cni0`…) önerilmez, çünkü her host'ta vardır.
- **Envanter, gönderenin sözüdür**; bütün host verisi gibi ([host kimliği](/tr/contracts/host-identity)). Lisans anahtarı olan biri uydurma bir host için adres bildirebilir; adresin o zaman iki sahibi olur ve reddedilir, bu da bir bulgudur.
- **Genel adresi olan host**, host hedefi değildir. Onun için bir alan adı kanıtla.
- **Alan adı OpenVAS ile taranmaz**: adresi çoğu zaman bir CDN'e ya da barındırma şirketine aittir; adı kanıtlamak adresi kanıtlamaz.
- **Alan adı kanıtı**: `_openlog-scan.<alan adı>` TXT kaydı ya da `https://<alan adı>/.well-known/openlog-scan.txt` (veya `http://`) sayfası tam olarak
  `openlog-scan=<token>` içerir. Her taramadan önce aranır; kaybolan kanıt izni geri alır. Her ad ayrı bir hedeftir, public suffix'ler reddedilir.
- **DNS rebinding**: tarayıcı adı bir kez daha çözer, adresleri kontrol eder ve bütün taramayı bu adreslere bağlar. Nuclei ve Trivy yalnızca tarayıcının kendi proxy'si üzerinden bağlanabilir;
  proxy, yönlendirmeler dahil başka her adı ve adresi reddeder.

Kontrolden geçemeyen hedef başarısız bir çalışmadır, yani bir bulgudur. Eski bulguları olduğu gibi kalır.

## 4. Taramalar {#_4-scans}

### 4.1 Bir taramanın yaşamı {#_4-1-life-of-a-scan}

1. Tarayıcı yaklaşık dakikada bir, yapabildiği taramalarla iş ister (`POST /security/scanner/claim`).
2. openlog, pencere en az 5 dakika daha açıksa önce bir kişinin istediğini, yoksa en uzun bekleyeni seçer. Bir organizasyonda aynı anda tek tarama çalışır.
3. Tarayıcı 30 saniyede bir haber verir. Cevap durmasını söyleyebilir: pencere ya da süre sınırı doldu, biri taramayı durdurdu, hedef ya da tarama
   kapatıldı.
4. Sonuçlar, çalışma kimliği olarak işin kimliğiyle `POST /security/results` üzerinden gider ([security.md](/tr/contracts/security) §7).
5. 2 dakika susan tarayıcı taramayı kaybetmiştir ve çalışma başarısızdır.

| Çalışma | ne zaman | sonraki |
|---|---|---|
| `complete` | tarama kesintisiz sonuna kadar gitti. Yalnızca bu, bulgu kapatır | hedefin aralığı kadar sonra |
| `partial` | durduruldu ya da her şeyi görmedi; buldukları saklanır | ertesi gece |
| `failed` | hiçbir sonuç çıkarılamaz: hedef kapalı, kontrolünden geçemedi, tarayıcı öldü | ertesi gece |

Başarı gibi görünüp öyle olmayanlar `partial` ya da `failed` sayılır: cevap vermeyi bırakan hedef, hiç açık portu olmayan host, zaman aşımına uğrayan OpenVAS testi, tarayıcıyı geri çeviren
SSH sunucusu, hata veren DNS sunucusu, Trivy'nin hiçbir paketini tanımadığı image.

**Hafif taramalar.** `github` ve `domain` yalnızca bir API'yi ya da herkese açık kayıtları okur; alan adının kendi adreslerine giden tek şey bir DNS sorusudur (§4.3). Hedefin aralığı, zaman penceresi ve makinenin yükü ne olursa olsun **6 saatte bir** çalışırlar: çalınan bir hesap ya da alan adı sabahı beklememelidir.
Organizasyonun süren başka bir taramasını yine beklerler. 24 saat geciken hafif tarama bulgudur. Alan adında daha pahalı olanlara, yani sertifika kayıtlarına ve benzer adlara günde bir bakılır.

**Taramanın karar veremediği.** Token'da olmayan GitHub yetkisi, cevap vermeyen sertifika kayıtları ve hata sayfası gösteren web sitesi çalışmayı yarım bırakmaz. Çalışma, bakamadığı kuralları adıyla söyler (`not_judged`) ve onların bulguları olduğu gibi kalır; geri kalan her şey her zamanki gibi açılır ve kapanır.

**Baskı.** Tarayıcı makinenin bekleme bilgisini (pressure stall information) okur ve makine bellek, disk ya da işlemci beklerken başlamaz. 15 saniye içinde sınırın üstünde üç ölçüm
süren taramayı durdurur. Bu bilgi (`/proc/pressure`) yoksa, aksi söylenmedikçe taramaz. İşlemci baskısı yalnızca işlemcilerin %15'inden azı boştayken sayılır, çünkü kendi sınırına
dayanan bir container da baskı gibi görünür. Süren bir tarama, bu sınırlar daha düşük olsa da ancak %90 işlemci ve %60 disk baskısının üstünde durur: ikisinin bir kısmına kendisi yol açar.

### 4.2 Bulguların kimliği {#_4-2-identity-of-findings}

`source`, `openlog-<tarama>`'dır; konu hedeftir. Sorun aynı kalırken değişen hiçbir şey kimliğin parçası değildir:

| Tarama | `rule_id` | `item` |
|---|---|---|
| OpenVAS | testin kimliği (OID) | port ve protokol |
| Nuclei | şablonun kimliği | şema, port ve eşleştirici; yol değil |
| Nuclei, web sitesinin kendisi | `web.…` | sorunun türü ya da cookie'nin adı |
| Trivy | CVE | paket, kütüphanelerde yeri de; sürüm değil |
| GitHub | `github.…` | repo ve anahtar, webhook, kişi ya da dosya |
| Alan adı | `domain.…` | kayıt, selector, sertifikayı veren ya da port |

Trivy'nin çekirdek başlık paketleri (`linux-libc-dev`, `linux-headers-*`) için bulduğu sonuçlar alınmaz: bunlar bir çekirdeğin açıklarıdır, container ise host'un çekirdeğiyle çalışır.

Bu yüzden bir testin adını ya da önemini değiştiren besleme güncellemesi bulguyu günceller, yenisini açmaz.

### 4.3 Her tarama ne yapar {#_4-3-what-each-scan-does}

| Tarama | Ne | Dışarıda kalan |
|---|---|---|
| OpenVAS | `openvasd` ile bütün TCP portlarında yaklaşık 26 000 ağ servisi testi, `safe_checks` açık. Önem, beslemenin CVSS vektörlerinden | servis durdurma, parola denemesi, varsayılan hesaplar, oturum isteyen testler (paketleri openlog kendisi karşılaştırır); `min_qod` altındaki sonuçlar |
| Nuclei | web sitesinin kendisi (aşağıda), sonra 443 ve 80 portlarında HTTP şablonları, yalnızca imzalı olanlar | servis durdurma, fuzzing, parola denemesi, varsayılan girişler, dışarıda sunucu isteyen şablonlar; info önemindeki sonuçlar |
| Trivy | image'daki paketlerin bilinen açıkları; registry'den oturum açmadan okunur | kritik olmadıkça düzeltmesi henüz olmayanlar |
| GitHub | branch koruması ve ruleset'ler, workflow yetkileri, izinli action'lar, deploy key'ler, webhook'lar, dışarıdan katılımcılar, son değişikliği birleştirilmiş bir pull request'ten gelmeyen workflow'lar, imzasız sürümler; hesabın ya da organizasyonun her üyesinin iki adımlı girişi ve organizasyonun bunu zorunlu tutup tutmadığı; temel yetki; GitHub'ın kendi uyarıları (Dependabot, code scanning, secret scanning); ve yeni olanlar (§4.4) | fork'lar ve arşivlenmiş repolar; yüksekten düşük önemdeki uyarılar; yalnız geliştiricilerin kullandığı paketler; sırrın değeri; yalnız GitHub Enterprise Cloud'da olan audit log, yani repoyu kimin nereden klonladığı |
| Alan adı | SPF, DMARC, DKIM, genel sertifika kayıtlarındaki geçerli sertifikaları verenler, başkasının üstüne alabileceği adlar, herkese açık DNS çözümleyicisi; ve yeni olanlar (§4.4) | ne yaygın ne de verilmiş DKIM selector'ları: listelenemezler; geçerli sertifikası olmayan adlar |
| Keşif | özel bir ağda kimler olduğu: adres başına birkaç TCP bağlantısı, SSH karşılaması, sertifika ve sayfa başlığı. Sonucu bulgu değil, [agent'ı olmayan makinelerdir](/tr/contracts/discovery) | açık arayan her şey; agent'ı olan adresler |

**Tespit kalitesi** bir testin ne kadar emin olduğudur: açığı kullanan test 100, sürüm numarasından tahmin eden 30. Dağıtımlar açıkları sürüm numarasını değiştirmeden kapatır; bu yüzden tahminlerin
çoğu yanlıştır ve 70 bunları gizler.

**Sertifikalar.** Beklenen otorite verilmemişse her otorite düşük önemde bir bulgudur. Bir alan adının otoriteleri girildikten sonra başka birinin sertifikası yüksek önemdedir.

**Eksik izinler.** Token'ın okuyamadığı her şey tek bir düşük bulgudur: `github.token-permissions`. Eksik olan her salt okunur izni ve ona neyin ihtiyacı olduğunu adıyla yazar; repo başına bulgu açılmaz. Hesapta iki adımlı giriş olup olmadığını GitHub yalnızca `read:user` kapsamlı
klasik token'a gösterir; başka eksik yoksa bulgu yalnızca bir nottur (info). Dependabot, code scanning ya da secret scanning kullanmayan repo eksik sayılmaz.

**GitHub'ın uyarıları.** Dependabot: paket ve repo başına tek bulgu, kritik ve yüksek olanlar. Code scanning: kural ve repo başına tek bulgu. Sırlar: sır başına tek bulgu; GitHub hâlâ çalıştığını ya da herkese açık yerde görüldüğünü söylüyorsa kritik. GitHub'dan sırrı göndermemesi istenir (`hide_secret`) ve openlog o alanı okumaz.

**Web sitesinin kendisi** (D-194). Şablonlardan önce tarayıcı, alan adının açılış sayfasına bakar: en çok beş istek ve bir TLS el sıkışması, aynı host içinde tek yönlendirme, okunan en çok 256 KiB; oturum açılmaz, başka yol denenmez. `nuclei` taramasının parçasıdır; onay, zaman penceresi ve açma kapama ayarı aynıdır.

| `rule_id` | Bulgu | Önem | Ne zaman sessiz |
|---|---|---|---|
| `web.cors-any-origin` | var olamayacak bir origin, `Access-Control-Allow-Origin` içinde geri yazılıyor ve credentials'a izin veriliyor | orta; `SameSite=None` olan bir oturum cookie'si görüldüyse yüksek | credentials'a izin yoksa ya da origin `*` ise; tarayıcılar `*` ile credentials'ı birlikte kabul etmez |
| `web.session-cookie` | adı oturuma benzeyen bir cookie'de (`session`, `sid`, `auth`, `token`, `jwt`, `remember`) `Secure` ya da `HttpOnly` yok | orta | script'lerin okuması gereken CSRF cookie'si ise ya da siliniyorsa. Çoğu site cookie'yi ancak girişten sonra verir; tarayıcı onu görmez |
| `web.no-https-redirect` | sitenin HTTPS'i var ama HTTP üzerinden de sayfa gösteriyor | orta | 80 portu kapalıysa, HTTPS'e yönlendiriyorsa ya da hata dönüyorsa |
| `web.old-tls` | yalnızca TLS 1.0 ve 1.1 öneren el sıkışması başarılı oluyor | orta | |
| `web.headers` | eksikleri sayan tek bulgu: `Strict-Transport-Security`, `Content-Security-Policy`, `X-Content-Type-Options`, sayfanın çerçeve içine alınmasına karşı koruma | düşük | son üçü yalnızca HTML sayfalarda aranır |

Hata sayfası ya da sonuna kadar izlenmeyen bir yönlendirme bir sorunu gösterebilir, sorun olmadığını gösteremez: o kurallar hakkında karar verilmez (§4.1); cevap vermeyen porttaki TLS için de öyle. Yarıda cevap vermeyi bırakan site çalışmayı `partial`, hiç cevap vermeyen `failed` yapar. Cookie'nin değeri hiçbir bulguda yer almaz.

**Herkese açık DNS çözümleyicisi** (`domain.open-resolver`, yüksek). Alan adının her adresine UDP 53 portunda herkese açık bir ad (`example.com`) bir kez sorulur; hiç cevap gelmezse bir kez daha. Özyineleme (recursion) sunan ve genel bir adres içeren cevap bulgudur. Bir DNS sunucusunu denetlemek için adını hedef olarak ekle.
Yalnızca kanıtlanmış bir alan adının adreslerine sorulur, onlar da geneldir. Host ve ağların adresleri özeldir; orada herkese cevap veren DNS sunucusu işini yapıyordur, bu yüzden oraya soru gitmez ve bulgu açılmaz. Yoldaki bütün DNS sorularını kendisi cevaplayan bir router ya da sağlayıcı her alan adını böyle gösterir.

**Ele geçirilebilen adlar.** Geçerli sertifikası olan her ada, en çok 300 tanesine, bakılır. Var olmayan bir ada giden alias `domain.dangling-cname` bulgusudur (yüksek). Gittiği alan adını kimse kaydetmemişse ya da barındırma servisi o adı orada kimsenin almadığını söylüyorsa
`domain.takeover` olur (kritik); bunun için tarayıcı yalnızca böyle bir servise giden adların ilk sayfasını okur.

**GitHub token'ı** yazamamalıdır. Yazan bir kapsamı olan klasik token reddedilir. GitHub, ince ayarlı (fine-grained) bir token'ın neler yapabildiğini söylemez; orası sana kalır.

**Sentetik izleme** bunun parçası değildir: sertifikanın geçerli olup olmadığını ve adın çözülüp çözülmediğini onun `tls` ve `dns` kontrolleri her dakika izler.

### 4.4 Son taramadan bu yana yeni olanlar {#_4-4-what-is-new-since-the-last-scan}

Bazı şeyler yalnızca değişince söylenmeye değer. Tarayıcı bunlar için **liste** gönderir (`POST …/jobs/{id}/facts`), openlog da önceki taramanınkiyle karşılaştırır (`internal/security/scan_facts.go`, D-187).

| Tarama | Listeler |
|---|---|
| GitHub | hesabın SSH anahtarları, imza anahtarları ve e-posta adresleri; organizasyonun uygulamaları ve üyeleri; repolar ve herkese açık olup olmadıkları; repo başına deploy key'ler, webhook'lar (yalnızca gönderdiği sunucunun adı), katılımcılar, workflow dosyaları, alışılmadık çok klonlanan günler |
| Alan adı | isim sunucuları, posta sunucuları, sertifikalardaki adlar, benzer alan adları |
| Keşif | agent'ı olmayan her makinenin açık portları; bu listeyi taramanın sonucundan openlog çıkarır |

- **İlk liste temeldir ve hiçbir şey söylemez.** Her listenin kendi temeli vardır; yeni bir repo ya da makine içindeki her şeyi bildirmez, token'a sonradan verilen izin de bildirmez.
- Okunamayan liste gönderilmez ve ondan sonuç çıkarılmaz. Bir şey, ancak sonuna kadar okunmuş bir listede artık yoksa gitmiş sayılır.
- Yeni olan, `scan_change` kategorisindeki yerleşik kuralların olayıdır ([security.md](/tr/contracts/security) §4): ciddi olanlar hemen gönderilir. Bir taramada aynı türden 10'dan fazlası tek bulgu olur.
- Hedef kaldırılınca listeleri de silinir. Adlar saklanır; anahtarlar ve sırlar hiçbir zaman saklanmaz.

**Workflow'lar.** Değişen workflow dosyası, değişiklik birleştirilmiş bir pull request ile gelmediyse bildirilir: bir bot, GitHub'ın tanımadığı biri ya da repoda en çok bir commit'i olan biri yaptıysa yüksek, yoksa orta.

**Klonlar.** GitHub 14 günün klonlarını sayar, kimin yaptığını söylemez. Gizli bir repo önceki bütün günlerden daha çok farklı makine tarafından ve en az 3'ünce klonlandıysa; ya da o güne kadarkinin üç katından ve en az 20 fazlasından çok klonlandıysa o gün alışılmadıktır. Daha önce klonlanan en az 3 gün gerekir.

**Benzer adlar.** openlog, insanların alan adıyla karıştıracağı en çok 400 ad üretir (`examp1e.com`, `example-login.com`, `example.net`, başka alfabelerin harfleri) ve saniyede yaklaşık 20 tanesini DNS'te arar. İlk taramada var olanlar temeldir. Sonradan kaydedilen orta önemdedir, e-posta almaya başlayınca
yüksek olur. Organizasyonun hedefi olan adlar dışarıda kalır. Böyle bir ada hiçbir şey bağlanmaz.

### 4.5 Eski tarayıcılar ve sunucular {#_4-5-older-scanners-and-servers}

Tarayıcı ve openlog art arda güncellenir; bu yüzden ikisi de ne bildiğini söyler (istekte ve taramada `features`): `facts` (§4.4), `light` ve `not_judged` (§4.1). `light` demeyen eski tarayıcı taramalarını eskisi gibi zaman penceresinde alır. Tarayıcı eski bir openlog'a liste göndermez, D-187 ve D-194 ile gelen kontrolleri yapmaz
ve eksik izni yarım kalan çalışma olarak bildirir.

### 4.6 Yeni Nuclei şablonları {#_4-6-newer-nuclei-templates}

Bir açık günler içinde kullanılır; şablonu openlog'un sürümünü beklememelidir. Tarayıcı günde bir kez, Nuclei taramasından önce [şablonların](https://github.com/projectdiscovery/nuclei-templates) yeni sürümüne bakar ve onu önbellek dizininde tutar.

- **Yalnızca imzası doğru olan şablonlar tutulur.** Proje her şablonu imzalar. Tarayıcı her birini Nuclei'nin kendi içindeki sertifikayla denetler, Nuclei de bir kez daha denetler.
- Image'daki şablonların %90'ından azını ya da onda birinden çok imzasız şablon içeren indirme bütünüyle reddedilir. Kelime listelerinin imzası yoktur ve her zaman image'dan gelir.
- Bir şey ters giderse eldeki şablonlar kullanılmaya devam eder; nedeni tarayıcı sayfasında sürümün yanında yazar. Yalnızca GitHub'a sorulur ve sizinle ilgili hiçbir şey gönderilmez.
- **Kapatmak için:** yukarıdaki ayar ya da `OPENLOG_SCANNER_NUCLEI_TEMPLATES_URL=off`. Aynı değişkene bir ayna da yazılabilir.

## 5. Lisanslar {#_5-licences}

Trivy Apache-2.0, Nuclei ve şablonları MIT'tir; tarayıcının image'ında lisanslarıyla birlikte bulunurlar. OpenVAS Greenbone'undur: motor ve testler GPL-2.0, besleme veritabanı
[ODbL 1.0](https://opendatacommons.org/licenses/odbl/1-0/). openlog onunla HTTP üzerinden konuşur; Greenbone'un image'larını ya da beslemesini ne paketler ne aynalar: resmi olanları sen çekersin.

ODbL, veritabanından üretilen bir şeyin gösterildiği her yerde bir bildirim ister. API bunu `openlog-openvas` kaynaklı her bulguyla `notice` olarak gönderir; istemci göstermek zorundadır.

## 6. Tarayıcının kendi trafiği {#_6-the-scanner-s-own-traffic}

Tarama, host'un logunda başarısız girişler ve yarım bağlantılar bırakır; log kuralları da bunları bildirirdi. openlog böyle bir satırı ancak şunların **hepsi** doğruysa dışarıda bırakır:

1. host o anda (± 1 dakika) openlog'un verdiği bir taramayla ve son tarihinden önce taranıyordu;
2. bağlantı, bir admin'in tarama başlamadan **önce** girdiği bir `source_addresses` adresinden geldi. Tarayıcı kendi adresini söyleyemez;
3. satır, sshd'nin hiç oturum açamamış bir ziyaretçi hakkında yazdıklarından biri. Başarısız giriş yalnızca var olmayan bir hesap ve OpenVAS'ın kullandığı ad (`OpenVASVT…`) için sayılır;
4. tarama payını doldurmadı: 20 giriş ve 500 satır.

**Başarılı bir giriş her zaman bildirilir**, kimden gelirse gelsin, çünkü tarayıcının hiçbir yerde hesabı yoktur. Var olan bir hesaba yapılan denemeler ve sınırların ötesindeki her şey de bildirilir. Tarayıcının makinesini
ele geçiren biri, yarım bağlantılardan ve hiçbir yere çıkmayan bir adla yapılan girişlerden fazlasını kazanmaz.

Dışarıda bırakılan satırlar taramayla birlikte saklanır (`security_scan_suppressed`) ve orada gösterilir. Girişten önceki başarısızlıkları arayan kurallar da tarayıcınınkileri saymaz.
`source_addresses` yoksa hiçbir şey dışarıda bırakılmaz.

`security.Store.ScannerWindows` aynı pencereleri bağlantı bulgusu üreten diğer kaynaklara verir. Onlar 1. ve 2. koşulu uygulamak, 3. ve 4.'ye kendi gördükleri için karar vermek zorundadır.

## 7. API {#_7-api}

| Yetki | Ne | Kim |
|---|---|---|
| `security.read` | durum, hedefler, çalışmalar, dışarıda bırakılan satırlar | admin, owner |
| `security.write` | taramayı durdurma | admin, owner |
| `security.scanner.manage` | onay, ayarlar, hedefler, kanıt, şimdi tara | oturum açmış admin ve owner; cihazda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device) (D-198); API anahtarı değil |
| `security.scanner.setup` | kodlar, tarayıcı kaldırma, tarayıcıların konsoldan aldıkları | oturum açmış admin ve owner; cihazda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device) (D-181); API anahtarı değil |
| `security.scanner.run` | tarama alma, haber verme, ayarlarını okuma | `scanner` rolündeki API anahtarları |

Endpoint'ler [api.md](/tr/contracts/api) "Güvenlik bulguları" bölümünde ve `openapi.yaml`'dadır. Audit log: `security.scanner.consent`, `.settings.update`, `.target.create`, `.update`, `.verify`, `.run`, `.delete`,
`security.scanner.job.start`, `.cancel`, `security.scanner.code.create`, `.code.delete`, `security.scanner.enroll`, `.remove`, `.options.update`. Kodlar, anahtarlar ve token'lar bunlarda yer almaz.

## 8. Saklama {#_8-storage}

| Tablo | İçeriği |
|---|---|
| `security_scan_settings` | ayarlar ve onay |
| `security_scan_targets`, `security_scan_checks` | hedefler ve her taramalarının ne zaman sırada olduğu |
| `security_scan_jobs` | taramalar (90 gün); benzersiz bir index aynı anda tek çalışmaya izin verir |
| `security_scan_suppressed` | dışarıda bırakılan satırlar (§6), taramalarıyla |
| `security_scan_fact_sets`, `security_scan_facts` | §4.4'ün listeleri, son taramanın gördüğü hâliyle, ve her birinin ilk ne zaman okunduğu |
| `security_scan_options` | tarayıcıların konsoldan aldıkları, şifreli token ile |
| `security_scanners` | kodla kurulmuş tarayıcılar ve son bir haftada iş isteyen diğerleri |
| `security_scanner_enrollments` | SHA-256 olarak kodlar ve her birinin karşılığında verilen anahtar |

Ayarlar ve hedefler organizasyonun veri dışa aktarımındadır; alan adını kanıtlayan token'lar ve GitHub token'ı değildir.

## 9. Tarayıcı anahtarını nasıl alır {#_9-how-a-scanner-gets-its-key}

Bir insanın oluşturup kopyaladığı anahtar shell geçmişinde, bir sohbette ve bir dosyada kalır. Bu yüzden insan bir kod alır; anahtar yalnızca openlog'dan tarayıcıya gider. openlog bunun için hiç container başlatmaz ve Docker'a erişmez: komutu
biri çalıştırır.

1. Oturum açmış bir admin **kod** oluşturur (`POST …/codes`): `ole_` ve 192 rastgele bit. Bir kez gösterilir, hash'i saklanır, 30 dakika ve tek kullanım için geçerlidir. Yeni kod, kullanılmamış olanı siler.
2. `openlog-scanner -enroll` kodu standart girdiden okur ve `POST …/enroll`'a gönderir; burada oturum istemeyen tek endpoint budur. openlog tek bir transaction'da kodu harcar, `scanner` rolünde API anahtarı oluşturur ve tarayıcıyı listeye ekler.
   Aynı kodla gelen isteklerden biri başarılı olur.
3. Tarayıcı anahtarı, ait olduğu adresle birlikte durum dizinindeki (`OPENLOG_SCANNER_STATE_DIR`, bir volume) `credentials.json` dosyasına 0600 izniyle yazar. Başka bir adres yapılandırılmışsa anahtar gönderilmez.

`409` kodu reddeder ve ne yapılacağını söyler:

| Kod | Neden |
|---|---|
| bilinmiyor | eksik kopyalanmış, silinmiş ya da yerine yenisi oluşturulmuş |
| çok eski | 30 dakika dolmuş |
| kullanılmış | cevap tarayıcının adını ve zamanı söyler. Başkasının kullandığı kod burada ortaya çıkar |
| artık admin olmayan birinin | ayrılan biri, sakladığı kodla tarayıcı ekleyemez |

Bir adres, bir dakikada 10 reddedilen koddan ya da 30 istekten sonra `429` alır.

| Ne olursa | Sonra |
|---|---|
| container yeniden oluşturulur | anahtar volume'dadır |
| komut yeniden çalıştırılır | tarayıcının anahtarı hâlâ çalışır; hiçbir şey değişmez ve kod kullanılmaz |
| volume kaybolur | eski kod harcanmıştır; tarayıcı anahtarı olmadığını loga yazar ve yeni kodu bekler. Eski kayıt, anahtarı hâlâ çalıştığı için biri kaldırana kadar kalır |
| anahtarı taşıyan cevap kaybolur | kod harcanmıştır ve tarayıcı hiç iş istemeden listede görünür. Onu kaldır ve yeni kod kullan |
| tarayıcı kaldırılır (`DELETE …/scanners/{id}`) ya da anahtarı iptal edilir | taraması biter. Tarayıcı nedenini loga yazar ve volume'da yeni bir anahtar bulana kadar sormayı bırakır. Yeniden başlatılınca bir kez sorar |
| iki tarayıcı aynı adı ister | ikincisi numara alır: `web-2`. Kodla kurulmuş tarayıcı, sonra ne söylerse söylesin adını korur |

`OPENLOG_SCANNER_API_KEY` bunların hepsinden önce gelir. `OPENLOG_SCANNER_ENROLL_CODE` kodu Kubernetes için ortam değişkeninden alır; volume'daki anahtar ondan önce gelir.
