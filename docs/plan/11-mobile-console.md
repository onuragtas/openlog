# 11 — Mobil Konsol (iOS + Android)

Nöbetçi mühendisin cebindeki openlog: alarmı telefondan görmek, servisin sağlığına bakmak ve logu
aramak. Flutter ile tek kod tabanı, iki platform.

Bu belge **tasarımı** anlatır, henüz alınmış kararları değil. Bağlı olduğu kararlar D-133 (API anahtarı
rolleri) ve D-136 (gerçek kullanıcı izleme). Kendisinin önerdiği iki şey — cihaz oturumu (§3.2) ve push
rölesi (§6) — kabul edildiğinde [02-decisions.md](02-decisions.md)'ye kendi D numaralarıyla girer; o satırlar
yazılmadan bu belge bir öneridir.

## 1. Kapsam

**Mobil konsol**, openlog'u telefondan *izlemek* için. Karıştırılmaması gereken şey, zaten yapılmış olan
**mobil SDK**'dır: `agents/swift`, `agents/kotlin` ve `agents/dart`, kullanıcının kendi mobil uygulamasından
openlog'a telemetri *gönderir* ve [../contracts/mobile-agent.md](../contracts/mobile-agent.md) sözleşmesini
uygular. Bu belge onların hiçbirine dokunmaz.

Kapsam dışı, bilerek:

- **Telemetri gönderme.** Konsol uygulaması bir ajan değil. Kendi çökmelerini bildirmek isterse
  `agents/dart`'ı kullanır, ki bu da onu sözleşmenin bir müşterisi yapar, parçası değil.
- ~~**Yapılandırma yönetimi.**~~ Artık kapsamda: alarm kuralı, kanal, SLO ve benzerleri telefonda da yazılır (D-199). Web'de kalanlar: `.claude/skills/parity-check/parity-exceptions.txt`.
- ~~**Dashboard düzenleme.**~~ Artık kapsamda: panolar telefonda da düzenlenir ve paylaşılır (D-200).

## 2. Sunucuya bağlanma

Mağazadan inen tek bir derleme, herkesin kendi sunucusuna bağlanır. Bu, ürünün en belirleyici mobil
farkıdır ve ilk ekranı o belirler.

- **Adres alanı, varsayılanı dolu: `https://apm.resoft.org`.** Barındırılan kurulumun adresi budur ve
  açılışta alanda yazıyor olur; kendi sunucusunda çalıştıran onu siler ve kendisininkini yazar. Varsayılan
  bir kolaylıktır, gizli bir zorunluluk değil — her kurulum eşit şekilde desteklenir.
- **Varsayılan bir derleme sabitidir, yani değiştirmek mağaza sürümü ister.** Adres uygulamanın içine
  gömülür; `apm.resoft.org` bir gün taşınırsa eski derlemeler onu bulamaz. Bunun bedelini ödememek için
  adres alanı her zaman düzenlenebilir kalır ve uygulama varsayılana dair başka hiçbir şey varsaymaz —
  sertifika sabitleme (certificate pinning) yok, bu adrese özel kod yolu yok. Barındırılan kurulum,
  uygulamanın gözünde yalnızca alanı önceden doldurulmuş bir self-hosted kurulumdur.
- **Adresin doğrulanması `GET /api/v1/auth/config` ile olur.** Bu uç nokta kimlik doğrulaması istemez
  (`security: []`) ve iki işi birden yapar: adresin gerçekten bir openlog sunucusu olduğunu kanıtlar ve
  giriş ekranının şeklini söyler.

`AuthConfig` ([openapi.yaml](../contracts/openapi.yaml) `AuthConfig`) uygulamanın bilmesi gereken her şeyi
taşır: `signup_enabled` (kayıt düğmesi gösterilsin mi), `password_min_length` (istemci tarafı doğrulama),
`email_enabled` ve `email_verification_required` (kayıttan sonra ne olacak), `captcha` (sağlayıcı ve
`site_key`), `sso_enabled`, `mode`.

Uygulama bu değerleri **varsaymaz, sorar.** Kayıt düğmesini kapalı bir sunucuda göstermek ya da 12 karakter
isteyen bir sunucuya 8 karakter yollamak, sunucunun yapılandırmasını istemciye kopyalamaktan doğan
hatalardır; tek kaynak sunucudur.

- **Birden çok sunucu.** Bir kullanıcının hem şirket sunucusu hem kendi kurulumu olabilir. Adres listesi
  saklanır ve aralarında geçiş yapılır; her adresin kendi oturumu vardır. Oturum paylaşmak yanlış olurdu —
  bunlar farklı kurulumlardır, aynı hesabın iki görünümü değil.

## 3. Kimlik: kayıt, giriş ve cihaz oturumu

**Bu, Faz 1'de çözülür.** Mobil kodun geri kalanı buna dayandığı için sonraya bırakmak, sonradan her
ekranı yeniden elden geçirmek demektir.

### 3.1 Mevcut oturum mobilde neden yetmiyor

Bugünkü oturum tarayıcı için tasarlanmış ve mobilde üç yerden kanıyor:

| Gerçek | Nerede | Mobildeki sonucu |
|---|---|---|
| `openlog_session` çerezi, HttpOnly, SameSite=Strict, Path=/api | `POST /api/v1/auth/login` | Native istemcide çerez kavramı yapay; saklama ve gönderme elle kurulur |
| `SessionTTL` **7 gün mutlak** | [internal/auth/service.go](../../internal/auth/service.go) `defaults()` | Haftada bir zorunlu yeniden giriş |
| `OPENLOG_SESSION_IDLE_TIMEOUT` varsayılan **24 saat** | [internal/config/config.go](../../internal/config/config.go) | Uygulamayı bir gün açmayan atılır |
| Mutasyonlar `X-CSRF-Token` ister | [internal/auth/principal.go](../../internal/auth/principal.go) | Çerez olmayan bir istemci için gereksiz tören |

24 saatlik boşta kalma süresi tek başına yeterli gerekçe: bir nöbet uygulaması, alarm geldiğinde açılır —
yani tam da uzun süre açılmadıktan sonra. O an giriş ekranı görmek, uygulamanın var olma sebebini ortadan
kaldırır.

API anahtarları (`ola_…`) bu boşluğu dolduramaz: organizasyon düzeyinde paylaşılan bir sırdır, sabit bir
rolle gelir ve kullanıcının kimliğini taşımaz. Bir kullanıcının telefonuna organizasyon anahtarı koymak,
telefon kaybolduğunda iptal edilecek şeyin yanlış şey olması demektir.

### 3.2 Cihaz oturumu — **yazıldı**

`POST /api/v1/auth/device`, e-posta ve parolayı `olm_…` bearer token'ına çeviriyor. Mobil kod yazılmadan
önce bitti, çünkü her ekran buna dayanıyor.

- **Bearer, çerez değil.** CSRF bir çerez problemidir, `Authorization` başlığında gelen bir istekte
  koruyacağı bir şey yok; o yüzden `/auth/me` cihaz oturumunda `csrf_token` döndürmüyor. Buna rağmen satırda
  bir CSRF token'ı **saklanıyor**: boş bir değer, herhangi bir yol oraya cihaz principal'ıyla ulaşırsa boş bir
  `X-CSRF-Token` başlığıyla eşit karşılaştırılırdı.
- **Kendi ömrü.** `OPENLOG_DEVICE_SESSION_TTL` (90 gün) ve `OPENLOG_DEVICE_SESSION_IDLE_TIMEOUT` (30 gün),
  tarayıcının 7 gün / 24 saatinden ayrı. Boşta kalma süresi TTL'i aşarsa yapılandırma reddediliyor — asla
  kapanamayacak bir pencere, sessizce hiçbir şey yapmayan bir ayardır.
- **Ayrı tablo değil, `sessions` üzerinde bir `kind` kolonu** (`0102_device_sessions`). Cihaz oturumu *bir*
  kullanıcı oturumudur: aynı kullanıcı, aynı rol, aynı iptal. Ayırmak ikinci bir arama yolu, ikinci bir iptal
  yolu ve yarısını unutan bir "her yerden çıkış" demekti. Bu sayede `GET /api/v1/sessions` telefonu
  tarayıcının yanında listeliyor ve `DELETE /api/v1/sessions/{id}` onu çıkış yaptırıyor — ikisi de
  değişmeden. Ayarlar → Güvenlik'te telefon kendi adıyla ve "Mobil uygulama" etiketiyle görünüyor.
- **Kısıtlama matristen geliyor, elle yazılmış bir listeden değil.** `auth.Allow`, `UserOnly` işaretli her
  eylemi oturum olmayan principal'lara reddediyordu; cihaz da oturum olmadığı için matrise tek satır
  dokunmadan üyeler, davetler, lisans/API/tarayıcı anahtarları, source map'ler, fleet, backend güncellemesi,
  sorgu limitleri, disk alanı ve hesap yönetiminin tamamı kapandı. Test bunu uç nokta listesiyle değil
  **matrisin tamamı üzerinden** doğruluyor, böylece sonradan eklenen bir `UserOnly` eylem eklendiği gün
  kapsama giriyor.
- **Yeniden doğrulama (D-181, D-198).** `UserOnly` eylemler, kişi parolasını (ve ikinci adımını) telefonda yeniden
  girdikten sonra açılır: çoğu 10 dakikalığına, on dakikadan uzun yaşayan bir şey üretenler (`Fresh`) her istekte ayrıca. Liste ve gerekçeleri `docs/contracts/api.md` "Step-up on a device" altında.
- **Okumak ayrı bir soru.** Üye listesini ya da anahtarların adlarını ve öneklerini okumak role bağlı, o
  yüzden telefon da okuyabiliyor — aynı rolde bir API anahtarı da okuyabildiği için telefon bununla fazladan
  yetki kazanmıyor. Yasak olan, o listelerdeki şeyleri **üretmek ya da iptal etmek**.
- **Çıkış yapmak serbest.** `POST /auth/logout` cihaza açık, çünkü çıkış yalnızca erişimi azaltır: reddetmek,
  endişelenen birinin ilk uzandığı düğmeyi erişilemez kılar ve oturumu açık bırakır. Bu tek kural matrisle
  ifade edilemiyordu (bir API anahtarı her kontrolü geçer ve sonra iptal edecek oturumu yoktur), o yüzden
  yerinde kontrol ediliyor.
- **Token çerez olarak kabul edilmiyor.** Cihaz token'ı `openlog_session` çerezinde gönderilse çerez yolu onu
  tarayıcı oturumu sanıp bütün bu kısıtlamanın etrafından dolaşırdı. Önek bunu kazara ulaşılmaz kılıyor,
  kontrol ise bilerek imkânsız.
- **Önek `olm_`, `old_` değil.** Akla gelen harf `d`'ydi ama `old_`, hem `olds_` (dashboard paylaşımı) hem
  `oldv_` (domain doğrulama) öneklerinin başlangıcı; bearer token'ı önekle yönlendirmek onları da yakalardı.

### 3.3 Kayıt

Kayıt uygulamanın içinde olur, `POST /api/v1/auth/signup`. Akışın şekli `AuthConfig`'ten gelir:

1. `signup_enabled: false` → kayıt düğmesi hiç gösterilmez. Kapalı bir sunucuda düğmeyi gösterip 403
   almak, kullanıcıya kendi sunucusunun kuralını hata olarak sunmaktır.
2. **Kayıt bir organizasyon kurar.** `SignupRequest` `organization_name`'i zorunlu tutuyor, yani mobilde
   "kaydol" düğmesi yeni kullanıcı değil, yeni *kurulum sahibi* üretir. Davet edilen kullanıcının yolu bu
   değildir — o, davet bağlantısıyla gelir (`POST /api/v1/invitations/lookup` ve `…/accept`, ikisi de
   kimlik doğrulamasız). İkisini aynı ekranda karıştırmamak gerekir: ekranın adı "openlog'a kaydol" değil,
   "yeni organizasyon oluştur" olmalı.

   **Davet kabulü mobilde ilk sürümde yok.** Davet e-postasındaki bağlantı web'i açar, kullanıcı daveti
   orada kabul eder ve sonra telefondan giriş yapar. Mobilde kabul etmek, e-posta bağlantısını uygulamaya
   yönlendiren bir universal link / app link kurulumu demektir; Faz 1'e değmez ve olmadığında kimse
   engellenmez.
3. `password_min_length` → istemcide doğrulanır, ama sunucunun cevabı son söz. Şemanın kendi tabanı 8
   karakter; sunucu daha fazlasını isteyebilir, daha azını isteyemez.
4. `email_verification_required: true` → kayıttan sonra "e-postanı doğrula" ekranı;
   `POST /api/v1/auth/verify-email/resend` ile yeniden gönderim. `email_enabled: false` olan bir sunucuda
   doğrulama e-postası hiç gitmeyeceği için bu ekran gösterilmez.

### 3.4 Captcha — yazılmıyor, karşılanıyor

Captcha varsayılan olarak kapalıdır: `OPENLOG_SIGNUP_CAPTCHA_PROVIDER` boş bırakıldığında hiç devreye
girmez ([../contracts/config.md](../contracts/config.md)). `apm.resoft.org`'da da ayarlı değil, dolayısıyla
uygulamanın en çok kullanılacak yolunda captcha yok ve **Faz 1'e captcha işi girmiyor.**

Yine de `AuthConfig.captcha` dolu gelebilir — kendi sunucusunu çalıştıran biri açabilir, ya da ileride
`apm.resoft.org`'da açılabilir. O durumda uygulama **kayıt widget'ını kendi içinde göstermez**: uygulama
içi kayıt kapanır ve kullanıcı o sunucunun web kayıt sayfasına yönlendirilir, sonra telefondan giriş yapar.

Alternatifi widget'ı bir WebView'de açmaktı. Sağlayıcıların ikisi de (`turnstile`, `hcaptcha`) web
bileşeni ve Turnstile'ın native mobil desteği yok, yani WebView tek yoldu. Bugün kimsenin kullanmadığı bir
yol için uygulamaya WebView bağımlılığı eklemek, taşınacak ama çalışmayacak kod demek. Gerçekten ihtiyaç
duyan bir kurulum çıkarsa o zaman yazılır.

Girişte captcha hiç yok: `captcha_token` yalnızca `SignupRequest`'te var, `LoginRequest`'te yok.

### 3.5 SSO — Faz 1'de değil

`POST /api/v1/auth/sso/start` bir `redirect_url` döndürüyor, ama akış `openlog_sso_<id>` çerezine bağlı
(HttpOnly, SameSite=Lax, 10 dakika) ve `redirect` alanı **göreli bir UI yolu** bekliyor. Mobil için
eksikler: custom scheme geri çağrısı (`openlog://auth/callback`), tek kullanımlık kod ve cihaz token'ına
takas.

Faz 1'e konmuyor çünkü sunucu tarafında kendi tasarımını istiyor ve e-posta/şifre girişi olmadan hiçbir
şey test edilemez. SSO zorunlu tutulan kurumsal kurulumlar bu yüzden ilk sürümde uygulamayı kullanamaz; bu,
bilerek kabul edilen bir eksik.

### 3.6 Organizasyon seçimi

`Me` yanıtı `organizations` listesini ve `organization` (geçerli olan) alanını taşır; seçim
`X-Openlog-Org-Id` başlığıyla yapılır. Birden çok organizasyonda olan kullanıcı için üst çubukta bir
seçici; tek organizasyonu olanda hiç gösterilmez. Seçim cihazda saklanır, çünkü nöbetteki kişi her açılışta
aynı organizasyona bakar.

## 4. Flutter

### 4.1 Tip üretimi ve CI bekçisi

Web, OpenAPI'den `web/src/api/schema.gen.ts` üretiyor ve sözleşme değişince `tsc` kırılıyor. Flutter'da bu
güvenlik ağı doğrudan kurulamaz, yerine konması gerekir:

**Yazıldı.** `mobile/tool/gen_api.dart`, `docs/contracts/openapi.yaml`'dan `lib/src/api/schema.g.dart`
üretiyor; `--check` kipi CI'da sözleşmeyle dosya ayrışmışsa düşüyor (`web`'de `npm run gen:api`'nin yaptığı
işin aynısı).

Hazır üreticileri önce denedim, ikisi de olmadı:

- **swagger_parser 1.45.0** bu spec'te çöküyor: `type 'List<Object?>' is not a subtype of type
  'Map<String, dynamic>' in type cast`, 0 dosya. Sebep spec'in OpenAPI **3.1** olması — `type: [string,
  "null"]` 108 yerde geçiyor, parser ise `type`'ı string sanıyor.
- **openapi-generator**'ın Dart hedefleri bu işe JVM istiyor ve 3.1'i deneysel sayıyor.

İkisi de ayrıca uygulamanın ~10 uç nokta ayrıştırdığı yerde 278'inin tamamını üretirdi. Ve bu spec'in dolu
olduğu yapılarda sessizce `dynamic`'e düşen bir üretici, bekçinin **sağlamadığı** bir güvenliği sağlıyormuş
gibi gösterir — ki bu, bekçinin hiç olmamasından kötüdür.

Bu yüzden üretici bize ait: spec'in kullandığı yapıları (`$ref`, null dallı `oneOf`, `type: [x, "null"]`,
gömülü nesneler, enum, dizi, map, `Timestamp`) biliyor ve tanımadığı bir şeyde **yüksek sesle duruyor**.
Nitekim ilk koşuda `Role`'de durdu; doğrusu bir dalı `dynamic`'e açmak değil, üreticiye o yapıyı öğretmekti.

İçindeki iki karar:

- **Bilinmeyen enum değeri `unknown` oluyor, istisna atmıyor.** Mağazadaki uygulama sunucuyla aynı anda
  güncellenmediği için, sunucuya eklenen bir rol eski telefonlarda çalışan bir ekranı düşürmemeli.
- **Eksik ya da yanlış tipte zorunlu alan, yolunu söyleyerek hata veriyor**
  (`DeviceSession.me.organizations[0].name`). Üç ekran sonraki "unexpected null", bir sözleşme kırığının
  alakasız bir hata raporuna dönüşme biçimidir.

Hata gövdeleri bilinçli olarak **üretilmiyor**: 502'yi bir proxy HTML olarak döndürebilir, captive portal
her şeyi yanıtlayabilir. Sözleşmenin söz veremediği tek şekil orası, o yüzden `client.dart` onu toleranslı
ayrıştırıyor ve "ulaşılamıyor" ile "sunucu reddetti"yi ayrı tutuyor — kişiye söylenecek şey farklı.

### 4.2 i18n

Web'de `en.ts` tip kaynağı, `tr.ts` ise `Messages` olarak tipli; eksik anahtar `tsc`'yi kırıyor. Mobilde
sözlükleri çatallamamak için bu dosyaları ARB'ye çeviren bir betik yazılır. Çeviriyi iki yerde ayrı
sürdürmek, ikisinin de eksik kalmasıyla sonuçlanır.

**Köprü yazılmadı, ve gerekçesi bir ölçüm.** Web sözlükleri **4985 satır**; uygulama Faz 1'de **56** metin
gösteriyor. Onlardan üretmek, bir avuç anahtardaki çatallanmayı önlemek için hiçbir ekranın okumadığı binlerce
anahtarı taşımak olurdu.

Bunun yerine ARB dosyaları uygulamanın kendisinin, ama **örtüşen her metinde web'in Türkçesi birebir
kullanılıyor** ("openlog'a giriş yap", "E-posta veya parola hatalı.") — iki ürün aynı Türkçeyi konuşsun diye.
Gerçek risk olan "bir dilde çevrilmiş, diğerinde unutulmuş anahtar" ise doğrudan yakalanıyor:
`tool/check_l10n.dart`, anahtar kümeleri ayrıştığında **ve** aynı anahtar iki dosyada farklı yer tutucu
kullandığında (`{min}`'e karşı `{sayi}`) düşüyor. gen-l10n bunu yalnızca uyarıp İngilizceye düşüyor, ki o da
kullanıcının CI'dan önce gördüğü "Türkçe ekranda İngilizce kelime" demek.

Uygulama web'de zaten var olan ekranlara (alarmlar, servisler, loglar) büyüdüğünde yeniden değerlendirilmeli:
örtüşme orada bir giriş formundakinden çok daha büyük olacak.

### 4.3 Grafikler

Grafikler web'in kullandığı aynı JSON'dan (`/api/v1/metrics/query`) Flutter tarafında çizilir.

`internal/renderer` sunucuda PNG üretiyor ama mobil için kestirme değil: zamanlanmış rapor e-postaları için
yazılmış (D-097), headless Chrome çalıştırıyor ve render token'ı tek bir raporun tek bir dashboard'una
bağlı. Mobil için kullanmak, raporlara bağlı bir mekanizmayı amacının dışına çekmek olurdu.

## 5. Ekranlar ve fazlar

| Faz | İçerik | Çıktı |
|---|---|---|
| **0** ✅ | `mobile/` iskeleti, Dart tip üretimi + CI bekçisi, API istemcisi, 22 test | Sözleşmeye bağlı temel |
| **1** ✅ | Sunucu adresi (§2), kayıt ve giriş (§3.3), **cihaz oturumu (§3.2)**, organizasyon seçimi | Uygulama bağlanıyor, kalıcı oturum açıyor |
| **2** ✅ | **Alarmlar:** açık/onaylanmış liste, önem rozetleri, onaylama, çekmecede hesap | Uygulamanın var olma sebebi |
| **3** ✅ | **Servis sağlığı:** APM servis listesi (RED), en kötü üstte, sunucu tarafı arama | Alarmdan sonra bakılan ilk yer |
| **4** ✅ | Loglar: gövde araması, önem filtresi (varsayılan WARN), son kayıtlar | Teşhis |
| **5** ✅ | Pano listesi ve görüntüleme (salt-okuma), **sonuç türüne göre** render | Tamamlayıcı |
| **6** ⛔ | **Push bildirim (§6)** | Kod değil, karar ve kimlik bilgisi bekliyor |

Faz 2 erken ve tam yapıldı: uygulamanın var olma sebebi o.

**Faz 5 hakkında bir not.** "En düşük getirili" değerlendirmesi doğruydu ve kapsam o yüzden daraltıldı.
Sözleşme sekiz görselleştirme sunuyor (`line, area, bar, table, billboard, pie, heatmap, markdown`) ama
sonuç yalnızca dört *türde* geliyor (`single, facets, timeseries, histogram`). Telefonda ayırt edici olan
türlerdir: bir `facets` sonucu, pano ona ister pasta ister çubuk desin, sıralı bir listedir — ve 390 puanlık
ekranda sıralı liste hem okunur hem kesindir, beş dilimli pasta ise ikisi de değildir. Bu yüzden widget'lar
**türe göre** çiziliyor: tek sayı, sparkline, oranlı sıralı liste. Histogram ve tanınmayan tür "en iyi web'de
okunur" diyor — boş görünen bir kart, bozuk görünen bir karttır.

*D-200 bunu değiştirdi:* pano telefonda da düzenlendiği için sekiz görselleştirmenin hepsi web'deki gibi çizilir.

Sparkline elle çiziliyor (`CustomPainter`): eksen, gösterge, ipucu ve etkileşim içermeyen tek bir çoklu çizgi
için bir grafik kütüphanesi bağımlılık, lisans ve sürüm yükü demekti.

## 6. Push bildirim — kod eksik değil, karar eksik

**Durum: başlanmadı, ve başlanamaz.** Faz 0–5 yazıldı; bu fazı bloke eden şey yazılacak kod değil, aşağıdaki
üç şeyin sahibinin vermesi gereken kararlar ve kimlik bilgileri. Bunlar gelmeden yazılacak her şey, var
olmayan bir protokole karşı spekülatif kod olurdu.

**Gereken, sırayla:**

1. **Bir karar: röle mi, yoksa push yok mu?** Aşağıdaki üç yoldan hangisi. Röle seçilirse proje bir sunucu
   işletmeyi üstlenmiş olur.
2. **Apple Developer hesabı ve bir APNs anahtarı**, uygulama kimliğine bağlı. Mağaza derlemesi projenin
   kimliğiyle imzalandığı için bu anahtar da projenindir — bir operatör kendi Firebase'iyle bu uygulamaya
   push gönderemez.
3. **Bir Firebase/FCM projesi** (Android tarafı için) ve rölenin çalışacağı yer.
4. **Gizlilik beyanının güncellenmesi**: bugün uygulama yalnızca kullanıcının kendi sunucusuna bağlanıyor ve
   projeye hiçbir veri akmıyor. Röle bunu değiştirir, az da olsa.

**Yazılmayanlar, bilerek:** sunucuya yeni bir `AlertChannelType` eklemedim ve uygulamaya bildirim
bağımlılığı koymadım. Protokolü belli olmayan bir röleye karşı kanal yazmak, taşınacak ama çalışmayacak kod
demekti.

**"ntfy köprüsü" neden tek başına yetmiyor:** mevcut `webhook` kanalı bugün herhangi bir URL'ye gönderebilir,
yani sunucu tarafı hazır. Ama uygulamanın içinden bir konuya abone olmak arka planda çalışmaz — iOS'ta bir
Dart SSE bağlantısı uygulama kapalıyken yaşamaz. Bu yolun gerçek hali, kullanıcının **ntfy'nin kendi
uygulamasını** kurup abone olmasıdır; o da bizim yazacağımız bir şey değil, bir kurulum talimatıdır.


Bugün altyapı yok: `AlertChannelType` enum'u `slack, email, webhook, teams, pagerduty, opsgenie, telegram`.

Self-hosted olmanın sert sonucu: mağazadaki uygulama **projenin** uygulama kimliğiyle imzalı, dolayısıyla
APNs/FCM kimlik bilgileri de projenindir. Bir operatörün kendi sunucusundan kendi Firebase'iyle bu
uygulamaya push göndermesi mümkün değildir — kendi derlemesini yayınlaması gerekir.

Üç yol:

1. **Mevcut `webhook` kanalı + ntfy benzeri bir servis.** Sunucuda sıfır değişiklik, bugün çalışır.
   Operatör bir webhook kanalı tanımlar, uygulama o konuya abone olur. Faz 6 beklerken erken değer almanın
   yolu; kalıcı çözüm değil, ama hiç bildirim almamaktan iyidir.
2. **Proje tarafından işletilen röle** (hedef çözüm). openlog sunucusu → röle → APNs/FCM. Tek mağaza
   derlemesiyle çalışır. Gizliliği korumanın yolu, röleden **yalnızca opak bir uyandırma** geçirmektir —
   "bir alarmın var" ve bir kimlik; içeriği uygulama kullanıcının kendi sunucusundan çeker. Röle alarm
   metnini, servis adını, eşik değerini görmez. Bedeli: proje olarak sunucu işletmek.
3. **Yoklama + yerel bildirim.** iOS arka plan uyandırması dakikalarla saatler arasında değişir. Nöbet için
   yeterli değil; bu yüzden yol olarak sayılmıyor, sadece neden sayılmadığı yazılıyor.

Push'un sona bırakılması bilinçli: önce uygulamanın gösterecek bir şeyi olması gerekir. Faz 2–5 bittiğinde
kullanıcı alarmı Slack'ten duyup uygulamayı açar, ki bu zaten bugünkü akıştır.

## 6b. Web ile aynı deneyim

Faz 0–5 çalışan bir uygulama verdi ama *openlog gibi* görünmüyordu. Bu bölüm onu kapatıyor.

**Renkler ölçülerek alındı, benzetilerek değil.** `web/src/index.css`'teki OKLCH belirteçleri standart OKLab
matrisleriyle sRGB'ye çevrilip `mobile/lib/src/ui/theme.dart`'a birebir taşındı. İlk ortaya çıkan şey
uygulamanın baştan beri **yanlış renkte** olduğuydu: openlog teal (`#00736A`), tohumlanmış bir
`ColorScheme` ise mavi üretiyordu. Artık tohum yok.

**Bileşenler web'in biçiminde:** kart `rounded-xl border bg-card shadow-xs` (12 piksel, kenarlıklı,
gölgesiz — Material'ın varsayılanının tersi), rozet ise anlamsal rengin %15–20 tonu artı ayrı bir metin
belirteci, ki index.css bunları WCAG AA için zaten ayrı tutuyor.

**Gezinme de web'in:** web kenar çubuğunu `lg` altında soldan açılan bir Sheet'e indiriyor, yani çekmece
mobil icadı değil. Aynı düz liste, aynı sıra, aynı etiketler. Uygulamanın sahip olduğu on üç bölüm web'in
yerlerinde duruyor; sahip olmadıkları listelenmiyor — hiçbir yere gitmeyen on satır da web'in deneyimi
değil.

İki yerde bilerek ayrıldık: uygulamanın **nerede açıldığı** (liste sırası web'in, ama nöbet uygulaması yanan
şeyle açılır) ve **bölümlerin ne zaman yüklendiği** (web her sayfayı gezinince yükler; burada `IndexedStack`
hepsini kuruyor ama her bölüm ilk bakıldığında yükleniyor — on üç ekran kurmak ucuz, henüz kimsenin sormadığı
on üç soruyu sunucuya sormak değil).

## 7. Depo yerleşimi ve sürüm hattı

Monorepo'da `mobile/` dizini, `web/` ve `agents/` ile tutarlıdır ve tip üretimi bekçisini (§4.1) mümkün
kılar — ayrı depoda sözleşme ile istemci aynı PR'da değişemez.

**Dikkat edilmesi gereken çakışma:** sürüm hattı master'a her push ile dönüyor (`ci.yml` → `v*` etiketi →
`release.yml`). Mobil uygulama bu hatta girerse her sunucu sürümünde sürümü artar, ki mağaza sürümleri için
yanlıştır. Mobil uygulamanın **kendi sürüm şeması ve yol filtreli kendi iş akışı** olmalı: sunucu günde
birkaç kez sürüm kesebilir, mağaza kesemez.

## 8. Riskler ve açık kararlar

- **Derin bağlantılar `apm.resoft.org`'dan sunulmak zorunda.** §3.3 (davet kabulü) ve §3.5 (SSO geri
  çağrısı) ilk sürümde yok, ama yapıldıklarında universal link / app link kurulumu gerekir: Apple için
  `/.well-known/apple-app-site-association`, Android için `/.well-known/assetlinks.json`, ikisi de o
  alan adından. Bunlar yalnızca barındırılan kurulumda çalışır — kendi sunucusunu çalıştıran bir kullanıcı
  için davet bağlantısı uygulamayı açmaz. O yüzden ikisinin de tasarımı, derin bağlantı *olmadan* çalışan
  bir yedek yola sahip olmalı (kodu elle yapıştırmak gibi); aksi halde self-hosted kurulumlar sessizce
  ikinci sınıf olur.
- ~~**Cihaz oturumu sunucu işi.**~~ Yapıldı (§3.2): `olm_` bearer token'ı, `sessions.kind`, 90/30 gün,
  matris üzerinden kısıtlama, Ayarlar → Güvenlik'te "Mobil uygulama" etiketi. Mobil ekranlar bundan sonra
  gelebilir. Not: yetki matrisine **hiç** satır eklenmedi, ki beklediğimden iyisi — `UserOnly` zaten
  "kimlik, kimlik bilgileri, kurulum makineleri" kümesini tam olarak ifade ediyordu.
- **Cihazda çalışıyor.** iOS ve Android derlemeleri elle yapıldı ve uygulama bir iPhone'a kuruldu
  (`org.resoft.openlogMobile`). CI hâlâ iki platformu da derlemiyor, yani native taraf her sürümde değil
  yalnızca elle doğrulanıyor.
- **Mağaza yayını.** App Store ve Play, uygulama kimliği, imzalama sertifikaları ve gizlilik beyanı demek.
  Self-hosted bir ürün için gizlilik beyanı özellikle dikkat ister: uygulama *kullanıcının* sunucusuna
  bağlanır, veri projeye akmaz — bunu beyanda doğru anlatmak gerekir. Push rölesi (§6) bu tabloyu
  değiştirir ve beyanın güncellenmesini gerektirir.
- **SSO zorunlu kurulumlar ilk sürümde dışarıda** (§3.5).
- **`apm.resoft.org`'da captcha açılırsa uygulama içi kayıt kapanır** (§3.4). Bugün kapalı olduğu için
  Faz 1'de captcha işi yok; açılması bir hata üretmez ama kayıt akışı sessizce web'e taşınır. Spam
  nedeniyle açmak gerekirse bunun mobil kayıt oranına etkisi önceden bilinmeli.

## 9. Web ile birebir eşitlik: ölçülmüş fark ve çalışma listesi

Sahibin kararı: mobil ve web **aynı** özellikleri sunmalı. Daha önce "telefona ait değil" diye webde
bırakılan yönetim işlemleri de buna dahil; yıkıcı olanlarda onay kutusu kalır, çünkü bu bir özellik farkı
değil, dokunmatik bir cihazda doğru davranıştır.

Fark tahminle değil ölçülerek çıkarıldı: webin `web/src` içinden çağırdığı `/api/v1/...` yolları ile
mobilin `mobile/lib/src/api/client.dart` içinden çağırdıkları karşılaştırıldı, sonra sözleşmede gerçekten
var olanlara indirgendi (regex artıkları elendi). **119 uç** mobilde yok. Bunların ~20'si imzalı konsolun
parçası değil ve listede değil: `operator/*` (ayrı süper-yönetici konsolu, ayrı giriş), `admin/*`,
`render/*` (e-posta için sunucu tarafı PNG), SSO yönlendirme uçları (`sso/oidc/callback`,
`sso/saml/complete`) ve tarayıcıya özgü giriş akışları.

Kalanlar, konu konu. Her satır bitince işaretlenir.

### 9.0 Gezinme: webin kenar çubuğu ne ise o

Sahibin uyarısı (2026-10-10): mobilin menüsü webde olmayan girişler taşıyordu. Menü insanların
öğrendiği harita; fazladan odası olan bir harita başka bir bina demek. Düzeltildi:

- [x] Kenar çubuğu webin 23 girişinin aynısı, aynı sırada (`web/src/components/AppShell.tsx`).
- [x] Hatalar menüden çıktı; webdeki gibi APM (Servisler) ekranından açılıyor.
- [x] Alarmlar tek giriş, içinde webin altı sekmesi: Olaylar, Kurallar, Şablonlar, Kanallar,
      Yönlendirme, Susturmalar. Önce dördü ayrı menü girişiydi.
- Bir test sekmelerin adını ve sırasını tutuyor; sırayı bozup kırmızıya döndüğünü gördüm.

### 9.0b Zaman aralığı ve otomatik yenileme

Sahibin sorusu (2026-10-10): webde üst çubukta bir zaman aralığı seçici ve bir otomatik
yenileme var; mobilde yoktu. Ölçüm: istemcinin 174 metodundan 173'ü hiç `from`/`to`
göndermiyordu, yani her ekran sunucunun varsayılanını (son 1 saat) gösteriyordu.

- [x] Zaman aralığı: webin `RangeSpec`'inin karşılığı (`15m/1h/6h/24h/7d` ya da mutlak
      from/to), uygulama çubuğunda aralığı yazan bir çip ve altında hazır aralıklar +
      özel aralık sayfası. Pencere istek anında çözülüyor, seçim anında değil — "son 1
      saat" her yenilemede son 1 saat demek.
      Hangi uçların aralık aldığını **üreteç sözleşmeden çıkarıyor** (`pathTakesRange`):
      43 yol. Aralık almayan bir uca pencere eklemek, o ekranı uygulanmamış bir aralıkla
      süzülmüş gibi gösterirdi. Kendi penceresini veren çağrı (olay korelasyonu)
      dokunulmadan bırakılıyor.
      Aralık değişince yüklenmiş her bölüm bayatlıyor, görünen bölüm hemen yeniden
      soruyor; diğerleri açıldıklarında. Hepsini birden yenilemek on üç istek olurdu.
- [x] Otomatik yenileme: webin altı aralığı (`5s/10s/30s/1m/5m/15m`), çubukta tek bir
      menüde "Şimdi yenile" ile birlikte — telefonun çubuğunda ayrıca bir düğmeye yer yok,
      listeyi aşağı çekmek de yeniliyor. Açıkken simge dönüyor ve seçili aralığı yazıyor.
      Dört "tıklama" kuralı: önceki istek sürerken atlanıyor (5 sn, yavaş bir şebekede
      cevaptan kısa), uygulama arkadayken duruyor, mutlak pencerede kapalı (iki ucu sabit
      bir pencereyi yeniden sormak aynı soru), yalnızca görünen bölümü yeniliyor.
      Seçilen aralık bu cihazda hatırlanıyor (`shared_preferences`, Keychain değil: bu bir
      kimlik bilgisi değil); pencere bilerek hatırlanmıyor — uygulamanın sessizce geçen
      haftaya açılması, hep son saate açılmasından kötü.

### 9.1 Alarmlar
- [x] Susturmalar (`alerts/mutes`): liste, süreli oluşturma, bitirme ve tekrarlayan takvimiyle
      bütün form (`mutes/preview`).
- [x] Yönlendirme kuralları (`alerts/routing-rules`, `.../reorder`): sıralı liste, sürükleyerek
      yeniden sıralama, açma/kapama; koşullarıyla oluşturma, düzenleme, silme (D-199).
- [x] Tatil takvimleri (`alerts/holiday-calendars`): susturmalar ekranından açılan liste,
      oluşturma, düzenleme, silme; tarihler metin olarak (`YYYY-AA-GG` ve her yıl için `AA-GG`).
- [x] Kural oluşturma (`alerts/templates`, `.../render`, `alerts/rules/preview`, `alerts/rule-types`,
      `POST alerts/rules`): kurallar ekranından "Yeni kural" → hazır kural seç → değerleri gir →
      önizle → oluştur. Önizlenen kural neyse o saklanıyor.
- [x] Kural editörü (D-199): webdeki on bir kural tipi, filtreler, değerlendirme, bildirim ve
      yazarken önizleme; düzenleme, çoğaltma, silme. Şablondan da açılıyor.
- [x] Kanallar (`alerts/channels`, D-199): yedi tip, kaydet ve test gönder, silme. Sırlar yalnızca
      giriliyor; sunucunun ürettiği imza sırrı bir kez gösteriliyor.
- [x] SLO'lar, iş monitörleri ve sentetik kontroller (D-199): oluşturma, düzenleme, silme; monitörde
      ping komutu ve adresi yenileme.
- [x] Teslimat günlüğü (`alerts/deliveries`): kanallar ekranından, tümü ya da tek kanal için;
      durum süzgeci sunucuda, her denemenin kodu ve süresiyle. (Webde bu uç için sorgu tanımlı
      ama hiçbir ekran çağırmıyor; web yalnızca olayın kendi teslimatlarını gösteriyor.)

### 9.2 APM
- [x] Hata gelen kutusu kendi bölümü olarak (`apm/errors`, `apm/errors/groups`,
      `.../comments`): **servisler ekranından** açılıyor — webde de kenar menüde değil, APM
      sayfasından bir bağlantıyla. Durum sekmeleri ve sayıları, arama, sıralama; grup ekranında
      çözüldü, sürümde çözüldü, yoksay, yeniden aç ve yorumlar. Başkasına atama webde (üye
      listesi gerekir).
- [x] Servis haritası (`apm/map`, `apm/map/path`): servis ekranında dördüncü sekme. Webin
      çizdiği grafik yerine iki liste — çağıranlar ve bağımlılıklar — aynı kenarlar ve aynı
      sayılarla; 390 puanlık ekranda kırk düğümlü bir resim hiçbir şeyin resmidir. İzler
      sekmesindeki bir işlemden o işlemin yolu işaretlenebiliyor. Sekmenin adı webdeki gibi
      "Harita"; servis ekranındaki altı sekme artık webin altı sekmesi, aynı sırada.

**Ölçüm düzeltmesi (2026-10-10):** §9'un ilk sayımı APM'in servis başına uçlarını atlamış.
Mobilin `client.dart` dosyasındaki yolları sözleşmedeki `/api/v1/apm/*` listesiyle tek tek
karşılaştırınca şunların da eksik olduğu çıktı; liste tamamlanmadan bu bölüm bitmiş sayılmaz:

- [x] Servis ayrıntısı (`apm/services/{s}`) ve Apdex ayarı (`apm/services/{s}/settings`):
      genel bakışın başında dil, sürüm, ortam ve Apdex eşiği (dokununca değiştirilebiliyor).
- [x] İşlemler (`apm/services/{s}/transactions`): servis ekranında webin sırasındaki ikinci
      sekme; sunucu sıralamasıyla (harcanan süre, hacim, en yavaş, hata). Tek işlem ayrıntısı
      (`.../transaction`) henüz yok.
- [x] Servis içi hata grubu (`apm/services/{s}/errors/{group_id}`): grup ekranı artık ayrıntı
      ucunu okuyor — yığın izi, etkilenen sürüm/sunucu/konteyner/işlem, örnek istekler (ize
      gidiyor), yorumlar ve geçmiş.
- [x] Dağıtımlar ve karşılaştırma (`apm/services/{s}/deployments`, `.../compare`): genel bakış
      sekmesinde, webdeki gibi; satıra dokununca öncesi/sonrası RED ve Apdex farkı, ve o
      dağıtımdan sonra ilk kez görülen hata grupları.
- [x] Servisin veritabanları (`apm/services/{s}/databases`): dördüncü sekme; normalize edilmiş
      ifade, sistem/veritabanı/işlem ve aynı dört sayı, sunucu sıralamasıyla.
- [x] Servisin sunucuları, konteynerleri, pod'ları (`apm/services/{s}` içindeki `hosts`,
      `.../containers`, `.../kubernetes`): aynı panelde, her biri kendi ekranına açılıyor;
      ajan verisi olmayan sunucu açılmıyor ve nedeni söyleniyor.
- [x] Bir sunucunun servisleri (`apm/hosts/{host_id}/services`): sunucu ekranında "iz gönderen
      servisler" bölümü; keşfedilen servisler listesinden ayrı, çünkü ayrı şeyler.
- [x] Ajanlar (`apm/agents`): servisler listesinden; servis × ajan × sürüm başına bir satır,
      geride olanlar üstte, arama ve "yalnızca geride olanlar". Yükseltme komutları webde
      (`upgrade=true` sunucuya her servis için paket deposu sorgulatıyor).
- [x] Örnekleme ayarları (`apm/sampling`, `.../preview`): servisler listesinden; taban oran,
      span hızı, beş türün hepsiyle kural ekleme/düzenleme/sıralama, tahmin ve sürümlü kayıt
      (409'da taslak korunuyor).
- [x] Servis izleri (`apm/traces`): servis ekranında üçüncü sekme; işlem, en az/en çok süre,
      öznitelik (`attr.k=v`), yalnızca hatalılar ve sıralama süzgeçleriyle.

### 9.3 Organizasyon ve hesap

Webin `/settings` sayfası 13 sekme (`web/src/components/settings/SettingsLayout.tsx`), her biri
rolüne göre gizleniyor. Mobil Ayarlar artık aynı yapıda; sekme, içeriği hazır olunca görünüyor.

- [x] Ayarlar sekmeli oldu, rol tablosu webden birebir (`lib/src/roles.dart`).
- [x] Profil: hesap, organizasyon, rol, organizasyon değiştirme ve sunucunun yazdığı dil
      (`PATCH auth/me`).
- [x] Güvenlik: parola değiştirme (`auth/password`) ve açık oturumlar — ikisi bir arada, çünkü
      parola değişince diğer oturumlar kapanıyor.
- [x] Üyeler (`members`) ve davetler (`invitations`, `.../resend`): Ayarlar'da tek sekme,
      webdeki gibi; rol değiştirme, çıkarma/ayrılma (onaylı), davet gönderme, yenileme, iptal.
      Tek seferlik davet kodu e-posta gidemediğinde ekranda duruyor. Daveti kabul etme
      (`.../accept`, `.../lookup`) girişten önceki akış; mobilde oturum açmış kişi için yok.
- [x] API anahtarları (`api-keys`), lisans anahtarları (`license-keys`), tarayıcı anahtarları
      (`browser-keys`): üçü webdeki gibi ayrı sekme, rolüne göre görünüyor; listeleme, oluşturma
      (değer bir kez gösteriliyor) ve onaylı iptal. Tarayıcı anahtarında tür seçimi izin
      listesini değiştiriyor, çünkü yanlışını göndermek 400.
      Bu iş sözleşmede bir hata ortaya çıkardı: `BrowserKey.last_used_at` ve `revoked_at`
      zorunlu `Timestamp` yazıyordu ama sunucu `*string` gönderiyor; `NullableTimestamp`
      olarak düzeltildi (webin kendi kodu da zaten null bekliyordu).
- [x] Denetim günlüğü (`audit-log`): kim/işlem süzgeçleri sunucuda, imleçle sayfalama;
      API anahtarıyla yapılan değişiklikte anahtarın adı yazıyor.
- [x] Source map'ler (`source-maps`): liste ve silme. Yükleme webde kalıyor — .map dosyası
      derleme çıktısı ve derleme makinesinde; bu bir kullanım şekli farkı.
- [x] APM örnekleme Ayarlar'a taşındı — webde de orada duruyor, APM sayfasında değil.
- [x] Kullanım ve plan (`usage`): dönem seçimi, plan, kota ölçerleri, sayımlar ve sinyale göre
      alınan/saklanan veri. Sınırı 0 olan kota "sınırsız", "hiç" değil.
- [x] Organizasyon ayarları (`orgs/current`): ad değiştirme, kimlikler, rol, oluşturulma ve
      organizasyon dili. `saas` ve `support-access` operatör uçları (ayrı konsol, §9'un dışında);
      organizasyon silme (`.../deletion`) yeniden kimlik doğrulama istiyor, sırada.
- [x] SSO yönetimi (`sso/connections`, `sso/domains`, `sso/enforcement`, `sso/role-mappings`,
      `scim/tokens`): bağlantılar (açma/kapama, sunucu tarafı test, sağlık), alan adları (ekleme,
      DNS/e-posta doğrulama, silme), zorunlu SSO, grup→rol eşlemeleri ve SCIM anahtarları.
      Bağlantı **oluşturmak** webde: metadata adresi, istemci sırrı ve sertifika yapıştırmak
      gerekiyor — kullanım şekli farkı.
- [x] Depolama (`storage/disk`): disk doluluğu, sunucunun bildirdiği seviyelerle.
- [x] Hesap: parola değiştirme (`auth/password`), e-posta doğrulama (`auth/verify-email/resend`),
      veri dışa aktarma (`account/data-exports`), hesap silme (`account/delete`) ve organizasyon
      silme/iptal (`orgs/current/deletion`, `org-deletions/{id}/cancel`). Doğrulama bağlantısına
      tıklamak (`auth/verify-email`) e-postadaki akış, uygulamanın değil.

### 9.4 Keşif ekranlarının derinliği
- [x] Filtre kurucusunun sözlüğü (`fields/keys`, `fields/values`): iki adımlı seçici (alan,
      sonra değer), her ikisinde sayımlarla; loglarda ve izlerde çip olarak duruyor. Seçerek,
      yazarak değil — hatırlanması gereken bir alan adı yanlış yazılan alan adıdır.
- [x] Log desenleri (`logs/patterns`): loglarda ikinci sekme, webdeki gibi; aynı arama ve
      süzgeçlerle, bir desene dokununca `pattern_id` süzgeciyle kayıtlarına dönüyor.
      Hacim grafiği (`logs/aggregate`) listenin üstünde, aynı koşullarla.
- [x] İz toplulaştırma (`traces/aggregate`): izler listesinin üstünde hacim ve p95 çizgisi,
      listenin koşullarıyla — kova sayısı tek başına isteklerin yavaş olup olmadığını söylemez.
- [x] Metrik korelasyonu ve exemplar (`metrics/correlate`, `metrics/exemplars`): korelasyon
      olay ekranında (webde de orada), olayın penceresiyle ve istekle; exemplar metrik
      ekranında, dokununca ize gidiyor. `metrics/names` metrik listesinin kendisi — zaten
      `metrics` ucuyla karşılanıyor.
- [x] Kayıtlı görünümler (`saved-views`): loglarda ve izlerde, webin kenar düğmesinin
      yerine bir alt sayfa — listesi, üzerine yazma, silme ve adıyla kaydetme. Durum
      webin kendi JSON'u, yani telefonda kaydedilen görünüm tarayıcıda açılıyor:
      servis kutusu ve önem düğmesi `service.name` / `severity_number` koşulu olarak
      yazılıyor, telefonun bilmediği anahtarlar (sütunlar, sıralama, zaman aralığı)
      olduğu gibi korunuyor. Telefonun gösteremediği ama listeyi değiştiren parçalar
      (VEYA grupları, kök olmayan span'ler) uygulanırken söyleniyor. PostgreSQL
      dışındaki kurulumda uç 404 verir, düğme de webdeki gibi hiç görünmez.
      Metrik görünümleri dışarıda: webde bir görünüm sorgu kümesi + formül, mobilde
      ise metrik ekranı henüz bir liste — kaydedilecek bir durum yok (9.7).
      Bu sırada bulunan hata: filtre çipleri `eq` gönderiyordu, sözleşmede operatör
      `=` — sunucu her tek değerli çipi 400 ile reddediyormuş.
      **İkinci ve büyük olan hata (2026-10-10, sahibin prod kurulumunda bulundu):** log
      listesi `GET /api/v1/logs`'a soruluyordu ve oraya `filters` diye bir parametre
      ekliyordu. Sözleşmede öyle bir parametre yok; sunucu bilmediği parametreyi
      sessizce atıp süzülmemiş listeyi döndürüyordu. Yani telefondaki her filtre çipi
      ve her kayıtlı görünüm hiçbir şey yapmıyordu — ekran değişmediği için de hata
      "görünümler uygulanmıyor" diye bildirildi. Liste artık webin kullandığı uca
      gidiyor: `POST /api/v1/logs/query`. O ucun `service`, `severity_min`, `trace_id`
      gibi adlandırılmış parametreleri yok; her biri bir koşul (`service.name`,
      `severity_number >=`, `trace_id`, `resource.k8s.pod.uid`,
      `resource.container.id`) — anahtarlar sunucunun kanonik adları
      (`internal/querybuilder`). Pencere de gövdede gidiyor, çünkü o uçta sorgu
      parametresi yok.
      Testler bu hatayı neden yakalamadı: sahte sunucu her yola aynı cevabı veriyor,
      yani testler "istemci ne gönderdi"yi doğruluyordu, "sunucu ne kabul eder"i değil.
      Artık log testleri yolu ve POST gövdesini birlikte tutuyor.
- [x] Log kaydının ayrıntısı (webin yan paneli): satıra dokununca kayıt bir ekran
      olarak açılıyor -- telefonun yanı yok. İçerik webin kendisi: üstte zaman, önem,
      servis ve host; mesaj seçilebilir ve kopyalanabilir; iz varsa "İzi aç"; altında
      **Alanlar** ve **JSON** sekmeleri. Alan listesi webin `recordFields`'i
      (`log_fields.dart`): satır alanları, sonra öznitelikler ve kaynak öznitelikleri
      ada göre, sonra gövde JSON ise onun anahtarları (`body.*`). Her alanın menüsünde
      webdeki üç eylem: bu değere göre süz, bu değeri hariç tut, kopyala. Süzme
      koşulu listeye ekleyip ekranı kapatıyor (webde panel listenin yanında açık
      kalır; telefonda değiştirdiği listenin üstünü örterdi).
      Sayısal anahtar sayı olarak gidiyor: `severity_number = "17"` ile `= 17`
      ClickHouse'a aynı soru değil. Bu yüzden `Filter` artık değerin sayı olup
      olmadığını da taşıyor ve bir görünümden okunan sayı geri yazılırken sayı
      kalıyor.
      1024 bayttan uzun bir değer süzgeçte kullanılamıyor (sunucunun sınırı) ve
      bunu gönderip 400 almak yerine söylüyor.
      Bu sırada düzeltilen: `fontFamily: 'monospace'` iOS'ta diye bir aile olmadığı
      için sessizce varsayılan fonta düşüyordu; artık `mono()` ve `monoFamilies`
      (theme.dart) -- takvim listesinin daha önce düştüğü tuzağın aynısı.
      Sahibin ikinci bakışı (2026-10-11): ekran webdeki kadarını göstermiyordu.
      Üç eksik kapatıldı. (1) İstek `include_record` göndermiyordu, yani satırlarda
      öznitelik haritaları hiç yoktu: ayrıntı, kaydın on satır alanını gösterip
      ajanın eklediği hiçbir şeyi göstermiyordu. Detay ekranı yokken "kimse
      okumuyor" diye çıkarılmıştı, ekran gelince geri konmamış. Web de `true`
      gönderiyor. (2) Alan menüsüne webdeki "Sütun olarak ekle / Sütunu kaldır"
      eklendi; sütun olan alanın yanında küçük bir sütun simgesi var ve ekran
      kapanmıyor -- üç sütun eklemek için kaydı üç kez açmak gerekmesin.
      (3) "Span'i aç": iz ekranı artık bir span'e açılabiliyor (`TraceScreen.spanId`),
      o satır vurgulanıp görünür alana kaydırılıyor. Seksen span'lik bir izde
      yalnız iz bağlantısı, gözle arama demekti.
      Sahibin üçüncü notu (2026-10-11): kayıttan kayda geçmek için açıp kapatmak
      gerekiyordu. Ayrıntı artık tek kayıt değil, listenin sayfası: yana kaydırma
      sonraki/önceki kayda geçiyor, çubukta "2 / 3" ve iki ok var (uçlarda pasif),
      alan araması sayfalar arasında taşınıyor -- `http.status_code`'u bu kayıtta
      arayan, sonrakinde de arıyor. JSON sekmesi kaldırıldı; alanların üstünde
      katlanır bir bölüm oldu: sekme, cevabı neredeyse her zaman "alanlar" olan
      bir soruya telefon ekranından bir satır harcıyordu.
- [x] Dinamik sütunlar ve sıralama (webin tablo seçenekleri): "Sütunlar" düğmesi
      sözlükten anahtar seçtiriyor (`timestamp` sabit, en çok 50, "Sıfırla" webin
      dört varsayılanına döner) ve "Önce en yeni / en eski" sıralamayı çeviriyor.
      Seçilen sütunlardan satırın kendinde olmayanlar istekte `columns` olarak
      gidiyor ve satırın `fields`'inden okunuyor; kartta `anahtar=değer` olarak
      webin dar ekranda yaptığının aynısı. Telefonda yatay kaydıran bir tablo
      yok -- web de `CARD_BELOW` altında kartlara düşüyor, yani bu webin kendi
      mobil görünümü.
      Sütunlar ve sıralama artık kayıtlı görünümün parçası: eskiden "telefonun
      anlamadığı anahtar" diye saklanıyordu, yani tarayıcıda altı sütunla
      kaydedilen görünüm burada dört sütunla açılıyordu -- adı aynı, tablosu
      başka bir görünüm. Bu yüzden `_kept` artık sinyale göre ayrı anahtar
      kümeleri kullanıyor: `order` logların, izlerin `sort`/`root_only`'si
      onların.
- [x] Liste ekranlarında arama alanı artık listenin içinde ve **yüzer başlık**
      (`SliverFloatingHeader`): aşağı kaydırınca yoldan çekiliyor, en küçük yukarı
      çekişte geri geliyor. Sahibin ölçüsü (2026-10-10): telefonda logların üst alanı
      ekranın yarısıydı, liste bir yarıktan okunuyordu. Ayrıca loglarda arama ve servis
      kutuları yan yana, "Görünümler", sıralama, "Sütunlar" ve koşullar tek bir saran
      satırda (her biri bir satır kaplıyordu; webin araç çubuğu da tek satır). Üst alan
      ~410 → ~255 bağımsız piksel, ilk kayıt ekranın %52'si yerine %31'inde başlıyor.
      `SavedViewsBar` artık çip, `FilterChips` bir `leading` listesi alıyor -- izler
      ekranı da aynı satırı kullanıyor.
- [x] OQL şema ve doğrulama (`query/schema`, `query/validate`): konsol artık webin
      konsolu — yazarken doğrulama (yazmayı bırakınca sorulur, hata ve uyarılar satır
      ve sütunuyla kutunun altında, kutunun çerçevesi kırmızı), webin altı örneği aynı
      başlıklarla ve **sorgu sihirbazı**. Sihirbaz `web/src/lib/oql-builder.ts`'in
      birebir Dart kopyası (`oql_builder.dart`), yani aynı seçimler iki tarafta da aynı
      metni yazıyor; alan, metrik ve ayırma listeleri `query/schema`'dan, koşul değerleri
      `fields/values`'tan geliyor. Uzun listeler açılır kutu değil aranabilir bir alt
      sayfa — telefonda tek fark bu. Webin CodeMirror tamamlaması mobilde yok: onun
      yerini sihirbaz tutuyor.
      Bu sırada üretici düzeltildi: `[string, "null"]` tipli bir enum'un listesindeki
      `null`'a takılıyordu (`OqlValidation.kind`).
- [x] Alev grafiği (`profiles/flame`): profil ekranı artık webin iki sekmesi — önce
      alev grafiği, sonra fonksiyonlar. Yerleşim webin kendisi (her satır bir yığın
      derinliği, her blok değerin payı kadar geniş); telefonda fark, dar bloğu okumanın
      tek yolunun ona dokunup grafiği oraya köklemek olması. Çizilemeyecek kadar dar
      kalan çerçeveler sayılıp söyleniyor, sessizce atılmıyor.
      Bu sırada düzeltilen: `formatProfileValue` 1 µs altını "0 µs" diye yazıyordu,
      artık webdeki gibi ns.

### 9.5 Altyapı
- [x] Kubernetes: kümeler, düğümler, iş yükleri, olaylar
      (`kubernetes/clusters|nodes|workloads|events`): bölüm artık webin dört sayfası —
      Genel bakış, İş yükleri, Pod'lar, Düğümler — tek küme seçicisinin altında, webdeki
      gibi seçim sekmeler arasında taşınıyor. Genel bakış kümenin sayaçları, türüne göre
      iş yükleri, uyarı olayları ve düğümler; listelerde webin süzgeçleri (ad alanı, tür,
      sağlık, durum) telefonda aranabilir bir alt sayfa olarak. Sunucu limitiyle kesilen
      liste "şu kadarın şu kadarı" diyor. Bir düğüme ya da iş yüküne dokunmak onun
      pod'larını kendi ekranında açıyor.
      Eksik kalan ve not edilen: iş yükü ayrıntı sayfası (zaman serileri, HPA, durum
      öznitelikleri) ile olay listesi ekranı — veri uçları bağlandı, ekranları yok.
- [x] Veritabanı: etkinlik, sorgular, oturumlar (`db/activity|queries|sessions`): bir
      örneğe dokununca webin üç sekmesi açılıyor — Etkinlik (bekleme türüne göre ortalama
      etkin oturum, bekleme olayları, en çok örneklenen ifadeler), Sorgular (arama, altı
      sıralama, pay çubuğu) ve Oturumlar (engelleme ağacı). Bir ifadeye dokununca
      maliyeti, zaman serisi, planları, beklemeleri ve çağıran servisleriyle kendi
      ekranı. Engelleme ağacı `web/src/lib/db.ts`'in birebir kopyası: örneklenmemiş
      tutucu da baş sayılıyor, döngü en çok engelleyenden başlıyor.
      Telefonda tek fark: webin tek yığılmış alan grafiği yerine bekleme türü başına bir
      çizgi ve bir ortalama — 360 puanda on iki yığılmış seri lekeden ibaret.
      `db/lookup` dışarıda: APM'in veritabanı sekmesinden gelen bağlantı için var,
      mobilde o yol henüz yok (9.2'de de yoktu).
- [x] Konteyner grupları (`containers/groups`): konteyner listesi artık webin dört
      denetimini taşıyor — sunucu, proje ("projesiz" dahil) ve durum süzgeçleri ile
      "Grupla" düğmesi. Gruplama webin kendi mantığı (`groupByComposeService`): yalnızca
      bildiren konteynerler sayıya giriyor, projesizler en sonda. Projelerin listesi
      `containers/groups`'tan geliyor — webde de o uç sadece bunun için kullanılıyor.
      Kesilen liste "şu kadarın şu kadarı" diyor.
- [x] Maliyet: özet, servisler, eğilim (`costs/summary|services|trend`): maliyet ekranı
      webin kalan üç parçasını da aldı — faturanın dağılımı (servisler, atanmamış,
      konteyner dışı, boşta; dördü toplamı tam verir, bu yüzden çubuk bir ayrıştırma),
      zaman içindeki eğilim (toplam ve boşta, tek ölçekte) ve servis bazında maliyet.
      Üç uç tek seferde isteniyor: aynı ekranın üç parçası üç farklı pencereyi
      anlatmamalı. Bir listenin ondalıkları kendi en büyük satırından kararlaştırılıyor;
      saatlik oran 1.72 "2"ye yuvarlanmıyor.
      `costs/containers`, `costs/hosts/{id}` ve `costs/prices` dışarıda: webin maliyet
      sayfası da bu üçünü kullanmıyor (konteyner maliyeti ve fiyat tablosu ekranı yok).
- [x] Bulut bağlantıları (`cloud/connections`, `.../runs`): webde olduğu gibi
      entegrasyonlar sayfasından açılıyor — yönetilen servisin keşfedilecek ajanı yok,
      yapılandırılıyor. Liste her bağlantının sağlayıcısını, kapsamlarını (AWS'de bölge,
      Azure'da abonelik, GCP'de proje), durumunu ve son yoklamasını; bağlantı ekranı
      kapsam başına son yoklamayı (toplanan, API çağrısı, sıradaki yoklama, üst üste
      hata) ve son yoklamaların listesini gösteriyor.
      D-199'dan beri oluşturma, kaydetmeden deneme, düzenleme ve silme de var
      (`cloud/providers`, `cloud/connections/test`).
- [x] Filo politikası ve dağıtımlar (`fleet/policy`, `fleet/rollouts`, `.../pause`,
      `.../resume`, `.../deploy-now`, `fleet/rollback`): filo ekranına webin dağıtım
      paneli ve politikası geldi. Süren dağıtım hangi dalgada olduğunu, başarılı/
      başarısız/bekleyen paylarını (üç parçalı çubuk — yedi başarılıyken kızaran tek
      çubuk dağıtım battı demek olurdu) ve sıradaki dalgayı söylüyor; yönetici için
      duraklat, sürdür, hepsine şimdi ve geri al düğmeleri, hepsi önce soruyor.
      Politika: mod (kapalı/haber ver/otomatik) telefondan değiştirilebiliyor — acil
      durumda her şeyi durduran anahtar budur — ve PUT sözleşmenin istediği gibi
      politikanın tamamını geri gönderiyor; dalgalar, pencereler ve ajan sürümleri
      okunur hâlde, düzenlemesi webde.
      Not: ekranın "burada salt okunur" satırı artık yanlış olduğu için kaldırıldı.
- [x] Entegrasyon ayarlarını düzenleme (`integrations/settings` yazma): keşfedilen bir
      örneğe "Yapılandır" dokunuşu webin satır içi formunu bir ekran olarak açıyor —
      uç nokta, kullanıcı, parola ve veritabanı, entegrasyonun kullandığı kadarıyla
      (`web/src/lib/integration-settings.ts`'in alan tablosu birebir taşındı). Parola
      yazma amaçlı: boş kutu saklananı korur, silmek ayrı bir seçim. Kaydedilen ayarın
      uygulanması ajanın bir sonraki eşleşmesine kalıyor, ekran bunu söylüyor; ajanda
      uzaktan yapılandırma kapalıysa kaydetmeden önce söylüyor.
      Yalnızca yöneticide görünüyor. Entegrasyonu host için kapatan anahtar, elle yapılandırma
      parçası ve tüm ayarların listesi (tüm hostlar için olanlar dahil) D-199 ile geldi.
- [x] Depolama (`storage/disk`): depolama sekmesi diskleri ve seviyeleri gösteriyordu;
      artık yer açmak için eski verinin silinip silinmediğini (hangi seviyede başlayıp
      hangisinde durduğunu), seviyeleri kimin ne zaman ayarladığını da söylüyor.
      `storage/disk/settings` yazma dışarıda: beş sayı alanı ve aralarında üç sıralama
      kuralı olan, bir anahtarı açılınca sunucunun telemetriyi silmesine izin veren bir
      form telefonda doğru doldurulacak şey değil — ekran nerede yapıldığını söylüyor.

### 9.6 RUM
- [x] Sayfalar, vitals ayrıntısı, oturumlar, sürümler, huni
      (`rum/pages|vitals|sessions|releases|funnel`): tarayıcı uygulaması ekranı artık
      webin beş sekmesi. **Oturumlar hiç yoktu** -- sahibin fark ettiği eksik buydu.
      Sayfalar listesinden bir rotaya dokununca o rotanın kendi ekranı açılıyor:
      yükleme süresinin p50/p75/p95'i, en yavaş tek yüklemesi, TTFB, hataları ve
      **o rotanın beş vitali** (`rum/vitals?route=`, ayrı bir sorgu çünkü bir rotanın
      p75'i uygulamanınkinden türetilemiyor).
      Oturum ekranı: özet, cihaz/tarayıcı, giriş/çıkış rotası, identify() çağrıldıysa
      kullanıcı ve ülke, en yeni trace'e düğme, ve olay zaman çizelgesi -- olaylar
      span'lerden geldiği için eski bir oturumda özet durup çizelge gidiyor, ekran
      hangisinin hangisi olduğunu söylüyor. Bir olaya dokunmak izi o span'de açıyor.
      Sürümler: hatasız oturum oranı, oturum/hatalı oturum, dağıtımlar geri alma
      rozetiyle, ve iki yarının farklı mesafe gördüğü notu.
      Huni: adımlar virgülle yazılıyor, pencere seçiliyor, her adım bir önceki adıma
      göre kaybıyla gösteriliyor; iki adımdan azken hiç sorulmuyor (uç 400 verir).
      Vital kartı webinkiyle aynı derinlikte ortak bir parça oldu (`rum_vitals.dart`):
      p50/p75/p95, bantlar, yayımlanmış eşikler ve p75'in eşiğe uzaklığı.
      Bu sırada düzeltilen: `formatNumber` tam sayıları "4.0" diye yazıyordu.
- [x] Kaynak haritaları (`source-maps`): ayarlardaki sekme; liste ve silme, yükleme
      webde (tarayıcıda dosya seçmek telefonda yapılacak iş değil).

### 9.7 Kullanım, sürüm, panolar
- [x] Kullanım ve kotalar (`usage`, `.../daily|top|status|query-limits`): kullanım
      sekmesinin altına dört bölüm. Dönemin günlük şekli (telefonda yığılmış çubuk
      yerine sparkline: sorulan şey "düzenli mi, yoksa bir gün mü yaptı"), en çok
      depolayan servisler ya da sunucular, kotanın şu anki seviyesi -- dolduysa "veri
      alımı durduruldu" satırıyla -- ve sorgu limitleri, her birinin yanında onu koyan
      katmanla ("sorgum neden 10 GB'da kesiliyor"un cevabı sayı değil katman).
      Dördü paralel gidiyor; dört ardışık tur bir ekran için fazla. Sorgu limitleri
      yalnız PostgreSQL kipinde var, oradaki 404/403 ekranı bozmuyor.
      Dışarıda: `usage/export` (telefonda CSV indirmenin gideceği bir yer yok) ve
      `plans` + plan ataması (operatör formu, webde).
- [x] Sürüm ve güncelleme (`version`, `.../check`, `.../update`): ayarlarda "Sürüm"
      sekmesi. Çalışan derleme, güncelleme kontrolü, son sürüm, güncelleyicinin durumu
      (mesajı, **uyarıları**, adımları, bitiş zamanı), bakım penceresi ve son istek;
      altında "Şimdi kontrol et" ve onay soran "Şimdi güncelle" -- bakım penceresi
      varsa pencere dışında kurmayı ayrıca onaylatan kutusuyla. Rol istemeye izin
      vermiyorsa düğmeler hiç çıkmıyor, ama durum yine okunuyor.
      Güncelleyicinin sabit mesajları (yirmi üç kod), durumları ve adımları artık
      Türkçe: sunucu kararlı bir kod ve parametreleri yolluyor, bu yapı bilmediği bir
      kodu gördüğünde sunucunun İngilizce cümlesini gösteriyor. Şablonlardaki yer
      tutucular `%ad%` biçiminde -- gen_l10n `{ad}`'ı tanımlanmamış bir placeholder
      sanardı ve yirmi üç mesaj için yirmi üç ayrı imza gerekirdi.
      Bu ekranın varlık sebebi uyarılar: "0.1.113 compose dosyaları clickhouse için…"
      diye bir şeyi masa başına dönünce öğrenmek geç oluyor.
- [x] Durum sayfası (`status`): ayarlarda sekme. Genel durum, bileşen başına 90 günlük
      şerit, olaylar ve bakımlar. Kimlik doğrulaması istemiyor -- "onlarda mı bende mi"
      sorusu masa başından uzakta soruluyor. Sayfa kapalıysa (404) ekran bunu bir ayar
      olarak söylüyor, kesinti gibi göstermiyor.
- [x] Pano ayarları (`dashboards/settings`): pano listesinin üstünde, salt okunur --
      paylaşım bağlantıları açık mı, rapor alan adları neler. Bütün organizasyonu
      ilgilendiren bir ayar telefonda yanlışlıkla açılacak bir şey değil, değiştirme
      webde kalıyor. Okuyamayan rol listeyi yine görüyor.
      `dashboards/import` dışarıda: içe aktarma bir JSON gövdesi yapıştırmak demek ve
      telefon bunun için yanlış alet. (D-200: ikisi de artık telefonda yapılır.)
- [x] Güvenlik açığı kataloğu durumu (`vulnerabilities/catalog/status`): zafiyet
      listesinin üstünde. Boş bir bulgu listesinin üç ayrı anlamı var ve yalnız biri
      iyi haber -- hiçbir şey zafiyetli değil, besleme hiç eşitlenmedi, ya da bu kurulum
      katalog tutmuyor. Hiç eşitlenmemişse uyarı renginde, bir besleme hata verdiyse
      hatasıyla.

### Yöntem notu

Bu liste uç bazında; bir satır bir ekran demek değil. Ölçüm tekrarlanabilir: webin ve mobilin çağırdığı
yolları çıkarıp sözleşmedekilerle kesiştirmek yeter. Bitirme ölçütü de bu — tahmin değil, aynı ölçümün
boş dönmesi.
