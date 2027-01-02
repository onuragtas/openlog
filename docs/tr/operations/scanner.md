# Güvenlik tarayıcısı {#security-scanner}

`openlog-scanner`; host'larını, alan adlarını, container image'larını ve GitHub hesaplarını bir takvime göre tarayan ve bulduklarını
[güvenlik bulgusuna](/tr/contracts/security) çeviren isteğe bağlı bir container'dır. Varsayılan olarak kapalıdır. Nasıl karar verdiği ve neyi reddettiği [contracts/scanner.md](/tr/contracts/scanner) sayfasındadır.

Önce bunu oku: **testler, taradıkları makinelerde komut çalıştırabilir.** Bir açığı kanıtlamak için test onu kullanır. Yalnızca taramaya yetkili olduğun şeyleri tara ve ilk taramayı yoğun bir güne denk getirme.

## 1. Kurulum {#_1-install}

**Bu kurulum başkalarına da açıksa** (herkese açık kayıt ya da SaaS modu), tarayıcı sayfası önce taramanın açık olmadığını söyler. Bir operatör (`OPENLOG_SUPERADMIN_EMAILS`) bir kez **Operatör → organizasyonunuz → Taramaya izin ver** der.

1. Konsolda **Güvenlik → Tarayıcı**'yı aç ve **Tarayıcı kur**'a bas. Bunu admin ve owner'lar yapabilir. Mobil uygulamada **Güvenlik → Ayarlar → Zafiyet tarayıcı** altındadır ve komut oradan paylaşılabilir; uygulama parolanı sorar. Hedefler web tarayıcısında eklenir.
2. Nerede çalışacağını seç ve komutu kopyala. Şuna benzer:

   ```sh
   curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh -s -- --scanner-code ole_...
   ```

3. Komutu o makinede root olarak çalıştır. Tarayıcı bağlanır bağlanmaz sayfada görünür.
4. Aynı sayfada taramanın ne yaptığını oku, onayla, zaman penceresini seç ve kaydet. Sonra hedefleri ekle. Alan adı, kanıt olarak yayınlanacak kaydı gösterir.

**Şimdi tara** zaman penceresini beklemez. Host'ları yalnızca OpenVAS tarar: [OpenVAS kurulana](#_2-openvas) kadar hedefin yanında taramanın başlayamayacağı yazar.

Kod bir kez ve 30 dakika boyunca çalışır. Tarayıcı onu kendi API anahtarıyla değiştirir ve anahtarı `scanner-state` adlı Docker volume'unda tutar; anahtarı kimse görmez ve kurulumun hiçbir dosyasında durmaz.
Yeni bir kod oluşturmak, kullanılmamış olanı geçersiz kılar.

**openlog'un çalıştığı makinede** komut `/opt/openlog-server` altındaki kurulumu kullanır; başka yerdeyse `--dir` ekle. `.env`'de yalnızca tarayıcının ayarlarını ve yalnızca tarayıcının container'ını değiştirir.

**Başka bir makinede** çalışacaksa bunu konsolda seç; komuta `--api-url https://apm.resoft.org` eklenir. Orada Docker gerekir ve dosyalar `/opt/openlog-scanner`'a yazılır. Host'larına openlog'un makinesinden ulaşılamıyorsa bunu kullan.
Tarayıcının openlog'a başka bir bağlantısı gerekmez. `https://` adresi ver: anahtarı ve GitHub token'ı ağdan geçer.

**Komutu istediğin zaman yeniden çalıştır:** kurulu bir tarayıcı olduğu gibi kalır ve kod kullanılmaz. Tarayıcıyı elle güncellemek için kod yerine `--scanner` ile çalıştır.

**Güncellemeler.** openlog kendini güncellerken (`openlog-updater`) aynı Compose kurulumundaki tarayıcı da aynı sürüme getirilir. Çalışan openlog'dan eski kalmış bir tarayıcı, `OPENLOG_UPDATER_MODE` `auto` ise bir sonraki kontrolde, bakım penceresi içinde yetişir;
`notify` ise bir sonraki güncellemeyi bekler. Süren tarama yarıda kesilir. Yeni tarayıcı başlamazsa eskisi geri gelir ve openlog'un güncellemesi yine geçerlidir. Durdurulmuş ya da kendi image'ını kullanan tarayıcıya ve OpenVAS container'larına dokunulmaz.
Başka bir makinedeki tarayıcıyı hiçbir şey güncellemez: komutu orada `--scanner` ve `--api-url` ile çalıştır.

### Ayarlar {#settings}

Aynı sayfadaki **Tarayıcı ne yapsın** bölümü hangi taramaların çalışacağını, Nuclei'nin hızını, sertifikaların nerede aranacağını ve GitHub token'ını (§5) belirler. Tarayıcılar değişikliği bir dakika içinde ya da süren taramadan sonra uygular.
Tarayıcının ortamındaki bir değişken sayfadan önce gelir ve sayfa bunu söyler.

### Kaldırma {#remove}

Tarayıcının yanındaki **Kaldır** onun anahtarını iptal eder. Tarayıcı hemen durur, bunu loguna yazar ve bir daha sormaz. Sonra container'ı sil:

```sh
cd /opt/openlog-server
docker compose -p openlog --profile scanner rm -sf openlog-scanner
```

OpenVAS da varsa `--profile openvas` ile `openvasd openvas-redis` servislerini ekle. Başka bir makinede: `cd /opt/openlog-scanner && docker compose down -v`.

### Kubernetes {#kubernetes}

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set scanner.enabled=true --set scanner.enrollCode=ole_...
```

Kodu, konsolun gösterdiği komuttan al. Anahtar 10 MiB'lık bir PersistentVolume'da durur; yeni bir pod da onu bulur. Pod'a hiçbir şey bağlanamaz (NetworkPolicy). `scanner.nodeSelector` ile host'larına ulaşan bir node seç.
Bu, chart render edilerek kontrol edildi; cluster üzerinde denenmedi.

### Kendi API anahtarınla {#with-an-api-key-of-your-own}

Kod yerine **Ayarlar → API anahtarları** altında **Tarayıcı** rolünde bir anahtar oluşturup tarayıcıya kendin verebilirsin; örneğin yapılandırması bir secret deposundan geliyorsa. Böyle bir anahtar koddan önce gelir.
Konsoldaki her ayarı alır, GitHub token'ını almaz; çünkü openlog anahtarın başka kimde olduğunu bilemez.

```sh
echo "OPENLOG_SCANNER_API_KEY=ola_..." >> .env
docker compose --profile scanner up -d --build openlog-scanner
```

Başka bir makinede `OPENLOG_SCANNER_API_URL=https://apm.resoft.org` da tanımla. Kubernetes'te: `--set scanner.apiKey=ola_...` ya da `scanner.existingSecret.name`.

## 2. OpenVAS {#_2-openvas}

Host'ların ağ servisleri OpenVAS ile taranır. OpenVAS, tarayıcının yanında Greenbone'un kendi container'ları olarak çalışır: tarama motoru, beslemesi ve bir Redis. Greenbone'un yönetim katmanı (gvmd, onun PostgreSQL'i ve web arayüzü) gerekmez.

Komutu kopyalamadan önce **Ağ servislerini de OpenVAS ile tara**'yı işaretle ya da kurulu tarayıcıya sonradan ekle:

```sh
curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh -s -- --openvas
```

Motorun istediği iki anahtarı kendisi üretir ve yaklaşık 5 GB indirir. Önce makinenin belleğine bakar: openlog'un yanında 16 GB'tan, başka bir makinede 8 GB'tan azsa hiçbir şeyi değiştirmez ve bunu söyler. `--ignore-memory` yine de başlatır.

Elle:

```sh
echo "OPENLOG_SCANNER_OPENVAS_URL=http://openvasd:3000" >> .env
echo "OPENLOG_SCANNER_OPENVAS_API_KEY=$(openssl rand -hex 32)" >> .env
echo "OPENLOG_OPENVAS_STORAGE_KEY=$(openssl rand -hex 32)" >> .env
docker compose --profile scanner --profile openvas up -d
```

Kubernetes'te: `--set scanner.openvas.enabled=true`. Motor `NET_RAW` ve `NET_ADMIN` yetkilerini ister; `restricted` politikalı bir namespace bunları reddeder.

İlk açılış beslemeyi yaklaşık bir dakikada yükler; o zamana kadar tarayıcı sayfası OpenVAS'ın hazır olmadığını söyler. Kurulduktan sonra **Tarayıcı ne yapsın** bölümü, container'lara dokunmadan taramalarını kapatıp açar.

**Başka herkesten uzak tut.** Motorun API'sine ulaşan, motorun ulaştığı her şeyi tarayabilir. Compose ona yalnızca `openlog-scanner`'ın paylaştığı bir ağ verir, Helm onu pod'un loopback arayüzüne koyar. 3000 portunu dışarı açma.

**Daha yeni besleme.** Image'lar digest ile sabitlenmiştir ve testler onlar kadar eskidir. Greenbone beslemeyi her gün yeniden üretir ve eski image'ların hepsini saklamaz; sabitlenen image artık bulunmayabilir. Kurulum scripti o zaman en yenisini alır ve `.env`'e yazar.
Elle kurulumda ve Kubernetes'te (`scanner.openvas.images.feed` ve `.notus`) bunu kendin ayarla. En yeni beslemeyi kullanmak için etiketleri `.env`'e yaz ve volume'lara yeniden yükle:

```sh
echo "OPENLOG_OPENVAS_FEED_IMAGE=registry.community.greenbone.net/community/vulnerability-tests:latest" >> .env
echo "OPENLOG_OPENVAS_NOTUS_IMAGE=registry.community.greenbone.net/community/notus-data:latest" >> .env
docker compose --profile openvas pull openvas-feed openvas-notus
docker compose --profile openvas up -d --force-recreate openvas-feed openvas-notus openvasd
```

Bulgular besleme değişse de kimliklerini korur. Motor ve besleme o zaman farklı sürümlerden gelir; bu birleşim denenmedi.

## 3. Ne kadar kaynak ister {#_3-what-it-needs}

arm64 üzerinde, geçici hedeflerle, 2027-01-01 tarihinde ölçüldü:

| | Bellek | Disk | Süre |
|---|---|---|---|
| Bekleyen `openlog-scanner` | 15 MiB | image 0,5 GB | |
| Nuclei, bir web sunucusu | en çok 1,0 GiB | | saniyede 30 istekle bir port için 5 dk, yaklaşık 8 300 istek |
| Trivy, bir image | yukarıdakinin yanında küçük | zafiyet veritabanı için 2,0 GB | veritabanı yüklendikten sonra saniyeler (her gün yeniden yüklenir) |
| OpenVAS motoru | beklerken 75–130 MiB, beslemeyi yüklerken 0,7 GiB; dosya önbelleğiyle en çok 1,4 GiB | 1,3 GB volume, 4,9 GB image | tek servisli bir host için 25 sn ile 2 dk arası, bütün TCP portları |
| Redis'i | 400–450 MiB | | |

Compose'daki sınırlar: tarayıcı 1,5 CPU ve 2 GB, motor 2 CPU ve 3 GB, Redis 1 CPU ve 1 GB. OpenVAS olmadan 2 GB boş bellek yeter. **OpenVAS, openlog'un çalıştığı makinede olacaksa en az 16 GB ve SSD planla.**

Denenmeyenler: amd64'te çalıştırma, döner disk, çok servisli host'lar.

### Baskı {#pressure}

Makine kendi kaynaklarını beklerken tarayıcı başlamaz, çalışıyorsa durur. `/proc/pressure`'ı okur; bunun için PSI destekli bir çekirdek gerekir (Linux 4.20 ve üstü; RHEL ve türevlerinde `psi=1` çekirdek parametresini ekle).
Yoksa tarayıcı sayfası bunu söyler ve hiçbir şey taranmaz. `OPENLOG_SCANNER_PRESSURE_REQUIRED=false` yine de tarar, ama makineyi izleyen bir şey olmaz; zaman penceresi ve container sınırları geçerli kalır. Sınırlar: [config.md](/tr/contracts/config). Bu sınırlar taramanın ne zaman başlayabileceğini söyler. Süren bir tarama %90 işlemci ve %60 disk baskısının üstünde durur; sınırın daha yüksekse onun üstünde.

Yalnızca çalıştığı makineyi görür. openlog başka yerde çalışıyorsa openlog'un yükü onu durdurmaz.

## 4. Host'larını hazırla {#_4-prepare-your-hosts}

- **Tarayıcının adresleri.** Host'larının tarayıcıyı gördüğü adresleri **Güvenlik → Tarayıcı** altında gir: Compose'da Docker host'unun, Kubernetes'te node'un adresi. Docker host'unun kendisi bunun yerine container'ın adresini görür (`openvasd` üzerinde `docker inspect`); container yeniden oluşturulunca değişebilir. Yoksa kendi log kuralların taramayı bildirebilir. Başarılı girişler her zaman bildirilir.
- **OpenSSH 9.8 ve üstü**, oturum açmadan sık bağlanan bir adresi geri çevirir. Tarama o zaman yarım kalır. Tarayıcıyı `sshd_config`'de muaf tut:

  ```
  PerSourcePenaltyExemptList 10.0.0.5
  ```

- **fail2ban** ve benzerleri aynı istisnayı ister.
- **Güvenlik duvarları.** Tarayıcının gözünden hiç açık portu olmayan host, temiz değil başarısız bir taramadır.

## 5. GitHub {#_5-github}

Hesap için bütün repolara erişen bir [fine-grained token](https://github.com/settings/personal-access-tokens) oluştur ve şu **salt okunur** izinleri ver. Her biri bir işe yarar; olmayanın kontrolleri bir şey söylemez:

| İzin | Ne için |
|---|---|
| Repo: *Administration* | branch koruması, deploy key'ler, workflow yetkileri, alışılmadık klonlar |
| Repo: *Contents*, *Pull requests*, *Metadata* | incelenmeden değişen workflow dosyaları, sürümler, katılımcılar |
| Repo: *Webhooks*, *Attestations* | webhook'lar, imzalı sürümler |
| Repo: *Dependabot alerts*, *Code scanning alerts*, *Secret scanning alerts* | GitHub'ın kendi uyarıları. Sırrın kendisi hiçbir zaman okunmaz |
| Hesap: *Email addresses* | hesaba eklenen yeni adres |
| Organizasyon: *Administration*, *Members*, *Webhooks*, sahibi tarafından | her üyenin iki adımlı girişi, uygulamalar, yeni üyeler |

Token'ı **Güvenlik → Tarayıcı** altında gir. openlog onu `OPENLOG_SECRETS_KEY` ile şifreleyip saklar, yalnızca organizasyonunun kodla kurulmuş tarayıcılarına verir ve bir daha kimseye göstermez.
Token tek bir adres içindir: GitHub API'sinin adresini değiştiren, token'ı yeniden girmek zorundadır. openlog'da hiç durmasın istersen tarayıcıya `OPENLOG_SCANNER_GITHUB_TOKEN` olarak ver. Yazabilen klasik token'lar reddedilir.

**Eksik olan bir kez söylenir:** *The GitHub token may not read everything that is checked* bulgusu eksik izinlerin hepsini adıyla yazar. Bir kontrolü istemiyorsan o bulguyu kabul et. GitHub, **kendi hesabında** iki adımlı giriş olup olmadığını yalnızca `read:user` kapsamlı klasik token'a gösterir; o token da gizli repoları görmez. Fine-grained token ile bulgu bir not olarak kalır; o tek ayarı kendin kontrol et.

Tarayıcı, zaman penceresi ne olursa olsun **6 saatte bir** yeniden bakar ve yeni olanı bildirir: anahtarlar, e-posta adresleri, uygulamalar, katılımcılar, deploy key'ler, webhook'lar, herkese açılan ya da yok olan repo, incelenmeden değişen workflow. İlk tarama temeldir ve bunların hiçbirini bildirmez; bu yüzden hesaba bir kez kendin bak.
Nasıl çalıştığı [contracts/scanner.md](/tr/contracts/scanner#_4-4-what-is-new-since-the-last-scan) sayfasındadır.

Testler gerçek bir hesaba karşı değil, taklit bir API'ye karşı denendi. İlk sonuçlara bunu bilerek bak.

## 6. Alan adları {#_6-domains}

Alan adının kayıtları 6 saatte bir, sistemin DNS'i üzerinden okunur: SPF, DMARC, DKIM ve isim ya da posta sunucularının değişip değişmediği.

Tarayıcı günde bir kez sertifika kayıtlarına da bakar ve alan adına benzeyen adları arar. Sertifikalar [crt.sh](https://crt.sh)'ten gelir; crt.sh böylece alan adlarını öğrenir. **Alan adlarının sertifikalarına bak** seçeneğini kapatmak bunu dışarıda bırakır. crt.sh sık sık meşguldür. O zaman tarama onsuz sürer ve ancak üç gün sonra bir bulgu bunu söyler.

Şunlar için bulgu açılır:

- daha önce hiçbir sertifikada olmayan bir ada ya da beklemediğin bir otoriteden kesilen sertifika;
- artık olmayan bir yere giden ve başkasının üstüne alabileceği bir ad;
- birinin kaydettiği ya da e-posta almaya başlayan benzer bir ad. Böyle en çok 400 ad, tarayıcının çalıştığı makinenin DNS'inde aranır. Kendi aldığın adları hedef olarak ekle; dışarıda kalırlar.

Alan adının adreslerine bir de DNS sorusu gider. Başka alan adlarını herkes için arayan sunucu bulgudur (yüksek): saldırganlar onunla başkalarını trafiğe boğar. DNS sunucunu denetlemek için adını, örneğin `ns1.example.com`, hedef olarak ekle. Her alan adında bu bulgu varsa DNS sorularını onların yerine router'ın ya da sağlayıcın cevaplıyordur.

**Web sitesine** gece, Nuclei'den önce bakılır: cevaplarını başka her siteye okutuyor mu (CORS), oturum cookie'leri korunuyor mu, HTTP HTTPS'e götürüyor mu, TLS 1.0 ya da 1.1'i hâlâ kabul ediyor mu ve hangi koruyucu header'lar eksik. Yalnızca açılış sayfası, oturum açmadan okunur; girişten sonra gelen cookie'ler görülmez.

Yenilikler için ilk taramada var olanlar temeldir. Alan adının Nuclei taramaları yine gece ve hedefte yazan sıklıkta çalışır.

## 7. Bir ağda kimler var {#_7-who-is-on-a-network}

Agent'ı olmayan makineleri bulmak için **Özel ağ** türünde bir hedef ekleyin: sunucularınızdan birinin içinde olduğu, en çok /22 büyüklüğünde özel bir ağ. Tarayıcı her adrese birkaç bağlantı açar ve açık aramaz. Saniyede 30 istekle bir /22 yaklaşık 8 dakika sürer.
Sonuç bulguların arasında değil, **Envanter → Agent'ı olmayan makineler** altındadır. Agent'ı olan sunuculara dokunulmaz.

Sunucularınız zaten tanıdıkları makineleri bu olmadan da bildirir; önce orada eksik olup olmadığına bakın. Tarayıcı ile ağ arasındaki firewall makineleri gizler; her adres adına cevap veren bir firewall taramayı kısmi yapar. Container'da çalışan tarayıcı donanım adreslerini göremez; hiçbir sunucunun da görmediği
bir makine bu yüzden yalnız adresiyle bilinir. Ayrıntı: [contracts/discovery.md](/tr/contracts/discovery).

## 8. Bir şey ters gittiğinde {#_8-when-something-is-wrong}

| Gördüğün | Nedeni |
|---|---|
| Komut, kodun kullanıldığını, eskidiğini ya da bilinmediğini söylüyor | konsolda yeni bir kod oluştur. Kodu sen kullanmadıysan, kullanan tarayıcıyı kaldır |
| Komut openlog'a ulaşamıyor | `--api-url`'deki adrese hem o makineden hem container'larından ulaşılabilmeli |
| Tarayıcının logu, anahtarı olmadığını ya da anahtarının artık kabul edilmediğini söylüyor | volume'u silinmiş ya da tarayıcı kaldırılmış: yeni bir kod oluştur ve komutu çalıştır. Konsoldaki eski kaydı kaldır |
| Ses yok | container çalışmıyor: `docker compose -p openlog --profile scanner logs openlog-scanner` |
| Anahtarı iptal edildi | anahtarı Ayarlar → API anahtarları altında iptal edilmiş. Tarayıcıyı kaldır ve yeniden kur |
| Sayfadaki bir ayar işe yaramıyor | tarayıcı onu ortam değişkeninden alıyor; sayfa hangisi olduğunu söyler |
| Bekliyor | makine baskı altında ya da baskısı bilinmiyor (§3). install-server.sh ile kurulmuş bir makinede değiştirdiğin sınırı `.env`'e yaz ve komutu `--scanner` ile çalıştır |
| Bir hedef hiç taranmıyor | pencere bütün hedeflere yetmiyor, alan adı kanıtlanmadı ya da hiçbir tarayıcıda o motor hazır değil |
| "the host does not have this address" | host bir gündür envanter göndermedi ya da adresi değişti. Yeni adresiyle yeniden ekle |
| "another host reports the same one" | iki host aynı adresi bildiriyor, örneğin aralarında gezen sanal bir adres |
| Nuclei şablonlarının sürümü yanında not var | en yeni şablonlar alınamadı, öncekiler kullanılıyor. Tarayıcı bunun için `github.com` ve `codeload.github.com` adreslerine ulaşmalıdır; istersen **Tarayıcı ne yapsın** altından kapat |
| Tekrar tekrar yarım | nedeni çalışmanın yanındadır; bir çalışma tam olana kadar o hedefin bulguları kapanmaz |

Her şeyi durdurmak için taramayı konsoldan kapat ya da container'ı durdur: süren tarama elindekini gönderir ve yarım sayılır. Tarayıcısı olmayan bir sürüme dönmeden önce onu konsoldan kaldır.
