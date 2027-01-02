# openlog neler yapar {#what-openlog-does}

Ürünün ekran ekran turu: her menü ve her sekme.

Konsol ve mobil uygulama **genel bakışla** açılır. Menüde hemen altında **olaylar** durur, yanında henüz kimsenin üstlenmediği olayların sayısıyla. Menünün geri kalanı yedi maddedir: Altyapı, Uygulamalar, Keşfet, Kontroller,
Güvenlik, Panolar ve Yönetim. Bir grup açılınca ekranları görünür ve siz kapatana kadar açık kalır.

Burada anlatılan her şey mevcut sürümde yapılmış ve yayınlanmış durumda.
Bilerek dışarıda bırakılanlar sonda adıyla sayılıyor, çünkü yalnızca başarıları sıralayan bir özellik listesine bakarak plan yapamazsın.

openlog **OTLP** konuşur, başka bir şey değil: ajanlar OpenTelemetry dağıtımlarıdır, yani gönderdiğin veri taşınabilir ve platformun seni kilitleyecek
özel bir veri formatı yok.

> Ekran görüntüleri demo veri setinden alındı, yani içlerindeki makineler, servisler ve incident'lar kurgusal. Ekranlar, sütunlar ve kontroller
> gerçek.

---

## Genel bakış {#overview}

Başlangıç sayfası üç soruya cevap verir: şu an bir sorun var mı, ne değişti, her şey nasıl. Kurulacak bir şey yoktur.

- **En üstte bir cümle:** "Her şey yolunda" ya da "3 şeye bakmak gerekiyor" ve bunların ne olduğu. Bilemediğini de söyler; örneğin iki saattir susan bir güvenlik sensörünü.
- **Önce bunlar:** olaylar, ani değişimler, saldırılar, kritik ya da süresi bugün dolan bulgular, sessiz sunucular, yakında dolacak diskler, başarısız kontroller ve işler, bitmek üzere olan hata payları. Bir şey tek satırdır; ne zamandan beri
  sürdüğünü ve hemen öncesinde bir deploy olduysa onu da söyler.
- **Ne değişti:** deploy'lar, openlog ve agent güncellemeleri, paketler, container'lar, sistem servisleri, kullanıcılar, gelen ve giden sunucular, kapanan olaylar.
- **Ani değişimler:** birden olağanın çok dışına çıkan değerler, normal aralıklarının üstünde çizilir.
- **Makineler ve Uygulamalar:** en yoğun sunucuların CPU, bellek, disk ve ağı adıyla, diğerleri bant olarak; en dolu diskler ve dolacakları gün. İstek, hata oranı, cevap süresi ve ziyaretler bir önceki dönemle yan yana; en yavaş ve en çok hata veren
  servisler, yeni hatalar.
- **Güvenlik** (yalnızca bulguları okuyabilen roller) **ve Kontroller:** açık bulgular ve saldırılar, izlenmeyen sunucular, son 30 günde açılan ve düzeltilen bulgular; geçmişiyle site kontrolleri, zamanlanmış işler, hedefler ve yedek.

Her sayı ve grafik, aynı aralıkla arkasındaki sayfaya götürür: son 1 saat, 24 saat ya da 7 gün. **Düzenle** ile bölümleri sürükleyerek ya da düğmelerle taşır, istemediğinizi gizlersiniz. Düzen sizin için sunucuda saklanır, telefonda da aynı görünür.
Yeni bir kurulum bunun yerine ilk sunucunun nasıl ekleneceğini gösterir.

---

## Add data {#add-data}

![Add data](../images/add-data.png)

Başlangıç noktası: neyi izleyeceğini seç ve bu sunucunun adresi ile bir lisans anahtarı dolu gelen komutu kopyala. Altyapı (Linux, macOS, Windows,
Docker, Kubernetes), APM (Go, Node.js, Python, Java, .NET, PHP) loglar (dosyalar ve journald, container'lar, tarayıcılar) ve güvenlik (sensör ve tarayıcı). Kartlar, bir adımın neye
bağlı olduğunu sonradan keşfetmene bırakmadan söyler: PHP ajanının üstünde *Set up first: Linux host* yazar.

---

## Hosts {#hosts}

![Hosts](../images/hosts.png)

Makine başına CPU, bellek, disk, load ve ajan sürümü; ajanın bildirdiği attribute'lar (`env=prod`, `region=eu-central`, `team=payments`) da filtre
olarak. Linux, macOS ve Windows, amd64 ve arm64. Veri göndermeyi bırakan makine kaybolmaz, satırını ve son görülme zamanını korur.

Bir makine altı sekmeyle açılır.

### Overview {#overview}

![Makine genel bakışı](../images/host-overview.png)

Moda göre CPU, load average, duruma göre bellek ve mount noktasına göre dosya sistemi; yanında da makinenin *ne olduğu*: işletim sistemi, mimari, ajan
sürümü, host id, etiketler, üzerinde bulunan servisler ve boşta kalan payıyla birlikte tahmini maliyeti.

### Services {#services}

![Makinenin servisleri](../images/host-services.png)

Ajanın çalışır halde bulduğu şeyler ve openlog'un onlar için yapabilecekleri: entegrasyonu açık, port ve PID'leriyle NGINX; entegrasyonu olmayan ve
PHP ajanını kuran bir butonu olan PHP-FPM. Servisler süreç ve dinlenen port üzerinden bulunur, kart hangisiyle bulunduğunu söyler.

### Containers {#containers}

![Makinenin container'ları](../images/host-containers.png)

Bu makinedeki container'lar; durum, imaj, compose servisi ve canlı CPU ile bellek. Genel ekrandaki tablonun aynısı, yalnızca host sütunu yok.

### Inventory {#inventory}

![Makinenin envanteri](../images/host-inventory.png)

Anlık görüntünün tamamı: paketler, süreçler, dinlenen portlar, systemd unit'leri, kernel modülleri, kullanıcılar, mount'lar ve bulunan servisler; kategori
başına sayılı ve anahtara veya değere göre filtrelenebilir. Gizli bilgiler makineden çıkmadan maskelenir; ortam değişkenleri ve dosya içerikleri asla
toplanmaz.

### Changes {#changes}

Bu makinede son 90 günde neyin değiştiği: portlar, kullanıcılar, paketler, unit'ler, konteynerler, mount'lar ve daha fazlası; envanter anlık görüntüleri
karşılaştırılarak bulunur. Zamana, kategoriye ve türe göre filtrele ya da bir paket yükseltmesinin açıkladıklarını gizle. Bir yükseltme, parçaları içinde
olan tek satırdır; yeniden başlatma satır bile değildir; aynı sırada olan bir deployment değişikliğin yanında gösterilir.

### Vulnerabilities {#vulnerabilities}

![Makinenin güvenlik açıkları](../images/host-vulnerabilities.png)

Bu makinenin bildirdiği paketler, yayınlanmış güvenlik bildirimleriyle eşleştirilmiş halde; önem derecesi, CVSS, EPSS ve her birini düzelten sürümle birlikte. İlk düzeltilmesi gereken en üsttedir: sahada istismar edilen, burada çalışan, ağa açık olan, sonra önem derecesi.

### Logs {#logs}

![Makinenin logları](../images/host-logs.png)

Kilitli bir `host.id` filtresiyle bu makineye daraltılmış log gezgini; önem derecesine göre gruplanmış hacim histogramı ve tam gezgine giden bir
bağlantıyla.

---

## Containers {#containers-1}

![Containers](../images/containers.png)

Docker Compose ve Kubernetes adlarıyla cgroup v2 metrikleri, durum ve yeniden başlatmalar. Yalnızca Docker değil, CRI API üzerinden containerd ve CRI-O
da. Sağlıksız ve kapanmış container'lar satırlarını korur.

![Container ayrıntısı](../images/container-detail.png)

Tek bir container: makineye karşı CPU, limitine karşı bellek, ağ ve blok I/O; ayrıca imaj, runtime, compose projesi, sağlık ve yeniden başlatma sayısı.
APM servisleri, logları ve attribute'ları bir sekme ötede.

---

## Costs {#costs}

![Costs](../images/costs.png)

Altyapının maliyeti, kendi telemetrinden tahmin edilir: toplam, saatlik, boşta kalan pay ve servislere atfedilebilen kısım, servise ve makineye göre
ayrılmış. Fiyatlar tarihli, herkese açık bir liste fiyatı tablosundan gelir. openlog'un fiyatlayamadığı makine ortalamaya sessizce katılmaz, hesap dışı
bırakılır ve bu *açıkça söylenir*.

---

## Kubernetes {#kubernetes}

![Kubernetes](../images/kubernetes.png)

Aynı ajan binary'sinin iki modundan (DaemonSet ve leader seçimli bir küme toplayıcısı) gelen küme sağlığı; client-go yok, pod başına sidecar yok. Hazır
node'lar, hazır olmayan pod'lar, sağlıksız workload'lar, ayrılabilir CPU ve bellek, türe göre workload sağlığı ve sayılarıyla birlikte son uyarı event'leri.

### Workloads {#workloads}

![Kubernetes workload'ları](../images/kubernetes-workloads.png)

Replika sağlığı, yeniden başlatmalar ve kaynak kullanımıyla Deployment, StatefulSet, DaemonSet, Job ve CronJob'lar. Kümesi veri göndermeyi bırakan bir
workload `Unknown` olur ve bu, sağlıksız olmakla aynı şey değildir.

### Pods {#pods}

![Kubernetes pod'ları](../images/kubernetes-pods.png)

Pod başına faz, hazır olma durumu, yeniden başlatmalar, node ve IP; namespace adın altında.

![Kubernetes pod'u](../images/kubernetes-pod.png)

Tek bir pod: CPU, bellek, ağ ve zaman içinde artan bir yeniden başlatma sayacı; node'u, workload'u, QoS sınıfı ve çalıştırdığı APM servisleriyle.

### Nodes {#nodes}

![Kubernetes node'ları](../images/kubernetes-nodes.png)

Node başına hazır olma durumu ve koşullar (`MemoryPressure`, `Ready`'nin yanında görünür, çünkü bir node ikisi birden olabilir); kapasite, kullanım,
kubelet sürümü ve arkasındaki openlog makinesiyle.

---

## Integrations {#integrations}

![Integrations](../images/integrations.png)

Bulunan servisler için makine başına metrik entegrasyonları: açık, yapılandırma gerekiyor, hata veya kullanılamıyor. Başarısız bir entegrasyon kırmızı bir
nokta yerine başarısızlık nedenini gösterir: `NOAUTH Authentication required` veya reddedilen bir bağlantı.

![Bulut bağlantıları](../images/integrations-cloud.png)

AWS, Azure ve Google Cloud hesaplarından yönetilen servisler; kapsamlar, sorgulanan servisler ve her bağlantının sağlığıyla.

---

## APM {#apm}

![APM](../images/apm.png)

Servis başına throughput, hata oranı, p95 ve Apdex; ajanın durumu da satırda: güncel, eski, desteklenmiyor. **Go, Node.js, Python, Java, .NET ve PHP için
ajanlar.** PHP ajanı bizim kendi C eklentimizdir, PHP 7.1–8.4'ü kapsar; Laravel, Symfony, WordPress ve worker runtime'ları (Octane, RoadRunner, Swoole,
FrankenPHP) dahil, yalnızca istek süresi değil fonksiyon düzeyinde ayrıntı verir.

### Service map {#service-map}

![Servis haritası](../images/apm-map.png)

Yapılandırmadan değil, gerçek trafikten çizilir: düğüm olarak servisler, veritabanları ve dış çağrılar; kenarlarda dakikadaki istek, hata oranı ve p95.
Her düğümün arkasındaki makineler ve container'lar bir düğme ötede.

### Error inbox {#error-inbox}

![Hata kutusu](../images/apm-errors.png)

Hatalar deploy'dan etkilenmeyen bir parmak izine göre gruplanır: paket adlarındaki içerik hash'leri, Go func literal'leri, Java lambda ve proxy numaraları,
PHP anonim sınıfları normalize edilip atılır. Böylece "aynı hata" sürümler boyunca aynı satır olarak kalır. Her grubun bir durumu (`unresolved` / `resolved`
/ `ignored`), atanan kişisi, yorumları ve etkinlik geçmişi vardır. Çözüldükten sonra geri gelen grup **kendini yeniden açar** ve *Regressed* olarak
işaretlenir. Tarayıcı hataları da aynı kutuya düşer; frontend için bilerek ikinci bir kutu yok.

### Agent versions {#agent-versions}

![Ajan sürümleri](../images/apm-agents.png)

Her servisi hangi ajanın raporladığı ve en son kararlı ile desteklenen en eski sürüme göre güncel olup olmadığı. Üçüncü taraf OpenTelemetry SDK'ları oldukları
gibi listelenir. openlog dil ajanlarını kendiliğinden güncellemez, çünkü onlar senin bağımlılıklarındır; bu yüzden ekran, aksini iddia etmek yerine Renovate
ve Dependabot'a bağlantı verir.

### Bir servis, baştan sona {#a-service-end-to-end}

![Servise genel bakış](../images/apm-service-overview.png)

Throughput, gecikme yüzdelikleri, hata oranı ve Apdex; grafiklerde deployment işaretleri ve servisin çalıştığı makineler, container'lar ve pod'larla. Apdex T
eşiği görünür ve düzenlenebilir, çünkü eşiğini göremediğin bir skor tartışamayacağın bir sayıdır.

![Transaction'lar](../images/apm-service-transactions.png)

Transaction başına throughput, ortalama, p95, hata oranı, Apdex ve toplam süredeki pay; harcanan süreye göre sıralı, çünkü "neyi düzeltmeliyim" sorusunu
cevaplayan sıra budur.

![Servisin hataları](../images/apm-service-errors.png)

Aynı hata kutusu, bu servise daraltılmış halde.

![Veritabanları](../images/apm-service-databases.png)

Bu servisin çalıştırdığı sorgular; throughput, gecikme ve süre payıyla (burada tek bir `pg_sleep` sorgusu veritabanı süresinin %96,6'sını alıyor) ve
veritabanı sunucusunun kendi görünümüne bir bağlantıyla.

![Odaklanmış servis haritası](../images/apm-service-map.png)

Bu servis ve doğrudan bağımlılıkları; grafik üzerinde vurgulayabileceğin bir transaction yoluyla.

![Trace'ler](../images/apm-service-traces.png)

Bu servisin trace'lerini transaction'a, süre sınırlarına, span attribute'larına göre veya yalnızca hataları ara.

---

## Browser {#browser}

![Tarayıcı uygulamaları](../images/rum.png)

Gerçek kullanıcı izleme: uygulama başına sayfa görüntülemeleri, oturumlar ve hatalar. SDK bağımlılıksızdır ve gzip'li haliyle yaklaşık 10 KB'tır.

### Overview {#overview-1}

![Tarayıcı genel bakışı](../images/rum-app-overview.png)

**Core Web Vitals** (LCP, INP, CLS, FCP, TTFB), yayınlanmış eşiklere karşı p75 üzerinden puanlanır. Bu eşikler burada ayar değil sabittir, çünkü programın
amacı her yerde aynı şeyi ifade eden bir sayıdır. Oturum **bir kişi değil, bir ziyarettir**: süresi dolan, sekme başına rastgele bir id. Birini ziyaretler arasında tanımak ise DAU ve retention'ın dayandığı ayrı ziyaretçi id'sinin işidir; bu varsayılan olarak açıktır ve [onay gerektirebilir](/tr/guide/product-analytics#_4-rıza-konusunda-karar-ver).

### Pages {#pages}

![Tarayıcı sayfaları](../images/rum-app-pages.png)

Rota başına görüntüleme, ortalama, p75, p95, TTFB, LCP p75 ve hatalar. Sayfa görüntülemesi trace'in kökü olduğu için tek bir trace tıklamadan backend'inden
geçip veritabanına kadar uzanır.

### Sessions {#sessions}

![Tarayıcı oturumları](../images/rum-app-sessions.png)

Süreleri, sayfa görüntülemeleri, hataları, giriş rotası ve tarayıcısıyla ziyaretler.

### Crashes {#crashes}

Mobil SDK'lardan yakalanmamış exception'lar ve native crash'ler, her sürümün crash-free oranıyla. [Crash raporlamaya](/tr/guide/crash-reporting) bak.

### Analytics {#analytics}

Her uygulama için DAU, WAU, MAU, yeni kullanıcılar, cohort'a göre retention, event'ler ve trafik kaynakları; funnel'lar API üzerinden. [Ürün analitiğine](/tr/guide/product-analytics) bak.

iOS (Swift), Android (Kotlin/JVM), Flutter (Dart) ve Unity için mobil SDK'lar ekranları, hataları, özel event'leri ve kimliği aynı hattan raporlar. Mobil uygulamanın
origin'i olmadığı için mobil anahtar origin'le değil, bir uygulama izin listesiyle sınırlanır.

---

## Profiling {#profiling}

![Profiling](../images/profiles.png)

Servis başına CPU ve allocation profilleri, örnek sayıları ve toplamlarıyla. Tür asla tahmin edilmez: nanosaniye ve bayt toplanamaz, bu yüzden tek bir sayıda
asla toplanmazlar.

![Flame graph](../images/profiles-flame.png)

Sürenin nereye gittiği, frame frame; herhangi bir alt ağaca yakınlaştırılabilir.

![Fonksiyonlar](../images/profiles-functions.png)

Fonksiyon başına self time, yani en içteki frame'e atfedilen değer (bir profile sorulan ilk soru budur); her fonksiyonun payı ve örnek sayısıyla.

**Go** ajanı varsayılan olarak profil çıkarır: maliyeti bir çekirdeğin yüzde birkaçıdır ve kimsenin profilini çıkarmadığı bir servisin yavaş span'inin
açıklaması yoktur. **Node.js** ajanı V8'den örnek alır ve varsayılan olarak kapalıdır (`OPENLOG_PROFILING=true`), çünkü güncelleyen herkes için yeni bir
sinyali açmak, kimse istemeden sakladıkları veriyi katlardı.

Enstrümante *edilmemiş* her şeyin (veritabanı, PHP-FPM havuzu, cron işi, kernel thread'i) de profili çıkarılabilir; bunu `install.sh`'ın ajanın yanına kurduğu
ayrı bir **eBPF tüm makine profilleyicisi** yapar (`--no-ebpf-profiler` onu dışarıda bırakır). Makinedeki her süreçten örnek alır ve frame'leri her binary'nin
sembollerinden adlandırır. Ayrı bir pakettir çünkü altyapı ajanının bilerek sahip olmadığı `CAP_BPF` ve `CAP_PERFMON` yetkileriyle çalışır; onu hiç kurmayan
bir operatör bu duruşu aynen korur. Bu profil çıkarmadır, otomatik enstrümantasyon değil: span değil, flame graph üretir.

---

## Databases {#databases}

![Databases](../images/databases.png)

İki görünüm var. **Uygulamalardan**, her servisin statement'larını APM ajanlarının ölçtüğü haliyle, veritabanına bağlanmadan listeler: throughput, gecikme, süre payı ve ajanda açıksa çalıştırma planı. **Sunuculardan**, altyapı ajanlarının izlediği veritabanı sunucularının sorgu performansıdır: saniyedeki çağrı, ortalama gecikme, ortalama aktif oturum ve baskın bekleme. Bekleme nedenleri ve oturumlar için bu ikinci görünüm gerekir, çünkü bunları tek bir uygulama göremez.

### Activity {#activity}

![Veritabanı etkinliği](../images/database-activity.png)

Zaman içinde bekleme türüne göre aktif oturumlar (CPU bekleme yok demektir, oturum çalışıyordur); süre payına göre sıralı wait event'leri ve yükü taşıyan
sorgularla.

### Queries {#queries}

![Veritabanı sorguları](../images/database-queries.png)

Toplam süredeki paya göre normalize edilmiş sorgular; çağrılar, ortalama gecikme, çağrı başına satır ve hatalarla. En yavaş sorgu nadiren en pahalı olandır
ve bu tablo ikisini de gösterir.

### Sessions {#sessions-1}

![Veritabanı oturumları](../images/database-sessions.png)

Engelleme zincirleri zincir olarak: engelleyen oturum, neyi beklediği, ne kadar süredir transaction içinde boşta durduğu ve arkasında takılan oturumlar.

---

## SLOs {#slos}

![SLOs](../images/slos.png)

7, 28 veya 30 günlük kayan pencerelerde erişilebilirlik veya gecikme hedefleri; SLI, kalan error budget ve güncel burn rate ile.

![SLO ayrıntısı](../images/slo-detail.png)

Pencere boyunca error budget ve alarmın arkasındaki **multi-window multi-burn-rate** pencereleri: hızlı bir pencere (1 sa / 5 dk) ve yavaş bir pencere
(6 sa / 30 dk), her biri tetiklendiği oran ve şu anda yanıp yanmadığıyla. Bütçeler ve burn rate'ler, güvenmek zorunda kalacağın bir tabloya önceden
hesaplanmaz, sorgu anında hesaplanır.

---

## Synthetics {#synthetics}

![Synthetics](../images/synthetics.png)

Endpoint'lerini çağıran ve uptime'ı, gecikmeyi ve dönen cevabı kaydeden zamanlanmış kontroller; hem sonuç *hem de* sıradan metrik olarak, yani mevcut alarm
kuralların ve dashboard'ların hiç değişmeden üzerlerinde çalışır. Kontrol türleri HTTP, TCP, DNS ve TLS sertifika süresidir.

![Sentetik kontrol ayrıntısı](../images/synthetic-detail.png)

Tek bir kontrol: uptime, çalışma ve hata sayıları, gecikme yüzdelikleri, çalıştığı konumlar ve bir sonraki çalışma zamanı.

---

## Job monitoring {#job-monitoring}

![Job monitoring](../images/jobs.png)

Cron işleri ve heartbeat'ler: iş çalıştığını bildirir, çalışmadığında openlog fark eder. Gecikmiş bir iş, kimse bakmak zorunda kalmadan `Late` olur.

![İş ayrıntısı](../images/job-detail.png)

Crontab satırının sonuna yapıştıracağın tek satır (`$?` hem işin çalıştığını hem de başarılı olup olmadığını bildirir); çalışma geçmişi, süreler, gecikme ve
son çıktıyla. Ping URL'si crontab'da durduğu için doğası gereği herkese açıktır; ekran bunu söyler ve değiştirmeyi önerir.

---

## Vulnerabilities {#vulnerabilities-1}

![Vulnerabilities](../images/vulnerabilities.png)

Sunucularınızın zaten bildirdiği paketler, yayınlanmış güvenlik duyurularıyla eşleştirilir ve yapılacak iş olarak listelenir: bir satır, bazı sunucularda güncellenecek tek bir
paket ya da kernel'i güncelleme, reboot veya temizlik bekleyen tek bir sunucudur. Önce sahada istismar edilenler (CISA'nın KEV kataloğu), sonra çalışan ve ağa açık olanlar,
sonra kritik ve yüksek olanlar gelir. Satırı açınca sunucular, CVE'ler, cevabın neye dayandığı ve kopyalanacak komut görünür; openlog komutu hiçbir zaman çalıştırmaz.

Bazen güncelleme hiçbir şey yapmaz; anlaşılabildiği yerde satır nedenini söyler. Dağıtımın **artık derlemediği** bir paket hiç düzeltme almaz, yapılacak iş onu
kaldırmaktır: ilk komut yalnızca onunla birlikte nelerin gideceğini gösterir. Paket hold'da (sürümü sabitlenmiş) da olabilir, düzeltme sunucunun depolarına henüz ulaşmamış da. Bunu
infra agent'ın Debian ve Ubuntu'da apt'nin paket listelerini okuması sağlar; diğerlerinde satır, depoların ne sunduğunu gösteren bir komut verir.

Şimdi bir şey yapamayacağınız kayıtlar listenin altında, açılabilen bir sayıdır: henüz düzeltmesi olmayanlar, yalnızca abonelere açık düzeltmeler, çalışmayan eski
kernel'ler, orta ve düşük önemdekiler. İstismar edilen bir açık, düzeltmesi olmasa da her zaman listelenir. openlog'un kontrol edemediği sunucular temiz diye değil, kapsam
dışı diye gösterilir. **Tüm CVE'ler**, duyuru başına bir satırlık listedir; EPSS'i ve paket ya da CVE araması vardır.

![Güvenlik açığı ayrıntısı](../images/vulnerability-detail.png)

Tek bir bildirim: hangi makinelerde var, hangi pakette ve kurulu sürümün yanında düzeltilmiş sürüm.

**Uygulamaların kütüphaneleri** aynısını servislerinin içindeki kütüphaneler için yapar: Node.js, Go, PHP ve Python agent'larının bildirdiği npm, Go, Composer ve PyPI paketleri. Agent'ın
kullanımda gördüğü kütüphaneler, yalnızca kurulu olanlardan önce gelir. Java, .NET ve diğer agent'lar kütüphaneleri henüz bildirmiyor. Bkz.
[Uygulama kütüphaneleri](/tr/contracts/apm#_14-application-libraries).

---

## Logs {#logs-1}

![Log gezgini](../images/logs.png)

Üst düzey alanlar, attribute'lar, resource attribute'ları ve JSON gövdeleri üzerinde tek bir filtre modeli; on altı operatör ve OR grupları. Log, trace ve
metrik gezginlerinde aynı model geçerli, anahtar ve değer otomatik tamamlaması da veri gelirken oluşturulan bir indeksten gelir. **Log kalıpları** milyonlarca
satırı geldikleri birkaç şablonda kümeler, böylece bir sıçrama sana *neyin* sıçradığını gösterir. Yakınlaştırmak için histogram üzerinde sürükle.

---

## Traces {#traces}

![Trace gezgini](../images/traces.png)

Aynı filtre modeliyle span'ler; herhangi bir anahtara göre gruplanır ve grafiğe dökülür, pencere üzerinde süre yüzdelikleri vardır, yalnızca kök span'ler ve
önce en yavaşlar birer tıklamadır.

![Trace ayrıntısı](../images/trace-detail.png)

Şelale, seçili span'in attribute'ları ve o trace'in logları aynı ekranda. **Log ↔ trace** geçişi iki yönde de çalışır, metrik grafiğindeki **exemplar**'lar da
veri noktasını üreten trace'e doğrudan atlar.

---

## Metrics {#metrics}

![Metrik gezgini](../images/metrics.png)

Türü, birimi, temporality'si, seri sayısı ve onu raporlayan servislerle her OTLP metriği. Herhangi bir attribute'a göre filtrele, topla ve grupla, birkaç sorgu
ekleyip formülle birleştir. Grafikteki noktalar **exemplar**'lardır: metrik ölçülürken kaydedilen trace'ler, her biri bir bağlantı.

---

## Query {#query}

![OQL](../images/query.png)

Sorgu dili **OQL**'dir: `SELECT count(*) FROM Log FACET severity TIMESERIES`. Bir beyaz liste üzerinden parametreli ClickHouse SQL'ine derlenir, organizasyon
başına limitlerle salt okunur bir kullanıcı olarak çalışır ve sözdizimi hatalarını bayt konumuyla bildirir. Her sonuç neye mal olduğunu söyler (okunan satır,
milisaniye, bucket boyutu, tablo), yani pahalı sorgu herkesin gözü önünde pahalıdır. Şemayı henüz bilmiyorsan rehberli bir oluşturucu sorguyu senin için yazar;
sorgu metni URL'de durur, yani bir bağlantı paylaşılmış bir cevaptır.

---

## Dashboards {#dashboards}

![Dashboards](../images/dashboards.png)

OQL'den yapılan dashboard'lar; satır başına görünürlük, içerik özeti ve dışa aktarma.

![Dashboard](../images/dashboard.png)

12 sütunlu bir ızgarada çizgi, alan, çubuk, tablo, billboard, pasta, heatmap ve markdown; değişkenler, widget'lar arası filtreler, birkaç sayfa, sürüm geçmişi
(diff ve geri yükleme), içe/dışa aktarma, süresi dolan herkese açık paylaşım bağlantıları ve e-postayla zamanlanmış PDF kalitesinde PNG raporlarla. Bir billboard
önceki dönemle karşılaştırabilir ve bunu belirtir.

Mobil uygulama da pano hazırlar ve paylaşır. Widget'ları tek sütunda, okuma sırasıyla gösterir. Oklar bu sırayı, **Boyut** web'deki ızgarada genişlik ve
yüksekliği değiştirir; yalnız yer açması gereken widget kayar. Siz düzenlerken panoyu başkası kaydettiyse hiçbir şeyin üzerine yazılmaz: uygulama yeniden
yüklemenizi ister.

---

## Inventory {#inventory-1}

![Envanter araması](../images/inventory.png)

Tüm filoya tek soru (*hangi makinelerde openssl var?*), ajanların zaten gönderdiği anlık görüntülerden cevaplanır; makine başına kurulu sürümle birlikte.

**[Agent'ı olmayan makineler](/tr/contracts/discovery)** ağlarınızda olup openlog'da olmayanı gösterir: sunucularınızın komşu tablosundan ve bağlantılarından zaten tanıdığı makineler ve bir admin isterse tarayıcının özel bir ağda buldukları.
Her birinde sistemin tahmini gerekçesiyle, kimin ve ne zamandan beri gördüğü yazar; agent kurulacak mı, kurulmayacaksa neden, siz karar verirsiniz. Agent veri gönderince kayıt kendiliğinden kapanır. Güvenlik sensörü olmayan sunucular da aynı sayfadadır.

---

## Fleet {#fleet}

![Fleet](../images/fleet.png)

Ajan sürümleri, güncelleme yeteneği ve kademeli yayılımlar. **Her şey için tek sürüm** (backend, arayüz, chart, imajlar ve ajanlar) imzalı bir release manifesti
olarak yayınlanır ve bir şey sunulmadan önce kataloğun imzası doğrulanır. Yayılımlar dalgalar halinde ilerler (%10 → %50 → %100), bakım pencerelerine uyar,
hata oranında otomatik durur ve adı belli bir sürüme geri alınabilir. Tek bir makine bekletilebilir veya sabitlenebilir. Kendini güncelleyemeyen ajanlar
(container'lar) başarısız olarak raporlanmak yerine ayrı sayılır.

**Host kimliği.** Her infra ajanı gönderdiğini makineden hiç çıkmayan bir anahtarla imzalar ve openlog her host'u kendi anahtarına bağlar. Çalınmış bir
lisans anahtarı o zaman host'larından biri adına veri göndermeye yetmez. Gözlemle başlar; ne zaman zorunlu olacağına sen karar verirsin
([rehber](/tr/operations/host-identity)).

---

## Güvenlik bulguları {#security-findings}

Host'larının sistem logları üzerindeki kurallar yeni adreslerden girişi, tahmin edilen parolayı, beklenmeyen sudo'yu, yeni ayrıcalıklı hesabı, silinen logu ve
şüpheli komutu bulur. Kendi tarayıcılarının sonuçları API ile SARIF ya da JSON olarak gelir. Her bulgunun önemi, düzeltme hedefi, sahibi ve geçmişi vardır;
risk kabulünün her zaman bir bitiş tarihi olur. Birden çok bulguyu çözmek önce sorar ve geri alınabilir. Ciddi olaylar alarm kanallarına bir dakika içinde, critical olanlar anında, kalanı günde bir kez ulaşır; neyin ciddi sayılacağını sen seçersin. Yalnızca admin ve owner görür. Host'ların
journal'ını ya da `auth.log`/`secure` dosyasını göndermesi gerekir; infra agent bunu `logs.journald.enabled` açıkken yapar. Bkz.
[Güvenlik bulguları](/tr/contracts/security).

Bulgu, açıldığı anda openlog'un bildiklerini söyler: komut, onu neyin başlattığı, container ya da servis, kullanıcı ve nereden giriş yaptığı. Genel bir adres için adını, ağını ve ülkesini, kendi host'un olup olmadığını ve herkese açık bir kötü adres listesinde
bulunup bulunmadığını ekler. Bir adresi, bir dosyayı ya da tek host üzerinde bir kullanıcıyı veya programı paylaşan bulgular tek zaman çizelgeli bir **saldırı** olarak görünür ve birlikte ele alınır. Bulgunun mesajı da aynı bilgiyi taşır; Telegram'da bulguyu
üstlenmek için [düğmeleri](/tr/guide/telegram-alerts#buttons-under-security-findings) olabilir.

İsteğe bağlı bir container olan `openlog-scanner`; host'larını (OpenVAS), alan adlarını (Nuclei, SPF, DKIM, DMARC, sertifika kayıtları), container image'larını (Trivy) ve GitHub hesaplarını bir takvime göre,
her seferinde tek hedef olarak ve yalnızca bir admin'in izin verdiklerini tarar. Varsayılan olarak kapalıdır ve onay ister, çünkü testler taradıkları şeyde komut çalıştırabilir. Konsoldan alınan tek komutla kurulur ve kimsenin görmediği kendi API anahtarını alır. Bkz.
[Güvenlik tarayıcısı](/tr/operations/scanner).

**AI ile inceleme**, AI'dan bir bulguya bakmasını ister: öncesinde ve sonrasında host'ta ne oldu, adres başka yerde görüldü mü, daha önce ne karar verildi. Kararı, her biri dayandığı kontrolle birlikte gerekçeleri ve
yapılacakları görürsün. Varsayılan olarak kapalıdır, yalnızca okur ve hiçbir bulguyu değiştirmez. Kendi Anthropic API anahtarını ya da openlog'un yanında, senin oturum açtığın bir aracı başlatan inceleyiciyi kullanır. Telegram'da bir düğme inceleme ister, `/sor` ise "web-1'e dün gece kim girdi?" gibi soruları cevaplar. Bkz. [Bulguları AI ile inceleme](/tr/operations/security-review).

Bulgudaki **Adresi engelle**, adresi bir saatten 7 güne kadar güvenlik duvarında engeller: güvenlik duvarının çektiği bir listeyle, pfSense'te ya da Cloudflare'de. Her engeli bir kişi parolasıyla onaylar; openlog kendiliğinden engellemez ve hiçbir sunucuda işlem yapmaz. Kendi
adreslerin, büyük proxy'ler ve koruduğun adresler reddedilir. Güvenlik duvarı tanımlayana kadar kapalıdır. Bkz. [Bir adresi güvenlik duvarında engelleme](/tr/operations/blocking).

**Öğrenme ve beklenen girişler:** üç kural bir host'ta neyin normal olduğunu 7 gün öğrenir. Konsol bunu söyler, öğrendiklerini gösterir ve öğrenmeyi bitirmeni sağlar. Girişleri ve `sudo` kullanımlarını tek tek ya da listeden beklenen olarak işaretle; katı kipte geri kalan her şey bildirilir. Bkz.
[Kim giriş yapıyor ve neyi bekliyorsunuz](/tr/guide/expected-logins).

**Kendi kuralların** bir formla yazılır: logdaki bir satırdan başla, bulgunun ne diyeceğini söyle ve kaydetmeden önce kuralın saklanan loglarında ne yapacağını gör. Bkz. [Kural yazma](/tr/guide/write-a-rule).

**Uyum**, CIS Controls v8, ISO/IEC 27001:2022 Ek A ve KVKK teknik tedbirlerinin hangi maddelerinin bir kısmını openlog'un izlediğini ve neyin açık olduğunu gösterir. Sertifika değildir; hiçbir şeyin
izlemediği maddede "İzlenmiyor" yazar. "3 açık" o üçüne götürür.

**Rapor**, son 30 günü, 90 günü ya da bir yılı denetçi veya yönetici için tek sayfada toplar: açık bulgular, ne kadar hızlı düzeltildikleri, saldırılar, kabul edilen riskler ve neyin izlenmediği. Yazdırın ya da yazdırma
penceresinde PDF'i seçin. Kabul edilen risk ya da bir kişinin yalnızca kapattığı bulgu düzeltilmiş sayılmaz ([ne neye sayılır](/tr/contracts/security#_17-report-and-fix-times)).

Her sunucuda admin ve owner için bir **Güvenlik** sekmesi vardır: sensör olsun olmasın önce açık bulgular, sonra sensör ya da nasıl kurulacağı.

Linux için isteğe bağlı **[güvenlik sensörü](/tr/guide/security-sensor)** logların söylemediğini görür: değişen SSH anahtarı, sudo kuralı, PAM, hesap, cron işi, servis ve setuid programlar, hiçbir paketin olmayan yeni programlar, ağa bağlı shell'ler, öğrenip sizin onayladığınız
izin listesinin dışındaki bağlantılar. Sunucunun ayarlarını da ölçer ve kritik bir anda sunucunun hâlini yazar. Yalnız okur, hash gönderir, içerik göndermez; susması da bulgudur.

**[Özel kontroller](/tr/guide/custom-checks)** kendi veriniz hakkındaki kurallardır: bir sunucunun kendi veritabanında çalıştırdığı salt okunur bir sorgu (örneğin işlemlerinin toplamını tutmayan bakiye) ya da hassas bir tabloya
kimin yazdığını, yetki değiştirdiğini ya da yeme dokunduğunu bildiren bir izleme. openlog'da yazılan bir sorgunun orada çalışıp çalışmayacağına sunucunun sahibi karar verir.

**[Program kaynağı](/tr/guide/program-origin)** çalışanları CI'ınızın ürettikleriyle karşılaştırır: hiçbir build'den çıkmamış program ya da container image bulgu, CI'ınızın programının yerine geçen ise kritik bulgudur. GitHub Actions, GitLab CI ve Jenkins için hazır adımlar vardır. Önizleme,
açmadan önce neyin bildirileceğini gösterir.

**[E-posta göndericileri](/tr/guide/dmarc)** alan adlarınızla ilgili DMARC raporlarını bir posta kutusundan, dosyadan ya da API'den okur: adınıza kim gönderiyor, ne geçiyor ve politikayı sıkılaştırmak ne zaman güvenli.

## Alerts {#alerts}

![Incident'lar](../images/alerts-incidents.png)

Durum, önem derecesi, onları açan koşul ve ne kadar süredir açık olduklarıyla incident'lar. Başlık neyin nerede olduğunu kendi dilinizde
söyler: *web-1: CPU %94 (sınır %90)*; yani liste bir satır açmadan okunur.

![Incident](../images/alerts-incident.png)

Tek bir incident: önce **Üstlen**, sonra sınır çizgisiyle birlikte değerin grafiği ve sunucuya, o andaki loglara ve önceki bir günde sunucuda değişenlere giden bağlantılar. Altında
onunla birlikte değişen metrikler, not ekleyebileceğiniz bir zaman çizelgesi ve başarısız olup yeniden denenenler dahil kanal başına teslim denemeleri var.

**[Ani değişimler](/tr/guide/sudden-changes)** kural istemez. openlog her servis, web sitesi, sunucu ve log için neyin normal olduğunu öğrenir, birden değişeni bildirir: üçe katlanan cevap süresi, düşen ziyaretçi sayısı, hatayla dolan log.
Birlikte olanlar tek incident olur; ilk başlayan ve öncesindeki deployment yazar. Her birinin normal aralığıyla bir grafiği ve *bu normal* diyen bir düğmesi vardır.

![Kurallar](../images/alerts-rules.png)

Tür, önem derecesi, durum ve son değerlendirmeyle kurallar. Kapatılmış bir kural bayat bir `OK` göstermek yerine değerlendirilmediğini söyler.

![Yeni kural](../images/alerts-rules-new.png)

On bir kural türü: metrik eşikleri, log eşleşmeleri, no-data, discovery event'leri, APM (hata oranı, gecikme, Apdex), APM sessizliği, APM hata grupları, OQL,
**SLO burn rate**, **baseline anomaly** ve **envanter değişiklikleri** (yeni bir port, kullanıcı ya da servis). Her birinde histerezis, `for`/toparlanma pencereleri, flapping koruması, yeniden bildirim ve çok boyutlu gruplama var.

![Şablonlar](../images/alerts-templates.png)

Makineler, container'lar, APM servisleri, Kubernetes ve tek tek entegrasyonlar için hazır kurallar: parametreleri gir, önizlemeye bak, kuralı oluştur veya
editörde açıp devam et.

![Kanallar](../images/alerts-channels.png)

Slack, e-posta, imzalı webhook'lar, Microsoft Teams, **PagerDuty** (Events API v2), **Opsgenie** ve [**Telegram**](/tr/guide/telegram-alerts); her biri satırdan, oluşturulurken ve kural formunun içinden test edilebilir ve kanal kapalıyken
bildirim kaybolmasın diye bir outbox vardır.

![Yönlendirme](../images/alerts-routing.png)

Bir incident'ın hangi kanallara ulaşacağına eşleşen ilk kural karar verir: önem derecesi, servis, kural türü, etiketler veya yerel saate göre. Eşleşme yoksa
alarm kuralının kendi kanallarına bildirilir.

![Sessize alma pencereleri](../images/alerts-mutes.png)

Tekrarlı, senin saat diliminde, yaz saati uygulaması hesaba katılmış, tüm kurallara veya tek bir koşula uygulanan sessize alma pencereleri; ayrıca tekrarlı
bir sessize almanın atladığı adlandırılmış tarih listeleri olan **tatil takvimleri**.

Her geçiş bir kez değerlendirilir: değerlendirme fencing'li bir PostgreSQL lease'i altında çalışır, yani iki replika sana birden bildirim gönderemez. Teslimat en az bir kezdir: openlog gönderirken ölürse mesaj iki kez gelebilir.

---

## Settings {#settings}

![Organizasyon](../images/settings-organization.png)

Organizasyonlar tenant'tır ve tenant **yalnızca** kimliği doğrulanmış kullanıcıdan gelir: hiçbir endpoint tenant parametresi kabul etmez, sorgu katmanı koşulu
kendisi ekler. Destek erişimi sen 24 saat veya 7 gün için verene kadar kapalıdır, veri dışa aktarımı da sinyal başına isteğe bağlıdır.

![Profil](../images/settings-profile.png)

Tüm organizasyonlardaki hesabın, kendin için bir veri talebi ve tek bir buton yerine e-posta ile parolanı soran hesap silme.

![Üyeler](../images/settings-members.png)

Dört rol, 7 gün sonra süresi dolan davetler. SMTP ayarlıysa davet e-postayla gider, değilse bağlantıyı sen gönderirsin.

![Lisans anahtarları](../images/settings-license-keys.png)

Ajanların ve OTLP exporter'larının kimlik doğrulamak için kullandığı ingest anahtarları; son kullanım ve iptal ile. İptal edilen anahtarlar listede kalır.

![API anahtarları](../images/settings-api-keys.png)

Script'ler ve entegrasyonlar için anahtarlar; her birinin kendi rolü ve son kullanma tarihi vardır. Yapılandırmayı değiştirebilen bir rol vermediğin sürece
anahtar yalnızca veri okur.

![Tarayıcı anahtarları](../images/settings-browser-keys.png)

RUM SDK'sının herkese açık anahtarları; gizlilikle değil, origin izin listesi, dakikadaki event sayısı ve örneklemeyle sınırlanır. Tarayıcı anahtarı web
sayfasının içinde gelir ve doğası gereği herkese açıktır, bu yüzden openlog internetin zaten sahip olduğu bir şeyi döndürmeye zorlamak yerine onu gösterir.

![Source map'ler](../images/settings-source-maps.png)

Derlemenin ürettiği `.map` dosyasını yükle, tarayıcı stack'leri okunur hale gelsin: `at n (main.3f2a1b9c.js:1:842)` yerine `at greet (src/app.ts:5:3)`.
Map'ler dosya adıyla eşleşir ve asla geri sunulmaz; yalnızca stack'i açmak için okunurlar.

![Güvenlik](../images/settings-security.png)

Parola değiştirme ve hesabına giriş yapmış tüm tarayıcılar; her biri iptal edilebilir.

![Tekli oturum açma](../images/settings-sso.png)

SLO ve back-channel logout ile OIDC ve SAML; dört adımlı sihirbazla kurulur, DNS TXT kaydıyla doğruladığın e-posta alan adları üzerinde, SCIM provisioning ve
gruptan role eşlemeyle.

![Denetim logu](../images/settings-audit-log.png)

Kim neyi değiştirdi: üyeler, davetler, anahtarlar, fleet, alarmlar ve ayarlar; yapan kişi, işlem ve döneme göre filtrelenebilir, her satırda IP adresiyle.

![APM örneklemesi](../images/settings-apm-sampling.png)

Trace tamamlandıktan sonra karar verilen tail sampling: temel bir oran üzerinde sıralı kurallar (her hatayı tut, bir servisin yavaş isteklerini tut, adı verilen
bir servis kümesini tut, health check'leri %1'e indir), bir span hızı tavanıyla. Eşleşen ilk kural kazanır ve **Preview on last hour**, kaydetmeden önce bir
politikanın neyi tutacağını tahmin eder. Tutulan span'ler ağırlıklandırılır, böylece APM sayıları doğru kalır.

![Kullanım](../images/settings-usage.png)

Faturalama dönemi için planın limitlerine karşı alınan veri, aktif makineler, kullanıcılar ve sorgu hesaplaması; dönem sonu tahmini, saklama süresiyle sinyal başına
döküm ve CSV veya JSON dışa aktarma.

![Durum sayfası](../images/settings-status-page.png)

openlog kurulumunun incident'larını ve bakım pencerelerini herkese açık bir durum sayfasında yayınla (varsayılan kapalı). Bileşenler sabittir: ingest, sorgu API'si, alarm ve işleme; kendi servislerini ekleyemezsin. Bileşen sağlığı ve uptime otomatik kontrollerden gelir.

---

## Kendin çalıştır {#run-it-yourself}

- Tek makinede Docker Compose veya kümede Helm chart'ı ile **deploy et** (Strimzi, Altinity ve CNPG operatörleri); katmanlı depolama soğuk veriyi S3'e taşır.
- Güncelleyici bir PostgreSQL yedeği alır, expand/contract migration'larını uygular, yeni sürümün sağlığını kontrol eder ve başarısızlıkta **geri alır**.
- Alarm kuralları, kanallar, yönlendirme, SLO'lar ve dashboard'lar için **Terraform provider**; bir yapay zeka asistanının telemetrini salt okunur sorgulayabilmesi
  için **MCP sunucusu**.
- Tenant başına saklama süresi, veri dışa aktarma ve sonunda sertifikayla silme.

---

## Burada olmayanlar {#what-is-not-here}

Plan yapabilesin diye bilerek adıyla sayılıyor:

- **eBPF otomatik enstrümantasyon:** yapılmadı. Bir süreci koduna dokunmadan enstrümante etmek ileriki bir kilometre taşı. Yukarıdaki eBPF profilleyici span değil,
  flame graph üretir.
- **Session replay:** kapsam dışı.
- **Bulut faturası:** maliyet ekranları kendi telemetrinden tahmin yapar; openlog bir sağlayıcının faturasını asla okumaz ve yalnızca compute fiyatlanır.
- **Sentetik kontroller tek bir konumdan çalışır:** openlog sunucusunun kendisi.
- **`rum` alarm kural türü yok** ve bu bilerek böyle: `oql` kural türü herhangi bir OQL sorgusunu çalıştırır, RUM sayfa görüntülemeleri, vitals ve oturumlar da OQL
  event türleridir, yani onlar için alarm kurmak ayrı bir kural türü gerektirmez.

Bunların herhangi biri hakkında daha fazla ayrıntı: [kontratlar](https://github.com/onuragtas/openlog/blob/master/docs/contracts/) her sinyali, endpoint'i ve garantiyi
anlatır, [yol haritası](https://github.com/onuragtas/openlog/blob/master/docs/plan/06-roadmap.md) da neyin doğrulandığını ve neyin hâlâ açık olduğunu listeler.
