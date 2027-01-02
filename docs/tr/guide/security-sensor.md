# Sunucuları saldırılara karşı izlemek

Güvenlik sensörü; birisi SSH anahtarı, sudo kuralı, servis ya da cron işi eklediğinde, ağa bağlı bir shell açıldığında ve bir program daha önce hiç gitmediği bir yere bağlandığında haber verir. Sunucunun şu anki hâlinde neyin güvensiz olduğunu da söyler: ağa parolasız açık bir veritabanı, SSH ile root girişi, duran yedekler. Linux sunucularda infra agent'ın yanında çalışan, isteğe bağlı bir
programdır.

## Kurulum {#install-it}

PostgreSQL hesaplarıyla çalışan bir openlog ve sunucuda `openlog-infra-agent` gerekir. [Host kimliği](../operations/host-identity.md) `observe` (varsayılan) ya da `enforce` olmalıdır.

```sh
curl -fsSL https://github.com/onuragtas/openlog/releases/latest/download/install.sh |
  sudo sh -s -- --license-key YOUR_LICENSE_KEY --endpoint https://apm.resoft.org --with-security-agent
```

Infra agent tarball ile kuruluysa `/etc/openlog-infra-agent/config.yaml` dosyasına şunu yazıp `openlog-infra-agent`'ı yeniden başlatın:

```yaml
security_agent:
  mode: auto
```

Sunucuda kontrol edin:

```sh
sudo systemctl status openlog-security-agent
sudo openlog-security-agent -self-test
```

Host bir dakika içinde openlog'da **Güvenlik → Sensörler** altında görünür. Bulguları admin ve owner görür.

**Güvenlik** sayfaları web konsolunda da uygulamada da beş grupta durur. **Bulgular**'da saldırılar, kabul edilen riskler ve engelli adresler de var. **Genel durum**'da kapsam, uyum ve yazdırılabilen ya da PDF olarak kaydedilebilen bir rapor var. **İzleme**'de sensörler, güvenlik logu, giden bağlantılar, program kaynağı ve e-posta göndericileri var. **Kurallar**'da kurallar ve taramalar, özel kontroller, zafiyet tarayıcı ve öğrenme var. Beşincisi **Ayarlar**.

Girişler, `sudo` ve hesaplar hakkındaki kurallar sunucunun sistem logunu okur; bu yüzden yukarıdaki komut infra agent'ın systemd journal'ını göndermesini de açar. İstemiyorsanız `--no-system-log` ekleyin. Daha önce
kurduğunuz bir sunucuda: `sudo openlog-infra-agent -configure -system-log on`, ardından `sudo systemctl restart openlog-infra-agent`. Sensörü olup sistem logu göndermeyen sunucu bir bulgudur.

Bir kez kurarsınız. Bundan sonra infra agent onu kendisiyle birlikte günceller ve yeni sürümün getirdiği özellikler başka bir adım istemeden çalışır. `config.yaml` içinde `security_agent.mode: manual` bunu kapatır.

**Güvendiğiniz bir sunucuya kurun.** O anda sunucudaki dosyalar, servisler ve anahtarlar normal durum sayılır ve raporlanmaz. Sunucunun ayarları ise baştan itibaren raporlanır; ne zaman yapıldığına bakılmadan yanlış olan dört şey de: ikinci bir root hesabı, `/etc/ld.so.preload` içinde bir kütüphane, PAM'in başlattığı bir program ve çalışan bir programa sokulmuş bir kütüphane. Hiçbir paketin olmayan programlar bir kez, düşük önemde bir bulguda listelenir: listeyi gözden geçirin.

## Sunucuda ne yapar {#what-it-does-on-the-host}

Kendi kullanıcısıyla çalışır; okur, yazmaz, port açmaz, komut almaz. Sunucudaki her dosyayı okuyabilir; hash, sahip, izin ve anahtar parmak izi gönderir, içerik göndermez. Komut satırındaki parolalar, parolaya benzediği sürece, sunucudan çıkmadan
maskelenir.

Bütçesi bir CPU'nun %2'si ve 100 MB'tır; aşarsa bunu bildirir. Testlerimizde yarım milyon dosyalı bir sunucuda %1,3 CPU ve 33 MB kullandı. Bu testler arm64'te, container içinde koştu; amd64 ve eski kernel'ler için derleniyor ama henüz denenmedi, bu yüzden önce tek bir host'ta dene. Dosyalar her kernel'de izlenir; süreçler ve bağlantılar (TCP ve UDP) için kernel 5.8 ya da yenisi gerekir.

## İlk hafta {#the-first-week}

- **Hemen:** SSH anahtarı, sudo, PAM, cron, servis, setuid program, hesap ve giriş betiği değişiklikleri, hiçbir paketin olmayan yeni programlar, içerik kaybeden loglar, şüpheli komutlar, başka birine bağlanan bir program (belleğinden parola almak için), Jenkins gibi bir CI'ın hesabının çalışma alanı dışında komut çalıştırması ve sensörün susması. `apt` ve `dnf` güncellemeleri tanınır ve bulgu açmaz; sizin ya da yapılandırma yönetiminizin yazdığı dosyalar açar.
- **7 gün sonra:** yeni bir yere bağlantı ve yeni dinleyen port kendiliğinden bulgu olur. Sunucunun ilk haftasında yaptıkları normal sayılır. UDP'nin, sensörün onu ilk gördüğü andan başlayan kendi 7 günü vardır; güncellemeden sonra da böyledir. Bulgudaki **Bu bekleniyor**, buna bu sunucu ya da hepsi için izin verir. **Güvenlik → Giden bağlantılar** altında öğrenilenleri gözden geçirip doğru olmayanı reddedebilirsiniz.
- **14 gün sonra:** oturum açan birinin bu sunucuda hiç çalıştırmadığı programlar. Bir kişinin bütün yenileri düşük önemde tek bulgudur ve günlük özettedir. Bilinenler **Güvenlik → Öğrenme** altında durur.

## Sunucunun ayarları {#how-the-host-is-set-up}

Sensör başladıktan bir dakika sonra ve ardından saatte bir (çok okuması gerekenler 6 saatte bir) şunları denetler: parolasız veritabanları, SSH, `sudo`, program argümanlarındaki sırlar, değiştirilmiş sistem programları, kernel modülleri, container'lara yazılan kod, webshell'ler, yedekler,
sürekli yeniden başlayan servisler, yeniden başlatma bekleyen güncellemeler, herkese cevap veren servisler (Docker API, Prometheus, Ollama…), host'a yol açan container'lar ve hesaplar. Sıradan bir Ubuntu ya da Debian hiçbir şey bildirmez.

- Yanlış olan şey, host'un **Güvenlik** sekmesinde bir bulgudur. Düzeltildikten sonraki denetimde kendiliğinden kapanır.
- Aynı sekmedeki **Ayar denetimleri**, hangi denetimin çalıştığını ve çalışmayanın nedenini gösterir. Çalışmayan denetim her şey yolunda demek değildir.
- Aynı sekmedeki **Sertleştirme** bir puandır: yaklaşık 30 ayardan kaçının doğru olduğu ve diğerlerinin nasıl düzeltileceği. Çoğu öneridir. Yalnız dağıtımla gelen bir korumayı birisi kapattığında, host başına tek bir bulgu olur.
- Sunucuda, hiçbir şey göndermeden görmek için: `sudo openlog-security-agent -checks`.

openlog, artık güvenlik güncellemesi almayan ve güncellemeleri 90 gün içinde bitecek işletim sistemini de bildirir. Bunun için infra agent yeterlidir.

## Yem dosyalar {#decoy-files}

Sızan birinin bakacağı bir yere, içinde gerçek bir şey olmayan bir dosya koyun; örneğin `/root/old-passwords.txt`. Adını `/etc/openlog-security-agent/openlog-security-agent.env` dosyasına yazıp sensörü yeniden başlatın:

```sh
echo 'OPENLOG_SECURITY_DECOYS=/root/old-passwords.txt' | sudo tee -a /etc/openlog-security-agent/openlog-security-agent.env
sudo systemctl restart openlog-security-agent
```

Birisi dosyayı açtığında bir dakika kadar içinde kritik bulgu alırsınız. Dosyayı yedeklerin ve virüs tarayıcılarının dışında bırakın, çünkü onlar da açar. Liste konsolda değil sunucudadır: sensör openlog'dan talimat almaz.

## Bu sunucuda önemli olan dosyalar {#files-that-matter-on-this-host}

Aynı dosyada üç ayar daha vardır. Değiştirdikten sonra sensörü yeniden başlatın.

```sh
# Every change of these files and directories is a finding.
OPENLOG_SECURITY_WATCH=/etc/hosts,/srv/shop/config.yml
# Only these programs may open the file. "jenkins" stands for the files that open every password kept in Jenkins.
OPENLOG_SECURITY_GUARD=jenkins,/srv/shop/key.pem=shop-api|restic
# The newest backup may be this old.
OPENLOG_SECURITY_BACKUP_HOURS=26
```

- `WATCH`: bu dosya ve dizinlerin her değişikliği bulgudur. Her sürümde değişen dosyaları yazmayın.
- `GUARD`: dosyayı yalnız yazılan programlar açabilir. `jenkins`, Jenkins'teki bütün parolaları açan dosyalar demektir. Jenkins'in dosyalarını bir yedek programı okuyorsa adını yazın: `jenkins=restic`. Yoksa her yedek kritik bulgu olur.
- `BACKUP_HOURS`: en yeni yedek en çok bu kadar saatlik olabilir.

## Proxy arkasındaki sunucular {#hosts-behind-a-proxy}

CDN ya da proxy arkasındaki bir sunucuya yalnız onun adreslerinden ulaşılmalıdır. **Güvenlik → Ayarlar → İnternetten gelen bağlantılar** altında son 24 saatte sunucularınıza neyin bağlandığını görürsünüz. Kimin beklendiğini her satıra bir tane yazın ve bildirimi açın:

```text
203.0.113.0/24
any 25
any 443 mail-1
```

İlk satır proxy'nin ağıdır. İkincisi 25. portta herkesi, üçüncüsü `mail-1` sunucusunun 443. portunda herkesi bekler. Bir sunucuya bağlanan diğer her genel adres artık bulgudur; program ve port başına bir tane.

## Kanıt {#evidence}

Sensör kritik bir şey, örneğin ağa bağlı bir kabuk gördüğünde, neyin çalıştığını, kimin bağlı olduğunu, kimin giriş yaptığını ve geçici ve web dizinlerinde hangi dosyaların değiştiğini hemen yazar. Bulgunun sayfasında, **O anda sunucu** başlığı altında 30 gün durur.

Ağır bulgular alarm kanallarınıza hemen, kalanı günlük özetle gider ([nasıl](../contracts/security.md)). Öğrenilenlere **Güvenlik → Öğrenme** altında bakabilir ve öğrenmeyi daha erken bitirebilirsiniz ([nasıl](expected-logins.md)).

## Bilerek bir şey değiştirdiğinizde {#when-something-changes-on-purpose}

- **Sunucuyu yeniden kurdunuz:** sensörler sayfasında şu anki dosyaları yeni temel olarak alın; yoksa her dosya değişmiş görünür.
- **Sensörü kaldırdınız:** sensörler sayfasından da kaldırın. Yoksa sustuğu raporlanır; bilerek yapıldığını kimse söylemedikçe doğrusu da budur.
- **Bulgu bekleniyordu:** onaylayın ya da gerekçe ve tarihle riski kabul edin.

## Çalışmadığında {#when-it-does-not-work}

| Gördüğünüz | Yapılacak |
|---|---|
| Host görünmüyor | `journalctl -u openlog-security-agent`. "no host key": infra agent henüz başlamadı ya da yapılandırmasında `host.identity` `off` |
| "refused the identity of this host: identity_off" | Fleet sayfasında host kimliğini `observe` yapın |
| "refused the identity of this host: key_mismatch" | `openlog-infra-agent -identity` çıktısını Fleet sayfasında bekleyen anahtarla karşılaştırın, aynıysa onaylayın |
| Kısıtlı, "the kernel…" | Kernel çok eski ya da eBPF'e izin vermiyor. Dosyalar yine izlenir |
| Çalışan bir serviste `strace` ya da `gdb` kullandıktan sonra gelen bulgu | openlog bunun siz olduğunuzu bilemez. Kapatın ya da bu program için kabul edin |
| Sensörün altında "Giden UDP: …" | Bu kernel UDP'yi kısmen gösteriyor ya da hiç göstermiyor; eksik olanı metin söyler. Diğer her şey çalışır. Daha yeni bir kernel bunu çözer |
| Kısıtlı, "to stay within its CPU…" | Sunucu çok fazla program başlatıyor. Sınırın iki katına kadar yalnız aynı programın komut satırları ayrılmaz; üstünde süreçler ve bağlantılar 5 dakika görülmez. `OPENLOG_SECURITY_CPU_PERCENT` değerini yükseltin ya da `OPENLOG_SECURITY_PROCESSES=false` ile süreçleri kapatın |

Ayrıntıların tamamı: [sözleşme](../contracts/security-sensor.md).
