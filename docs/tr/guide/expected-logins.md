# Kim giriş yapıyor ve neyi bekliyorsunuz

openlog, bir host'un daha önce görmediği bir adresten gelen SSH girişini, bir kullanıcının ilk `sudo` kullanımını ve [güvenlik sensörü](/tr/guide/security-sensor) varsa izin listesi dışındaki bağlantıları bildirir. Neyin yeni olduğunu bilmek için bu
üçü önce neyin normal olduğunu öğrenir. Host başına 7 gün süren bu dönemde hiçbir şey bildirmezler. Diğer her şey baştan beri bildirilir: art arda başarısız denemelerden sonra, parolayla ya da herkese açık bir listedeki adresten yapılan giriş,
reddedilen `sudo`, yeni hesap.

Bu sayfa öğrenilenleri nasıl göreceğinizi, öğrenmeyi nasıl erken bitireceğinizi ve haber vermediğiniz her girişten nasıl haberdar olacağınızı anlatır.

Admin ya da owner rolünüz ve sistem logunu gönderen host'larınız olmalı. Bunun ayarı `/etc/openlog-infra-agent/config.yaml` dosyasındadır:

```yaml
logs:
  journald:
    enabled: true
```

O olmadan o host'taki girişleri ve `sudo`'yu kimse görmez. **Güvenlik → Öğrenme** sayfası log göndermeyen host'ları adıyla söyler.

## Öğrenilenleri görün {#see-what-was-learned}

**Güvenlik → Öğrenme**, her kural için hâlâ öğrenip öğrenmediğini, kaç host'ta ve ne zamana kadar öğrendiğini gösterir. Altında kuralın bildikleri vardır: kim nereden hangi host'a girdi, kim kimin adına `sudo` kullandı, hangi program nereye bağlanıyor;
ilk ve son zamanı ve kaç kez olduğuyla.

Bu listeye güvenmeden önce okuyun. Zaten içeride olan biri de listededir.

- Oraya ait olmayanı **Kaldır** ile çıkarın. Host hâlâ öğreniyor olsa bile bir daha görüldüğünde bildirilir.
- **Beklenen**, kaydı gerekçesiyle resmileştirir. Aşağıya bakın.
- Liste doğruysa **Öğrenmeyi şimdi bitir** düğmesine basın. Bundan sonra yeni olan her şey bildirilir. Bir kural, bir host ya da her şey için bitirebilirsiniz. Sonradan eklediğiniz bir host yine 7 gün öğrenir.

## Neyi beklediğinizi söyleyin {#say-what-you-expect}

Beklenen bir girişi ya da `sudo` kullanımını bu kurallar, öğrenilmiş olsun olmasın, hiçbir zaman bildirmez. **Güvenlik → Öğrenme → Bekledikleriniz** altından, öğrenilmiş bir kayıttan ya da bir bulgudaki **Bu bekleniyor** ile eklersiniz; sonuncusu bulguyu da kapatır.

| | Neyi daraltabilirsiniz |
|---|---|
| SSH girişi | kullanıcı, adres ya da `192.0.2.0/24` gibi bir ağ, host |
| sudo | kullanıcı, hangi kullanıcı olarak çalıştığı, komut, host |

"Hepsi" için alanı boş bırakın. Komut tam yoluyla yazılır ve `*` herhangi bir metnin yerini tutar: `/usr/bin/apt-get *`. Ansible gibi her seferinde başka komut çalıştıran bir yapılandırma aracı için komutu boş bırakın, kullanıcısını ve
host'u yazın.

Bir kaydın bitişi olabilir; örneğin bir danışman ya da bir taşıma için. Bitişten sonraki ilk giriş bildirilir.

Diğer kurallar beklenen girişlere de bakar. Parolayla ya da herkese açık bir listedeki adresten yapılan giriş eskisi gibi bulgudur.

### Liste içe aktarma {#import-a-list}

**Girişleri içe aktar**, yapıştırılmış ya da dosyadaki kullanıcı, ağ ve host satırlarını alır:

```text
# user, network, host
ada, 192.0.2.0/24, web-1
deploy, 198.51.100.7, *
```

`*` hepsi demektir. openlog önce ne anladığını gösterir. Tek bir satır bile kullanılamıyorsa hiçbir şey kaydedilmez.

## Geri kalan her şeyden haberdar olun {#be-told-about-everything-else}

Aynı sayfadaki **Katı kip** kuralı tersine çevirir: neyin normal olduğunu öğrenmek yerine, açtığınız andan itibaren beklenen olarak işaretlemediğiniz her şeyi bildirir.

1. Beklediklerinizi elle, öğrenilenlerden ya da liste olarak ekleyin.
2. "Yeni bir kaynaktan SSH girişi", "Beklenmeyen sudo kullanımı" ya da ikisi için **Katı kip**'i açın.
3. Önem derecesini seçin. `sudo` kendi başına orta düzeydedir ve günlük özeti bekler. Hemen haber almak için yüksek seçin.

Aynı kullanıcı, adres ya da hedef kullanıcı ve host için günde bir bulgu alırsınız. O gün yeniden olanlar ona eklenir. Günler UTC'ye göre sayılır.

## Neyin hemen gönderileceğini seçin {#choose-what-is-sent-at-once}

**Güvenlik → Ayarlar → Hemen gönderilenler** altında, bir olayın hangi önem derecesinden itibaren bir dakika içinde gönderileceğini seçersiniz: yalnızca kritik, kritik ve yüksek (varsayılan), orta ya da düşük. Kalanı günlük özeti bekler.

Kurallar öğrenirken özet ve bir kanalın deneme mesajı hangilerinin, ne zamana kadar öğrendiğini söyler.

Mobil konsol, içe aktarma ve bu ayar dışında bunların hepsini gösterir; o ikisi web'dedir.
