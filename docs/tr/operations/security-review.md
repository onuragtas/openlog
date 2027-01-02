# Bulguları AI ile inceleme

Anthropic'in modeli Claude bir [güvenlik bulgusuna](/tr/contracts/security) bakıp saldırı olup olmadığını, nedenini ve ne yapacağını söyleyebilir. Varsayılan olarak kapalıdır ve hiçbir bulguyu değiştirmez.

İki yolu var; **Güvenlik → Ayarlar → AI ile inceleme** hangisini istediğini sorar:

- **openlog, organizasyonunun bir Anthropic API anahtarıyla.** 1-5. bölümler bunu anlatır. Bu openlog'u başkaları da kullanıyorsa doğru seçim budur.
- **Kendi makinendeki bir inceleyici.** openlog ile gelir ve senin oturum açtığın bir aracı başlatır, örneğin Claude Code'u. openlog'a anahtar gerekmez. Bkz. [6. bölüm](#_6-use-a-reviewer-on-your-own-machine).

Gerisi ikisinde de aynıdır: düğme, otomatik incelemeler, Telegram, notlar, günlük sınır ve geçmiş.

## 1. Aç {#_1-switch-it-on}

openlog'da admin ya da owner hesabı, kredisi olan bir Anthropic hesabı ve sunucuda `OPENLOG_SECRETS_KEY` gerekir (eksikse ayar sayfası söyler).

1. [Claude Console](https://platform.claude.com)'da sıradan bir API anahtarı oluştur. openlog'a ayrı bir anahtar ver; böylece iptal edebilir ve ne harcadığını görebilirsin. Admin API anahtarı reddedilir.
2. openlog'da **Güvenlik → Ayarlar → AI ile inceleme** bölümünü aç ve anahtarı yapıştır.
3. **AI ile incelemeye izin ver**'i işaretle, Anthropic'e ne gönderildiğini oku ve onayla.
4. Kaydet, sonra **Bağlantıyı test et**'e bas. Test kısa bir cümle gönderir, organizasyonunla ilgili hiçbir şey göndermez.

Modeli, 24 saatte kaç inceleme yapılabileceğini ve cevapların dilini aynı sayfada seç. Veri saklamayan (zero data retention) bir Anthropic hesabı Claude Opus 5.6'yı kullanamaz; Claude Opus 5.5'i seç.

**Kritik ve yüksek olayları kendiliğinden incele**, böyle bir bulgu açıldıktan 90 saniye sonra inceleme başlatır. Karar, bulgunun gittiği kanallara tek mesaj olarak gider; PagerDuty ve Opsgenie hariç.

## 2. Kararı oku {#_2-read-a-verdict}

Bir bulguyu aç ve **AI ile incele**'ye bas. Bir iki dakika sürer. Şunları görürsün:

- karar: saldırı, şüpheli, muhtemelen yetkili işlem, yanlış alarm ya da belirsiz; yanında güven oranı;
- gerekçeler, her biri dayandığı kontrolle. **Dayandığı kontrol yok**, Claude'un bakmadığı bir şeyi iddia ettiği anlamına gelir;
- yapılacaklar;
- kimin istediği, model ve kullanılan token'lar.

**Gönderilen veriyi göster**, bu inceleme için kurulumundan çıkan her şeyi gönderildiği gibi listeler. 90 gün saklanır ve okunması audit loguna yazılır.

Karar bir görüştür ve yanlış olabilir. Ona dayanarak bulgu kapatmadan önce gerekçelere bak. Saldırgan loglarına yazabilir, inceleyeni etkilemek için de yazabilir; openlog buna benzeyen metni belirtir.

**Telegram'dan:** bulgunun altındaki *Review with AI* düğmesi aynısını ister ve karar yanıt olarak gelir. **Telegram'dan gelen soruları cevapla**'yı açarsan orada [soru da sorabilirsin](/tr/guide/telegram-alerts#ask-a-question).

## 3. Bildiklerini söyle {#_3-tell-it-what-you-know}

Aynı ayar sayfasındaki **İnceleme notları**'na incelemenin göremeyeceği gerçekleri yazarsın: "03:00'teki rsync yedek işidir", "192.0.2.0/28 pentest firmamız". Not; her şey, bir host, bir kural ya da bir
adres hakkındadır. Notlara parola yazma: incelemeyle birlikte gönderilir. İnceleme not önerebilir; yalnızca sen ekledikten sonra kullanılır.

## 4. Maliyet {#_4-costs}

Anthropic hesabın token başına öder. Günlük sınır inceleme ve soru sayısını sınırlar, tutarını değil: bir inceleme birkaç yüz bin token'a kadar okuyabilir; çoğu Anthropic'in önbelleğinden gelir. Claude Console'da da
bir harcama sınırı koy.

## 5. Sorunlar {#_5-problems}

| openlog ne diyor | Ne yapmalı |
|---|---|
| Anthropic API anahtarını kabul etmiyor | Geçerli bir anahtar gir |
| Kayıtlı anahtar okunamıyor | `OPENLOG_SECRETS_KEY`, eskisi `OPENLOG_SECRETS_KEY_PREVIOUS`'a konmadan değişmiş. Anahtarı yeniden gir |
| Hesapta kredi yok ya da bu model kullanılamıyor | Kredi ekle ya da başka bir model seç |
| Anthropic'e ulaşılamadı | api container'ının `api.anthropic.com`'a dışarı HTTPS erişimi olmalı |
| Güvenlik filtresi cevabı durdurdu | Saldırılarla ilgili metinlerde olur. Yeniden iste ya da başka bir model seç |
| İnceleme sürerken openlog yeniden başladı | Yeniden iste |

Operatörler için: istekler api pod'larından çıkar. Kendi gateway'inden göndermek için `OPENLOG_ANTHROPIC_BASE_URL`'i ayarla ([config.md](/tr/contracts/config)). Cevapların nasıl denetlendiği ve sınırlar
[contracts/security-review.md](/tr/contracts/security-review) sayfasındadır.

## 6. Kendi makinendeki inceleyiciyi kullan {#_6-use-a-reviewer-on-your-own-machine}

`openlog-reviewer`, her Docker Compose kurulumundaki bir container'dır. Sen seçene kadar hiçbir şey yapmaz: yaklaşık 10 MB bellek, 20 saniyede bir openlog'a küçük bir istek; diske yazmaz, hiçbir şey indirmez.

**Sana uygun mu?** Kendi kullanımın içindir. Araç, sağlayıcısıyla senin kendi sözleşmene göre çalışır ve sağlayıcının şartlarına uyman gerekir; Claude Code için bu, Anthropic'in
[oturum açma ve şartlar](https://code.claude.com/docs/en/legal-and-compliance) sayfasıdır. Bu openlog'u başkaları da kullanıyorsa doğru seçim API anahtarıdır.

### Kurulum {#set-it-up}

1. **Güvenlik → Ayarlar → AI ile inceleme**'yi aç ve **Kendi makinendeki bir inceleyici**'yi seç. Sayfa bu openlog'da inceleyici olmadığını söylüyorsa, kurulum inceleyiciden öncedir. Kurulum betiğini sunucuda yeniden çalıştır;
   container'ı ekler, verilerini ve ayarlarını korur:

   ```sh
   curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh | sudo sh
   ```

2. **AI ile incelemeye izin ver**'i işaretle, inceleyiciye ne gittiğini oku, onayla ve kaydet.
3. Sunucudaki bir terminalde Claude Code'da oturum aç. Sayfa, komutu senin container'ının adıyla gösterir; şu da çalışır:

   ```sh
   cd /opt/openlog-server
   sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer sign-in
   ```

   Komut, kurulu değilse Claude Code'u kurar, sonra onun kendi oturum açma adımını başlatır. Gösterdiği adresi herhangi bir cihazın tarayıcısında aç, orada oturum aç ve kodu terminale yapıştır.
4. Birkaç saniye sonra sayfada, tarayıcıda da mobil uygulamada da, **Hazır** yazar. **İnceleyiciyi test et**'e bas: araç üzerinden kısa bir cümle gönderir, organizasyonunla ilgili hiçbir şey göndermez.

Token başına ödenen bir Claude Console hesabıyla oturum açmak için komuta `--console` ekle.

### openlog oturumun hakkında ne bilir {#what-openlog-knows-of-your-sign-in}

Yalnızca oturumun açık olup olmadığını. openlog'da Claude Code için bir oturum açma adımı ya da kimlik bilgisi girilecek bir alan yoktur. Claude Code'un kendisine yazarsın; o da doğrudan Anthropic ile konuşur ve gerekeni container'ın `reviewer-state`
volume'unda, yalnızca kendi kullanıcısının okuyabildiği bir dosyada tutar. Bu volume openlog'un yedeklerine dahil değildir. Sunucuda root olan kişi, oradaki her programda olduğu gibi onu okuyabilir. Oturumu kapatmak için:

```sh
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer sign-out
```

### Claude Code nereden gelir {#where-claude-code-comes-from}

Claude Code, Anthropic'in şartlarına tabi Anthropic yazılımıdır; bu yüzden hiçbir openlog image'ında yoktur. İnceleyiciyi seçtikten ya da oturum açma komutunu çalıştırdıktan sonra container, Anthropic'in `stable` kanalındaki sürümü `downloads.claude.ai`'dan indirir (yaklaşık
300 MB) ve volume'unda tutar. İndirileni [Anthropic'in belgelerinde](https://code.claude.com/docs/en/setup) anlatıldığı gibi denetler: sürüm listesi Anthropic'in anahtarıyla imzalı olmalı, program da
listedeki SHA-256'ya uymalıdır. Uymazsa silinir. Günde bir kez yeni sürüme bakar. Ne yaptığı logunda yazar; şu komutlar gösterir ve günceller:

```sh
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer status
sudo docker compose -p openlog exec openlog-reviewer openlog-reviewer update
sudo docker compose -p openlog logs openlog-reviewer
```

Sayfa aracın başlamadığını söylüyorsa inceleyici her dakika yeniden dener; örneğin sunucu yeniden başlatmadan sonra hâlâ meşgulse. **İnceleyiciyi test et** hemen dener.

`status`, organizasyonunla ilgili hiçbir şey göndermeden Claude Code'un kurulu ve oturumun açık olup olmadığını söyler.

### Sunucunda ne yapabilir {#what-it-can-do-on-your-server}

Saldırganların yazmış olabileceği log satırlarını okur, bu yüzden kapalı bir yerde çalışır:

- root olmayan, port açmayan, dosya sistemi salt okunur ve yalnızca kendi volume'u olan bir container. Docker'a, openlog'un veritabanlarına ve `.env` ile yedekler gibi sunucu dosyalarına erişimi yoktur;
- Claude Code araçları olmadan çalışır: shell yok, dosya yok, web yok. openlog'a yalnızca üzerinde çalıştığı incelemenin okuma sorularını sorabilir;
- aynı anda tek inceleme, en çok 768 MB bellek (`OPENLOG_REVIEWER_MEMORY`), işlemci ve diskte en düşük öncelik; sunucu baskı altındayken yeni inceleme başlamaz.

**Zorlanamayan şeyler.** Docker, bir container'ı kendi ağındaki adreslerden uzak tutmaz. Linux 6.7 ve üstünde araç yalnızca 443 portuna bağlanabilir; daha eski kernel'lerde başka portlara da ulaşabilir. Bu senin için önemliyse sunucunun güvenlik duvarında
`openlog_reviewer` ağını engelle. Disk önceliği yalnızca bunu bilen I/O zamanlayıcılarında işe yarar.

### Birden fazla organizasyon {#several-organizations}

İnceleyici, sunucuda oturum açan kişinin hesabıyla çalışır. Kimsenin bulguları yanlışlıkla başkasının hesabıyla incelenmesin diye, bir organizasyon onu ancak kimsenin kaydolamadığı bir kurulumdaki tek organizasyonsa
seçebilir. Diğer durumda bir operatör, [operatör konsolunda](/tr/operations/saas) ya da mobil uygulamada **Güvenlik → Ayarlar** altında her organizasyona ayrı izin verir.

### Kubernetes'te ya da başka bir makinede {#on-kubernetes-or-on-another-machine}

Helm chart'ında kapalıdır. Aç ve `kubectl` ile oturum aç:

```sh
helm upgrade openlog deploy/helm/openlog --reuse-values --set reviewer.enabled=true
kubectl exec -it deploy/openlog-reviewer -- openlog-reviewer sign-in
```

openlog'un yanındaki başka bir makinede çalıştırmak için aynı image'ı orada, openlog'un adresi ve openlog'un `.env` dosyasındaki `OPENLOG_REVIEWER_TOKEN` değeriyle başlat. Bulgular bu bağlantıdan geçtiği için HTTPS kullan:

```sh
docker run -d --name openlog-reviewer --read-only --tmpfs /tmp:mode=1777 --cap-drop ALL --security-opt no-new-privileges --memory 768m \
  -v reviewer-state:/var/lib/openlog-reviewer -e OPENLOG_REVIEWER_TOKEN -e OPENLOG_REVIEWER_API_URL=https://apm.resoft.org \
  --entrypoint /usr/local/bin/openlog-reviewer ghcr.io/onuragtas/openlog:latest
```

### Claude Code dışında bir araç {#another-tool-than-claude-code}

`OPENLOG_REVIEWER_TOOL=command`, her inceleme için kendi programını başlatır; örneğin yerel bir modele soran bir program. openlog ile JSON satırlarıyla konuşur ([sözleşme](/tr/contracts/security-review#_12-the-protocol-for-any-command)).
`FROM ghcr.io/onuragtas/openlog` ile başlayan ve programını içeren bir image oluştur ya da programı mount et, sonra `OPENLOG_REVIEWER_COMMAND`'da adını ver. 443 dışındaki portlar `OPENLOG_REVIEWER_PORTS`'a yazılır.

### İnceleyiciyle ilgili sorunlar {#problems-with-the-reviewer}

| openlog ne diyor | Ne yapmalı |
|---|---|
| Bağlı bir inceleyici yok | `docker compose -p openlog ps openlog-reviewer`: başlat ya da kurulum betiğini yeniden çalıştır |
| Oturum açılmamış | Oturum açma komutunu çalıştır |
| Claude Code kurulamadı | Container'ın `downloads.claude.ai`'a HTTPS erişimi ve 700 MB diski olmalı. Ne olduğu logunda yazar |
| Araç kullanım sınırına ulaştı | Bekle ya da API anahtarı kullan |
| Araç hata verdi | `openlog-reviewer` loguna bak |
| Sunucu çok yoğundu | Sunucu baskı altındayken inceleme başlamaz, bir saat sonra vazgeçilir. Bkz. [config.md](/tr/contracts/config) içindeki `OPENLOG_REVIEWER_MAX_*_PRESSURE` |
