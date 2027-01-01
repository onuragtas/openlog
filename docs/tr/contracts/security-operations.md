# Sözleşme: Koruyanı izlemek (D-185)

openlog'un kendi koruması kimse fark etmeden bozulmasın ya da kapatılmasın diye yaptıkları ve [security.md](security.md) kurallarının ayarları.
`migrations/postgres/0156_security_operations.sql` için bağlayıcıdır.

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
| daha az bulgu hemen gönderiliyor (eşik); günlük özet kapatıldı; yem hesaplar silindi | özet ve yemler |
| bütün güvenlik mesajlarını bekleten bir susturma | evet, susturmayı siler |
| bir kuralın tamamı için bütün sunucularda ya da birden çok kural için istisna (§6) | evet |
| yeni giden bağlantılar artık bildirilmiyor (§8) | evet |
| bir güvenlik sensörü kaldırıldı, temeli sıfırlandı | hayır |
| taramalar kapatıldı, bir hedef kapatıldı ya da silindi, bir tarayıcı kaldırıldı | ilk ikisi |
| engelleme için bir güvenlik duvarı kapatıldı ya da kaldırıldı | hayır |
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

- Her istisna gibi gerekçesi, sahibi ve en çok 90 gün sonra bir bitişi vardır. Aynı kural, sunucu ve konuyla yazılan yenisi eskisinin yerine geçer.
- Kapsadığı açık bulgular hemen kabul edilir. Sonradan açılan bulgu açıldığı anda kabul edilir ve kimseye bildirilmez. İkisi de istisnayı gösterir.
- Süresi bitince ya da biri bitirince kapsadıkları yeniden açılır ve yeni bir şey gibi bildirilir.
- `POST /security/exception-patterns/preview` kaç açık bulguyu kabul edeceğini söyler. Konsol bunu kaydetmeden önce gösterir.
- Yalnız `*` bir kural değildir. Bir kuralın tamamı için bütün sunucularda ya da birden çok kural için desen yazılabilir ve kapatılan bir kural gibi bildirilir (§5).

Aynı anda en çok 500 tane. Denetim kaydı: `security.exception.pattern.create`, `security.exception.pattern.end`.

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

## 8. Giden bağlantılar listesi kendiliğinden başlar

Bir sunucunun ilk 7 gününde bağlandıkları izinli sayılır ve başka bir yere ilk bağlantı `openlog.sensor-outbound` (yüksek) olur. Kimsenin bir şeyi açması gerekmez. Öğrenilen
bağlantılar **Güvenlik → Giden bağlantılar** altında gözden geçirilmeyi bekler: kalıcı olması için izin verin ya da reddedin; reddedilen bir sonraki bağlantıda bulgu olur.

Sessiz kalması için:

- aynı programın aynı portta öğrenilmiş bir adresiyle aynı /16'daki (IPv6: /32) adres bilinir;
- bir portta 5'ten çok adresle konuşmuş bir program o portta herhangi bir adresle konuşabilir;
- başka bir sunucudaki aynı programın konuştuğu adres bilinir;
- programın yolundaki sayılar sayılmaz; yani yükseltme yeni bir program değildir;
- bir programın yeni adreslerinden günde 5'i kendi bulgusunu açar. Kalanlar için tek bulgu, "many addresses" açılır.

Bir kabuğun kendisinin bağlandığı yer hiçbir zaman öğrenilmez. Kendi ağınızın içindeki bağlantılar bildirilmez.

Bulgudaki **Bu bekleniyor**, bağlantıya bu sunucu ya da hepsi için izin verir. Uyarıları bu sürümden önce açmış ya da kapatmış bir organizasyonun kararı korunur; hiç karar
vermemiş olan, sunucularının güncellemeye kadar bağlandığı her şeyle başlar. `PUT /security/outbound/alerts`, yalnız bir kişinin izin verdiklerinden oluşan bir liste için
`learned_counts: false` alır.

Sessizliğin bedeli: sunucuda ilk haftasında zaten olan ya da bilinen birinin yanındaki bir adresi kullanan kişiyi bu kural görmez. Diğer kurallar görür.
