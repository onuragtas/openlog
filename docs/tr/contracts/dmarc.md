# Sözleşme: DMARC raporları (D-176)

E-posta alıcıları, DMARC kaydında `rua=` ile isteyen her alan adı için her gün bir rapor gönderir: o alan adı adına hangi adresler kaç e-posta gönderdi, SPF ve DKIM geçti mi.
openlog bu toplu raporları (RFC 7489, ek C) okur ve bir organizasyonun alan adları adına kimlerin gönderdiğini söyler. Kurulumu [rehberdedir](/tr/guide/dmarc).

Bu dosya `internal/dmarc` paketi, `internal/security/dmarc*.go` dosyaları, `security_dmarc_*` tabloları (`0144_security_dmarc.sql`) ve `/api/v1/security/dmarc` altındaki API için bağlayıcıdır.

## 1. Hangi raporlar kullanılır {#_1-which-reports-are-used}

Yalnızca organizasyonun tarayıcı için **doğruladığı** alan adlarının ([scanner.md](/tr/contracts/scanner) §3) ve onların altındakilerin raporları. Başkalarıyla ilgili raporlar sayılır, alan adları yazılır (ilk 10'u) ve içlerinden hiçbir şey saklanmaz.
Doğrulama kaybolursa alan adı artık gösterilmez, bulguları olduğu gibi kalır.

- Aynı rapor bir kez sayılır: alan adı, raporlayan ve rapor kimliği birlikte benzersizdir.
- Raporlar bitişlerinden sonra 30 gün tutulur. Daha eskiler ve bitişi bir günden fazla ileride olanlar alınmaz.
- Organizasyon başına en fazla 300 000 satır; sığmayan `full` olarak sayılır.

**Rapor bir beyandır.** Posta kutusuna e-posta gönderebilen herkes uydurma bir rapor da gönderebilir. Başka e-posta gelmeyen bir kutu kullanın ve DMARC politikasını değiştirmeden önce sayfaya bakın.

## 2. Üç yol {#_2-three-ways-in}

| Yol | Ayrıntı |
|---|---|
| Posta kutusu | Yalnızca 993 portunda TLS içinde IMAP; STARTTLS ya da başka port yoktur. TLS 1.2 ve üstü, sistemin güvendiği bir sertifikayla |
| Yükleme | konsolun sayfası: web'de tek dosya |
| API | gövdesi dosya olan `POST /api/v1/security/dmarc/reports`; `findings_writer` rolünde bir API anahtarı yeter |

**Posta kutusu değişmez.** `EXAMINE` ile açılır, e-postalar `BODY.PEEK[]` ile okunur: hiçbir şey işaretlenmez, taşınmaz, silinmez.

- `openlog-alert` kutuyu saatte bir, aynı anda tek pod'la okur (veritabanında lease). Bir çalışma en fazla 200 e-posta, 64 MiB ve 80 saniye sürer; daha fazlası varsa sonraki çalışma hemen başlar.
- Kalınan yer, klasörün `UIDVALIDITY` değeri ve son UID'dir. Klasör yeniden oluşturulmuşsa okuma baştan başlar; zaten bilinenler iki kez sayılmaz. `from_start` ile `POST /dmarc/read` aynısını yapar; alan adı doğrulanmadan önce gelmiş raporlar içindir.
- Parola `OPENLOG_SECRETS_KEY` ile şifrelenir; organizasyona, kullanıcıya ve sunucuya bağlıdır, hiçbir zaman gösterilmez. Başka bir kullanıcı ya da sunucu için yeniden girilmesi gerekir; böylece kimse kayıtlı parolayı kendi makinesine göndertemez. Kullanıldığında yeni anahtara geçer.
- Sunucunun adı bağlanırken çözülür ve kontrol edilir. Private adreslere, operatör [sentetik kontrollerin](/tr/contracts/config) onlara erişmesine izin veriyorsa (`OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS`) ve `OPENLOG_ALERT_BLOCK_PRIVATE_DESTINATIONS` kapalıysa bağlanılır. Loopback, link-local ve bulut metadata adreslerine hiçbir zaman bağlanılmaz.

**Yabancıların gönderdiklerine sınırlar.** Bir e-posta ya da dosya en fazla 16 MiB'dır; raporları toplam en fazla 32 MiB'a, 1 MiB üstünde de boyutlarının en fazla 200 katına açılır. Dosya başına 10 rapor, rapor başına 20 000 kayıt, e-posta başına 50 parça ve 5 seviye. Belge türü bildirimi olan XML reddedilir, yani entity yoktur. Bir rapor en fazla 8 günü kapsar.

## 3. Raporlardan ne çıkar {#_3-what-follows-from-them}

Bir e-posta, alıcının değerlendirmesine göre `From` alanındaki alan adı için SPF ya da DKIM geçtiyse DMARC'tan geçer.

| Kural | Önem | Ne zaman |
|---|---|---|
| `openlog.dmarc-unauthorized-source` | yüksek | bir adres 7 günde `min_messages`'tan (varsayılan 10) fazla geçemeyen e-posta gönderdi ve 30 günde hiçbiri geçmedi. Adres başına bir bulgu |
| `openlog.dmarc-ready-for-reject` | düşük | politika `none` ya da `quarantine`, son 14 günün en az 10'unda rapor var ve meşru göndericilerin bütün e-postaları geçti. 30 günde en az bir kez geçen ya da izin verilen gönderici meşrudur |
| `openlog.dmarc-mailbox-unreadable` | düşük | posta kutusu art arda en az iki kez okunamadı |

Bunlar durum bulgusudur ([security.md](/tr/contracts/security) §2) ve kendiliğinden kapanır. **Son 3 günde raporu olmayan alan adı için hiçbir şey açılmaz ve kapanmaz**: sessizlik bir şey göstermez.

Sahte gönderim dalgalarında olduğu gibi bir alan adının 20'den fazla adresi bulgu olacaksa 20'si olur, kalanlar için bir bulgu daha açılır. Zaten açık olanlar yerini korur; böylece bulgular günün sıralamasıyla değişmez.

**İzin verilen göndericiler**, alan adı başına adres ya da ağlardır (en geniş /16, IPv6 için /32): SPF'yi ve çoğu zaman DKIM'i bozan yönlendiriciler ve e-posta listeleri. Hiç bildirilmezler; geçemedikleri sürece de daha sıkı politika önerilmez, çünkü o politika onların e-postalarını durdururdu.

Adreslerin adı ve sahibi [openlog'un adresler hakkında öğrendiklerinden](/tr/contracts/security#_13-addresses) gelir; sayfa her açıldığında birkaç yenisine bakılır.

## 4. API {#_4-api}

Yetkiler [bulgularınkidir](/tr/contracts/security#3-permissions); `POST /dmarc/reports` için `security.reports.ingest` gerekir (admin, owner ve `findings_writer` anahtar rolü). Denetim kaydı: `security.dmarc.settings.update`, `.read`, `.upload`, `.source.allow`, `.source.delete`.

| Endpoint | Ne |
|---|---|
| `GET /security/dmarc` | posta kutusu, son okumanın sonucu ve alan adları |
| `PUT /security/dmarc/settings` | posta kutusu ve sınır |
| `POST /security/dmarc/read` | şimdi ya da baştan oku |
| `POST /security/dmarc/reports` | bir rapor dosyası |
| `GET /security/dmarc/domains/{domain}` | bir alan adının göndericileri (en fazla 200) ve izin verilenler |
| `POST /security/dmarc/domains/{domain}/allowed`, `DELETE /security/dmarc/allowed/{id}` | izin verilen göndericiler |

Metrik: sonuca göre `openlog_security_dmarc_runs_total`.

## 5. Ne test edildi {#_5-what-was-tested}

Birim testleri §2'deki sınırları, entegrasyon testleri raporların ve bulguların yaşamını PostgreSQL ve posta kutusunu değiştirebilecek her komutu reddeden küçük bir IMAP sunucusuyla sınar. Elle, container'daki bir Dovecot 2.4 kutusu okundu; e-postaları
sonrasında hâlâ okunmamıştı. **Test edilmedi:** büyük sağlayıcıların posta kutuları ve gerçek alıcılardan gelen raporlar.

Yapılmadı: adli raporlar (`ruf=`), TLS raporları, IMAP için OAuth.
