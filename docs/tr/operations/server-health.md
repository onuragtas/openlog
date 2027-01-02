# openlog'un kendisini izlemek

openlog size host'larınızı ve servislerinizi anlatır. Bu sayfa, openlog'un kendisinde sorun olunca size kimin haber vereceğiyle ilgilidir: duran
bir sunucu, dolan bir disk, yazılamayan veri, eskiyen bir yedek.

Ayarlar konsolda, **Ayarlar → Sunucu** altındadır. Bir organizasyona değil kuruluma aittirler; bu yüzden "Şimdi güncelle"yi kullanabilen kişiler
görür: owner ve admin'ler, herkesin kayıt olabildiği kurulumda (`OPENLOG_SIGNUP_ENABLED=true`) yalnızca superadmin'ler
(`OPENLOG_SUPERADMIN_EMAILS`). Her değişiklik denetim kaydına yazılır ve bir dakika içinde, yeniden başlatma olmadan uygulanır. Mobil uygulamada
aynı ayarlar vardır; değişiklikten önce parolayı sorar.

Her ayarın `.env` için bir değişkeni de vardır. Ayarlanmış bir değişken önceliklidir; konsol o değeri sabit olarak gösterir. Tek istisna
[kayıt olmadır](#closing-sign-up). Veritabanı parolaları,
`OPENLOG_SECRETS_KEY`, portlar ve bellek sınırları yalnızca `.env`'dedir: openlog bir ayarı okuyabilmek için önce onlara ihtiyaç duyar.

## Heartbeat: openlog durunca haberiniz olsun {#heartbeat-know-when-openlog-is-down}

Alarmlar openlog'un içinde değerlendirilir; openlog durduğunu kendisi bildiremez. Bunun yerine çalıştığı sürece dışarıdaki bir servisin adresine her
dakika istek atar. İstekler kesilince o servis size haber verir.

1. [healthchecks.io](https://healthchecks.io) ya da benzeri bir serviste bir kontrol oluşturun. Periyodu 1 dakika, tolerans süresini 5 dakika ya da
   daha fazla yapın; böylece bir güncelleme (openlog yaklaşık 10 saniye yok) sizi uyandırmaz.
2. Orada nasıl haber almak istediğinizi seçin: e-posta, Slack, Telegram. openlog sunucusunda çalışan bir şeyi seçmeyin.
3. `https://hc-ping.com/<id>` gibi bir ping adresini kopyalayıp **Ayarlar → Sunucu → Heartbeat** altına yapıştırın ve kaydedin.
4. **Şimdi dene**'ye basın. Konsol servisin cevap verip vermediğini gösterir, kontrol orada yeşile döner.

Adres `OPENLOG_SECRETS_KEY` ile şifreli saklanır ve bir daha gösterilmez; konsol, loglar ve denetim kaydı yalnızca host adını yazar. `.env` içindeki
`OPENLOG_HEARTBEAT_URL` aynı ayarı konsol olmadan yapar.

İstek yalnızca kurulum işini yaparken atılır:

- en az bir ingest süreci hazırdır, yani veri kabul edilir;
- her processor okuduğunu yazar. 2 dakika boyunca başarısız olan yazmalar ya da Kafka'da 5 dakika bekleyip hiç yazılmayan veri istekleri durdurur.
  Hiç veri almayan bir kurulum sorun sayılmaz;
- PostgreSQL ve ClickHouse cevap verir;
- güvenlik kuralları ve güvenlik sensörlerinin olayları değerlendiriliyor, mesajlar gönderiliyordur ([ayrıntı](/tr/contracts/security-operations)).

İsteği kurulum başına tek bir süreç atar: api süreçlerinin lideri, kaç replica olursa olsun. Ayrı servislerde bunun için ingest ve processor'da
`OPENLOG_POSTGRES_DSN` gerekir; Helm chart'ı bunu ayarlar.

`openlog_heartbeat_last_success_timestamp_seconds` ve `openlog_heartbeat_pings_total{result="ok|error|skipped"}` api'nin `/metrics` çıktısındadır.

## openlog'un kendi sorunlarıyla ilgili mesajlar {#messages-about-openlog-s-own-problems}

| Sorun | Ne zaman | Önem |
|---|---|---|
| Bir ClickHouse diski doluyor | uyarı seviyesine, sonra kritik seviyeye gelince ([disk-space.md](/tr/operations/disk-space)) | warning, critical |
| Veri yazılamıyor | yazmalar 2 dakikadır başarısızsa ya da bekleyen veri 5 dakikadır yazılmıyorsa | critical |
| Koruma çalışmıyor | güvenlik kuralları ya da sensör olayları 10 dakikadır değerlendirilmediyse ya da mesajlar 15 dakikadır bekliyorsa | critical |
| Son iyi yedek çok eski | yedek ya da S3'teki kopyası 50 saatten eskiyse | warning |
| Bir yedek haftalık denemede geri yüklenemedi | hemen; deneme 15 gündür yapılamadıysa da | warning |
| Yedeklerin şifrelenmesi işe yaramıyor | özel anahtar sunucuda duruyor ya da `.env` eklenemedi | warning |
| Güvenlik logları S3'e kopyalanmıyor | kopya açık ve 6 saat geride | warning |

Her biri başlayınca bir, bitince bir kez gider. Düzelen ama henüz uyarı seviyesinin altına inmeyen bir disk mesaj göndermez.

**Kime gider.** Tek bir organizasyona, çünkü sorun sunucuya aittir:

1. **Ayarlar → Sunucu** altında seçilen organizasyon;
2. yoksa `OPENLOG_SIGNUP_ENABLED=true` ya da `OPENLOG_SAAS_MODE=true` ile, owner ya da admin'i superadmin olan bir organizasyon. Böylesi yoksa kimseye
   haber verilmez: disklerinizin durumu müşterilerinizi ilgilendirmez;
3. yoksa en eski organizasyon, yani kurulum script'inin oluşturduğu.

O organizasyonun içinde, orada seçtiğiniz kanallara. Hiçbiri seçilmezse yönlendirme kuralları karar verir (kural türü "openlog'un kendisi"); uyan kural yoksa
mesaj açık olan bütün kanallara gider, PagerDuty ve Opsgenie o durumda yalnızca kritik olanları alır. Bütün kuralları kapsayan bir susturma bunları da
bekletir. Kanalı olmayan bir organizasyon, kanalı olana kadar mesaj almaz.

## /readyz ne söyler {#what-readyz-says}

`/readyz` çıktısında `storage_writes` alanı vardır: `ok` ya da ne zamandan beri ve neden veri yazılamadığı. Bu alan `/readyz`'yi **başarısız yapmaz**.
Durum kodunu yük dengeleyiciler, konteyner sağlık kontrolü ve `openlog-updater` okur ve hiçbiri dolu bir diski boşaltamaz: 503, sebebi gösteren konsolu
ve veriyi hâlâ Kafka'ya kabul eden ingest'i devreden çıkarır, her güncellemeyi de geri aldırır. Başarısız olması gereken bir kontrol için, bu durumda da
503 dönen `/readyz?strict=1` adresini kullanın:

```sh
curl -s -o /dev/null -w '%{http_code}\n' 'http://127.0.0.1:9464/readyz?strict=1'
```

## Yedekler {#backups}

Docker Compose'da `openlog-updater` her gün 02:30 UTC'de PostgreSQL veritabanının yedeğini alır ve 7 gün saklar. Bunun için güncelleme olması gerekmez;
konteyner çalıştığı sürece `OPENLOG_UPDATER_MODE=notify` ya da `off` ile de çalışır. Dosyalar `backups/daily-<zaman>-<sürüm>.dump` adını taşır;
güncellemeden önce alınan yedeklerin (`openlog-<zaman>-<sürüm>.dump`) kendi saklama kuralı vardır.

**Ayarlar → Sunucu → Yedekler** altında saati ve saklama süresini değiştirir, son sonucu görür, **Şimdi yedek al** ile hemen bir yedek alırsınız. Başarısız
yedek bir saat sonra yeniden denenir. Diskte son yedeğin iki katı artı 200 MB boş yer yoksa yedek başlatılmaz.

### Sunucunun dışında bir kopya {#a-copy-outside-the-server}

Veritabanıyla aynı diskteki yedek, disk gidince işe yaramaz. **Her yedeği S3 uyumlu depolamaya kopyala** seçeneğini açın:

- adres, ön ekiyle birlikte bucket'tır ve `/` ile biter: `https://s3.eu-central-1.amazonaws.com/my-bucket/openlog/` ya da kendi MinIO'nuz;
- anahtara yalnızca o ön ek için `s3:PutObject` yetkisi yeter. openlog orada okuma ve silme yapmaz; sunucuyu ele geçiren biri bu anahtarla kopyaları
  silemez. Bucket'a süre dolumu kuralı koyun;
- anahtar verilmezse sunucunun AWS rolü kullanılır;
- gizli anahtar şifreli saklanır. Adres ya da erişim anahtarı değişince konsol onu yeniden ister;
- tek bir dosya en çok 5 GB olabilir.

| Değişken | Varsayılan | |
|---|---|---|
| `OPENLOG_BACKUP_ENABLED` | `true` | |
| `OPENLOG_BACKUP_AT` | `02:30` | UTC |
| `OPENLOG_BACKUP_KEEP_DAYS` | `7` | 1–365; en yenisi her zaman kalır |
| `OPENLOG_BACKUP_RECIPIENTS` | – | yedeklerin şifrelendiği açık anahtarlar |
| `OPENLOG_BACKUP_RESTORE_TEST` | `true` | haftalık geri yükleme denemesi |
| `OPENLOG_BACKUP_SECURITY_LOGS` | `false` | güvenlik loglarını da S3'e kopyala |
| `OPENLOG_BACKUP_S3_URL`, `_REGION`, `_ACCESS_KEY_ID`, `_SECRET_ACCESS_KEY` | – | URL ayarlanınca hepsi birlikte kullanılır |

`openlog_backup_last_success_timestamp_seconds`, `openlog_backup_copy_last_success_timestamp_seconds`, `openlog_backup_size_bytes` ve
`openlog_backup_restore_test_last_success_timestamp_seconds` api'nin `/metrics`
çıktısındadır.

### Şifreleme {#encryption}

Yedekte parola özetleri, e-posta adresleri ve veritabanındaki her şey vardır; bir diskte ve bir bucket'ta durur. Şifrelemeyi **Ayarlar → Sunucu → Yedekler →
Şifreleme** altında açın:

1. **Anahtar oluştur**'a basın. Konsol bir özel, bir açık anahtar gösterir. Özel anahtarı parola yöneticisine koyun ya da yazdırın. openlog onu saklamaz ve
   bir daha gösteremez.
2. Özel anahtarı bir kez daha yapıştırarak onaylayın ve kaydedin. Mobil uygulamada anahtarı dosya olarak kaydedip o dosyayı yeniden seçin ya da anahtarı girin. Sunucuya yalnızca açık anahtar gider. O şifreler, çözemez.

`install-server.sh --encrypt-backups` aynısını kurulum sırasında ya da sonradan var olan kurulumda yapar ve anahtarı sonda yazar. Elinizdeki bir anahtar
`--backup-key age1…` ile kullanılır.

- **Özel anahtar olmadan yedekleri kimse açamaz, siz de.** En çok beş açık anahtar girebilirsiniz, örneğin iki kişinin; o zaman her bir özel anahtar bütün
  yedekleri açar.
- Sonraki yedekten başlayarak iki dosya olur: veritabanını taşıyan `daily-….dump.age` ile `.env`'i ve tabloların satır sayılarını taşıyan `daily-….files.age`.
  İkisini birlikte saklayın. Güncellemeden önce alınan yedekler de şifrelenir: `openlog-….dump.age`.
- Önceki şifresiz yedekler süreleri dolana kadar durur ve geri yüklenebilir. Hemen gitmeleri gerekiyorsa elle silin, bucket'takileri de.
- Özel anahtarı sunucudan ve bucket'tan uzak tutun. openlog onu yedeklerin ya da `.env`'in yanındaki bir dosyada görürse bildirir.
- Dosyalar X25519 anahtarlı sıradan [age](https://age-encryption.org) dosyalarıdır. `age` programının her sürümü açar, openlog olmasa da. Birinin onları,
  kuantum bilgisayarlar böyle anahtarları kırana kadar saklamasından çekiniyorsanız bucket'ı da gizli tutun.
- Son güncelleme `openlog-updater`'ı yenilemediyse çalışan updater şifrelemeyi bilmeyecek kadar eski olabilir. Konsol o zaman ayarı reddeder ve nedenini söyler.

### Haftalık geri yükleme denemesi {#the-weekly-restore-test}

Hiç geri yüklenmemiş yedek bir umuttur. `openlog-updater` haftada bir, günlük yedeğin hemen ardından yeni dosyayı geri yükler ve her tabloyu, yedek
alındığı andaki satır sayısıyla karşılaştırır. Sonuç **Ayarlar → Sunucu → Yedekler** altındadır; **Geri yüklemeyi şimdi dene** hemen bir yedek alıp dener.

- Kopya, `openlog-restore-test` adlı ayrı bir PostgreSQL container'ına yüklenir; ağı yoktur, çalışan veritabanının volume'unu görmez. Denemedeki hiçbir şey canlı
  veriye ulaşamaz. Container sonra silinir, hata olsa da.
- En çok yarım işlemci ve 512 MB bellek kullanır, diskte en düşük önceliği ister. Diskte veritabanının bir buçuk katı, dump ve 2 GB daha boş yer yoksa başlamaz.
- Özel anahtarınız gerekmez. Denenecek yedek ikinci bir anahtar için de şifrelenir; o anahtar yalnızca updater'ın belleğindedir ve denemeden sonra unutulur. Yani
  deneme, dosyanın ve içeriğinin sağlam olduğunu kanıtlar. *Sizin* anahtarınızın açtığını ancak deneyerek görürsünüz: yılda bir, bir yedeği kendi
  bilgisayarınızda çözün.
- Deneme başarısız olursa ya da 15 gün boyunca yapılamazsa, openlog'un sorunları bildirilen organizasyon bir mesaj alır ve **Güvenlik**'te bir bulgu
  (`openlog.installation-backup-untested`) açılır. Bir deneme başarılı olunca kapanır.

### Yedekte olmayanlar {#what-is-not-in-a-backup}

- **Log, metrik, trace, profil ve ClickHouse'daki diğer her şey.** Sunucu giderse onlar da gider; [katmanlı depolamayı](/tr/operations/tiered-storage) kendi
  [yedeğiyle](/tr/operations/tiered-storage#backups-and-restore) kullanmıyorsanız ya da bir saldırıdan sonra gereken kısım için aşağıdaki kopyayı açmadıysanız.
- **Yedekler şifreli değilse `.env`.** `OPENLOG_SECRETS_KEY` olmadan yedekteki parolalar (bildirim kanalları, entegrasyonlar) okunamaz; `OPENLOG_KEY_HASH_SECRET` ayarladıysanız
  o olmadan hiçbir agent'ın lisans anahtarı geçerli olmaz. Şifreleme yoksa dosyayı kurulumda ve her değişiklikten sonra parola yöneticinize kopyalayın. Yedeklerin yanına
  koymayın: ikisini birden alan her şeyi almış olur.
- Sunucuya kendinizin koyduğu dosyalar, örneğin sertifikalar ya da `releases/plans.json`.
- S3'te değillerse source map'ler, crash sembolleri ve tamamlanmış veri dışa aktarımları.

### Güvenlik loglarının kopyası {#a-copy-of-the-security-logs}

Sunucuyu yok eden, nasıl girdiğinin izini de yok eder. **Güvenlik loglarını da kopyala** onları 15 dakikada bir yedeklerin S3 hedefine gönderir; böylece en çok yaklaşık 20 dakika
kaybolur:

- journald'dan sshd, sudo, su, logind, cron, kernel, auditd ve hesap araçlarının satırları; `auth.log`, `secure`, `cron`, `kern.log` ve `audit.log` dosyaları;
- güvenlik sensörünün olayları;
- değişen bulgular ve openlog'un denetim kaydı.

Organizasyon ve çeyrek saat başına bir dosya olur: `security-logs/<organizasyon>/<yıl>/<ay>/<gün>/<ssdd>.ndjson.gz`; yedekler şifreliyse sonunda `.age` vardır. Her satır bir JSON
nesnesidir. Okumak içindirler, örneğin `age -d -i key.txt 1415.ndjson.gz.age | zcat | grep sshd`; openlog onları geri yükleyemez. 5 dakikadan geç gelen satırlar içinde olmaz.
Uygulama logları, container'lar ve metrikler kopyalanmaz. Kesintiden sonra en çok 7 gün tamamlanır; 6 saatten fazla geride kalan kopya bildirilir. Bucket'a süre dolumu kuralı
koyun; openlog orada hiçbir şey silmez.

### Geri yükleme {#restore}

Komutlar [upgrading.md §5](/tr/operations/upgrading#_5-backups-and-restore) içinde: boş sunucu için tek komut, aynı sunucuda geri dönmek için adımlar. Anahtarın ve bucket'ın yerini,
sunucuya ihtiyaç duymayan bir yere yazın.

### Kubernetes {#kubernetes}

`openlog-updater` Kubernetes'te yedek almaz, şifrelemez ve geri yükleme denemez. PostgreSQL'i operatörüyle ya da sağlayıcınızla yedekleyin, şifrelemeyi orada yapın (örneğin
bucket'ın sunucu tarafı şifrelemesiyle) ve ara sıra başka bir namespace'e geri yükleyin. Chart'ın Secret'ını da cluster dışında saklayın: `OPENLOG_SECRETS_KEY` oradadır ve o olmadan
kayıtlı parolalar okunamaz. Güvenlik loglarının kopyası çalışır, çünkü onu api yapar: S3 hedefini ve anahtarı **Ayarlar → Sunucu → Yedekler** altında ayarlayın; dosyalar şifrelensin
istiyorsanız bir açık anahtar da girin.

## Kaydı kapatmak {#closing-sign-up}

`OPENLOG_SIGNUP_ENABLED=true` ile sunucuya ulaşan herkes hesap ve organizasyon oluşturabilir. Bir superadmin bunu **Ayarlar → Sunucu → Kayıt olma** altında,
bütün replica'larda aynı anda ve yeniden başlatma olmadan kapatır; yine orada, bir onaydan sonra yeniden açar.

- Konsol, ortamın açtığını kapatabilir. `OPENLOG_SIGNUP_ENABLED=true` olmadan çalışan bir sunucuda kaydı açamaz; bunun için değişkeni ayarlayın.
- Kapalı demek: kayıt endpoint'i reddeder, giriş sayfası kayıt olmayı göstermez. Davetler çalışmaya devam eder; var olan bir organizasyona kişi ekleyen tek
  oturum açma ve SCIM de öyle. Daha önce kayıt olmuş biri e-posta adresini yine doğrulayabilir.
- Var olan hesap ve organizasyonlara dokunulmaz.
- **Burada kapatmak sunucuyu özel bir sunucuya çevirmez.** `OPENLOG_SIGNUP_ENABLED`, "Şimdi güncelle"yi ve bu ayarları kimin kullanabileceğini (yalnızca
  superadmin'ler), sentetik kontrollerin ve tek oturum açmanın özel ağlara ulaşıp ulaşamayacağını ve tarayıcıyı kimin kullanabileceğini de belirler. Bunların
  hepsi değişkeni izlemeye devam eder, çünkü yabancıların oluşturduğu organizasyonlar hâlâ oradadır. Bunun da değişmesini istiyorsanız o organizasyonları
  silin, değişkeni `false` yapın ve konteynerleri yeniden oluşturun.

## Denetim kaydının saklanması {#audit-log-retention}

Denetim kayıtları varsayılan olarak sonsuza kadar saklanır. `OPENLOG_AUDIT_RETENTION_DAYS=365` daha eskilerini günde bir kez, bütün organizasyonlarda siler ve
kaç tane sildiğini yazar (`audit_log.pruned`). Önce bunları ne kadar saklamanız gerektiğine bakın.
