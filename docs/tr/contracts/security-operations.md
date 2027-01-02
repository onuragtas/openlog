# Sözleşme: Koruyanı izlemek (D-185)

openlog'un kendi koruması kimse fark etmeden bozulmasın ya da kapatılmasın diye yaptıkları ve [security.md](security.md) kurallarının ayarları.
`migrations/postgres/0156_security_operations.sql`, `0157_security_protection.sql` ve `schema/clickhouse/0155_security_logs.sql` için bağlayıcıdır.

## 1. Yem SSH hesapları

**Güvenlik → Ayarlar** altında, hiçbir yerde olmayan en çok 20 hesap adı yazın. Adı yalnız bir saldırganın okuyacağı bir yere bırakın: eski bir
`~/.ssh/config` dosyasına, bir betiğe, dosya sunucusundaki bir nota. Bu adla giriş denemesi, başarısız olsa da olmasa da, `openlog.ssh-decoy-account`
bulgusunu açar (kritik, hemen bildirilir). Hesabı hiçbir sunucuda oluşturmayın.

Tarayıcıların zaten denediği bir ad (`admin`, `backup`, `oracle`…) kabul edilmez, çünkü internetin gürültüsünü bildirirdi.
Sunucuların sistem logu gerekir (§2).

## 2. İzlenen her sunucunun sistem logu

Girişler, sudo, hesaplar ve silinen log hakkındaki kurallar sistem logunu okur; infra agent onu yalnız istenirse gönderir. Log yoksa bu kurallar kördür ve kör bir
sunucu, sakin bir sunucu gibi görünür.

**Bulgu.** Güvenlik sensörü bildiren ama sistem logu gelmeyen sunucu için `openlog.host-no-system-log` (yüksek, hemen bildirilir) açılır: ne journal ne de bir syslog
dosyası (`auth.log`, `secure`, `syslog`, `messages`…) geliyordur. Uygulamaların logları sayılmaz. Bir satır gelince kendiliğinden kapanır.

| Sunucu | Ne zaman bildirilir |
|---|---|
| hiç sistem logu göndermedi | sensörün ilk raporundan 1 saat sonra |
| her beş saatin en az dördünde log yazıyor; cron olan her sunucu böyledir | 70 dakika satır gelmeyince |
| seyrek log yazıyor | 26 saat satır gelmeyince |

5 dakikada bir bakılır. Hakkında 10 dakikadır hiçbir şey saklanmamış bir sunucu değerlendirilmez; openlog'un kendi ingest'i kapalıyken hiçbir sunucu değerlendirilmez.

**Kurulum.** `install.sh --with-security-agent`, agent journal'ı ya da `/var/log` altında bir syslog dosyasını zaten okumuyorsa `logs.journald.enabled` ayarını açar. İstemiyorsanız:
`--no-system-log`; karar `/etc/openlog-infra-agent/no-system-log` dosyasında hatırlanır. `--with-system-log` aynısını sensör olmadan yapar. Sensörü olan ve sistem logu göndermeyen
bir sunucuda bu bayraklardan biri verilmezse kurulum bunu söyler ve hiçbir şeyi değiştirmez. Var olan bir sunucuda elle:

```sh
sudo openlog-infra-agent -configure -system-log on
sudo systemctl restart openlog-infra-agent
```

`-system-log auto`, sistem logunu zaten okuyan bir yapılandırmaya dokunmaz; `off` journal'ı kapatır. Yorumlar ve dosyadaki diğer her şey yerinde kalır.

## 3. En yeni kayıtlarını kaybeden journal

journald yer gerektiğinde en eski kayıtlarını siler. Infra agent 5 dakikada bir ve açılırken, en son okuduğu kaydın hâlâ yerinde olup olmadığına bakar. Yoksa onu biri
silmiştir ve agent bunu sunucunun loguna yazar: `openlog.journal-lost` (yüksek). `openlog.journal-reset` (orta), journald'ın bir döndürme hakkında kendi yazdığını okur;
dosyaları silmek hiçbir şey yazmaz.

Bildirilmeyenler: bir günden eski kayıt (agent açıldıktan sonra bir saatten eski) ve journal'ını yalnız bellekte tutan bir sunucunun yeniden başlaması.
Infra agent'ın bu sürümü ve `logs.journald` gerekir.

## 4. Korumanın kendisi durursa

openlog, kimse değerlendirmezken de veri kabul edip saklayabilir. Bu yüzden dışarıdaki servise giden [heartbeat](../operations/server-health.md) şu durumlarda da kesilir:

- bir organizasyonun yerleşik kuralları 10 dakikadır değerlendirilmedi ya da 10 dakika geride;
- güvenlik sensörlerinin olayları 10 dakikadır değerlendirilmedi;
- gönderilecek bir güvenlik bulgusu ya da zamanı gelmiş bir bildirim 15 dakikadır bekliyor. Başarısız olup daha sonra yeniden denenecek olan ve bir susturmanın beklettiği
  sayılmaz.

Aynı durum art arda üç dakika sürerse, mesajlar hâlâ gidebiliyorsa, openlog'un kendisi hakkında bir mesaj olur ("openlog does not watch for attacks"). Konsol nedeni
**Ayarlar → Sunucu → Heartbeat** altında gösterir. `OPENLOG_SECURITY_RULES_ENABLED=false` iken yalnız bildirimlerin gönderilmesine bakılır.

## 5. Korumayı zayıflatan değişiklikler

Bir yöneticinin oturumunu ele geçiren biri önce alarmı kapatır. Bu türden her değişiklik, kim yaparsa yapsın (bir kişi, bir API anahtarı ya da openlog'un başka bir parçası),
saniyeler içinde güvenlik mesajlarının kanallarına bildirilir. Hiçbir şey geciktirilmez; doğru olan değişiklik hemen çalışır. Mesaj kimin, hangi adresten yaptığını söyler ve
tek tıkla geri alınabildiği **Güvenlik → Kapsam** sayfasına bağlanır.

| Bildirilen | Oradan geri alınır mı |
|---|---|
| bir kural kapatıldı; kendi kuralınız silindi | evet |
| kendi kuralınızın önemi düşürüldü; öğrenme bitirildi; katı kip kapatıldı | hayır |
| bir kanala artık güvenlik mesajı gitmiyor; kendi ayarı, bir yönlendirme kuralı ya da güvenlik ayarları yüzünden | kanal kapatıldıysa ya da güvenlik ayarlarından çıkarıldıysa evet |
| bir kanal başka bir yere gönderiyor | hayır |
| daha az bulgu hemen gönderiliyor (eşik); günlük özet kapatıldı; yem hesaplar silindi; güvenlik logu daha az gün tutuluyor (§12) | evet |
| bütün güvenlik mesajlarını bekleten bir susturma | evet, susturmayı siler |
| bir kuralın tamamı için bütün sunucularda ya da birden çok kural için istisna (§6) | evet |
| yeni giden bağlantılar artık bildirilmiyor (§8) | evet |
| internetten gelen bağlantılar artık bildirilmiyor ([security-sensor.md](security-sensor.md) §6) | evet |
| bir güvenlik sensörü kaldırıldı, temeli sıfırlandı | hayır |
| taramalar kapatıldı, bir hedef kapatıldı ya da silindi, bir tarayıcı kaldırıldı | ilk ikisi |
| engelleme için bir güvenlik duvarı kapatıldı ya da kaldırıldı | hayır |
| openlog'un kendi yedekleri ya da geri yükleme denemesi kapatıldı, şifreleme anahtarı değişti ya da kaldırıldı (operatörün organizasyonuna bildirilir) | hayır |
| AI incelemesi, program kaynağı denetimi ya da bir özel kontrol kapatıldı | evet; silinen kontrol hayır |
| sunucu kimliği `enforce`'tan `observe` ya da `off`'a indirildi; iki adımlı giriş artık zorunlu değil | sunucu kimliği |

**Nasıl çalışır.** Bunların hepsi zaten denetim kaydındadır ve değişiklikle aynı transaction'da yazılır. `openlog-alert` kaydı her saniye okur, yalnız yeni değerin saklandığı yerde
onu bir önceki kayıtla karşılaştırır. Güvenlik mesajlarının hangi kanallara ulaştığı, bir hafta üzerinden bütün olarak karşılaştırılır; çünkü yönlendirme kuralları, kanallar ve
ayarların her biri bir kanalı elinden alabilir. 20 saniye içinde art arda gelen değişiklikler birlikte gelir.

**Kime söylenir.** Ciddi bulguların kanallarına ve elinden mesaj alınan kanala. Kapatılan kanal bu tek mesajı yine alır ve hiçbir susturma onu bekletmez. Silinen ya da adresi
değişen kanala, artık gönderilemez olmadan, doğrudan son bir mesaj gönderilir; bu bir kez denenir. PagerDuty ve Opsgenie yalnız başka kanal yoksa alır. Webhook'ların olayı
`security.protection`'dır.

`GET /api/v1/security/protection/changes` 400 günün değişikliklerini listeler, `POST …/{id}/undo` birini geri alır (`security.write`; geri alınamıyorsa ya da alındıysa `409`).

## 6. Desenli istisnalar

Bir istisna tek bir bulguyu kabul eder. On sunucudaki aynı beklenen şey ise tek bir karardır ve desenle verilir: bir kural, bir sunucu ya da hepsi ve bulgunun konusu; `*` herhangi
bir metnin yerine geçer.

```json
{"rule_id": "openlog.sensor-web-account-shell", "host_id": "", "item": "www-data: /usr/bin/dash from /usr/bin/php*",
 "reason": "Mağaza PDF faturalarını böyle üretiyor", "owner_user_id": "…", "expires_at": "2027-03-01T00:00:00Z"}
```

- Her istisna gibi gerekçesi, sahibi ve en çok 90 gün sonra bir bitişi vardır. openlog'un daha az gördüğünü söyleyen kurallarda (susan sensör gibi) en çok 7 gündür. Aynı kural, sunucu ve konuyla yazılan yenisi eskisinin yerine geçer.
- Kapsadığı açık bulgular hemen kabul edilir. Sonradan açılan bulgu açıldığı anda kabul edilir ve kimseye bildirilmez. İkisi de istisnayı gösterir.
- Süresi bitince ya da biri bitirince kapsadıkları yeniden açılır ve yeni bir şey gibi bildirilir.
- `POST /security/exception-patterns/preview` kaç açık bulguyu kabul edeceğini söyler. Konsol bunu kaydetmeden önce gösterir.
- Yalnız `*` bir kural değildir. Bir kuralın tamamı için bütün sunucularda ya da birden çok kural için desen yazılabilir ve kapatılan bir kural gibi bildirilir (§5).

İki konsolda da: **Güvenlik → Kabul edilen riskler → Birden fazla bulgu için istisnalar** ya da bulgudaki **Tüm host'larda kabul et…**. Aynı anda en çok 500 tane. Denetim kaydı: `security.exception.pattern.create`, `security.exception.pattern.end`.

## 7. Yeni dinleyen portlar

`openlog.host-new-port` (yüksek, hemen bildirilir): bir program başka makinelerin erişebildiği bir adresi dinliyor ve sunucunun ilk 7 gününde dinlemiyordu. Yalnız infra agent
gerekir; port kümesi değişince envanterini hemen gönderir, bu yüzden bulgu bir iki dakika içinde gelir. Kimse dinlemeyince kapanır; yeniden başlatılan bir servis ikinci kez
bildirilmez.

| Sayılan | Dışarıda bırakılan |
|---|---|
| TCP ve 32768'in altındaki UDP | loopback adresi; istemcilerin tuttuğu UDP 68, 546 ve 5353 |
| container'ın dışarı açtığı port, image adıyla; Docker'ın proxy'si olsun olmasın | aynı image'ın ya da programın yeni sürümü: yoldaki sayılar sayılmaz |
| 32767'nin üstündeki portlar program başına tek; programlar her açılışta başka birini alır | |

openlog'un 7 günden uzun süredir tanıdığı bir sunucu, güncelleme anındaki portlarıyla başlar. Bulgudaki **Bu bekleniyor**, porta bu sunucu ya da hepsi için izin verir
(`POST /security/findings/{id}/allow`) ve kapsadığı bulguları kapatır.

`GET /security/ports` öğrenilen, bildirilen ve beklenen portları listeler. `POST` elle beklenen port ekler, `DELETE …/{id}` birini geri alır: orada hâlâ bir şey dinliyorsa, sunucu daha öğreniyor olsa da
birkaç dakika içinde yeni bulgu olur. Bütün sunucularda beklenen bir port geri alınırsa, onu kendisi öğrenmiş sunucularda bilinmeye devam eder.

İki konsolda da liste **Güvenlik → Öğrenme → Bilinen dinleyen portlar** altındadır.

## 8. Giden bağlantılar listesi kendiliğinden başlar

Bir sunucunun ilk 7 gününde bağlandıkları izinli sayılır ve başka bir yere ilk bağlantı `openlog.sensor-outbound` (yüksek) olur. Kimsenin bir şeyi açması gerekmez. Öğrenilen
bağlantılar **Güvenlik → Giden bağlantılar** altında gözden geçirilmeyi bekler: kalıcı olması için izin verin ya da reddedin; reddedilen bir sonraki bağlantıda bulgu olur.

Sessiz kalması için:

- aynı programın aynı portta öğrenilmiş bir adresiyle aynı /16'daki (IPv6: /32) adres bilinir;
- bir portta 5'ten çok adresle konuşmuş bir program o portta herhangi bir adresle konuşabilir;
- başka bir sunucudaki aynı programın konuştuğu adres bilinir;
- programın yolundaki sayılar sayılmaz; yani yükseltme yeni bir program değildir;
- bir programın yeni adreslerinden günde 5'i kendi bulgusunu açar. Kalanlar için tek bulgu, "many addresses" açılır.

UDP de listededir (`203.0.113.7:443/udp`) ve ayrı öğrenilir: bir sunucunun sensörü onu ilk gördükten sonraki 7 gün. Sunucunun cevap olarak gönderdikleri sayılmaz. Karşı taraflar adres gibi port da değiştirdiği
için burada 30 günde 5 yeni hedef kendi bulgusunu açar ([security-sensor.md](security-sensor.md) §5 ve §6). Protokolü yazılmamış kayıt TCP ve UDP'yi kapsar.

Bir kabuğun kendisinin bağlandığı yer hiçbir zaman öğrenilmez. Kendi ağınızın içindeki bağlantılar bildirilmez.

Bulgudaki **Bu bekleniyor**, bağlantıya bu sunucu ya da hepsi için izin verir. Uyarıları bu sürümden önce açmış ya da kapatmış bir organizasyonun kararı korunur; hiç karar
vermemiş olan, sunucularının güncellemeye kadar bağlandığı her şeyle başlar. `PUT /security/outbound/alerts`, yalnız bir kişinin izin verdiklerinden oluşan bir liste için
`learned_counts: false` alır.

Sessizliğin bedeli: sunucuda ilk haftasında zaten olan ya da bilinen birinin yanındaki bir adresi kullanan kişiyi bu kural görmez. Diğer kurallar görür.

## 9. Koddan veriye

GitHub'da bir hesabı ele geçiren kişi derlemeye kod koyar, saatler sonra da bir şey veritabanına yazar. İki bulgunun ortak adresi, kullanıcısı ya da programı yoktur. GitHub taraması bir
değişiklik, [veritabanı denetimi](custom-checks.md) de bir yazma, tanınmayan istemci ya da okunmuş yem bildirirse ve aralarında en çok 24 saat varsa ikisi tek saldırı olur (security.md §14)
ve önemi kritiktir: her birinin tek başına iyi bir nedeni olabilir, ikisinin birlikte nadiren olur. Bir deponun yıllardır nasıl ayarlı olduğu sayılmaz.

## 10. Mesajlar: dil ve günlük özet

- **Dil.** Kanalın kendi dili olabilir (`config.language`); yoksa güvenlik mesajları güvenlik ayarlarındaki dilde, o da yoksa organizasyonun dilinde gelir. Alarmlar, kanal başka bir şey
  demedikçe İngilizcedir. Hazır kuralların başlıkları çevrilir; kendi kurallarınız ve sunuculardan gelen metinler çevrilmez. Webhook'lar dili `language` alanında söyler.
- **Özet.** Yeni olanı, kapananı ve insanların yaptığını söyler: kabul edilen, izin verilen, kapatılan. `digest_daily` açıksa yeni bir şey olmadığında da gelir; böylece gelmeyen özet bir şey
  anlatır. Organizasyon açana kadar kapalıdır.

## 11. Telegram komutları

[Hesabı bağlı](security.md) bir sohbette bot bunlara hemen, AI'sız cevap verir ve hiçbir şeyi değiştirmez. İngilizce ve Türkçe adların ikisi de çalışır.

| Komut | Cevap |
|---|---|
| `/status`, `/durum` | ne açık, susan bir şey var mı |
| `/findings`, `/bulgular` `[sunucu]` | açık bulgular |
| `/attacks`, `/saldirilar`; `/attack`, `/saldiri` | saldırılar; içlerinden biri |
| `/timeline`, `/zaman` `<sunucu> [saat]` | bir sunucuda olanlar; söylenmezse 24 saat, en çok 7 gün |
| `/changes`, `/degisiklik` `[sunucu]` | son 7 günün değişiklikleri |
| `/backups`, `/yedek` | bütün sunucuların yedekleri |

Bulgunun altındaki **Engelle…** konsoldaki formu açar, onayı orada bir kişi verir. Düğmenin kendisi hiçbir şeyi engellemez.

## 12. Güvenlik logu

Loglar, plan başka bir şey demedikçe 14 gün saklanır; içeri giren biri ise çoğu zaman haftalar sonra fark edilir. Giriş, sudo, hesap ve cron satırları ayrıca ikinci bir tabloya,
ClickHouse'taki `security_logs`'a yazılır ve orada `log_keep_days` kadar durur: değiştirilmezse 90 gün, 14 ile 365 arasında.

| İçinde olan | İçinde olmayan |
|---|---|
| sshd, sudo, su, login, logind, polkit, cron, hesap değiştiren araçlar, auditd, journald ve openlog'un kendi agent'larının journal satırları | diğer programlar |
| `auth.log` ve `secure`, döndürülmüş olanlar dahil | `audit.log`; kalanların toplamından büyük olurdu |
| bu sürümden beri gelenler | daha eski satırlar |

**Güvenlik → Güvenlik logu** altında ya da `GET /api/v1/security/log` ile aranır (`host_id`, `q`, `from`, `to`; `security.read`). Satırlardaki parolalar ve anahtarlar maskelenir. Sonraki sayfa için
`offset` ile ilk cevabın `to` değerini gönderin. AI incelemeleri, diğer logların artık bulunmadığı bir zaman için burayı okur.

api lideri eski günleri 6 saatte bir siler. Gün sayısını azaltmak, korumayı zayıflatan her değişiklik gibi bildirilir (§5); **geri al** ayarı geri getirir, satırları getirmez. Sıradan bir
sunucuda bunlar günde birkaç bin satırdır; SSH portu internete açık olanda çok daha fazladır, çünkü her deneme bir satırdır.

## 13. Ne izleniyor

Hiçbir şey olmaması ile kimsenin bakmaması aynı sessizliktir. **Güvenlik → Kapsam** (`GET /api/v1/security/coverage`, `security.read`) ikisini ayırır.

- **Alanlar**; sensör, sistem logu, yedek, yem, tarama, engelleme gibi: *açık*, bir ayar ya da veri *bekliyor* ya da biri kapattığı için *kapalı*; nedeniyle birlikte. openlog'un onsuz da
  çalışabildikleri isteğe bağlı diye işaretlidir.
- **Sunucular**: her Linux sunucusunun nesi görülüyor; en çok eksiği olan başta.
- **MITRE ATT&CK**: bir kuralın ilgilendiği teknikler ve içlerinden birinin şu an izleyip izlemediği. Kuralı olan teknik, tamamı kapsanan teknik demek değildir.
- **Korumayı zayıflatan değişiklikler** (§5).

`openlog.no-security-channel` (yüksek), sunucular bir saattir izlenirken ciddi bir bulgu hiçbir kanala ulaşmayacaksa açılır: güvenlik ayarlarında kanal seçilmemiştir ve hiçbir yönlendirme kuralı
birine götürmez. Yalnız konsolda görülebilir. Kanal seçildikten sonra 5 dakika içinde kapanır. openlog'u yalnız deniyorsanız kabul edin.

ATT&CK®, The MITRE Corporation'ın tescilli markasıdır.

## 14. Başka bir araçtan geçiş

`POST /api/v1/security/import` (`security.write`), başka bir aracın bildiklerini içeren bir JSON dosyası alır. Açık bulgular içinde yoktur: openlog onları kendisi yeniden bulur.

```json
{"file": {
  "format": "openlog-security-import", "version": 1,
  "exceptions": [{"rule_id": "openlog.sensor-setuid-file", "host": "web-1", "item": "/opt/app/*", "reason": "Needed by the app", "expires_at": "2027-03-01"}],
  "expected": [{"kind": "ssh_login", "user": "deploy", "network": "192.0.2.0/28", "reason": "Deployments"}],
  "outbound": [{"host": "web-1", "program": "/usr/bin/curl", "destination": "203.0.113.7", "port": 443, "note": "Payment provider"}],
  "ports": [{"host": "web-1", "port": 8080, "program": "image:example/app"}],
  "decoy_users": ["svc-archive"],
  "notes": [{"scope": "host", "value": "web-1", "text": "Runs the nightly import."}]
}, "dry_run": true}
```

| Liste | Ne olur |
|---|---|
| `exceptions` | desenli istisna (§6); sahibi içe aktaran kişidir. Bitişi olmayan ya da daha geç olan, izin verilen en uzun sürenin (§6) sonunda biter |
| `expected` | beklenen girişler (`ssh_login`) ve sudo kullanımları (`sudo`) ([security.md](security.md) §4.1) |
| `outbound`, `ports` | izinli bağlantılar (§8; yalnız UDP için `"protocol": "udp"`) ve beklenen portlar (§7). Bağlantılarla ilgili açık bulgular, biri kapatana kadar açık kalır |
| `decoy_users` | yem hesaplara eklenir (§1) |
| `notes` | AI incelemeleri için notlar; incelemeleri yönetme yetkisi ister |

- `host` bir ad ya da id'dir; boşsa bütün sunucular demektir. İki sunucunun taşıdığı ad reddedilir. Bilinmeyen alan da reddedilir, çünkü yanlış yazılmış bir `host` yoksa hepsi anlamına gelirdi.
- İki konsolda da: **Güvenlik → Ayarlar → Başka bir araçtan aktar**. Dosyayı seçin ya da yapıştırın; neyin alınacağı ve neyin hatalı olduğu, hiçbir şey kaydedilmeden gösterilir.
- Hatalı girdi, listesi ve 0'dan sayılan sırasıyla `problems` içinde yazar; diğerleri alınır. Önce `dry_run` ile bakın.
- Dosyayı yeniden göndermek yaptıklarının yerine geçer, hiçbir şeyi iki kez eklemez.
- En çok 2000 girdi ve 2 MiB. API anahtarı istisna aktaramaz, çünkü onlardan sorumlu kimse olmazdı.
