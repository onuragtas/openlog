# Sözleşme: Bulguların AI ile incelenmesi (D-173)

Claude bir güvenlik bulgusuna bakıp saldırı olup olmadığını, nedenini ve ne yapılacağını söyleyebilir. Cevap, bulgunun yanında duran bir görüştür. Hiçbir bulguyu
kapatmaz, kabul etmez, değiştirmez.

Bu dosya şunlar için bağlayıcıdır: `security_review*` tabloları (`migrations/postgres/0133_security_reviews.sql`), `internal/security/aireview` paketi,
`migrations/postgres/0134_security_questions.sql`, `0155_security_own_reviewer.sql`, `internal/security/review*.go`, `internal/reviewer`, `cmd/openlog-reviewer`, `internal/telegrambot/review.go` ve `/api/v1/security/review-settings`, `/review-notes`, `/questions`, `/findings/{id}/reviews` altındaki API
([openapi.yaml](https://github.com/onuragtas/openlog/blob/master/docs/contracts/openapi.yaml)). Nasıl kullanıldığı
[operations/security-review.md](/tr/operations/security-review) sayfasındadır.

**Ne kadar test edildi:** Messages API'nin belgelenmiş biçimine uyan bir taklidine karşı (`internal/security/aireview/aitest`), arkasında gerçek PostgreSQL ve ClickHouse ile. Bu iş yapılırken Anthropic'e
hiç istek gönderilmedi; bir modelin ne kadar iyi karar verdiği buradan bilinmez (§8). Kendi inceleyici (§11), Claude Code'un belgelenmiş biçimini konuşan bir taklitle test edildi (`internal/reviewer/reviewertest`, `test/reviewer/run.sh`); seçenekler ve indirme ise
değiştirilmemiş Claude Code 2.1.352 ile, ağı ve hesabı olmayan bir container'da, Messages API'nin bir taklidine karşı denendi.

## 1. Bir inceleme {#_1-one-review}

1. `security.write` yetkisi olan biri ister (`POST /security/findings/{id}/reviews`, `Store.RequestReview`) ya da önemli bir olay açılır ve organizasyon bunu istemiştir.
   İnceleme `queued` durumunda bir satırdır.
2. Bir api pod'u onu alır (`running`); pod başına aynı anda en çok dört, organizasyon başına iki.
3. Claude bulguyu alır ve cevap verebilene ya da sınıra ulaşana kadar soru sorar (§5).
4. Cevap denetlenir (§3), saklanır (`done`) ve bulgunun geçmişine bir satır eklenir.

Süren incelemenin bir dakikalık lease'i vardır. Process'i durursa inceleme `interrupted` ile `failed` olur; kendiliğinden yeniden başlamaz, çünkü bu kimsenin istemediği token'ları
harcardı. İncelemeyi kapatmak bekleyenleri hemen, sürenleri 15 saniye içinde bitirir.

## 2. Ayarlar, anahtar ve onay {#_2-settings-key-and-consent}

Ayarlar organizasyonundur ve varsayılan olarak kapalıdır. İncelemeyi kimin yapacağını `provider` söyler: bu bölümün anlattığı `api` ya da `own` (§11). Değiştirmek için oturum açmış bir admin ya da owner gerekir (`security.review.manage`), cihazda ayrıca [yeniden doğrulama](/tr/contracts/api#step-up-on-a-device); API anahtarı değiştiremez.

- **Anahtar organizasyonun kendisinindir.** `OPENLOG_SECRETS_KEY` ile şifrelenir ve organizasyona bağlıdır; kopyalanan satır çözülmez. Hiçbir API cevabında, logda, audit olayında ve veri dışa
  aktarımında yoktur. Admin API anahtarları (`sk-ant-admin…`) reddedilir. Bütün kurulum için ortak bir anahtar yoktur ve kütüphaneye ortamdaki `ANTHROPIC_API_KEY` ve benzerlerini
  yok sayması söylenir: başkalarına açık bir kurulumda kimse başkasının yerine ödemez.
- **Adres sabittir:** `https://api.anthropic.com`. İstekleri başka yere yalnızca operatör gönderebilir (`OPENLOG_ANTHROPIC_BASE_URL`) ve ayar sayfası bunu söyler.
  İstekler alarm kanallarının dış bağlantılarını kullanır: yönlendirme izlenmez, TLS 1.2 veya üstü, `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS=true` ile iç adreslere bağlanılmaz
  (operatörün kendi adresine uygulanmaz).
- **Onay.** Açmak için ne gönderildiğini anlatan metni, sürümüyle birlikte kabul etmek gerekir (`ReviewConsentVersion`; sorular geldiğinden beri 2, §10). Metnin söylediğinden fazlası gönderilecekse sürüm artar
  ve biri yeniden onaylayana kadar incelemeler durur.
- **Günlük sınır:** son 24 saatteki incelemeler ve sorular; varsayılan 20, en çok 500. Bir şey gönderilmeden başarısız olan inceleme sayılmaz. Otomatik incelemeler sınırın dörtte üçünde durur ki bir kişi yine de sorabilsin.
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

**Sorular.** Kanalın sohbetinde `/ask <soru>` ya da `/sor`. Botla özel sohbette ve bir cevaba yanıt olarak komutsuz da sorulur; gruptaki diğer yazılar yok sayılır. Ayrı bir ayardır (`questions`) ve varsayılan olarak kapalıdır.

- Soru, incelemenin `security_reviews`'dan geçtiği gibi `security_questions`'dan geçer: aynı process, anahtar, onay, maskeleme, işaretleme, sınırlar (§5) ve günlük sınır. Bekleyen incelemelerden önce alınır. Organizasyonun aynı anda tek açık sorusu olur (kısmi unique index) ve
  aynı mesaj iki kez sorulmaz.
- Başlanacak bir bulgu yoktur; bu yüzden Claude'un sorabilecekleri `list_hosts`, `search_findings`, `get_finding`, `logins` ve §5'ten `timeline`, `search_logs`, `sensor_events`, `host_changes`, `seen_elsewhere`, `openlog_activity`, `allowed_here`'dir; host her seferinde adlandırılır. Her türden not verilir, en
  yeni 20 tanesi.
- Cevabın gerçekleri vardır ve her biri dayandığı soruları söyler. Dayanağı olmayan gerçek, hiçbir şeye bakmadan verilen cevap ve okuyana seslenen veri sohbette belirtilir. Sohbet, gerçeklerin neye dayandığını adlandırır ("web-1: girişler"); konsol gerçekleri ve gönderilen veriyi gösterir.
- "Dün gece" gibi zamanlar günlük özetin saat dilimindedir.
- **Devam sorusu.** Cevap kendi adıyla biter (`Q-1a2b3c4d`). Ona komutla başlayan bir yanıt onu izler; önceki en çok üç soru ve cevap, veri olarak işaretlenip birlikte gönderilir: veriden üretilmişlerdir. Komutsuz metin, yanıt da olsa okunmaz.
- openlog'daki rolü ne olursa olsun cevabı sohbetteki herkes okur. Onay metni bunu söyler.

Botun kendi metinleri düğmeleri gibi İngilizcedir; cevaplar ve cevabın neden olmadığı ayarlardaki dildedir.

## 11. Kendi inceleyicin (D-184) {#_11-a-reviewer-of-your-own-d-184}

`provider: own` ile incelemeleri `openlog-reviewer` yapar: kurulumun, operatörünün oturum açtığı bir aracı (örneğin Claude Code) başlatan bir container'ı. Bu bölüm aksini söylemedikçe sözleşmenin tamamı onun için de geçerlidir.

**Diğerlerinden önce gelen kural.** openlog aracın kimlik bilgisini hiçbir zaman görmez, istemez, saklamaz, iletmez ve onun için oturum açma adımı sunmaz. Anthropic, ürünlerin bunu claude.ai hesaplarıyla yapmasına izin vermez. Bu yüzden hiçbir endpoint'te, ayarda, değişkende ya da
logda bunun yeri yoktur; inceleyici Claude Code'u değiştirmeden başlatır ve `claude auth status`'tan yalnızca çıkış kodunu öğrenir; aracın yazdıkları, anahtara benzeyen her şey çıkarılarak container'ın logunda kalır, openlog ise `signed_out` gibi bir
kod alır. Kimlik bilgisine ihtiyaç duyan bir değişiklik bu özelliğin değişikliği değildir.

**Kim kullanabilir.** İnceleyici kurulumundur ve tek bir kişinin hesabıyla çalışır. Bir organizasyon onu, operatör izin verdiyse (`org_saas_state.reviewer_allowed`; `POST /operator/orgs/{org}/allow-reviewer`) ya da kaydolmanın kapalı olduğu bir kurulumdaki tek
organizasyonsa seçebilir; bu durumda seçmek izni kaydeder, böylece başkaları gelince de kalır. Her inceleme izne yeniden bakar. Onayın kendi metni ve sürümü vardır (`OwnReviewConsentVersion`); birini onaylamak diğeri hakkında bir şey söylemez.

**Kimlik.** `OPENLOG_REVIEWER_TOKEN`'ı install-server.sh üretir ve iki container'a da verir. Yalnızca `/security/reviewer/` altındaki endpoint'leri açar; onları da hiçbir oturum ya da API anahtarı açmaz. Boşsa inceleyici yoktur ve konsol nasıl edinileceğini söyler.

**Bir inceleme.**

1. İnceleyici 5 saniyede bir iş olup olmadığını sorar (hiçbir organizasyon istemiyorken 20 saniyede bir) ve durumunu söyler. Yalnızca `ready` olan iş alır; aynı anda tek inceleme.
2. §3 ve §4'teki metinleri, cevabın biçimini ve §5'teki soruları açıklamalarıyla alır. 0. adım, çıkmadan önce kaydedilir.
3. Aracı başlatır. Aracın her sorusu openlog'a gider; openlog cevaplar, anahtarlı bir incelemedeki gibi maskeler, işaretler ve kaydeder. İki soru arasında hatırlanması gereken, satırdadır (`session`), çünkü sonraki soru herhangi bir api pod'una gelebilir.
4. Cevap §3'teki denetimlerden geçer.

Çalışabilecek kimse yoksa kişiye hemen söylenir: bağlı inceleyici yokken (90 saniyedir ses yok) ya da aracı hazır değilken istek, konsolda ve Telegram'da `409` ile reddedilir. Otomatik inceleme bekler ve 10 dakika inceleyici gelmezse `no_reviewer` ile biter. Süren incelemenin
bir dakikalık lease'i vardır (`reviewer_gone`); 15 dakikada biter, 11 dakikadan sonra soru cevaplanmaz.

**Araç nasıl başlatılır** (`internal/reviewer/claude.go`): `claude -p`; `--tools ""`, `--permission-mode dontAsk`, `--permission-prompts none`, `--restricted`, `--strict-mcp-config`, `--disable-slash-commands`, `--no-session-persistence` ile; tek MCP sunucusu olarak da sorular verilir
ve `--allowedTools` içinde yalnızca onlar vardır. Metin standart girdiden gider. Ortam sıfırdan kurulur; `CLAUDE_CODE_DISABLE_ATTACHMENTS`, bir log satırındaki `@/yol`'un o dosyanın içeriğine dönüşmesini önler. Claude Code'un başlattığı MCP sunucusu, inceleyicinin bir soketine giden köprüden ibarettir; token hiçbir zaman aracın erişimine girmez.
Çıktı 2 MB ile sınırlıdır. Process en düşük önceliktedir, grubu incelemeyle birlikte biter ve kernel yapabiliyorsa (Linux 6.7) Landlock TCP bağlantılarını 443 portuyla sınırlar.

**Claude Code'un kurulması** (`install.go`). Yeniden dağıtılamadığı için hiçbir openlog image'ında yoktur. Bir organizasyon inceleyiciyi istemeden ya da bir kişi `sign-in` veya `update` çalıştırmadan hiçbir şey indirilmez. Sürüm listesinin imzası, parmak izi hem Anthropic'in belgelerinde hem kodda olan anahtarla denetlenir; listedeki sürüm istenen sürüm olmalı,
program da listedeki SHA-256'ya uymalıdır.

**Sunucuya maliyeti.** Claude Code 2.1.352 ve API'nin bir taklidiyle, arm64'te ölçüldü: boşta 2-4 MB özel bellek (toplam 10-12 MB); inceleme sırasında yaklaşık 40 MB, programın önbellekteki sayfalarıyla birlikte 340 MB. Kernel bu sayfaları gerektiğinde geri alır: aynı inceleme 256 MB sınırıyla da çalıştı. Gerçek bir konuşma daha uzundur; sınır 768 MB'tır.

**Çalınan bir token ne yapabilir.** `OPENLOG_REVIEWER_TOKEN`'a sahip olup API'ye ulaşan biri inceleyici gibi davranabilir: onu seçmiş organizasyonların incelenecek bulgularını alır, o incelemelerin sorularını sorar (o organizasyonun herhangi bir host'unun log satırları, komut satırları ve girişleri; maskeli ve §5'teki sınırlarla) ve yanlış karar verebilir.
İnceleme başlatamaz, bir incelemenin dışında hiçbir şey okuyamaz, bulgu değiştiremez. Her soru kaydedilir. Sonlandırmak için `.env`'e yeni bir değer yaz ve iki container'ı yeniden başlat.

**Prompt injection.** Bir log satırı, modeli yanlış bir karara ikna edebilir. Araca bir şey çalıştırtamaz, okutamaz ya da gönderttiremez; çünkü elinde bu incelemenin soruları dışında bunu yapacak bir şey yoktur. Ona ne söylendiği görünür kalır (§4), talimat içeren veriden çıkan zararsız karar `unclear` olur ve hiçbir karar bulguyu değiştirmez. Geriye yanlış bir görüş ve
verideki metnin aracın sağlayıcısına giden istekte yer alması kalır; o metin zaten oraya gider.

**Güncellemeler.** `openlog-updater` container'ı openlog'un image'ıyla yeniden oluşturur (`followers` adımı); başlamazsa eskisi geri gelir ve openlog'un güncellemesi yine geçerlidir. Kendi image'ına dokunulmaz.

## 12. Herhangi bir komut için protokol {#_12-the-protocol-for-any-command}

`OPENLOG_REVIEWER_TOOL=command`, her inceleme için `OPENLOG_REVIEWER_COMMAND`'ı (shell'siz bir JSON listesi) başlatır. İki taraf da satır başına bir JSON nesnesi yazar. İnceleyici başlar:

```json
{"type":"review","version":1,"id":"…","kind":"finding","language":"en","system":"…","prompt":"…","answer_schema":{},"questions":[{"name":"timeline","description":"…","input_schema":{}}],"deadline_at":"2027-01-05T14:25:00Z"}
```

Komut istediği kadar, tek tek ya da birkaçını birden sorar ve her biri için cevap alır:

```json
{"type":"question","id":"1","name":"timeline","input":{"minutes_before":5}}
{"type":"reply","id":"1","text":"Check 1:\n…","failed":false}
```

`answer_schema` biçimindeki cevabıyla biter. `model` ve `usage` isteğe bağlıdır ve yalnızca gösterilir:

```json
{"type":"answer","answer":{"reasons":[],"summary":"…","verdict":"unclear","confidence":0,"todo":[],"suggested_note":null},"model":"my-model","usage":{"requests":3,"input_tokens":41250,"cached_tokens":0,"output_tokens":2100}}
```

Kurallar `system`'de, veri `prompt`'tadır; modele de öyle verilmelidir. Başka bir satır, 2 MB'tan fazla çıktı ya da cevapsız bitiş incelemeyi başarısız yapar. Standart hata container'ın loguna gider. Komut; volume'daki `HOME`'u, `PATH`, `LANG`, `TMPDIR` ve kendine ait bir dizin alır, başka
değişken almaz: kendi ayarların bir dosyaya ya da komutu saran bir betiğe yazılır.
