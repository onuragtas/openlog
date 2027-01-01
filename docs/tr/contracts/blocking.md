# Sözleşme: Bir adresi güvenlik duvarında engelleme (D-178)

Bir kişi, internetteki bir adresi bir bulgudan ya da elle yazarak organizasyonun güvenlik duvarında engelleyebilir.

Bu dosya `migrations/postgres/0148_security_blocks.sql` tabloları, `internal/firewall` paketi, `internal/security` içindeki `blocks.go`, `firewalls.go` ve `blocker.go` dosyaları ile `/api/v1/security/blocks`, `/api/v1/security/firewalls` ve
`/api/v1/public/blocklists/{token}` API'si için bağlayıcıdır. Yalnız PostgreSQL auth modunda. Kurulumu [operations/blocking.md](/tr/operations/blocking) sayfasındadır.

## 1. Her zaman geçerli olanlar {#_1-what-always-holds}

1. **Her engeli bir kişi onaylar.** openlog'da hiçbir şey kendiliğinden engellemez: kural, zamanlama, yapay zekâ ya da API anahtarı.
2. **Her engel kendiliğinden biter**, en geç 7 gün sonra. Tablo daha uzununu kabul etmez.
3. **Yalnız güvenlik duvarında.** Agent'lar, sensör ve tarayıcı eskisi gibi komut almaz.
4. **openlog, bir yöneticinin oluşturduğu tek bir listeyi değiştirir** ve onda yalnız kendi işaretini taşıyan kayıtları. Kural yazmaz.
5. Bilmemek hayır demektir: organizasyonun sunucularının adreslerine bakılamıyorsa hiçbir şey engellenmez.

## 2. Güvenlik duvarları {#_2-firewalls}

Başta hiçbiri tanımlı değildir. Bir organizasyonun en fazla 5 tane olabilir.

| `kind` | openlog ne yapar | Secret |
|---|---|---|
| `feed` | adresleri `/api/v1/public/blocklists/{token}` altında metin olarak, satır satır sunar. Hiçbir yere bağlanmaz | token; SHA-256 olarak saklanır, bir kez gösterilir |
| `pfsense` | [pfSense-pkg-RESTAPI](https://pfrest.org) v2 üzerinden, türü `host` olan tek bir alias'ın adreslerini ve açıklamalarını değiştirir | API anahtarı |
| `cloudflare` | türü `ip` olan tek bir [özel listenin](https://developers.cloudflare.com/waf/tools/lists/) kayıtlarını değiştirir | *Account Filter Lists: Edit* yetkili API token'ı |

Yeni bir tür, `internal/firewall` içinde `Firewall` arayüzünü uygulayan tek bir dosyadır: `Apply` işaretli kayıtları plana eşitler, `Check` değiştirmeden okur.

**Secret'lar** `OPENLOG_SECRETS_KEY` ile, organizasyona, güvenlik duvarına ve hedefe bağlı olarak şifrelenir: adres ya da hesap değişirse anahtar yeniden girilmelidir. Hiçbir cevapta, log satırında ya da hatada yer almaz. `openlog-alert rotate-secrets` bunları da kapsar.

**Dışarı bağlantılar** sentetik kontrollerin gidebildiği yere gider: `OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS` yoksa yalnız genel adreslere (bağlanırken denetlenir), openlog'un kendi veritabanlarına, iç portlarına ve link-local adreslere hiçbir zaman. Yalnız `https`; proxy yok, yönlendirme yok, en az TLS 1.2. CA sertifikası
verilebilir, denetim kapatılamaz.

**İşaret**, açıklamadaki (pfSense) ya da yorumdaki (Cloudflare) `openlog:<güvenlik duvarı kimliğinin 8 karakteri> until <zaman>` metnidir. İşareti olmayan kayıt başkasınındır. Engellenecek adres zaten böyle bir kayıtsa ona dokunulmaz, sonrasında da (`foreign`).

pfSense yalnız bekleyen her şeyi birlikte uygulayabilir. openlog yazmadan önce `GET /firewall/apply` cevabına bakar; alias dışında bir şey bekliyorsa hiçbir şeyi değiştirmez ve bunu bildirir. Alias'ın id'si kayabilen bir sıra numarasıdır; bu yüzden ad da gönderilir ve pfSense başka bir alias için isteği reddeder.
Alias okunup yazılırken tam o anda birinin eklediği kayıt kaybolabilir; bu, saniyenin küçük bir parçasıdır.

**Feed** `text/plain` döner. `family=4` ya da `6` sınırlar; `empty=placeholder` boş listeye `192.0.2.1` koyar. Adres başına dakikada 60 istek, bilinmeyen token'la 10. Süresi biten adres, worker çalışsın ya da çalışmasın, hemen listeden düşer.

## 3. Kim {#_3-who}

| Ne | Gereken |
|---|---|
| engelleri ve güvenlik duvarlarını görmek | `security.read` |
| engeli bitirmek | `security.write`: admin ve owner, telefondan da, ve admin rollü API anahtarları |
| engellemek, yenilemek, güvenlik duvarı tanımlamak, korunan adresleri değiştirmek | `security.block`: admin ya da owner; tarayıcıda ya da cihazda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device) (D-181). API anahtarları reddedilir |

Engellemek ve yenilemek ayrıca organizasyon silmenin istediğini ister: parola ve iki adımlı girişte kod; parolasız hesapta son 10 dakikada açılmış bir oturum. Yanlış parolalar kişi başına sayılır. Cihazda bunun yerini, aynı şeyi isteyen ve on dakika geçerli olan yeniden doğrulama tutar.

`security.Store.BlockLink`, bir bulgunun adresini engellemenin onaylandığı sayfanın adresini verir (`/security/findings/{id}?block=<adres>`); mesajdaki bir düğme içindir. Sayfa, bağlantı ne derse desin yalnız bulgunun adını verdiği adresleri sunar. Engelleyen tek fonksiyon `BlockAddress`'tir. Bir aktör alır ve kişi olmayanı
reddeder.

## 4. Hiç engellenmeyenler {#_4-what-is-never-blocked}

Biri sorduğunda (`POST /security/blocks/check`) ve engel oluşturulurken yeniden denetlenir. Her reddin bir `code`'u vardır ve nedenini söyler.

| `code` | Reddedilen |
|---|---|
| `invalid`, `range` | tek bir IPv4 ya da IPv6 adresi olmayan her şey |
| `private`, `reserved` | özel, loopback, link-local, paylaşılan (100.64.0.0/10), dokümantasyon, multicast ve diğer özel aralıklar |
| `yourself` | kişinin bağlandığı adres; IPv6'da /64'ü |
| `protected` | organizasyonun listesi, en fazla 200 adres ve aralık. Eklenen, kapsadığı engelleri bitirir |
| `proxy`, `dns` | Cloudflare, Fastly ve Google yük dengeleyicileri; genel DNS sunucuları. Aralıklar Ocak 2027 hâliyle `internal/firewall/guard.go` içindedir. Başka CDN'ler yoktur |
| `openlog` | bu kurulumun adresleri: ağ arayüzleri, genel adları ve `OPENLOG_API_TRUSTED_PROXIES` |
| `scanner` | tarayıcı için girilen adresler |
| `own_host` | organizasyonun bir sunucusunun son 7 günde bildirdiği adres. NAT önündeki adresi sunucu bilmez: onu korunanlara ekle |
| `firewall` | bir güvenlik duvarının adresi ve listeyi en son çeken adres |
| `own_domain` | tarayıcının doğrulanmış bir alan adının çözüldüğü adres |

En fazla 200 engel etkin olabilir.

## 5. Bir engelin ömrü {#_5-life-of-a-block}

`expires_at` engel oluşturulurken sabitlenir. Engel `expired`, `unblocked`, `renewed` (yerini yeni bir onay aldı) ya da `protected` olarak biter. Her güvenlik duvarındaki durumu ayrıdır:

| `state` | Anlamı | Sonraki |
|---|---|---|
| `pending` | henüz orada değil | `applied`, `foreign`, `removing` |
| `applied` | orada | `gone`, `removing` |
| `foreign` | adres listede başkasının kaydı olarak var | `gone`, `removed` |
| `gone` | biri güvenlik duvarında çıkardı. openlog geri koymaz | `removed` |
| `removing` | engel bitti, adres hâlâ orada | `removed` |
| `removed`, `abandoned` | çıkarıldı; ya da güvenlik duvarı openlog'dan önce silindi | |

`GET /security/blocks?state=active`, bitmiş ama hâlâ bir güvenlik duvarında olan engelleri de listeler.

**Worker** `openlog-api` içinde, liderde, 5 saniyede bir çalışır. Her güvenlik duvarı tek bir sürece kiralanır (`lease_until`, 3 dakika, veritabanının saatiyle); iki süreç aynı anda yazmaz. Yapılacak iş satırlarda durur, yeniden başlatma bir şey kaybettirmez. Yalnız planın gördüğü hâlde kalan satırlar
güncellenir: değişiklik sürerken gelen kaldırma isteği hemen ardından uygulanır.

**Karşılaştırma.** Engelli bir şey olduğu sürece liste 5 dakikada bir karşılaştırılır. openlog'un tanımadığı işaretli kayıtlar çıkarılır. Eksik olanlar `gone` olur.

**Hatalar** 30 saniye sonra, 15 dakikaya kadar ikiye katlanarak tekrarlanır. Üçüncüden itibaren `openlog.firewall-failed` bulgusu (orta, kaynak `openlog`) açıktır ve ilk başarıyla kapanır. Feed'de hata, bir değişikliğin `fetch_minutes` artı 5 dakika içinde çekilmemesidir.
Metrik: `openlog_security_firewall_syncs_total{kind, result}`.

**Güvenlik duvarını kapatmak** kayıtlarını oradan çıkarır. Orada bir şey varken yeri (adres, alias, hesap, liste) değişemez. Kayıt varken silmek `force` ister ve bir kişinin çıkarması gerekenleri döner.

## 6. Mesajlar ve kayıtlar {#_6-messages-and-records}

Kanallar ve yönlendirme bulgularınkidir ([security.md](/tr/contracts/security) §6); PagerDuty ve Opsgenie hariç. Webhook olayı `security.block`, kural `openlog.address-block`'tur. Engel başına, bir kişinin kaldırması başına ve üç kez başarısız olan adım başına tek mesaj gider. Zamanında biten engel mesaj göndermez.

Denetim kaydı: `security.block.create`, `.expire`, `.end` (kaldırıldı, yenilendi ya da korunuyor), `security.block.protected.update`, `security.firewall.create`, `.update`, `.delete`, `.token.create`, `.token.revoke`. Engeller bulgunun geçmişinde de görünür.

## 7. Saklama {#_7-storage}

| Tablo | Tuttuğu |
|---|---|
| `security_firewalls` | güvenlik duvarları, şifreli anahtarları ya da token'larının özeti ve son denemenin sonucu |
| `security_blocks`, `security_block_targets` | engeller ve güvenlik duvarı başına durumları; bitişten sonra 400 gün |
| `security_block_settings` | korunan adresler |

Secret'lar dışında hepsi organizasyonun veri dışa aktarımındadır.

## 8. Sınırlar {#_8-limits}

- Güvenlik duvarı zaten açık olan bağlantıları kesmez.
- İstemciler yayımlanmış API'lere uyan programlara karşı denendi, gerçek bir pfSense ya da Cloudflare hesabında değil.
