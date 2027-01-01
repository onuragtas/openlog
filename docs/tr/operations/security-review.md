# Bulguları AI ile inceleme

Anthropic'in modeli Claude bir [güvenlik bulgusuna](/tr/contracts/security) bakıp saldırı olup olmadığını, nedenini ve ne yapacağını söyleyebilir. Varsayılan olarak kapalıdır, organizasyonunun API anahtarını
kullanır ve hiçbir bulguyu değiştirmez.

## 1. Aç {#_1-switch-it-on}

openlog'da admin ya da owner hesabı, kredisi olan bir Anthropic hesabı ve sunucuda `OPENLOG_SECRETS_KEY` gerekir (eksikse ayar sayfası söyler).

1. [Claude Console](https://platform.claude.com)'da sıradan bir API anahtarı oluştur. openlog'a ayrı bir anahtar ver; böylece iptal edebilir ve ne harcadığını görebilirsin. Admin API anahtarı reddedilir.
2. openlog'da **Güvenlik → Ayarlar → AI ile inceleme** bölümünü aç ve anahtarı yapıştır.
3. **AI ile incelemeye izin ver**'i işaretle, Anthropic'e ne gönderildiğini oku ve onayla.
4. Kaydet, sonra **Bağlantıyı test et**'e bas. Test kısa bir cümle gönderir, organizasyonunla ilgili hiçbir şey göndermez.

Modeli, 24 saatte kaç inceleme yapılabileceğini ve cevapların dilini aynı sayfada seç. Veri saklamayan (zero data retention) bir Anthropic hesabı Claude Opus 5.6'yı kullanamaz; Claude Opus 5.5'i seç.

**Kritik ve yüksek olayları kendiliğinden incele**, böyle bir bulgu açıldıktan 90 saniye sonra inceleme başlatır. Karar, bulgunun gittiği kanallara tek mesaj olarak gider; PagerDuty ve Opsgenie hariç.

## 2. Kararı oku {#_2-read-a-verdict}

Bir bulguyu aç ve **AI ile incele**'ye bas. Bir iki dakika sürer. Şunları görürsün:

- karar: saldırı, şüpheli, muhtemelen yetkili işlem, yanlış alarm ya da belirsiz; yanında güven oranı;
- gerekçeler, her biri dayandığı kontrolle. **Dayandığı kontrol yok**, Claude'un bakmadığı bir şeyi iddia ettiği anlamına gelir;
- yapılacaklar;
- kimin istediği, model ve kullanılan token'lar.

**Gönderilen veriyi göster**, bu inceleme için kurulumundan çıkan her şeyi gönderildiği gibi listeler. 90 gün saklanır ve okunması audit loguna yazılır.

Karar bir görüştür ve yanlış olabilir. Ona dayanarak bulgu kapatmadan önce gerekçelere bak. Saldırgan loglarına yazabilir, inceleyeni etkilemek için de yazabilir; openlog buna benzeyen metni belirtir.

**Telegram'dan:** bulgunun altındaki *Review with AI* düğmesi aynısını ister ve karar yanıt olarak gelir. **Telegram'dan gelen soruları cevapla**'yı açarsan orada [soru da sorabilirsin](/tr/guide/telegram-alerts#ask-a-question).

## 3. Bildiklerini söyle {#_3-tell-it-what-you-know}

Aynı ayar sayfasındaki **İnceleme notları**'na incelemenin göremeyeceği gerçekleri yazarsın: "03:00'teki rsync yedek işidir", "192.0.2.0/28 pentest firmamız". Not; her şey, bir host, bir kural ya da bir
adres hakkındadır. Notlara parola yazma: Anthropic'e gönderilir. İnceleme not önerebilir; yalnızca sen ekledikten sonra kullanılır.

## 4. Maliyet {#_4-costs}

Anthropic hesabın token başına öder. Günlük sınır inceleme ve soru sayısını sınırlar, tutarını değil: bir inceleme birkaç yüz bin token'a kadar okuyabilir; çoğu Anthropic'in önbelleğinden gelir. Claude Console'da da
bir harcama sınırı koy.

## 5. Sorunlar {#_5-problems}

| openlog ne diyor | Ne yapmalı |
|---|---|
| Anthropic API anahtarını kabul etmiyor | Geçerli bir anahtar gir |
| Kayıtlı anahtar okunamıyor | `OPENLOG_SECRETS_KEY`, eskisi `OPENLOG_SECRETS_KEY_PREVIOUS`'a konmadan değişmiş. Anahtarı yeniden gir |
| Hesapta kredi yok ya da bu model kullanılamıyor | Kredi ekle ya da başka bir model seç |
| Anthropic'e ulaşılamadı | api container'ının `api.anthropic.com`'a dışarı HTTPS erişimi olmalı |
| Güvenlik filtresi cevabı durdurdu | Saldırılarla ilgili metinlerde olur. Yeniden iste ya da başka bir model seç |
| İnceleme sürerken openlog yeniden başladı | Yeniden iste |

Operatörler için: istekler api pod'larından çıkar. Kendi gateway'inden göndermek için `OPENLOG_ANTHROPIC_BASE_URL`'i ayarla ([config.md](/tr/contracts/config)). Cevapların nasıl denetlendiği ve sınırlar
[contracts/security-review.md](/tr/contracts/security-review) sayfasındadır.
