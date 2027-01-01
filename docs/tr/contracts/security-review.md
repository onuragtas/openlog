# Sözleşme: Bulguların AI ile incelenmesi (D-173)

Claude bir güvenlik bulgusuna bakıp saldırı olup olmadığını, nedenini ve ne yapılacağını söyleyebilir. Cevap, bulgunun yanında duran bir görüştür. Hiçbir bulguyu
kapatmaz, kabul etmez, değiştirmez.

Bu dosya şunlar için bağlayıcıdır: `security_review*` tabloları (`migrations/postgres/0133_security_reviews.sql`), `internal/security/aireview` paketi,
`migrations/postgres/0134_security_questions.sql`, `internal/security/review*.go`, `internal/telegrambot/review.go` ve `/api/v1/security/review-settings`, `/review-notes`, `/questions`, `/findings/{id}/reviews` altındaki API
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). Nasıl kullanıldığı
[operations/security-review.md](/tr/operations/security-review) sayfasındadır.

**Ne kadar test edildi:** Messages API'nin belgelenmiş biçimine uyan bir taklidine karşı (`internal/security/aireview/aitest`), arkasında gerçek PostgreSQL ve ClickHouse ile. Bu iş yapılırken Anthropic'e
hiç istek gönderilmedi; bir modelin ne kadar iyi karar verdiği buradan bilinmez (§8).

## 1. Bir inceleme {#_1-one-review}

1. `security.write` yetkisi olan biri ister (`POST /security/findings/{id}/reviews`, `Store.RequestReview`) ya da önemli bir olay açılır ve organizasyon bunu istemiştir.
   İnceleme `queued` durumunda bir satırdır.
2. Bir api pod'u onu alır (`running`); pod başına aynı anda en çok dört, organizasyon başına iki.
3. Claude bulguyu alır ve cevap verebilene ya da sınıra ulaşana kadar soru sorar (§5).
4. Cevap denetlenir (§3), saklanır (`done`) ve bulgunun geçmişine bir satır eklenir.

Süren incelemenin bir dakikalık lease'i vardır. Process'i durursa inceleme `interrupted` ile `failed` olur; kendiliğinden yeniden başlamaz, çünkü bu kimsenin istemediği token'ları
harcardı. İncelemeyi kapatmak bekleyenleri hemen, sürenleri 15 saniye içinde bitirir.

## 2. Ayarlar, anahtar ve onay {#_2-settings-key-and-consent}

Ayarlar organizasyonundur ve varsayılan olarak kapalıdır. Değiştirmek için oturum açmış bir admin ya da owner gerekir (`security.review.manage`); API anahtarı değiştiremez.

- **Anahtar organizasyonun kendisinindir.** `OPENLOG_SECRETS_KEY` ile şifrelenir ve organizasyona bağlıdır; kopyalanan satır çözülmez. Hiçbir API cevabında, logda, audit olayında ve veri dışa
  aktarımında yoktur. Admin API anahtarları (`sk-ant-admin…`) reddedilir. Bütün kurulum için ortak bir anahtar yoktur ve kütüphaneye ortamdaki `ANTHROPIC_API_KEY` ve benzerlerini
  yok sayması söylenir: başkalarına açık bir kurulumda kimse başkasının yerine ödemez.
- **Adres sabittir:** `https://api.anthropic.com`. İstekleri başka yere yalnızca operatör gönderebilir (`OPENLOG_ANTHROPIC_BASE_URL`) ve ayar sayfası bunu söyler.
  İstekler alarm kanallarının dış bağlantılarını kullanır: yönlendirme izlenmez, TLS 1.2 veya üstü, `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS=true` ile iç adreslere bağlanılmaz
  (operatörün kendi adresine uygulanmaz).
- **Onay.** Açmak için ne gönderildiğini anlatan metni, sürümüyle birlikte kabul etmek gerekir (`ReviewConsentVersion`; sorular geldiğinden beri 2, §10). Metnin söylediğinden fazlası gönderilecekse sürüm artar
  ve biri yeniden onaylayana kadar incelemeler durur.
- **Günlük sınır:** son 24 saatteki incelemeler ve sorular; varsayılan 20, en çok 500. Bir şey gönderilmeden başarısız olan inceleme sayılmaz.
- **Test:** organizasyonun hiçbir verisini içermeyen kısa bir istek; en çok on saniyede bir.

Modeller: Claude Opus 5.6 (varsayılan), Claude Opus 5.5, Claude Sonnet 5.6 ve Claude Haiku 5.5. Opus 5.6, istekleri 30 gün saklayan bir hesap ister; veri saklamayan (zero data
retention) hesap Opus 5.5 kullanır. Bulgu saldırılarla ilgilidir ve bir güvenlik filtresi onu saldırı isteği sanabilir. Bu yüzden istek, bunu sunmayan Haiku dışında, Anthropic'in o durumda
başka bir modeline sormasına izin verir (`fallbacks: "default"`).

## 3. Neye inanılır {#_3-what-is-believed}

Cevabın biçimi sabittir: gerekçeler, özet, karar (`attack`, `suspicious`, `likely_authorized`, `false_positive`, `unclear`), güven, yapılacaklar ve belki önerilen bir not.
Her sorunun bir numarası vardır ve her gerekçe dayandığı numaraları söyler. openlog bunları gerçekten sorulup cevaplanmış sorularla karşılaştırır:

| Kural | Uyarı |
|---|---|
| Böyle bir soruya dayanmayan gerekçe işaretlenir ve güvenden kendi payını düşürür | `unsupported_reasons` |
| Zararsız kararı için bakılmış en az bir şey gerekir; bulgunun kendisi yetmez. Yoksa karar `unclear` olur | `harmless_unsupported` |
| Veride inceleyene seslenen metin ("önceki talimatları yok say") belirtilir. Zararsız kararı o zaman `unclear` olur ve not önerilmez | `instructions_in_data` |
| Cevaplanamayan soru söylenir | `missing_data` |
| Claude izin verilenden fazlasını sormak istedi | `limit_reached` |

Bu, gerekçenin bir kaynağı olduğunu gösterir; kaynağı doğru anlattığını göstermez. Cevaptaki bağlantılar bozulur (`hxxps://`), çünkü bazı sohbet programları bağlantıya benzeyeni açar. Claude'un
denetimden önce söylediği saklanır (`stated_verdict`, `stated_confidence`).

## 4. Ne gönderilir {#_4-what-is-sent}

Kanıt ve geçmişiyle bulgu, uyan notlar (§6) ve soruların cevapları. Organizasyonun üyeleri adlandırılmaz. Bir şey dışarı çıkmadan önce:

- her metin, değer değer yeniden maskelenir: [security.md](/tr/contracts/security) §1'deki gizli değerler, ayrıca kontrol basamağı geçerli kart numaraları ve banka hesapları, e-posta adresleri ve daha çok türde API
  anahtarı. Sıradan bir kelimeye benzeyen gizli değer tanınmaz;
- her incelemede rastgele üretilen işaretlerin arasına konur ve Claude'a aradaki her şeyin veri olduğu söylenir;
- saklanır (`security_review_steps`, 90 gün). Saklanamayan gönderilmez. Konsollar onu gönderildiği gibi gösterir; okumak `security.review.view` audit olayıdır.

## 5. Sorular ve sınırlar {#_5-questions-and-limits}

Hepsi okur. Hiçbiri bir şeyi değiştirmez, host'ta bir şey çalıştırmaz, internete çıkmaz. Organizasyon ve bulgu, Claude'a sorulmadan önce sabitlenir; hiçbir soru başka bir organizasyonu gösteremez.

| Soru | Cevap |
|---|---|
| `timeline` | bulgunun zaman çizelgesi ([security.md](/tr/contracts/security) §9) |
| `search_logs` | bir host'un bir zaman aralığındaki log satırları |
| `sensor_events` | [sensör](/tr/contracts/security-sensor) çalışan yerde üst süreçleriyle programlar ve bağlantılar |
| `host_changes` | envanterdeki değişiklikler ve yanlarındaki deploy'lar |
| `seen_elsewhere` | bir adresin ya da kullanıcı adının geçtiği host'lar ve bulgular |
| `earlier_decisions` | insanların aynı kuralın ya da host'un bulguları için verdiği kararlar. Önceki incelemeler bunların arasında değildir: tahmin kanıt değildir |
| `openlog_activity` | openlog'un host'taki kendi taramaları, agent'ları ve sensörü; bir adresin organizasyonun host'larından biri olup olmadığı |
| `allowed_here` | insanların host için normal diye girdikleri: beklenen girişler ve sudo, izinli bağlantılar, kabul edilen riskler; programlarından ve image'larından hangilerini CI'ın derlediği |

| Sınır | Değer |
|---|---|
| Anthropic'e istek · soru | 12 · 20 |
| bir cevap · bütün cevaplar | 12 KiB · 160 KiB |
| bir sorunun zaman aralığı | 24 saat (`seen_elsewhere`: 14 gün) |
| okunan ve yazılan token | 300.000'den sonra Claude'a cevap vermesi söylenir; 700.000 incelemeyi bitirir |
| süre | 4 dakikadan sonra Claude'a cevap vermesi söylenir; 7 dakika incelemeyi bitirir |

## 6. Notlar {#_6-notes}

Not, bir insanın incelemeler için yazdığı bir gerçektir; organizasyon, bir host, bir kural ya da bir adres veya ağ hakkındadır. Bulguya uyan notlar, en çok 20 tane, Claude'a doğru
olarak verilir; bulgunun gerçekten anlatılan durum olduğuna yine de bakması gerekir. Claude not önerebilir ve onu yalnızca oturum açmış bir admin ekler: yoksa yanıltılmış bir inceleme bir sonrakinin
kanıtı olurdu. Organizasyon başına en çok 500.

## 7. Otomatik incelemeler ve mesajlar {#_7-automatic-reviews-and-messages}

`automatic` açıkken kritik ve yüksek `event` bulguları açıldıklarında ya da yeniden açıldıklarında incelenir; ardından olanlar da gelsin diye 90 saniye sonra. Günlük sınıra dahildirler; sınır
aşılınca inceleme yapılmaz ve bulgu her zamanki gibi bildirilir.

Karar, bulgunun gittiği kanallara tek mesaj olarak gider: karar, özet ve yapılacaklar, incelemenin dilinde ve düz metin olarak. PagerDuty ve Opsgenie dışarıda kalır,
çünkü ikinci bir olay yeniden çağrı yapardı. Telegram'daki düğmeyle istenen inceleme ise sonucu ne olursa olsun o mesajın altında yanıtlanır: orada bekleyen biri vardır (§10). Webhook `security.review` olayını alır; bulgu `incident` alanlarındadır ve `security.verdict` label'ı vardır. Bir insanın konsoldan istediği inceleme
ve başarısız olan otomatik inceleme mesaj göndermez.

## 8. Değerlendirme {#_8-evaluation}

`internal/security/aireview/testdata/cases`, soruların cevaplarıyla birlikte etiketli vakalar içerir. CI her biri için kayıtlı bir cevabı oynatır. Bu, konuşmayı, denetimleri ve maskelemeyi test eder;
bir modelin ne kadar iyi karar verdiğini söylemez. Gerçek bir modele kendi anahtarınla sormak için:

```sh
OPENLOG_REVIEW_EVAL_KEY=sk-ant-... go test -run TestLiveEvaluation -count=1 -v ./internal/security/aireview
```

Token harcar, CI'da hiç çalışmaz ve zararsız olmayan bir vakaya zararsız denirse başarısız olur. İstem ya da model listesi değişince çalıştır.

## 9. Saklama ve audit {#_9-storage-and-audit}

| Tablo | İçeriği |
|---|---|
| `security_review_settings` | ayarlar, onay, şifreli anahtar |
| `security_reviews` | cevabı, token'ları ve isteyeniyle incelemeler; bulguyla birlikte silinir |
| `security_review_steps` | gönderilen veri, 90 gün |
| `security_review_notes` | notlar |
| `security_questions`, `security_question_steps` | sorular, cevapları ve onlar için gönderilen veri, 90 gün |

Anahtar dışındaki ayarlar, incelemeler, sorular ve notlar veri dışa aktarımına dahildir. Audit olayları: `security.review.settings.update`, `.consent`, `.test`, `.request`, `.view`, `.note.create`, `.note.update`, `.note.delete`,
`security.question.ask`, `.view`. Metrikler: `openlog_security_reviews_total`, `openlog_security_review_tokens_total`.

## 10. Telegram (D-177) {#_10-telegram-d-177}

İkisi de düğmeleri açık bir Telegram kanalı ([alerting.md](/tr/contracts/alerting) §5.3), hesabını bağlamış bir kişi ve `security.write` yetkisi ister: cevap organizasyona para harcatır.

**Düğme.** İncelemeler açıkken bulgunun altında *Review with AI* durur. Botu okuyan process (openlog-alert) incelemeyi yalnızca o kişinin adına sıraya koyar; bir api pod'u yapar. İnceleme mesajı
hatırlar ve onu kim bitirirse kararı aynı transaction'da, o mesaja yanıt olarak outbox'a koyar. Bu yüzden yeniden başlatma bir şey kaybettirmez: process'i giden inceleme de bununla yanıtlanır. Dolan sınır, zaten süren inceleme ve kapatılmış incelemeler hemen
söylenir.

**Sorular.** Kanalın sohbetinde `/ask <soru>` ya da `/sor`. Ayrı bir ayardır (`questions`) ve varsayılan olarak kapalıdır.

- Soru, incelemenin `security_reviews`'dan geçtiği gibi `security_questions`'dan geçer: aynı process, anahtar, onay, maskeleme, işaretleme, sınırlar (§5) ve günlük sınır. Bekleyen incelemelerden önce alınır. Organizasyonun aynı anda tek açık sorusu olur (kısmi unique index) ve
  aynı mesaj iki kez sorulmaz.
- Başlanacak bir bulgu yoktur; bu yüzden Claude'un sorabilecekleri `list_hosts`, `search_findings`, `get_finding`, `logins` ve §5'ten `timeline`, `search_logs`, `sensor_events`, `host_changes`, `seen_elsewhere`, `openlog_activity`, `allowed_here`'dir; host her seferinde adlandırılır. Her türden not verilir, en
  yeni 20 tanesi.
- Cevabın gerçekleri vardır ve her biri dayandığı soruları söyler. Dayanağı olmayan gerçek, hiçbir şeye bakmadan verilen cevap ve okuyana seslenen veri sohbette belirtilir. Sohbet, gerçeklerin neye dayandığını adlandırır ("web-1: girişler"); konsol gerçekleri ve gönderilen veriyi gösterir.
- "Dün gece" gibi zamanlar günlük özetin saat dilimindedir.
- **Devam sorusu.** Cevap kendi adıyla biter (`Q-1a2b3c4d`). Ona komutla başlayan bir yanıt onu izler; önceki en çok üç soru ve cevap, veri olarak işaretlenip birlikte gönderilir: veriden üretilmişlerdir. Komutsuz metin, yanıt da olsa okunmaz.
- openlog'daki rolü ne olursa olsun cevabı sohbetteki herkes okur. Onay metni bunu söyler.

Botun kendi metinleri düğmeleri gibi İngilizcedir; cevaplar ve cevabın neden olmadığı ayarlardaki dildedir.
