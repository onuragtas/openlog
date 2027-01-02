# Kural yazma

Kural, sunucularınızın loglarında bir şeyi bekler ve olunca bulgu açar. openlog birçok kuralla gelir. Bu sayfa kendi kuralınızı yazmayı anlatır; örneğin kendi programınızın yazdığı bir satır için. Özel bir dil bilmeniz gerekmez ve kuralın ne yapacağını kaydetmeden önce görürsünüz.

Admin ya da owner rolü ve sistem logunu gönderen sunucular gerekir:

```yaml
# /etc/openlog-infra-agent/config.yaml
logs:
  journald:
    enabled: true
```

Kurallar yalnızca sistem logunu okur. Container'ların ve uygulamaların kendi dosyalarına yazdıkları burada yoktur.

## Başlayın

Web konsolunda ya da mobil uygulamada **Güvenlik → Kurallar → Yeni kural**'ı açın. Nereden başlayacağınızı seçin:

- **Logdaki bir satırdan.** En kolay yol. Bir satır arayıp tıklayın; programı, aranacak metni ve kullanıcı ile adres gibi değerleri openlog doldurur.
- **Bir şablondan**, örneğin "Çok sayıda hata ve ardından başarı".
- **Boş kural.**

Ya da yerleşik bir kuralda **Kendi kuralım olarak kopyala**'yı seçin. İkisini birden istemiyorsanız yerleşik olanı kapatın.

Sayfada üç adım vardır. Aralarında gidip gelebilirsiniz, hiçbir şey kaybolmaz.

## 1. Ne fark edilsin

**Nereye bakılsın**, bir programın logudur: SSH, `sudo` ya da kendi programınız. [Güvenlik sensörü](/tr/guide/security-sensor) varsa başlatılan programlar, bağlantılar ve değişen dosyalar da olabilir.

Koşullar bir şeyi bir ya da birkaç değerle karşılaştırır:

| Grup | Ne zaman eşleşir |
|---|---|
| Hepsi doğruysa | bütün koşullar doğruysa |
| En az biri doğruysa | biri doğruysa |
| Şunlar hariç | hiçbiri doğru değilse |

En az bir koşul satırın metniyle ilgili olmalı ve 4 harf ya da daha uzun olmalı. Yoksa openlog bütün sunucuların bütün satırlarını okumak zorunda kalırdı.

İki seçenek kuralı daha sessiz yapar:

- **Yalnızca birkaç kez olursa:** örneğin aynı adresle 10 dakikada en az 5 kez. Önce gelen başka olayları da sayabilir: başarılı girişten önceki başarısız girişler gibi.
- **Yalnızca sunucuda yeni olan:** openlog birkaç gün neyin normal olduğunu öğrenir ve bir şey söylemez. Sonra, daha önce görmediğini bildirir.

## 2. Bulgu ne desin

Kurala bir ad verin ve ne kadar ciddi olduğunu seçin. Sonra satırdan değer alın: değişen parçayı, örneğin müşteri numarasını seçin ve ona bir ad verin. Klavyede Shift'e basılı tutup ok tuşlarını kullanın, telefonda metni seçin. Adresler ve
kullanıcılar kendiliğinden önerilir.

Değerin adına tıklayınca başlığa girer: `Ödeme reddedildi: {musteri}`.

**Her biri için ayrı bulgu**, neyin bir arada sayılacağını söyler. Oraya `{musteri}` yazarsanız müşteri başına bir bulgu olur, sonraki satırlar yalnızca sayıyı artırır. Boş bırakırsanız sunucu başına tek bulgu olur.

## 3. Deneyin

Siz bir şey değiştirdikçe openlog kuralı saklanan loglarınızda çalıştırır. Şunları görürsünüz:

- son 1 saat, 24 saat ya da 7 günde kaç bulgu açardı ve ne zaman,
- bulgunun nasıl görüneceği ve kanalınıza gidecek mesaj,
- eşleşen satırlar, içlerinde bulunanlar işaretli olarak; ve eşleşmeyen birkaç satır, nedeniyle.

Hiçbir şey eşleşmedi mi? Bu doğru olabilir, olay henüz yaşanmamıştır. Kendi satırınızı yapıştırıp eşleşip eşleşmediğine, eşleşmiyorsa hangi koşulun engel olduğuna bakın. "Günde yaklaşık 200 bulgu açardı" kuralın fazla geniş olduğunu söyler: bir koşul ya da istisna ekleyin.

Bir satırı örnek olarak saklamak için **Eşleşmeli** ya da **Eşleşmemeli** deyin. Örnekler kuralla birlikte saklanır; örneği yanlış çıkan kural kaydedilemez. Siz seçmezseniz openlog bulduğu satırlardan ikisini saklar. Satırlar logdaki halleriyle, parolalar ve token'lar çıkarılarak saklanır.

Sonra **Kuralı oluştur**. Kural o andan itibaren geçerlidir, eski loglara uygulanmaz.

## Sonrası

- Kural listesindeki **Açık bulgu** sayısı o kuralın bulgularına götürür.
- Kural gereğinden fazla bulgu açıyorsa buradan bir istisna ekleyin. Tek bir bulguyu kabul etmek için bulgunun kendisini kullanın.
- Kuralın kimliği adından üretilir ve hiç değişmez, çünkü bulgular ona göre saklanır.

## Sigma biliyorsanız

Kural, YAML biçiminde [Sigma](https://sigmahq.io) olarak saklanır. **Gelişmiş: YAML** onu gösterir; orada değiştirebilir ya da hazır bir kural yapıştırabilirsiniz, form da buna uyar. Formun gösteremediği kural (koşulların içinde koşul olan) YAML olarak açılır ve hiçbir şeyi kaybolmaz. Yorumlar, kuralı
YAML olarak değiştirdiğiniz sürece kalır; formdaki bir değişiklik kuralı yeniden yazar. Nelerin desteklendiği [sözleşmede](/tr/contracts/security#_4-rules) yazar.
