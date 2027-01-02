# Telegram'da alarmlar

openlog alarmlarını bir Telegram sohbetinde, grubunda, konusunda veya kanalında al. Her alarm oraya gidebilir: Telegram kanalı Slack veya
e-posta kanalı gibi çalışır, hangi incident'ların ulaşacağına [routing kuralları](/tr/contracts/alerting#_5-6-routing-rules) karar verir.

[Düğmeleri](#buttons-under-security-findings) açmadığın sürece openlog yalnızca gönderir ve bota yazılanları hiç okumaz. Incident sohbette değil openlog'da onaylanır.

## Başlamadan önce

- openlog'da admin veya owner rolü ve sunucuda `OPENLOG_SECRETS_KEY` gerekir; bot token'ı bununla şifrelenir.
- Sunucu `https://api.telegram.org` adresine erişebilmelidir. Telegram ağında engelliyse bildirimler başarısız olur ve bir süre yeniden
  denenir; kritik alarmlar için ikinci bir kanal tut.
- Alarm metinleri sunucundan çıkar ve Telegram'da saklanır. Bot mesajları uçtan uca şifreli değildir.

## 1. Bot oluştur

1. Telegram'da [@BotFather](https://t.me/BotFather) ile sohbet aç ve `/newbot` gönder.
2. Bir ad ve kullanıcı adı seç.
3. Cevaptaki token'ı kopyala. `123456789:AA…` biçimindedir.

Token'a sahip olan herkes botun adına yazabilir. openlog için ayrı bir bot oluştur; böylece token'ı başka bir şeyi bozmadan iptal
edebilirsin.

## 2. Botu sohbete al

| Alarmların gideceği yer | Yapılacak |
|---|---|
| Özel sohbet | Botu aç ve **Başlat**'a bas. Bot, kendisini başlatmamış birine yazamaz |
| Grup | Botu üye olarak ekle |
| Kanal | Botu mesaj gönderebilen bir yönetici olarak ekle |

## 3. Sohbet kimliğini bul

**Herkese açık kanal veya grup** için sayı gerekmez: `@ops_alerts` gibi adını kullan.

**Mesaj bağlantısı veren özel grup veya kanal:** bir mesajın bağlantısını kopyala. `https://t.me/c/1234567890/57` için sohbet kimliği
`-1001234567890`, yani `-100` ve ardından ilk sayıdır.

**Diğerleri:** bota bir mesaj veya gruba `/start@your_bot` gönder, sonra Telegram'a botun ne gördüğünü sor. Bu komut token'ı kabuk
geçmişinde bırakmadan okur:

```sh
read -rs TOKEN
printf 'url = "https://api.telegram.org/bot%s/getUpdates"\n' "$TOKEN" | curl -s --config -
```

Aradığın sayı cevaptaki `chat.id` değeridir. Eksi işaretini koru: grupların ve kanalların kimliği negatiftir. Boş cevap, botun son 24 saatte
bir şey görmediği ya da güncellemelerini başka bir programın okuduğu anlamına gelir.

**Bir grubun konusu:** konunun bağlantısını kopyala. `https://t.me/c/1234567890/42` için konu kimliği `42`'dir. Grubun kendisine yazmak için
konuyu boş bırak.

## 4. Kanalı ekle

Web konsolunda ya da mobil uygulamada **Alarmlar → Kanallar → Yeni kanal**'ı aç, **Telegram**'ı seç; token'ı, sohbet kimliğini ve istiyorsan konu kimliğini gir. **Kaydet ve test gönder**,
sonuç gelene kadar formu açık tutar; yanlış bir kimlik orada düzeltilir. Alarm kuralı formundaki **Kanal ekle** aynısını kuralın yanında yapar ve kural o kanalı kullanır.

Token şifreli saklanır ve bir daha gösterilmez. Değiştirmek için kanalı düzenle ve yenisini gir.

Bir şey kanalı göstermedikçe oraya bildirim gitmez: kanalı bir alarm kuralında seç veya bir routing kuralı ekle.
[Terraform](/tr/operations/terraform) ile `type = "telegram"` kullan.

## Neler gelir

Incident açıldığında, üstlenildiğinde, kuralın hatırlatma aralığından sonra hâlâ sürüyorsa ve çözüldüğünde birer mesaj. Her mesaj `[openlog]` ile başlar; böylece başka sistemlerin de yazdığı bir sohbette ayırt edilir. Mesaj özeti, önem
derecesini, değeri ve label'ları, `OPENLOG_PUBLIC_URL` ayarlıysa incident'ın bağlantısını taşır.

Mesajlar düz metindir, çünkü içlerinde host ve log içeriği bulunabilir ve bu içerik biçimlendirme sayılmamalıdır. Telegram adresleri ve
`@adları` yine de kendiliğinden bağlantıya çevirir; özetteki veya label'daki bir bağlantıya, geldiği host'a güvendiğin kadar güven. Telegram'ın 4096
karakter sınırını aşan metin kesilir ve kesildiği yazılır.

[Güvenlik bulgusu](/tr/contracts/security#_6-notifications) ne olduğunu, hangi host'ta, kim tarafından ve hangi adresle olduğunu söyler. Aynı host'un bir dakika içindeki bulguları tek mesajda gelir.

## Güvenlik bulgularının altında düğmeler {#buttons-under-security-findings}

Varsayılan olarak kapalıdır. Açıkken bir yönetici bulguyu sohbetten üstlenebilir ve durumu sorabilir. openlog o zaman botun mesajlarını okur.

1. Yalnızca openlog'a ait bir bot kullan. Telegram bir botun mesajlarını tek programa verir; okuyan ikinci program onları openlog'un elinden alır.
2. **Alarmlar → Kanallar** altında kanalı düzenle ve **Güvenlik bulgularının altında düğmeler**'i aç.
3. **Güvenlik → Ayarlar → Telegram düğmeleri**'ni aç ve **Telegram hesabımı bağla**'ya bas; web konsolunda ya da önce parolanı soran mobil uygulamada. Gösterdiği `/link …` satırını bota özel sohbette ya da kanalın sohbetinde gönder. 10 dakika içinde, bir kez kullanılır. Her yönetici bunu web konsolunda oturum
   açarak kendisi için yapar.

Grupta bot, yönetici olmadan `/status` gibi komutları ve kendi mesajlarına verilen yanıtları görür; gizlilik modu açık olduğu sürece (varsayılan budur) orada yazılan başka bir şeyi görmez. openlog yalnızca komutlara bakar. Birden çok bot olan grupta `/status@botun` yaz.

Yalnızca yöneticilerin yazdığı bir Telegram *kanalında* düğmeler çalışır, komutlar çalışmaz. Orada hesabını botla özel sohbette bağla.

| Sohbette | Ne yapar |
|---|---|
| **Acknowledge** | Bulguyu senin adına üstlenir. Mesaj kimin yaptığını yazar |
| **Acknowledge all** | Mesaj gönderildiğinde saldırıda olan ya da mesajdaki bütün bulgular için aynısını yapar. Sonradan eklenenin kendi mesajı vardır |
| **Open** | Bulguyu openlog'da açar. `OPENLOG_PUBLIC_URL` internette bir adresse görünür |
| **Review with AI** | Bulgunun incelenmesini ister. Karar yanıt olarak gelir. [AI ile inceleme](/tr/operations/security-review) açıksa görünür |
| **Bu normal**, **Bu değeri hiç bildirme** | [Ani değişimin](/tr/guide/sudden-changes) altında: onu bitirir ya da o değeri kalıcı olarak kapatır |
| `/status` | Öneme göre açık bulgular ve sessiz kalan host'lar |
| `/findings` | En ciddi 10 açık bulgu |
| `/sor <soru>` | Claude'a soru sorar. [Aşağıya](#ask-a-question) bak. `/ask` aynısını yapar |
| `/help` | Bu sohbette neler yapılabileceği |

Bunu yalnızca hesabını bağlamış ve bulguları değiştirebilen kişiler, yalnızca kanalın sohbetinde yapabilir. Başkası cevap almaz. Sohbetten hiçbir host'ta bir şey engellenemez, durdurulamaz ya da değiştirilemez.

Telegram hesabını ele geçiren biri senin adına bulgu üstlenebilir. Hesabını iki adımlı doğrulamayla koru, telefonunu kaybedersen ayarlardan bağlantıyı kaldır.

## Soru sor {#ask-a-question}

Claude, host'ların ve bulguların hakkındaki soruları sohbette cevaplayabilir:

```text
/sor web-1'e dün gece kim girdi?
/sor açık kritik bulgu var mı, önce ne yapmalıyım?
```

1. **Güvenlik → Ayarlar** altında [AI ile incelemeyi](/tr/operations/security-review) aç. Organizasyonunun bir Anthropic API anahtarı ya da kendi makinendeki bir inceleyici gerekir.
2. Aynı sayfada **Telegram'dan gelen soruları cevapla**'yı işaretle ve Anthropic'e ne gönderildiğini onayla.

Cevap bir iki dakika içinde yanıt olarak gelir ve neye bakıldığını söyler. Devam etmek için o mesajı yeni sorunla yanıtla: Claude son üç soruyu ve cevabı bilir. Botla özel sohbette komuta hiç gerek yoktur: yazdığın her şey sorudur.

- Aynı anda tek soru cevaplanır. Sorular incelemelerle aynı günlük sınıra dahildir, çünkü her biri organizasyonuna para harcatır.
- "Dün gece" günlük özetin saat dilimine göre anlaşılır.
- Claude yalnızca okur. Bulgu üstlenemez, host'ta hiçbir şey yapamaz.
- Cevabı sohbetteki herkes okur; openlog'un güvenlik sayfalarını açamayanlar da. Üyelerinin bilmesinde sakınca olmayan bir sohbette sor.
- Cevap yanlış olabilir. **Güvenlik → Ayarlar → Telegram'dan sorular** altında her birinin neye dayandığını ve ne gönderildiğini 90 gün boyunca görürsün.

## Başarısız olduğunda

Hata test düğmesinin altında ve teslimat kaydında görünür.

| Hata | Anlamı |
|---|---|
| `HTTP 401`, `HTTP 404` | Token yanlış veya iptal edilmiş. @BotFather'dan yenisini al ve kanalı düzenle |
| `HTTP 400 … chat not found` | Sohbet kimliği yanlış (çoğunlukla eksi işareti unutulur) ya da bot sohbette değil |
| `HTTP 400 … message thread not found` | Konu kimliği yanlış veya konu silinmiş |
| `HTTP 400 … upgraded to a supergroup` | Grubun kimliği değişti. Yenisi hatada yazar: kanalı düzenle |
| `HTTP 403` | Bot çıkarılmış, engellenmiş, hiç başlatılmamış veya kanala yazma izni yok |
| `another program reads the updates of this bot` | Aynı botu iki program okuyor, bazı basışlar kaybolur. **Güvenlik → Ayarlar**'da görünür. openlog'a ayrı bir bot ver |
| `this bot sends its updates to a webhook` | Bot başka bir programa ait. Başka bir bot kullan ya da webhook'unu kaldır |
| `HTTP 429` | Çok fazla mesaj. openlog Telegram'ın istediği kadar bekleyip yeniden gönderir; yapman gereken bir şey yok |

openlog 400, 401, 403 ve 404 hatalarını yeniden denemez, çünkü bunları yalnızca sen düzeltebilirsin.
