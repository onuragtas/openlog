# Sözleşme: Agent'ı olmayan makineler (D-179) {#contract-machines-without-an-agent-d-179}

openlog, bir organizasyonun ağlarında olup agent'ı olmayan makineleri gösterir. Agent'ı olan sunucular zaten tanıdıkları makineleri bildirir;
[tarayıcı](scanner.md) da bir adminin adını verdiği ağa sorabilir.

Bu dosya şunlar için bağlayıcıdır: envanter kategorisi `network_neighbor`, `network_discovery`, `network_observers` ve `network_machines` tabloları
(`migrations/postgres/0150_network_machines.sql`), `discovery` taraması (`0151_network_scan.sql`) ve `/api/v1/machines` API'si. Kod `internal/security/machines*.go`,
`internal/scanner/discovery.go` ve `agents/infra/internal/inventory/neighbors*.go` dosyalarındadır.

## 1. Sunucuların bildirdiği {#_1-what-hosts-report}

Infra agent (Linux) her envanterde kernel'in iki tablosunu okur. **Makine bulmak için hiçbir şey göndermez** ve bunun için yetki istemez.

| Nereden | Ne | Bildirilmeyen |
|---|---|---|
| komşu tablosu (ARP ve NDP, netlink ile; agent kendi ağı olan bir container'da çalışıyorsa `/proc/net/arp`) | adres, donanım adresi, arayüz, kernel'in ondan en son ne zaman haber aldığı | hiç cevap vermemiş, bir programın yazdığı ya da 24 saatten eski kayıtlar |
| açık TCP bağlantıları (`/proc/net/tcp`, `tcp6`) | adres; bağlantıyı bu sunucu açtıysa port | kurulmamış bağlantılar; Kubernetes node'unda komşu olmayan her şey de, çünkü orada bağlantı bir servisin adresini gösterebilir ve o bir makine değildir |
| varsayılan rota | bir adresin ağ geçidi olduğu | |

Yalnız özel adresler (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), sunucu başına en çok 512 tane, önce ağ geçidi ve komşular. Sunucunun kendi adresleri ve yalnız kendi container'ları ile sanal makineleri için olan köprülerin arkasındakiler
(`docker0`, `br-<id>`, `veth…`, `virbr…`, `cni…`, `flannel…`, `cali…`) dışarıda kalır. Proxmox'un `vmbr0`'ı gibi başka adlı bir köprü gerçek ağa bağlıdır ve sayılır.

Bu tablolardaki bir değişiklik ayrıca envanter göndertmez ve sunucunun değişiklik geçmişine girmez. Agent yapılandırmasındaki `inventory.neighbors: false` kategoriyi kapatır. Bu kategoriden önceki agent'lar ayarı
reddeder, o yüzden güncellemeden sonra yazın.

**Sınırlar.** Sunucu yalnız konuştuklarını tanır. Agent'ı olan hiçbir sunucunun konuşmadığı makine bu yolla bulunmaz; macOS ve Windows sunucuları komşu bildirmez.

## 2. Hangi görülmeler tek makinedir {#_2-which-sightings-are-one-machine}

`openlog-alert` bir organizasyonun son envanterlerini 5 dakikada bir karşılaştırır.

1. **Aynı donanım adresi tek makinedir**, adresi ne olursa olsun. Böylece değişen DHCP adresi yeni kayıt açmaz ve birden çok adresi olan makine tek kayıttır.
2. Donanım adresi yoksa (yalnız bağlantıdan ya da başka ağdaki tarayıcıdan görüldüyse) adres belirler. Donanım adresini sonradan biri bildirince kayıt onu alır.
3. **Tek makineye ait olmayan donanım adresi** kullanılmaz: router'ların paylaştıkları (VRRP, HSRP) ve 8'den çok IPv4 adresiyle görülen, yani başkaları adına cevap veren router.
4. **Agent'ı olan makine kayıt olmaz.** Arayüzlerinden birinin donanım adresinden ya da son 24 saatte bildirdiği adresten tanınır. Bir sunucunun adresinde başka bir donanım adresi başka bir makinedir, çünkü özel
   adresler yandaki ağda yeniden kullanılır; o donanım adresi başka adreslerle de görüldüyse aradaki router'dır.

Bunun yanıldığı yerler: her seferinde yeni donanım adresi uyduran telefon her seferinde yeni makinedir. Agent'ı olan bir sunucunun donanım adresi üzerinden ulaşılan sanal makine o sunucu sayılır. Yalnız bağlantılardan görülen, iki ayrı ağda aynı adresi taşıyan iki makine
tek kayıttır.

**Kayıt kendiliğinden kapanır:** bir agent onun donanım adresini, donanım adresi bilinmiyorsa adresini bildirince. Makine görülürken 7 gündür hiçbir agent bildirmiyorsa yeniden açılır.
Kayıt, makine en son görüldükten 90 gün sonra silinir. Organizasyon başına en çok 5000 kayıt tutulur.

Buradaki her şey, bütün sunucu verisi gibi gönderenin beyanıdır ([host-identity.md](host-identity.md)): lisans anahtarı olan biri komşu uydurabilir.

## 3. Bir ağa sormak {#_3-asking-a-network}

Bir admin **Güvenlik → Tarayıcı** altında `network` türünde hedef ekleyene kadar kapalıdır. [scanner.md](scanner.md) içindeki her şey geçerlidir: onay, zaman aralığı, en uzun süre, baskı, aynı anda tek tarama ve kurulum başkalarına açıksa operatörün izni.

- **Hangi ağlar:** özel IPv4, hedef başına en çok /22 (1022 adres) ve yalnız organizasyonun bir sunucusu son 24 saatte içinde bir adres bildirdiyse. Eklenirken ve her verilişinde denetlenir; aralığı ve büyüklüğü tarayıcı da denetler.
- **Ne yapar:** her adresin 22, 80, 135, 443, 445, 631, 3306, 3389, 5432, 6379, 8006, 8080, 8443 ve 9100 portlarına TCP bağlantısı açar; tarayıcının saniyedeki istek sayısından hızlı gitmez (varsayılan 30: bir /22 yaklaşık 8 dakika sürer). Açık olanlardan SSH'ın
  karşılamasını, web portlarında sertifikayı ve açılış sayfasının başlığını okur. Adresin adını tarayıcının DNS'inden sorar. **Başka porta hiçbir şey göndermez**, çünkü yazıcı 9100'e geleni basar. Parola denemez, açık kullanmaz, açık aramaz.
- **Kime dokunmaz:** agent'ı olan sunucuların adreslerine, bulut metadata servislerine ve kendisine.
- **Ne makine sayılır:** açık port, reddedilen bağlantı ya da tarayıcının kendi komşu tablosundaki kayıt. Ağın %90'ından fazlası (ve en az 50 adres) cevap veriyorsa yoldaki bir şey hepsi adına cevap veriyordur; o zaman tarama kısmidir ve bunlar yazılmaz.
- **Sonuç:** makineler `POST /security/scanner/jobs/{id}/machines` ile gider ve yalnız o taramanın ağındaki adresler kabul edilir. Sonra çalışma diğerleri gibi biter. Kimseyi bulamamak da tam çalışmadır.

## 4. İnsanların gördüğü ve karar verdiği {#_4-what-people-see-and-decide}

`GET /api/v1/machines` ve iki konsolda **Envanter → Agent'ı olmayan makineler**.

Sistemin **tahmini**, gerekçesi ve ne kadar güvenilir olduğuyla birlikte gelir: `likely` (SSH karşılaması adını söylüyor, sayfa başlığı söylüyor, yalnız Windows'ta ya da yazıcıda olan portlar) ya da `possible` (sistem adı vermeyen OpenSSH, yalnız 3389 portu, varsayılan ağ geçidi). Hiçbir işaret yoksa tahmin de yoktur.
Donanım adresinin sahibi yalnız hipervizörler için, kısa bir listeden yazılır; IEEE'nin kayıt listesi openlog'la dağıtılmaz.

| Durum | Anlamı |
|---|---|
| `new` | kimse karar vermedi |
| `install` | agent kurulacak; konsol kurulum komutuna götürür, adı biliniyorsa doldurulmuş olarak |
| `cannot_install` | gerekçesiyle; gerekçe zorunludur |
| `not_ours` | başkasının |
| `ignored` | bir tarihe kadar, en çok bir yıl; sonra yeniden `new` olur |

Karar makineye aittir ve adresi değişince kalır.

**Güvenlik sensörü olmayan sunucular** aynı sayfadadır: son 24 saatte veri gönderen ve [sensörü](security-sensor.md) hiç olmamış Linux sunucuları.

## 5. Yeni makinenin bulgu olması {#_5-new-machines-as-findings}

Önceki bir keşfin bulduğu makinedeki **yeni port** da aynı anahtarla bildirilir (`openlog.machine-port-new`, orta, D-187): agent'ı olmayan makine bunu kendisi söyleyemez. Bir makineye ilk bakış onun temelidir.

**Kapalı kalması gereken bir port ya da makine** için sonraki keşfi beklemek yerine dakikada bir bakmak daha iyidir: onun için TCP türünde bir sentetik kontrol ve `synthetics.check.success` metriğinde, o kontrolün `check.id` özelliğiyle, koşulu *0'ın üstünde* olan bir alarm kuralı oluşturun. Bir şey cevap verdiği anda çalar.

Varsayılan kapalıdır. Açılınca (`PUT /machines/settings`) yerleşik kural `openlog.machine-new` (orta), o andan sonra ortaya çıkan makine için bulgu açar; ama onu görenlerden biri en az **7 gündür** bakıyorsa: sunucu ilk komşularından, tarayıcı o ağa ilk bakışından beri. 7 gün
susan sunucu öğrenmeye baştan başlar. Bulgu bütün [güvenlik bulgularının](security.md) yolundan gider (orta: günlük özetle) ve biri karar verince ya da agent bildirince kapanır. Bunun için
`OPENLOG_SECURITY_RULES_ENABLED` gerekir; liste için gerekmez.

## 6. Yetkiler ve denetim kaydı {#_6-permissions-and-audit}

| Ne | Kim |
|---|---|
| listeyi okumak | sunucuları okuyabilen herkes (viewer ve üstü, API anahtarları da); `findings_writer` ve `scanner` rolleri hariç |
| karar vermek, bulguyu açmak | `security.write`: admin, owner |
| sensörü olmayan sunucular | `security.read`: admin, owner |
| tarayıcı için ağlar | `security.scanner.manage`: oturum açmış admin ve owner; cihazda [yeniden doğrulamayla](/tr/contracts/api#step-up-on-a-device) |

Denetim kaydı: `discovery.machine.decide`, `discovery.settings.update` ve hedeflerle taramalar için tarayıcının kendi olayları. Makineler ve ayar, organizasyonun veri dışa aktarımındadır.

## 7. Test edilenler {#_7-what-was-tested}

Birim testleri eşleştirmeyi, tahmini ve ayrıştırıcıları kapsar. Bir Docker ağındaki container'larla (arm64): netlink'ten ve `/proc/net/arp`'tan komşu tablosu, root olarak ve hiçbir yetki olmadan; SSH sunucusu, web sunucusu, 9100 portunu dinleyen bir program (tek bayt almadı), açık portu olmayan
bir container ve dışarıda bırakılan bir adres bulunan bir /24'ün keşfi. Envanterden kapanan kayda kadar yol ve işin alınmasından sonuca kadar bir tarama, gerçek PostgreSQL ve ClickHouse ile.

**Bunun kanıtlamadığı:** switch'li, router'lı, yazıcılı gerçek bir ağ, büyük bir ağ, birim testi dışında IPv6 komşuları ve tahminin gerçek cihazlardaki başarısı.
