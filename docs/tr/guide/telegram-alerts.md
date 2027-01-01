# Telegram'da alarmlar

openlog alarmlarını bir Telegram sohbetinde, grubunda, konusunda veya kanalında al. Her alarm oraya gidebilir: Telegram kanalı Slack veya
e-posta kanalı gibi çalışır, hangi incident'ların ulaşacağına [routing kuralları](/tr/contracts/alerting#_5-6-routing-rules) karar verir.

openlog yalnızca gönderir. Bota yazılanları hiç okumaz, yani incident sohbette değil openlog'da onaylanır.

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

Web'de **Alarmlar → Kanallar → Yeni kanal**'ı aç, **Telegram**'ı seç; token'ı, sohbet kimliğini ve istiyorsan konu kimliğini gir. **Kaydet ve test gönder**,
sonuç gelene kadar formu açık tutar; yanlış bir kimlik orada düzeltilir. Alarm kuralı formundaki **Kanal ekle** aynısını kuralın yanında yapar ve kural o kanalı kullanır. Mobil konsol kanalı gösterir ve test edebilir; kanallar web'de oluşturulur.

Token şifreli saklanır ve bir daha gösterilmez. Değiştirmek için kanalı düzenle ve yenisini gir.

Bir şey kanalı göstermedikçe oraya bildirim gitmez: kanalı bir alarm kuralında seç veya bir routing kuralı ekle.
[Terraform](/tr/operations/terraform) ile `type = "telegram"` kullan.

## Neler gelir

Incident açıldığında, üstlenildiğinde, kuralın hatırlatma aralığından sonra hâlâ sürüyorsa ve çözüldüğünde birer mesaj. Her mesaj `[openlog]` ile başlar; böylece başka sistemlerin de yazdığı bir sohbette ayırt edilir. Mesaj özeti, önem
derecesini, değeri ve label'ları, `OPENLOG_PUBLIC_URL` ayarlıysa incident'ın bağlantısını taşır.

Mesajlar düz metindir, çünkü içlerinde host ve log içeriği bulunabilir ve bu içerik biçimlendirme sayılmamalıdır. Telegram adresleri ve
`@adları` yine de kendiliğinden bağlantıya çevirir; özetteki veya label'daki bir bağlantıya, geldiği host'a güvendiğin kadar güven. Telegram'ın 4096
karakter sınırını aşan metin kesilir ve kesildiği yazılır.

## Başarısız olduğunda

Hata test düğmesinin altında ve teslimat kaydında görünür.

| Hata | Anlamı |
|---|---|
| `HTTP 401`, `HTTP 404` | Token yanlış veya iptal edilmiş. @BotFather'dan yenisini al ve kanalı düzenle |
| `HTTP 400 … chat not found` | Sohbet kimliği yanlış (çoğunlukla eksi işareti unutulur) ya da bot sohbette değil |
| `HTTP 400 … message thread not found` | Konu kimliği yanlış veya konu silinmiş |
| `HTTP 400 … upgraded to a supergroup` | Grubun kimliği değişti. Yenisi hatada yazar: kanalı düzenle |
| `HTTP 403` | Bot çıkarılmış, engellenmiş, hiç başlatılmamış veya kanala yazma izni yok |
| `HTTP 429` | Çok fazla mesaj. openlog Telegram'ın istediği kadar bekleyip yeniden gönderir; yapman gereken bir şey yok |

openlog 400, 401, 403 ve 404 hatalarını yeniden denemez, çünkü bunları yalnızca sen düzeltebilirsin.
