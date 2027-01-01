# Host kimliği {#host-identity}

Lisans anahtarı elinde olan herkes, openlog makineleri birbirinden ayırt edemediği sürece, istediğin host adına veri gönderebilir. Bu sürümden
itibaren her infra agent ilk açılışında bir anahtar üretir ve gönderdiğini imzalar. openlog bir host için gördüğü ilk anahtarı hatırlar ve
eşleşmeyen her şeyi fark eder. Bunları ne zaman reddetmeye başlayacağına sen karar verirsin.

Nasıl çalıştığı ve neye karşı korumadığı [sözleşmede](/tr/contracts/host-identity).

## Açmak {#turn-it-on}

1. **Önce backend'i, sonra agent'ları yükselt.** Verin için hiçbir şey değişmez: mod **Gözlem**'dir.
2. **Filo → Host kimliği'ni aç.** *Anahtarlı* imzalayan host'ları, *Anahtarsız* imzalamayan agent'ları sayar: eski sürümler ya da
   `host.identity: off`.
3. **Birkaç gün *Geçemeyen*'lere bak.** Sık görülen nedenler aşağıdaki tabloda.
4. **Modu Zorunlu yap.** Anahtarı olan bir host'un metrikleri, envanteri ve logları artık yalnızca kendi imzasıyla kabul edilir. Trace'ler ve
   uygulamalarının metrikleri ile logları etkilenmez.

İhtiyacın olan bir şey reddedilirse modu geri al. Ingest 30 saniye içinde uyar.

## Bir anahtar bekliyor {#a-key-is-waiting}

Zaten anahtarı olan bir host için başka bir anahtar imza attı. Yeniden kurulmuş bir makine, bir klon ya da başka biridir. Onaylamadan önce
karşılaştır:

```sh
sudo openlog-infra-agent -identity
```

Makinedeki parmak izi openlog'dakiyle aynıysa onayla. O parmak izine sahip bir makine bulamıyorsan reddet ve
[lisans anahtarını değiştir](/tr/contracts/api): başka birinin elinde demektir.

O zamana kadar agent verisini disk buffer'ında tutar ve onaydan sonra gönderir.

## Parola göndermeden önce host'u onayla {#approve-a-host-before-it-gets-passwords}

openlog'da girdiğin entegrasyon parolaları yalnızca onayladığın host'lara gönderilir. Bu kuraldan sonra eklenen bir host, entegrasyonu
ayarladığın yerde "Parolalı ayarlar bu host'a henüz gönderilmiyor" der.

1. Sunucuyu açın: **Genel bakış → Sunucu kimliği → Anahtar ayrıntıları**. Kart, karar bekleyen bir şey varken görünür; yoksa durumu sunucu adının yanındaki rozet söyler.
2. Makinede `sudo openlog-infra-agent -identity` çalıştır ve parmak izini karşılaştır.
3. **Host'u onayla**'yı seç. Parolalar sonraki sync'lerden biriyle gider.

**Filo → Host kimliği → Henüz parola almayanlar** hepsini listeler. openlog'un yükseltmeden önce tanıdığı host'lar onaylı sayılır: listeye bir kez
bak ve tanımadığın host'ları unut. Parolasız ayarlar onay istemez.

İmzalamayan agent'lar (eski sürümler, `host.identity: off`) da parola almaz. Ellerindekini korurlar.

## Geçemeyen denetimler {#failed-checks}

| openlog'un söylediği | Sık görülen neden | Ne yapmalı |
|---|---|---|
| İmzasız host verisi | Aynı makinede bir OpenTelemetry Collector ya da eski sürüme dönmüş bir agent | Collector'dan `system.*` metriklerini ya da `host.id`'yi çıkar, veya host'u unut |
| Başka bir anahtarla imzalanmış | Yukarıya bak | Parmak izini karşılaştır |
| Host'un saati 5 dakikadan fazla sapmış | NTP çalışmıyor | Saati düzelt; agent sakladığını sonra gönderir |
| İmza istekle eşleşmiyor | Agent ile openlog arasındaki bir proxy gövdeyi değiştiriyor | Gövdeyi olduğu gibi geçirsin. Sıkıştırmayı kaldırması ya da yeniden yapması sorun değil |
| Aynı istek iki kez geldi | İstekleri yeniden gönderen bir proxy | `POST` isteklerinin yeniden denenmesini kapat |

## İmajlar ve klonlar {#images-and-clones}

Bir makineyi imaja dönüştürmeden önce agent'ı durdur ve kimliğini sil. Hem machine id'yi hem anahtarı taşıyan bir kopya aslından ayırt edilemez.

```sh
sudo systemctl stop openlog-infra-agent
sudo rm -rf /var/lib/openlog-infra-agent/identity /var/lib/openlog-infra-agent/buffer
sudo truncate -s 0 /etc/machine-id
```

## Container'lar ve Kubernetes {#containers-and-kubernetes}

Anahtar agent'ın `state_dir`'indedir. Helm chart'ı onu node üzerinde tutar (`node.stateHostPath`), bu yüzden pod'lar serbestçe değişebilir. Orada
volume'u olmayan bir agent container'ı her seferinde yeni anahtar üretir ve her seferinde onay ister: bir volume bağla ya da yapılandırmasına
şunu yaz:

```yaml
host:
  identity: off
```

## Makine artık yok {#a-machine-is-gone}

**Host'u unut** anahtarını siler. İmzalamayan bir agent sürümüne dönerken de aynısını yap.
