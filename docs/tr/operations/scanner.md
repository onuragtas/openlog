# Güvenlik tarayıcısı {#security-scanner}

`openlog-scanner`; host'larını, alan adlarını, container image'larını ve GitHub hesaplarını bir takvime göre tarayan ve bulduklarını
[güvenlik bulgusuna](/tr/contracts/security) çeviren isteğe bağlı bir container'dır. Varsayılan olarak kapalıdır. Nasıl karar verdiği ve neyi reddettiği [contracts/scanner.md](/tr/contracts/scanner) sayfasındadır.

Önce bunu oku: **testler, taradıkları makinelerde komut çalıştırabilir.** Bir açığı kanıtlamak için test onu kullanır. Yalnızca taramaya yetkili olduğun şeyleri tara ve ilk taramayı yoğun bir güne denk getirme.

## 1. Kurulum (Docker Compose) {#_1-install-docker-compose}

1. Konsolda **Ayarlar → API anahtarları**'nı aç ve **Zafiyet tarayıcı** rolünde bir anahtar oluştur.
2. Anahtarı `.env`'e koy ve container'ı başlat:

   ```sh
   echo "OPENLOG_SCANNER_API_KEY=ola_..." >> .env
   docker compose --profile scanner up -d --build openlog-scanner
   ```

3. **Güvenlik → Tarayıcı**'yı aç. Tarayıcı bir dakika içinde listelenir. Metni oku, onayla, zaman penceresini seç ve kaydet.
4. Hedefleri orada ekle. Alan adı, kanıt olarak yayınlanacak kaydı gösterir.

**Şimdi tara** zaman penceresini beklemez.

Tarayıcı başka bir makinede çalışabilir; host'lara openlog'un makinesinden ulaşılamıyorsa orada çalışmalıdır. Orada `OPENLOG_SCANNER_API_URL=https://apm.resoft.org` tanımla; openlog'a başka bir bağlantısı gerekmez.

### Kubernetes {#kubernetes}

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set scanner.enabled=true --set scanner.apiKey=ola_...
```

Pod'a hiçbir şey bağlanamaz (NetworkPolicy). `scanner.nodeSelector` ile host'larına ulaşan bir node seç.

## 2. OpenVAS {#_2-openvas}

Host'ların ağ servisleri OpenVAS ile taranır. OpenVAS, tarayıcının yanında Greenbone'un kendi container'ları olarak çalışır: tarama motoru, beslemesi ve bir Redis. Greenbone'un yönetim katmanı (gvmd, onun PostgreSQL'i ve web arayüzü) gerekmez.

```sh
echo "OPENLOG_SCANNER_OPENVAS_URL=http://openvasd:3000" >> .env
echo "OPENLOG_SCANNER_OPENVAS_API_KEY=$(openssl rand -hex 32)" >> .env
echo "OPENLOG_OPENVAS_STORAGE_KEY=$(openssl rand -hex 32)" >> .env
docker compose --profile scanner --profile openvas up -d
```

Kubernetes'te: `--set scanner.openvas.enabled=true`. Motor `NET_RAW` ve `NET_ADMIN` yetkilerini ister; `restricted` politikalı bir namespace bunları reddeder.

İlk açılış beslemeyi yaklaşık bir dakikada yükler; o zamana kadar tarayıcı sayfası OpenVAS'ın hazır olmadığını söyler.

**Başka herkesten uzak tut.** Motorun API'sine ulaşan, motorun ulaştığı her şeyi tarayabilir. Compose ona yalnızca `openlog-scanner`'ın paylaştığı bir ağ verir, Helm onu pod'un loopback arayüzüne koyar. 3000 portunu dışarı açma.

**Daha yeni besleme.** Image'lar digest ile sabitlenmiştir ve testler onlar kadar eskidir. En yeni beslemeyi kullanmak için etiketleri `.env`'e yaz ve volume'lara yeniden yükle:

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
Yoksa tarayıcı sayfası bunu söyler ve hiçbir şey taranmaz. `OPENLOG_SCANNER_PRESSURE_REQUIRED=false` yine de tarar, ama makineyi izleyen bir şey olmaz; zaman penceresi ve container sınırları geçerli kalır. Sınırlar: [config.md](/tr/contracts/config).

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

Hesap için [fine-grained token](https://github.com/settings/personal-access-tokens) oluştur: **salt okunur** repo yetkileri *Administration*, *Actions*, *Attestations*, *Contents*, *Metadata*, *Pull requests* ve *Webhooks*; organizasyonda ayrıca salt okunur organizasyon yetkileri
*Administration*, *Members* ve *Webhooks*. Tarayıcıya `OPENLOG_SCANNER_GITHUB_TOKEN` olarak ver; openlog bunu hiç görmez. Eksik yetki taramayı yarım bırakır ve orada adıyla yazılır. Yazabilen klasik token'lar reddedilir.

Testler gerçek bir hesaba karşı değil, taklit bir API'ye karşı denendi. İlk sonuçlara bunu bilerek bak.

## 6. Alan adları {#_6-domains}

SPF, DMARC ve DKIM sistemin DNS'i üzerinden okunur. Sertifikalar [crt.sh](https://crt.sh)'ten gelir; crt.sh böylece alan adlarını öğrenir. `OPENLOG_SCANNER_CT_URL=off` bunu dışarıda bırakır. crt.sh sık sık meşguldür ve tarama o zaman yarım kalır.

## 7. Bir şey ters gittiğinde {#_7-when-something-is-wrong}

| Gördüğün | Nedeni |
|---|---|
| Hiçbir tarayıcı iş istemedi | container çalışmıyor, anahtarı yanlış ya da iptal edildi: `docker compose logs openlog-scanner` |
| Bekliyor | makine baskı altında ya da baskısı bilinmiyor (§3) |
| Bir hedef hiç taranmıyor | pencere bütün hedeflere yetmiyor, alan adı kanıtlanmadı ya da hiçbir tarayıcıda o motor hazır değil |
| "the host does not have this address" | host bir gündür envanter göndermedi ya da adresi değişti. Yeni adresiyle yeniden ekle |
| "another host reports the same one" | iki host aynı adresi bildiriyor, örneğin aralarında gezen sanal bir adres |
| Tekrar tekrar yarım | nedeni çalışmanın yanındadır; bir çalışma tam olana kadar o hedefin bulguları kapanmaz |

Her şeyi durdurmak için taramayı konsoldan kapat ya da container'ı durdur: süren tarama elindekini gönderir ve yarım sayılır. Tarayıcısı olmayan bir sürüme dönmeden önce anahtarını iptal et.
