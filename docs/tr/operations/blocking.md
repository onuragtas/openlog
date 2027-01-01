# Bir adresi güvenlik duvarında engelleme

Bir bulgu sana saldıran bir adresin adını veriyorsa onu konsoldan engelleyebilirsin. Engel güvenlik duvarında ya da Cloudflare'de uygulanır, hiçbir sunucuda değil. Her engeli bir kişi onaylar ve her engel en geç 7 gün sonra kendiliğinden biter.

Güvenlik duvarı tanımlayana kadar kapalıdır. openlog'un neyi denetlediği ve sakladığı [contracts/blocking.md](/tr/contracts/blocking) sayfasındadır.

## Başlamadan önce: kendini dışarıda bırakma {#before-you-start-do-not-lock-yourself-out}

1. Güvenlik duvarına, engelleme kuralının kapsamadığı **ikinci bir giriş yolun** olsun: konsolu, seri bağlantı ya da kuralda yer almayan bir yönetim ağı.
2. **Kuralı WAN tarafıyla sınırla** ve listeyi *kaynak* olarak kullan. Kendi yönetimini içeri alan kuralları onun **üstüne** koy.
3. **Güvenlik → Ayarlar → Korunan adresler** bölümünü aç; ofislerini, VPN'ini, dış izleme servislerini, ödeme sağlayıcılarını ve iş ortaklarını yaz. openlog bunları hiç engellemez. Özel ve ayrılmış adresleri, sunucularının ve doğrulanmış alan adlarının
   genel adreslerini, kendisininkini, tarayıcınınkini, güvenlik duvarınınkini ve seninkini, Cloudflare, Fastly, Google yük dengeleyicileri ve genel DNS sunucularını zaten reddeder. CloudFront gibi başka CDN'leri **bilmez**: ziyaretçilerin böyle birinden geçiyorsa aralıklarını gir.
4. Vazgeçebileceğin kendi adreslerinden biriyle, örneğin mobil verideki bir telefonla, bir saatliğine **bir kez dene**. Sonra engeli kaldır ve yeniden çalıştığını gör.

**Proxy arkasında** güvenlik duvarın ziyaretçiyi değil proxy'yi görür. Cloudflare arkasındaki siteler için [Cloudflare](#_3-cloudflare) kullan; kendi güvenlik duvarındaki bir engel orada hiçbir şeyi durdurmaz.

## 1. Güvenlik duvarının çektiği liste {#_1-a-list-that-the-firewall-fetches}

openlog engelli adresleri gizli bir adreste, satır satır sunar. openlog güvenlik duvarına erişmez; emin değilsen bunu seç.

**Güvenlik → Ayarlar → Çekilen liste ekle** de ve güvenlik duvarının listeyi ne sıklıkta çekeceğini gir. Adres bir kez gösterilir:

```text
https://apm.resoft.org/api/v1/public/blocklists/olb_...
```

Bu adrese sahip olan listeyi okuyabilir, başka bir şey yapamaz. **Yeni adres** onu değiştirir, **Adresi iptal et** işe yaramaz hâle getirir.

**Engel sonraki çekişte başlar ve yine sonraki çekişte biter.** Günde bir kez çeken bir güvenlik duvarı, adresi seçtiğinden bir güne kadar daha uzun engelli tutar. Konsol listenin en son ne zaman ve nereden çekildiğini gösterir, girdiğinden uzun sürerse uyarır.
Adresi kendin açman da çekiş sayılır.

| Adrese ekle | Etkisi |
|---|---|
| `?family=4`, `?family=6` | yalnız IPv4 ya da yalnız IPv6 adresleri; tek tür tutan listeler için |
| `?empty=placeholder` | boş listede, kimsenin olmayan `192.0.2.1` adresi yer alır. Güvenlik duvarın boş dosyayı başarısız indirme sayıyorsa kullan: yoksa son adresi sonsuza kadar tutardı |

**pfBlockerNG ile pfSense:** *Firewall → pfBlockerNG → IP → IPv4 → Add*. Format *Auto*, state *On*, kaynak `?family=4&empty=placeholder` ekli adres; action *Deny Inbound*; update frequency *Every hour*. Aynısını *IPv6* altında `?family=6` ile yap.

**Paketsiz pfSense:** *Firewall → Aliases → URLs*, tür *URL Table (IPs)*. pfSense böyle bir tabloyu en fazla günde bir kez çeker; bu, kısa engeller için yavaştır. pfBlockerNG ya da [API'yi](#_2-pfsense) kullan.

**OPNsense:** *Firewall → Aliases*, tür *URL Table (IPs)*, refresh frequency 0 gün 1 saat, içerik bu adres. Sonra WAN'da kaynağı bu alias olan bir engelleme kuralı.

**nftables ile Linux.** Bunu bir kez, sonra her açılışta yükle:

```text
table inet openlog {
  set blocked4 { type ipv4_addr; }
  set blocked6 { type ipv6_addr; }
  chain input {
    type filter hook input priority -10; policy accept;
    ip saddr @blocked4 drop
    ip6 saddr @blocked6 drop
  }
  chain forward {
    type filter hook forward priority -10; policy accept;
    ip saddr @blocked4 drop
    ip6 saddr @blocked6 drop
  }
}
```

ve şu script'i birkaç dakikada bir, adresi argüman vererek çalıştır:

```sh
#!/bin/sh
# Makes the nftables sets equal to openlog's block list. When the download fails nothing changes.
set -eu
list=$(curl -fsS --max-time 20 "$1")
if printf '%s\n' "$list" | grep -qvE '^[0-9a-f.:]*$'; then
  echo "this is not a block list" >&2
  exit 1
fi
{
  echo 'flush set inet openlog blocked4'
  echo 'flush set inet openlog blocked6'
  for a in $list; do
    case $a in
      *:*) echo "add element inet openlog blocked6 { $a }" ;;
      *) echo "add element inet openlog blocked4 { $a }" ;;
    esac
  done
} | nft -f -
```

## 2. pfSense {#_2-pfsense}

openlog, REST API paketi üzerinden tek bir alias'ın adreslerini saniyeler içinde değiştirir.

pfSense'te bir kez:

1. [pfSense-pkg-RESTAPI](https://pfrest.org) paketinin **2. sürümünü** kur.
2. *Firewall → Aliases → IP → Add*: ad `openlog_block`, tür **Host(s)**, adres yok. Kaydet ve uygula.
3. *Firewall → Rules → WAN → Add*: action **Block**, adres ailesi IPv4+IPv6, protokol *Any*, kaynak *openlog_block*. Kendi yönetimini içeri alan kuralların altına koy. Kaydet ve uygula. openlog kurallara hiç dokunmaz.
4. *System → User Manager*: openlog için yalnız şu yetkilere sahip bir kullanıcı. Asla *WebCfg - All pages* verme.

   | Yetki | Neden |
   |---|---|
   | `api-v2-firewall-aliases-get` | alias'ı okumak |
   | `api-v2-firewall-alias-patch` | adreslerini değiştirmek |
   | `api-v2-firewall-apply-get`, `api-v2-firewall-apply-post` | uygulamak ve uygulandığını görmek |

   Patch yetkisi bütün alias'lar içindir; pfSense'te daha darı yoktur. openlog yalnız adını verdiğini değiştirir, ama anahtarı çalan biri başkalarını da değiştirebilir.
5. *System → REST API → Settings → Authentication Methods*: *Key* yöntemine izin ver.
6. Anahtarı o kullanıcı olarak üret; anahtar, onu üreten kullanıcının haklarını taşır. Kullanıcıya yalnız bu çağrı için `api-v2-auth-key-post` yetkisi ver, sonra geri al:

   ```sh
   curl -u openlog -X POST https://fw.example.com/api/v2/auth/key -H 'Content-Type: application/json' -d '{"descr": "openlog"}'
   ```

   Anahtar cevabın `key` alanındadır, başka hiçbir yerde yoktur.

openlog'da: **Güvenlik → Ayarlar → pfSense ekle**. `https://` ile adresi, alias'ı ve anahtarı gir. pfSense'in sertifikası kendi üretimiyse onu imzalayan otoritenin sertifikasını yapıştır (*System → Certificates → Authorities → Export*); girdiğin ad ya da adres pfSense'in
sertifikasında yer almalıdır. Bu denetimi kapatmanın yolu yoktur. Sonra **Bağlantıyı dene** de.

- Anahtar şifreli saklanır, bu yüzden openlog'da `OPENLOG_SECRETS_KEY` gerekir. Geri okunamaz ve yalnız bu adres için çalışır.
- `https://10.0.0.1` gibi özel bir adres, operatörün özel ağlara izin verdiği yerde çalışır. Kayıt başkalarına açık değilse varsayılan budur (`OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS`).
- **Elle girilen adresler kalır.** openlog yalnız açıklaması kendi işaretiyle, `openlog:…` ile başlayan kayıtları çıkarır. openlog'un bir kaydını pfSense'te silersen silinmiş kalır.
- pfSense kayıtlı bütün değişiklikleri birlikte uygular. Biri bir kuralı kaydedip uygulamadıysa openlog bekler ve bunu söyler; çünkü başkasının işini devreye almamalıdır.
- **Zaten açık olan bağlantılar** bitene kadar sürer: kural yeniler içindir. Kesmek için *Diagnostics → States* sayfasında adrese göre süz.

## 3. Cloudflare {#_3-cloudflare}

Cloudflare arkasındaki siteler için. Hesabında bir IP listesi ve onu kullanan bir kural gerekir. Free planda bir özel liste vardır.

1. *Manage account → Configurations → Lists → Create new list*: ad `openlog_block`, content type **IP**.
2. Her zone'da: *Security → WAF → Custom rules* altında, ifadesi aşağıdaki ve action'ı **Block** olan bir kural.

   ```text
   (ip.src in $openlog_block)
   ```

   Kendi ofislerini geçiren kuralları onun üstüne koy.
3. *Manage account → Account API tokens → Create token → Custom token*: yetki **Account → Account Filter Lists → Edit**, yalnız bu hesap için.
4. openlog'da: **Güvenlik → Ayarlar → Cloudflare ekle**; hesap kimliği, listenin adı ve token. **Bağlantıyı dene** de.

pfSense'teki gibi elle girilen kayıtlar kalır. Cloudflare bir hesabın listelerini tek tek değiştirir; bu yüzden başka biri bir listeyi değiştirirken engel bir dakika sürebilir.

## Engelleme ve kaldırma {#block-and-unblock}

İnternetteki bir adresin adını veren bulguda **Adresi engelle** de. Adresi, süreyi (1 saatten 7 güne, başta 24 saat) ve yeri seç, parolanı yaz; iki adımlı giriş kullanıyorsan kodu da. Tek oturum açma kullananlar son 10 dakika içinde giriş yapmış olmalıdır.
**Güvenlik → Engelli adresler** elle yazılan adresi de kabul eder ve neyin, kim tarafından, neden, ne zamana kadar engellendiğini ve her güvenlik duvarının bunu yapıp yapmadığını listeler.

Engellemek için admin ya da owner olmak gerekir. Mobil uygulamadan da engellenebilir (**Güvenlik → Engelli adresler** ya da bir bulgudan); uygulama parolanı sorar, sonra on dakika boyunca yeniden sormaz. Güvenlik duvarları orada **Güvenlik → Ayarlar** altında kurulur. **Yenile** her şeyi yeniden sorar.

| Durum | Anlamı |
|---|---|
| Engelleniyor, Sonraki çekişi bekliyor | güvenlik duvarında henüz yok |
| Engelli, Çekildi | güvenlik duvarında var |
| Orada elle engellenmiş | adresi biri güvenlik duvarına zaten girmişti. Engel bitince de orada kalır |
| Güvenlik duvarında silinmiş | biri onu orada çıkardı. openlog geri koymaz; istiyorsan engeli yenile |
| Kaldırılıyor | engel bitti, adres hâlâ orada |
| Orada kaldı | güvenlik duvarı openlog'dan önce kaldırıldı. Adresi kendin çıkar |

Güvenlik kanalların bir adres engellendiğinde, biri engeli kaldırdığında ve bir güvenlik duvarı güncellenemediğinde tek mesaj alır. PagerDuty ve Opsgenie'ye gitmez.

## Güvenlik duvarı güncellenemediğinde {#when-a-firewall-cannot-be-updated}

openlog 30 saniye sonra yeniden dener, sonra seyrekleşir ama en geç 15 dakikada bir dener. Üçüncü hatadan sonra ilgili adreslerle bir mesaj alırsın ve *The firewall could not be updated* bulgusu yeniden çalışana kadar açık kalır. Nedeni ayarlarda güvenlik duvarının yanındadır.

**Her şeyi durdurmak için:** **Güvenlik → Ayarlar** içinde güvenlik duvarını kapat. openlog bütün adreslerini oradan çıkarır. openlog'un kendisi çalışmıyorsa alias'ı ya da listeyi boşalt veya engelleme kuralını kapat: güvenlik duvarındaki başka hiçbir şey openlog'a bağlı değildir.

## Ne kadar denendi {#how-far-this-was-tested}

pfSense paketinin ve Cloudflare'in yayımlanmış API'lerine uyan programlara karşı, script de bir nftables container'ında denendi. Gerçek bir pfSense, OPNsense, pfBlockerNG ya da Cloudflare hesabında henüz çalışmadı. Güvenmeden önce yukarıdaki denemeyi kendi adresinle yap.
