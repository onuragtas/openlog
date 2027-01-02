# Girişi korumak {#protecting-the-sign-in}

openlog'un tahmin edilen ve sızan parolalara karşı ne yaptığı ve iki adımlı girişin nasıl açılacağı. Ayrıntılar
[API sözleşmesinde](/tr/contracts/api#two-factor-sign-in).

## İki adımlı giriş {#two-factor-sign-in}

Açıkken openlog paroladan sonra altı haneli bir kod ister. Kod, telefonundaki bir kimlik doğrulama uygulamasından gelir (Google Authenticator,
1Password, Aegis ve benzerleri; TOTP okuyan her uygulama olur). O zaman parola tek başına giriş için yetmez.

**Açmak için**

1. Web konsolunda ya da mobil uygulamada **Ayarlar → Güvenlik** sayfasını aç ve **İki adımlı girişi kur**'u seç.
2. Parolanı gir, QR kodunu doğrulama uygulamasıyla tara ve gösterdiği altı rakamı gir. Uygulama elindeki telefondaysa **Bu telefondaki doğrulama uygulamasını aç**'a bas ya da anahtarı kopyala. Kod cihazında çizilir; başka hiçbir servis görmez.
3. On kurtarma kodunu sakla. Telefonunu kaybedersen her biri bir kez giriş yapmanı sağlar. Yalnızca şimdi gösterilir.

Bundan sonra web konsolu ve mobil uygulama paroladan sonra kod ister. Bir kod bir kez çalışır. Açık oturumlar sürer, API anahtarları
etkilenmez. Parola değiştirmek, yeni kurtarma kodu üretmek ve kapatmak parolayı ve bir kodu ister.

## Mobil uygulamada tek oturum açma ve davetler {#single-sign-on-and-invitations-in-the-mobile-app}

Giriş ekranındaki **SSO ile devam et** iş e-posta adresini sorar ve kimlik sağlayıcıyı telefonun tarayıcısında açar. Sonunda tarayıcı, bu cihazdaki uygulamanın giriş yapıp yapamayacağını sorar: yalnızca bunu az önce sen başlattıysan devam et.

E-postadaki davet ya da doğrulama bağlantısı tarayıcıda açılır. Onu uygulamada kullanmak için bağlantıya basılı tutup kopyala ve ilk ekranlarda ya da **Ayarlar → Profil** altında **E-postayla gelen bir bağlantım var** bölümüne yapıştır. Uygulama bu bağlantıları
kendisi açamaz: onlar senin sunucuna aittir, telefon ise bir uygulamanın yalnız derlenirken belirlenmiş adresleri sahiplenmesine izin verir.

## Mobil uygulamada hassas değişiklikler

Uygulama, yanlış ellerde zarar verecek bir değişiklikten önce parolanı, iki adımlı giriş kullanıyorsan bir kodu da yeniden ister. İki türü vardır:

- **On dakikalık:** adres engellemek, güvenlik duvarı, zafiyet tarayıcı ve hedefleri, AI ile inceleme, özel kontroller, Telegram bağlamak, filo ve sunucu kimliği, anahtar iptal etmek, tarayıcı anahtarları, organizasyonun ayarları ve operatör konsolundaki her şey.
  Sonra on dakika boyunca sormaz; yalnız o telefonda ve o organizasyonda. **Ayarlar → Güvenlik** altındaki **Şimdi kapat** bunu daha erken bitirir.
- **Her seferinde:** sonrasında da yürürlükte kalanlar. API ya da lisans anahtarı oluşturmak, birini davet etmek, rol değiştirmek ya da üye çıkarmak, tek oturum açmayı değiştirmek, parolan, ikinci adımın ve kurtarma kodların, hesap ya
  da organizasyon silmek. Sunucu e-posta gönderebiliyorsa sana bir e-posta gelir.

Tek oturum açma kullandığın için parolan yoksa uygulama sen olduğunu doğrulayamaz; bu değişiklikleri web konsolunda yap. Telefonu mu kaybettin? Web konsolunda **Ayarlar → Güvenlik** altından oturumunu kapat ya da parolanı değiştir:
ikisi de onu hemen bitirir.

**Telefonu mu kaybettin?** Kurtarma koduyla gir, iki adımlı girişi kapat ve yeniden kur. Kurtarma kodu yoksa bir admin
**Ayarlar → Üyeler** altında sıfırlar (owner için: başka bir owner). Birden fazla organizasyondaysan ya da yardım edecek kimse yoksa sunucunun operatörü sıfırlar:

```sh
openlog-admin reset-two-factor --email ada@example.com
```

**Tek oturum açma (SSO) ile giren hesapların** burada parolası yoktur. Onların ikinci adımı kimlik sağlayıcının işidir.

### Zorunlu tutmak {#requiring-it}

**Ayarlar → Organizasyon → Parolayla giren herkes için zorunlu.** Zorunlu tutmadan önce kendinde açık olmalıdır.

- Kurmamış üyeler yine giriş yapabilir, ama kurana kadar yalnızca kurulum sayfasını görür.
- O anda açık olan oturumlar bitene kadar sürer (varsayılan ayarlarla tarayıcıda en çok 7, mobil uygulamada 90 gün). Kimde açık olduğunu **Ayarlar → Üyeler** gösterir.
- API anahtarları ve tek oturum açma etkilenmez.

### Sunucunun ihtiyacı {#what-the-server-needs}

`OPENLOG_SECRETS_KEY`: alarm kanallarının gizli değerlerini de şifreleyen anahtar. Kurulum betiği bir tane üretir. O olmadan iki adımlı giriş kurulamaz ve
konsol bunu söyler. **Anahtarı yedeklerinle birlikte sakla:** kaybolursa ya da değişirse uygulamadaki kodlar artık denetlenemez. Sunucu o zaman onları geri çevirir (kimseyi
kodsuz içeri almaz); kurtarma kodları çalışmaya devam eder ve `openlog-admin reset-two-factor` kapatır. Anahtarı bilerek değiştirmek için [yapılandırmadaki](/tr/contracts/config)
`OPENLOG_SECRETS_KEY_PREVIOUS` ve `openlog-alert rotate-secrets` bölümlerine bak.

İki adımlı girişten önceki bir sürüme dönersen o sürüm herkesi yalnızca parolayla içeri alır.

## Tahmin edilen parolalar {#guessed-passwords}

Başarısız girişler aynı anda üç biçimde yavaşlatılır; varsayılan ayarlarla:

| Neyin sayısı | Serbest deneme | Sonrası |
|---|---|---|
| tek yerden tek hesap | 10 | 15 dakika bekleme |
| tek hesap, daha önce giriş yapmadığı bütün yerlerden | 10 | 30 saniye, her seferinde ikiye katlanarak en çok 15 dakika; günde yaklaşık 100 deneme |
| tek adres, bütün hesaplar için | 50 | aynısı; günde yaklaşık 300 deneme |

Bu sayıları `OPENLOG_LOGIN_MAX_FAILURES` ve `OPENLOG_LOGIN_WINDOW` değiştirir. Hesap olsa da olmasa da mesaj aynıdır.

**Kimse seni kalıcı olarak dışarıda bırakamaz.** Son 90 günde giriş yaptığın tarayıcının ya da adresin kendi sayacı vardır; başka yerlerden yapılan denemeler sana
yazılmaz. Saldırı sırasında yalnızca yeni bir yerden giriş biraz sürebilir; bekleme kendiliğinden biter. Açık oturumlar hiç etkilenmez.
Operatör beklemeyi `openlog-admin reset-password` ile bitirir.

Başarısız girişler audit log'da `user.login_failed` olarak durur (hesap başına saatte en çok 20, parola olmadan) ve admin'ler çok sayıda başarısız giriş, çok sayıda başarısız denemeden
sonra yeni bir yerden giriş ve doğru parolayla yanlış kod için [güvenlik bulgusu](/tr/contracts/security) alır.

## Proxy arkasında {#behind-a-proxy}

openlog'un önünde bir ters proxy, yük dengeleyici ya da tünel varsa `OPENLOG_API_TRUSTED_PROXIES`'e onun adresini ya da ağını yaz. Yoksa her istek proxy'den
geliyor görünür: audit log ve oturum listesi onun adresini gösterir, özel ağdaki bir proxy için adres başına sınır kapanır ve proxy üzerinden yeni bir tarayıcıyla
giren herkes hesap başına tek sayacı paylaşır. openlog-api bunu görünce uyarı loglar. Proxy aynı sunucudaysa ve UI portu
loopback arayüzüne bağlıysa (`OPENLOG_API_PORT=127.0.0.1:8080`, böylece kimse proxy'yi atlayamaz) `install-server.sh --domain` bu ayarı kendisi yapar; değilse yapmanı söyler.
