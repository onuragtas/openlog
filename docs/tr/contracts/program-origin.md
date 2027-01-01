# Sözleşme: Çalışan programların kaynağı (D-176)

Production'da çalışan şey CI'dan mı geliyor? CI ne ürettiğini, host'lar neyin çalıştığını söyler; openlog hash'leri karşılaştırır. Birinin elle kopyaladığı, host üzerinde derlediği ya da sızma sonrası değiştirdiği programın hash'i hiçbir build'den çıkmamıştır.
Kurulumu [rehberdedir](/tr/guide/program-origin).

Bu dosya `internal/security/origin*.go`, `security_builds`, `security_build_artifacts` ve `security_origin_*` tabloları (`0145_security_program_origin.sql`), `openlog.security.programs` sensör olayı ve `/api/v1/security/origin` ile `/api/v1/security/builds`
altındaki API için bağlayıcıdır.

## 1. Neyi gösterir, neyi göstermez {#_1-what-it-shows-and-what-it-does-not}

- Diskte duranı değil, **çalışanı** karşılaştırır. Değiştirilen bir dosya, servisi yeniden başlayınca görülür.
- CI'a güvenir. CI'ın anahtarını elinde tutan ya da pipeline'ı değiştirebilen biri her programı doğru gösterebilir.
- **Yorumlayıcıyla çalışan servisler kapsam dışıdır** (Python, Node.js, PHP, Java, shell): kodları tek dosya değildir ve `node` programının hash'i onlar hakkında bir şey söylemez. "Kontrol edilemiyor" olarak listelenirler. Image olarak yayınlanırlarsa kapsama girerler.
- Programlar [güvenlik sensörünün](/tr/contracts/security-sensor) çalıştığı, image'lar infra agent'ın Docker, containerd ya da CRI-O okuduğu yerde kapsanır.
- Sensörün bildirdiğini host imzalar. Container envanteri yalnızca [host kimliği](/tr/contracts/host-identity) açıksa imzalıdır.

## 2. CI ne gönderir {#_2-what-the-ci-sends}

```sh
curl -fsS https://apm.resoft.org/api/v1/security/builds \
  -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' -d '{
  "job": "acme/shop", "build": 42, "commit": "0123456789abcdef0123456789abcdef01234567",
  "built_at": "2027-01-05T02:00:00Z",
  "artifacts": [
    {"path": "dist/api", "sha256": "3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855e"},
    {"image": "registry.example.com/shop/web:42", "digest": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"}]}'
```

- `build` bir sayı ya da addır. `commit` (7–64 onaltılık hane) ve `built_at` (varsayılan: şimdi) isteğe bağlıdır.
- Artifact ya SHA-256'sıyla bir dosya ya da digest'iyle bir image'dır. Yol ve image adı insanlar içindir; yalnızca hash karşılaştırılır. İstek başına en fazla 1000 artifact ve 1 MiB.
- Hatalı bir artifact, listedeki yeri yazılarak isteğin tamamını reddettirir; böylece kontrol değil pipeline hata verir.
- Aynı job, build ve commit yeniden gönderilirse yeni olanlar eklenir; yani bir build'i birden çok job bildirebilir.

**Anahtar.** `build_writer` yalnızca API anahtarları için bir roldür. Böyle bir anahtar build gönderir ve başka hiçbir şey yapamaz, okuyamaz da. openlog hiçbir CI'a soru sormaz ve erişim istemez.

Build'ler 400 gün, ayrıca ürettikleri bir şey çalıştığı sürece saklanır.

## 3. Host'lar ne gönderir {#_3-what-the-hosts-send}

**Programlar.** Sensör 5 dakikada bir systemd servislerinin süreçlerine bakar; liste değişince ve her saat `programs` olayını gönderir ([security-sensor.md](/tr/contracts/security-sensor) §3). `/proc/<pid>/exe` dosyasını okur: bu, dosyası sonradan değiştirilmiş olsa bile başlatılan programdır.

- Ana süreçler hemen, servisin diğer süreçleri bir dakika sonra sayılır. Kullanıcı oturumları ve container içindeki süreçler dışarıda kalır.
- Dışarıda kalanlar: `/usr/bin`, `/usr/lib` ve dağıtımın diğer dizinlerindeki programlar ile `dpkg` ya da `rpm`'in listelediği her yol.
- En fazla 100 program, her biri 512 MiB. Dosya bir kez, değiştiğinde (aygıt, inode, boyut, değişme zamanları) ya da bir gün sonra yeniden okunur; küçük parçalarla, aralıklı, sensörün CPU bütçesinin dörtte biriyle ve yalnızca sensörün tamamı bütçesinin %70'inden azını kullanırken. Bu, saniyede yaklaşık 1 MB demektir: testimizde 100 MB'lık on programı olan bir host ilk raporunu 16 dakika sonra gönderdi, sensör CPU'nun %1,2'sinde ve 22 MB'ta kaldı. İlk bakış, sensör başladıktan 2-3 dakika sonradır.
- `OPENLOG_SECURITY_PROGRAMS=false` kapatır.

**Image'lar.** Infra agent, çalışan container'ların image'larının registry digest'lerini gönderir (container envanterindeki `image_digests`). Build, digest'le ya da image kimliğiyle eşleşir. Henüz digest göndermeyen bir agent'tan sonuç çıkarılmaz.

## 4. Neyin CI'dan gelmesi gerekir {#_4-what-has-to-come-from-the-ci}

| Ayar | Anlamı |
|---|---|
| `paths` | `/opt/*/*` gibi program yolu desenleri. `*` tek bir ad içindeki her şey, sondaki `/**` altındaki her şeydir |
| `image_prefixes` | organizasyonun image adlarının başlangıcı, örneğin `registry.example.com/shop/` |
| `state` | `off` (varsayılan); `preview`: her şey karşılaştırılıp gösterilir, hiçbir şey bildirilmez; `on` |

`on` için bir CI'ın en az bir build göndermiş olması gerekir. Konsollar, açılmadan önce kaç bulgu açılacağını söyler.

**Zaten çalışanlar.** Bir CI bildirmeye başladığında çalışan her şey daha önce üretilmiştir. Yönetici bunları önizlemede bir gerekçeyle kabul edebilir: her program olduğu hâliyle kabul edilir, başka bir sürümü diğerleri gibi kontrol edilir. Sonrasında bilerek elle deploy edilen program için
sahibi ve bitişi olan bir [istisna](/tr/contracts/security#2-life-of-a-finding) açılır.

## 5. Sonuçlar {#_5-results}

| Sonuç | Ne zaman | Bulgu |
|---|---|---|
| `match` | hash bir build'de var | yok |
| `waiting` | hiçbir build'de yok ve ilk kez 15 dakikadan kısa süre önce görüldü: birçok pipeline önce deploy eder, sonra bildirir | yok |
| `unknown` | hiçbir build'de yok | `openlog.program-unknown-origin`, `openlog.image-unknown-origin`: yüksek |
| `changed` | hiçbir build'de yok ve bu host'ta bu adla daha önce çalışan bir build'den geliyordu | `openlog.program-changed`: kritik, hemen gönderilir |
| `unchecked` | karşılaştırılacak hash yok | yok |
| `outside` | hiçbir ayar kapsamıyor | yok |

Karşılaştırma her dakika yapılır, image'lar 5 dakikada bir okunur. Host ve program yolu (ya da etiketsiz image adı) başına bir bulgu vardır. Bulgu, değişikliğin yakınındaki [deployment'ları](/tr/contracts/security#10-deployments-next-to-a-change) yazar.

Yerinde bir build'den gelen program çalışınca ya da hash'i taşıyan bir build bildirilince bulgu kendiliğinden kapanır. Şu durumlarda **kapanmaz**:

- host 3 saattir ne çalıştırdığını bildirmedi,
- CI 30 gündür hiçbir şey göndermedi,
- program yalnızca durdu; 7 gün sonra artık sayılmaz.

Bir host ya da CI susmuşsa sayfa bunu söyler. CI sustuğunda da yeni bulgular açılmaya devam eder; bulgular açıkken CI 30 gün susarsa bu da tek bir düşük bulgudur (`openlog.build-reports-stopped`).

## 6. API {#_6-api}

Yetkiler [bulgularınkidir](/tr/contracts/security#3-permissions); `POST /security/builds` için `security.builds.ingest` gerekir (admin, owner ve `build_writer` anahtar rolü). Denetim kaydı: `security.origin.settings.update`, `security.origin.accept`, `security.build.add`.

| Endpoint | Ne |
|---|---|
| `GET /security/origin`, `PUT /security/origin/settings` | ayarlar, sayılar, iki tarafın ne kadar güncel olduğu |
| `GET /security/origin/programs?host_id=&verdict=&q=` | çalışanlar ve build'leri |
| `POST /security/origin/accept` | önizlemede çalışanları kabul et |
| `GET /security/builds`, `POST /security/builds` | build'ler |

## 7. Ne test edildi {#_7-what-was-tested}

`agents/security/test/run.sh programs IMAGE` bunu systemd'li container'larda, sensör kendi biriminin sandbox'ındayken ve gerçek bir backend'le tekrarlar. Son çalıştırma 2027-01-01, Debian 12 ve Rocky Linux 9 (arm64):
CI'ın programı tanınır, elle kopyalanan bulgu olur, paketten gelen bildirilmez, Python'la çalışan servis kontrol edilemez olarak yazılır ve CI'ın programını değiştirmek kritik bulgudur. Rehberdeki adımların shell komutları da bu backend'e karşı çalıştırıldı.

`packaging/test/report-jenkins-builds.sh`, bütün Jenkins için olan betiği Jenkins'inki gibi dizilmiş bir dizin ve gelenleri kaydeden bir sunucuyla sınar.

**Test edilmedi:** betiğin gerçek bir Jenkins'te çalışması; adımların GitHub Actions, GitLab CI ve Jenkins içinde çalışması; gerçek bir containerd ya da CRI-O (cevapları birim testlerinde taklit edilir); amd64.
