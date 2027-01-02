# Ani değişimler {#sudden-changes}

Deployment'tan sonra üçe katlanan cevap süresi, öğlen birden düşen ziyaretçi sayısı, hatayla dolan bir log: openlog bunları alarm kuralı olmadan söyler. Servislerinizin, web
sitelerinizin, sunucularınızın ve loglarınızın her biri için neyin normal olduğunu öğrenir, birden değişeni bildirir. Yeni kurulumda da güncellemeden sonra da baştan açıktır.

## Ne gelir {#what-you-get}

Bir olay için bir mesaj. Deployment bir servisi yavaşlatır, hataları artar ve sunucusunun CPU'su yükselirse bu tek bir olaydır. İlk başlayan en üstte durur, deployment da yazar:

```text
📈 [openlog] ANİ DEĞİŞİM: checkout (production): cevap süresi arttı
Şu an 1240 ms, normalde en çok 410 ms. Başlangıç: 14:05 UTC.
Hemen öncesinde, 14:02 UTC'de checkout deploy edildi: 1.4.2, önceki 1.4.1.

İlk bu başladı. Aynı sırada:
- checkout (production): hata oranı arttı, şu an %23,4
- web-1: CPU arttı, şu an %94
```

Bağlantı, normal aralığıyla birlikte grafiği açar. Bütün değişimler web konsolunda ve mobil uygulamada **Alarmlar > Ani değişimler** altındadır.

Mesaj bütün kanallarınıza gider; PagerDuty ve Opsgenie yalnız kritik olanda çalar. [Yönlendirme kurallarıyla](/tr/contracts/alerting#_5-6-routing-rules) nereye gideceğini siz seçersiniz: oradaki türü **Ani değişim (otomatik)**'tir. Değer normale dönünce kendiliğinden biter.

## İlk günler {#the-first-days}

openlog önceki günlerin aynı saatiyle karşılaştırır, yani önce birkaç gün görmesi gerekir.

| Bilinen | Ne olur |
|---|---|
| Bir günden az | Hiçbir şey bildirilmez. Sayfa ne zamana kadar öğreneceğini yazar |
| İlk günler | Son saatler ve günlerle karşılaştırılır; yalnız büyük farklar |
| Üç iş günü ya da üç hafta sonu günü | Böyle günlerin aynı saatiyle karşılaştırılır |
| Üç hafta | Haftanın aynı gününün aynı saatiyle karşılaştırılır |

Güncellemeden sonra son dört haftayı openlog'da kayıtlı olandan okur; birkaç dakika sürer, sonra bilir.

## Çok mesaj geliyorsa {#too-many-messages}

1. **Normal olduğunu söyleyin.** Değişimin sayfasında **Evet, bu seferlik** onu bitirir ve aynısı bir hafta bildirilmez. **… hiç bildirme** o servisin o değerini ya da her şeyini kapatır. [Düğmeli](/tr/guide/telegram-alerts#buttons-under-security-findings) bir Telegram sohbetinde bunu mesajın altından da yapabilirsiniz.
2. **Yalnız büyükler.** **Alarmlar > Ani değişimler > Ayarlar > Ne bildirilsin**: *Yalnız büyükler* kritik olanı ya da üç katına çıkanı gönderir. *Hiçbiri* listeyi tutar, mesaj göndermez.
3. Aynı sayfada **daha az hassas** ya da daha az alan seçin.

Planlı iş için bir [susturma](/tr/contracts/alerting#_5-2-mute-windows) oluşturun: süresince hiçbir şey bildirilmez. Resmi tatilleri bir tatil takvimine girin (**Alarmlar > Susturmalar**); o gün az ziyaretçi gelmesi haber sayılmaz.

Tekrar eden kendiliğinden normal olur. Gece yedeği iki üç gecede öğrenilir; kalıcı olan yeni düzey yaklaşık üç günde normal sayılır.

## Neyin yerini tutmaz {#what-it-does-not-replace}

*Birden* olanı ve *alışılmadık* olanı arar. Alışılmış ne olursa olsun tutması gereken bir sınır varsa kural yazın:

- yavaş yavaş dolan disk, haftalar içinde uzayan cevap süresi;
- hiç durmaması gereken küçük servis: dakikada 10 istekten azsa sessizlik alışılmadık değildir. **APM servisi sessiz** kuralını ya da bir [sentetik kontrol](/tr/features) kullanın;
- "hata hiçbir zaman %1'i geçmesin": kural ya da [SLO](/tr/contracts/slo).

Değişimin sürmesi gerektiği için bildirilmesi 10-20 dakika alır. Kural daha hızlı olabilir.

## Kapatmak {#switching-it-off}

Organizasyonunuz için **Alarmlar > Ani değişimler > Ayarlar > Ani değişimleri ara** (yönetici ya da sahip). `OPENLOG_ANOMALIES_ENABLED=false` bütün kurulumda kapatır.

Nasıl karar verdiği, neye mal olduğu ve denemelerde ne sıklıkla yanıldığı [sözleşmede](/tr/contracts/alerting#_8-sudden-changes-d-204) yazar.
