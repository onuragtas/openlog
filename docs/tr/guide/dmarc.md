# Adınıza kimlerin e-posta gönderdiğini görmek

Herkes bir e-postanın From satırına sizin alan adınızı yazabilir. E-posta servisleri bunu kontrol eder ve alan adınız DMARC kaydıyla isterse gördüklerini size her gün bildirir. openlog bu raporları okur: adınıza gönderen bütün adresleri görürsünüz, bir yabancı gönderdiğinde de bulgu açılır.

## 1. Raporları isteyin {#_1-ask-for-the-reports}

`_dmarc.example.com` için bir TXT kaydı yayınlayın:

```
v=DMARC1; p=none; rua=mailto:dmarc@example.com
```

`p=none` e-postalarınız için hiçbir şeyi değiştirmez, yalnızca rapor ister. Bu adres için başka e-posta gelmeyen bir posta kutusu açın. İlk raporlar bir gün sonra gelir.

## 2. Alan adını doğrulayın {#_2-prove-the-domain}

Yalnızca size ait olduğunu doğruladığınız alan adlarının raporları kullanılır. Alan adını **Güvenlik → Zafiyet tarayıcı** altında ekleyin ve orada gösterilen kaydı yayınlayın. Taramayı açmanız gerekmez.

## 3. openlog posta kutusunu okusun {#_3-let-openlog-read-the-mailbox}

**Güvenlik → E-posta göndericileri** altında e-posta sunucusunu, kullanıcı adını ve parolayı girin. Birçok e-posta servisi IMAP için uygulama parolası ister. Parola şifreli saklandığı için sunucuda `OPENLOG_SECRETS_KEY` tanımlı olmalıdır.

openlog kutuyu saatte bir, 993 portundan TLS ile okur ve içinde hiçbir şeyi değiştirmez. Alan adı doğrulanmadan önce rapor geldiyse **Baştan oku**'yu seçin.

**Posta kutusu olmadan:** rapor dosyalarını aynı sayfadan yükleyin ya da **Bulgu gönderici** rolündeki bir API anahtarıyla gönderin:

```sh
curl -fsS https://apm.resoft.org/api/v1/security/dmarc/reports \
  -H "Authorization: Bearer $OPENLOG_FINDINGS_KEY" --data-binary @report.xml.gz
```

## 4. Göndericilere bakın {#_4-look-at-the-senders}

| Gördüğünüz | Anlamı | Yapılacak |
|---|---|---|
| Geçiyor | SPF ya da DKIM doğru | hiçbir şey |
| Kısmen geçiyor | ayarı yarım kalmış bir servisiniz ya da bir yönlendirici | servis için DKIM'i açın |
| Bilinmeyen gönderici | 7 günde 10'dan fazla e-posta ve hiçbiri geçmemiş | sizin servisinizse SPF'ye ekleyip DKIM'i açın. E-posta listesi ya da yönlendiriciyse izin verin. Kimse tanımıyorsa biri alan adınızı taklit ediyor |

## 5. Sahteleri durdurun {#_5-stop-the-forged-ones}

Kendi e-postalarınızın hepsi 14 gün boyunca geçince "DMARC politikası sıkılaştırılabilir" bulgusu açılır. Kaydı `p=quarantine`, birkaç hafta sonra `p=reject` yapın. Alıcılar o zaman geçemeyen e-postaları reddeder. Öncesinde yıllık fatura gibi seyrek gönderen bir servisin eksik kalmadığını kontrol edin.

## Çalışmadığında {#when-it-does-not-work}

| Gördüğünüz | Yapılacak |
|---|---|
| "refused the user name or the password" | uygulama parolası kullanın; bazı servislerde IMAP'i de açmak gerekir |
| "no secure connection" | sunucunun sertifikası girdiğiniz ad için geçerli olmalı |
| "openlog may not connect to…" | sunucunun adresi private; operatör bunlara `OPENLOG_SYNTHETICS_ALLOW_PRIVATE_NETWORKS` ile izin verir |
| "başka alan adlarıyla ilgili" raporlar | adı yazılan alan adlarını doğrulayın, sonra baştan okutun |
| 3 gündür rapor yok | posta kutusuna ve DMARC kaydına bakın. Bulgular bu sırada olduğu gibi kalır |

Bütün ayrıntılar: [sözleşme](/tr/contracts/dmarc).
