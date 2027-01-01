# 12 — Güvenlik izleme

Durum: **uygulandı** (2027-01-01, D-157). Faz 1–7 uygulandı: D-158 (Telegram), D-159 (değişiklik geçmişi), D-160 (host kimliği), D-161 (bulgular), D-162 (tarayıcı), D-163 (sensör), D-164 (APM ekleri); zafiyet eşleme D-165; DMARC raporları ve çalışan programların kaynağı D-176. Bulgu bağlamı, adres bilgisi, saldırı grubu ve Telegram düğmeleri: D-174. Sunucu ayarlarının denetimi D-172.

## Amaç

openlog bir makinede ne çalıştığını ve hangi paketin açık olduğunu zaten biliyor. Eksik olan üç soru: **ne değişti**, **kim girdi**,
**bu normal mi?** Hedef, bunları ayrı bir üründe değil, aynı agent ailesi, aynı alarm hattı ve aynı ekranlarda cevaplamak.

## İlkeler

1. **Agent yalnız okur.** Sunucudan komut almaz. Süreç öldürme ve ağdan ayırma kapsam dışıdır; adres engelleme yalnız güvenlik duvarında, bir kişinin onayıyla ve sürelidir (D-178).
2. **Ek yetki ayrı bileşende durur.** Infra agent'ın sandbox'ı gevşetilmez (D-148 ile aynı gerekçe).
3. **Susan sensör bulgudur.** Veri gelmeyen host'un açık bulguları "düzeldi" sayılmaz.
4. **Bulgu kimliği değişen sayıya bağlı değildir.** "26 saat önce" ile "27 saat önce" aynı bulgudur.
5. **Kalıcı istisna yoktur.** Her istisnanın gerekçesi, sahibi ve bitiş tarihi olur.
6. **Kuruluma özel kural koda girmez.** Host adı, adres, iş kuralı ve izin listesi veridir; organizasyona aittir.
7. **Her kural kötü bir örnekle test edilir.** Kötü örnekte ateşlenmeyen ya da temiz örnekte ateşlenen kural CI'ı düşürür.

## Bugünkü durum

| Konu | Var olan | Eksik |
|---|---|---|
| Envanter | Paket, port, süreç, systemd, kernel modülü, kullanıcı; saatlik ve değişiklikte (`agents/infra/internal/inventory`) | Snapshot 7 gün saklanır, değişiklik kaydı yok. SUID, cron, sudoers, `authorized_keys` toplanmaz |
| Zafiyet | Dağıtım paketleri için OSV eşlemesi (`internal/vuln`) | KEV, EPSS, "gerçekten çalışıyor mu" bilgisi, zafiyet alarmı (ilk üçü ve kullanılan açıklar için bildirim eklendi) |
| Log | journald ve dosya toplama, `log_match` alarmı | SSH, sudo ve audit kayıtlarını anlayan kural |
| Alarm | Yönlendirme, susturma, incident; Slack, Teams, e-posta, webhook, PagerDuty, Opsgenie | Telegram; bulgu yaşam döngüsü (onay, istisna, düzeltme süresi) |
| Kimlik | Organizasyon başına lisans anahtarı | Host başına kimlik: `host.id` gönderenin beyanıdır |
| AI | Salt okunur MCP sunucusu (D-126), bulgunun AI ile incelenmesi (D-173) | Bulgu ve değişiklik geçmişi araçları (eklendi) |

## Fazlar

Her faz tek başına yayınlanabilir. Faz 1 ve 2 yeni yetki istemez.

### Faz 1 — Telegram kanalı

Normal alarmlar da güvenlik alarmları da aynı kanaldan gider; güvenliğe özel ikinci bir bildirim yolu kurulmaz.

- Yeni kanal türü `telegram`: bot token'ı (şifreli `secrets` alanında) ve `chat_id`. Yalnız gönderir; bot gelen mesajı okumaz. (D-174: kanalda düğmeler
  açılırsa okur; yalnız hesabı bağlı yöneticinin onayını ve iki sorguyu işler.)
- Mesaj düz metindir: host'tan gelen metin saldırgan kontrolünde olabilir, biçimlendirme olarak yorumlanmaz.
- 4096 karakter sınırında kesilir ve kesildiği yazılır. `429` cevabındaki `retry_after` süresine uyulur.
- Güvenlik bulguları mevcut yönlendirme kurallarıyla ayrı bir sohbete ayrılabilir.
- Dokunulan yerler: `internal/alert/notify`, `internal/alert/channels.go`, kanal türü `CHECK` migration'ı, `openapi.yaml`,
  web ve mobil konsol (D-156), Terraform sağlayıcısı, iki dilde doküman.

**Kabul:** test mesajı, açılış, hatırlatma ve kapanış gerçek bir sohbete ulaşır; yanlış token kanalda anlaşılır hata gösterir; token
API cevabında ve logda görünmez.

### Faz 2 — Değişiklik geçmişi ve zafiyet önceliği

- `inventory_changes` tablosu: ardışık iki tam snapshot'ın farkı (`added`, `removed`, `changed`; eski ve yeni değer). 90 gün.
  Yarım snapshot karşılaştırılmaz.
- Host'ta "Değişiklikler" sekmesi ve `inventory_change` alarm türü (kategori, anahtar deseni, host filtresi).
- Paket yöneticisinin yaptığı değişiklik öyle işaretlenir; deploy işareti varsa değişikliğin yanında görünür.
- Zafiyete KEV (sahada istismar ediliyor) ve EPSS (istismar olasılığı) eklenir; beslemeler OSV gibi aynalanabilir.
- Sıralama: istismar ediliyor mu → paket çalışan bir süreçte mi → o süreç dışarı açık bir port dinliyor mu → önem.

**Kabul:** yeni port, kullanıcı ve servis en geç bir snapshot sonra listede ve alarmda; paket güncellemesi tek satırda toplanır.

### Faz 3 — Host kimliği

Durum: **uygulandı** (D-160). Sözleşme: `docs/contracts/host-identity.md`. "Bulgu üretir" kısmı faz 4'ündür: reddedilen ve bekleyen anahtarlar
`host_identity_candidates` ve `host_identity_failures` tablolarında hazırdır.

Bugün lisans anahtarını ele geçiren biri başka bir host adına "her şey normal" verisi gönderebilir. Güvenlik verisi bu hâliyle
kanıt sayılmaz; bu yüzden faz 4 ve 6 buna bağlıdır.

- Agent ilk açılışta Ed25519 anahtarı üretir; özel anahtar makineden çıkmaz.
- Kayıt: host'un ilk anahtarı lisans anahtarıyla kaydolur. Aynı `host.id` için farklı anahtar kabul edilmez ve bulgu üretir; değişim
  yönetici onayı ister.
- İstekler gövde özeti, zaman ve tek kullanımlık rastgele sayıyla (nonce) imzalanır. mTLS seçilmedi: TLS'i çoğu kurulumda öndeki proxy sonlandırır.
- Mod: `off` → `observe` (uyuşmazlık yalnız raporlanır) → `enforce`. Eski agent'lar `observe`'da çalışmaya devam eder.
- Güvenlik verisi imzasız kabul edilmez; dil agent'ları ve üçüncü taraf OTLP bundan etkilenmez.

**Kabul:** çalınmış lisans anahtarıyla başka host adına gönderilen veri `enforce`'ta reddedilir ve bulgu açar; eski istek yeniden
gönderilemez.

### Faz 4 — Bulgular ve log kuralları

- `security_findings` (PostgreSQL): kural, host, konu, önem, ilk ve son görülme, durum (`open`, `acknowledged`, `accepted`,
  `resolved`), sahip, kanıt. Türü ya **olay** (oldu) ya **durum**dur (düzeltilene kadar açık).
- Kurallar veridir (YAML, Sigma uyumlu alt küme). Yerleşik paket: beklenmeyen kaynaktan SSH girişi, başarısız denemelerden sonra
  başarı, parola ile giriş, beklenmeyen sudo, hesap ve yetki değişikliği, journal'ın silinmesi, şüpheli komut kalıpları.
- **Öğrenme süresi:** yeni host'ta giriş kaynakları 7 gün öğrenilir; "ilk kez" bulguları bundan sonra başlar.
- Anlık bildirim yalnız yüksek ve kritik olaylara; kalanı günlük özettir. Açık bulgular tek tek hatırlatılmaz.
- Düzeltme hedefi: kritik 1, yüksek 7, orta 30, düşük 90 gün; organizasyon değiştirebilir.
- Yetki: `security:read` ve `security:write` ayrı izinlerdir, varsayılan olarak yalnız `admin` ve `owner`'da. Bulgu görüntüleme,
  onay ve istisna denetim kaydına yazılır.
- Tarama sonuçları API ile içeri alınır (SARIF; ağ tarayıcıları için ortak bir JSON biçimi). Taramaları faz 5'teki tarayıcı ya da
  reponun CI'ı çalıştırır.
- Süresi geçen ya da hata veren tarama kendisi bulgudur; o taramanın eski bulguları kapanmaz.

**Kabul:** her yerleşik kuralın kötü ve temiz örnek testi vardır; aynı olay iki bulgu açmaz; susan host'un bulgusu kapanmaz.

### Faz 5 — Tarayıcı (`openlog-scanner`)

Zamanlanmış taramaları çalıştıran, isteğe bağlı ayrı container. Hedefler, zamanlama ve sonuçlar openlog ekranından yönetilir.

| Tarama | Nerede çalışır |
|---|---|
| İşletim sistemi paketleri | openlog (`internal/vuln`), zaten var |
| Container image paketleri (Trivy) | `openlog-scanner` |
| Dışa açık web yüzeyi (Nuclei) | `openlog-scanner` |
| Ağ servisleri (OpenVAS) | `openlog-scanner`, ayrı container'daki tarama motoruyla |
| GitHub hesap ve repo denetimi | `openlog-scanner`, salt okunur token |
| Alan adı: DNS ve TLS | openlog sentetik kontrolleri; sertifika kayıtları (CT) ve e-posta kayıtları (SPF, DMARC) eklenir |
| Repo: sır, kaynak kod, bağımlılık, yapılandırma | Reponun CI'ı, günlük ve her push'ta |

**OpenVAS yalnız motoruyla alınır.** Greenbone'un yönetim katmanı (gvmd, onun PostgreSQL'i ve web arayüzü) kurulmaz; bellek ve disk
yükünün çoğu oradaki günlük CVE veritabanı hesaplamasından gelir. Zamanlama, geçmiş, önem ve CVE bilgisi zaten openlog'dadır; motor
(`openvasd`), test beslemesi ve Redis kalır.

- **Prototip önce:** motorun gvmd olmadan tarama başlatıp sonuç verdiği, gerçek bellek ve disk kullanımı ve Greenbone'la aynı hedefte
  bulgu farkı ölçülür. Sonuç kötüyse OpenVAS bırakılır; Nuclei, paket eşleme ve port izleme kalır.
- Aynı makinede çalışacaksa en az 16 GB RAM ve SSD gerekir. CPU ve bellek sınırı vardır; gece, her seferinde tek host taranır.
  Sunucu baskı altındaysa (PSI) tarama başlamaz, süren tarama durdurulur.
- Tarayıcı güvenilmeyen cevapları işler, bu yüzden yalıtılır: Docker soketi, veritabanı ve Kafka erişimi yoktur; host'lara giriş
  anahtarı tutmaz; yalnız bulgu yazabilen bir API anahtarı vardır.
- Varsayılan parola ve kaba kuvvet testleri kapalıdır. Tarayıcının kendi bağlantıları işaretlenir ve saldırı bulgusu üretmez.
- Yalnız organizasyonun kendi host'ları ve doğrulanmış alan adları taranabilir. SaaS'ta kapalıdır.

**Kabul:** haftalık tarama boyunca openlog'un `/readyz`'si 200 kalır; tarama kendi alarmını üretmez; yarım kalan tarama bulgu kapatmaz.

### Faz 6 — Güvenlik sensörü

Yeni, isteğe bağlı bileşen: `openlog-security-agent` (`agents/security`). Ayrı kullanıcı, ayrı systemd birimi, port dinlemez.

- Dosya bütünlüğü: `sshd`, PAM, sudoers, cron, systemd, `authorized_keys` ve SUID listesi. İçerik gönderilmez; özet, sahip ve izin
  gönderilir. `authorized_keys` için yalnız anahtar parmak izi.
- Paketin kendi dosyasıyla birebir aynı olan değişiklik bulgu değildir.
- Süreç ve bağlantı olayları: kernel audit; komut satırı host'ta maskelenir.
- Dış bağlantı izin listesi: 7 gün öğrenir, sonra taslak önerir. Kabuk, yorumlayıcı ve indirme araçları otomatik eklenmez.
- Olay önce diske yazılır, sunucu onaylayınca silinir. Kuyruk taşarsa kaç olayın kaybolduğu bildirilir.
- Kaynak sınırı: < %2 CPU, < 100 MB. Aşılırsa hacmi düşürür ve bunu bulgu olarak söyler.

- Ayar denetimleri (D-172): parolasız veritabanı, SSH, sudo, sırlar, paket bütünlüğü, kernel modülü, container'a yazılan kod, webshell, yedek, yeniden başlayan servis, yem dosya. Durum bulgusudur, düzelince kapanır.

**Kabul:** Debian/Ubuntu'da her yerleşik saldırı senaryosu 60 saniye içinde bulgu açar; ağ kesintisinde olay kaybolmaz.

### Faz 7 — Yalnız bir APM'in yapabilecekleri

- **İstekten saldırıya iz:** şüpheli istek → trace → açılan süreç → dış bağlantı, tek zaman çizelgesinde.
- **Deploy'u bilen tespit:** deploy penceresindeki beklenen değişiklik ile dışındaki değişiklik ayrılır.
- **Uygulama kütüphaneleri:** dil agent'ları yüklü paket listesini bildirir; npm, PyPI, Go ve Composer açıkları eşlenir.
- **İş kuralı alarmı:** kullanıcı kendi değişmezini OQL ya da salt okunur sorgu olarak tanımlar.
- **Özel kontroller (D-175):** satırları gösteren, bulgu açan sorgular ve veritabanı izlemesi; tanımlar organizasyonun verisidir ([sözleşme](../contracts/custom-checks.md)).
- **AI incelemesi:** MCP'ye salt okunur `list_findings`, `host_changes`, `finding_timeline`. Log metni güvenilmeyen veridir; araçlar
  bulguyu kapatamaz.
- **Uyum görünümü:** bulguların CIS ve ISO 27001 teknik maddelerine eşlenmesi.

### Faz 8 — Sunucunun sağlamlığı, inceleme ve özel kontroller

Durum: **yapılıyor** (Ocak 2027). Kararlar D-172 – D-179.

- **Sağlamlık (D-172):** sensör yalnız değişikliği değil, güvensiz durumu da bildirir: parolasız veritabanı, zayıf SSH ve sudo ayarı, değişmiş
  sistem dosyası, webshell, çalışmayan yedek, desteği bitmiş işletim sistemi, okunmaması gereken yem dosya. Düzelince kendi kapanır.
- **AI incelemesi (D-173):** organizasyonun kendi anahtarıyla, varsayılan kapalı. Salt okunur araçlarla bakar; karar yazar, hiçbir şeyi kapatamaz.
- **Anlaşılır bildirim (D-174):** komut, süreç zinciri, oturum ve adres bilgisi; aynı saldırının bulguları tek kayıtta; Telegram'da onay düğmesi.
- **Özel kontroller (D-175):** organizasyon kendi iş kuralını konsolda tanımlar: salt okunur SQL ile "olmaması gereken satırlar", hassas tabloya
  uygulama dışından yazma, yem hesap ve tablo. Kod değişmez, tanım organizasyonun verisidir. Host sahibi kendi yapılandırmasında izin vermeden
  konsoldan gelen SQL çalışmaz.
- **DMARC ve program kökeni (D-176):** alan adı adına kimin e-posta gönderdiği; production'da çalışan programın CI'dan çıkıp çıkmadığı.
- **Adres engelleme (D-178):** bir kişi onaylayınca adres, güvenlik duvarındaki tek bir listeye süreli eklenir. openlog sunucuda işlem yapmaz, duvarın
  kurallarına dokunmaz; onaysız engel yoktur.
- **Keşif (D-179):** agent'ların zaten gördüğü komşu adreslerden ve bağlantılardan, agent'ı olmayan makineler bulunur; ağ taranmaz. İsteyen,
  onay verip tarayıcıya kendi özel ağını da yoklatabilir. Her makine "agent kur", "kurulamaz" ya da "bizim değil" olarak işaretlenir; ağa yeni
  giren makine bulgu olabilir.
- **Hesap, alan adı, image ve dışarıdan görünüş (D-187):** GitHub hesabında ve alan adında son taramadan bu yana yeni olanlar, GitHub'ın kendi uyarıları, container image'larının açıkları ve destek sonu, internetten gerçekten erişilen
  portlar, saldırılarda kullanılan açıkların her tarayıcıda işaretlenmesi ve repolar için hazır CI taraması.
- **Telegram'dan soru (D-177):** hesabını bağlamış kullanıcı AI incelemesine serbest soru sorar; aynı salt okunur araçlar ve günlük sınır.

**Kabul:** temiz bir Ubuntu/Debian kurulumu sağlamlık bulgusu açmaz; özel kontrol sorgusu veritabanına yazamaz; log'a gizlenmiş bir talimat AI
kararını değiştirmez.

## Tehdit modeli

| Tehdit | Önlem |
|---|---|
| Çalınmış lisans anahtarıyla sahte veri | Faz 3: host kimliği |
| Root olan saldırganın sensörü durdurması | Tamamen önlenemez; susma dakikalar içinde alarm olur, önceki kayıtlar sunucudadır |
| openlog'un ele geçirilmesi | Host'larda komut çalıştırılamaz; güncelleme çevrimdışı anahtarla imzalıdır. Açık listesi okunabilir: ayrı yetki ve ağ kısıtı |
| openlog'un durması | Kurulum dışındaki bir servise düzenli ping; ping kesilince o servis kendi kanalından haber verir |
| Host'tan gelen metinle enjeksiyon | Ekranlarda ve Telegram'da düz metin; AI araçları salt okunur |
| Log ve olay seli | Host başına kota; atılan olay sayısı bildirilir |

## Kapsam dışı

- Otomatik engelleme, süreç öldürme, host'u ağdan ayırma. Onaylı ve süreli IP engeli güvenlik duvarında vardır (D-178, `docs/contracts/blocking.md`).
- Kendi zafiyet tarayıcımızı yazmak; hazır tarayıcıların sonucu içeri alınır.
- Windows ve macOS sensörü (faz 6 yalnız Linux).

## Karar bekleyenler

1. Sensörün lisansı: diğer agent'lar gibi Apache-2.0 mı?
2. Yerleşik kurallar açık repoda mı, ayrı imzalı bir kural paketinde mi? Öneri: genel kurallar açık, organizasyona özel olanlar veritabanında.
3. OpenVAS prototipinin sonucu: motor alınacak mı, bırakılacak mı?
4. SaaS'ta güvenlik verisinin saklama süresi ve plan sınırı.
