# Sözleşme: Koruyanı izlemek (D-185)

openlog'un kendi koruması kimse fark etmeden bozulmasın ya da kapatılmasın diye yaptıkları ve [security.md](security.md) kurallarının ayarları.
`migrations/postgres/0156_security_operations.sql` için bağlayıcıdır.

## 1. Yem SSH hesapları

**Güvenlik → Ayarlar** altında, hiçbir yerde olmayan en çok 20 hesap adı yazın. Adı yalnız bir saldırganın okuyacağı bir yere bırakın: eski bir
`~/.ssh/config` dosyasına, bir betiğe, dosya sunucusundaki bir nota. Bu adla giriş denemesi, başarısız olsa da olmasa da, `openlog.ssh-decoy-account`
bulgusunu açar (kritik, hemen bildirilir). Hesabı hiçbir sunucuda oluşturmayın.

Tarayıcıların zaten denediği bir ad (`admin`, `backup`, `oracle`…) kabul edilmez, çünkü internetin gürültüsünü bildirirdi.
Sunucuların sistem logu gerekir (§2).

## 2. İzlenen her sunucunun sistem logu

Girişler, sudo, hesaplar ve silinen log hakkındaki kurallar sistem logunu okur; infra agent onu yalnız istenirse gönderir. Log yoksa bu kurallar kördür ve kör bir
sunucu, sakin bir sunucu gibi görünür.

**Bulgu.** Güvenlik sensörü bildiren ama sistem logu gelmeyen sunucu için `openlog.host-no-system-log` (yüksek, hemen bildirilir) açılır: ne journal ne de bir syslog
dosyası (`auth.log`, `secure`, `syslog`, `messages`…) geliyordur. Uygulamaların logları sayılmaz. Bir satır gelince kendiliğinden kapanır.

| Sunucu | Ne zaman bildirilir |
|---|---|
| hiç sistem logu göndermedi | sensörün ilk raporundan 1 saat sonra |
| her beş saatin en az dördünde log yazıyor; cron olan her sunucu böyledir | 70 dakika satır gelmeyince |
| seyrek log yazıyor | 26 saat satır gelmeyince |

5 dakikada bir bakılır. Hakkında 10 dakikadır hiçbir şey saklanmamış bir sunucu değerlendirilmez; openlog'un kendi ingest'i kapalıyken hiçbir sunucu değerlendirilmez.

**Kurulum.** `install.sh --with-security-agent`, agent journal'ı ya da `/var/log` altında bir syslog dosyasını zaten okumuyorsa `logs.journald.enabled` ayarını açar. İstemiyorsanız:
`--no-system-log`; karar `/etc/openlog-infra-agent/no-system-log` dosyasında hatırlanır. `--with-system-log` aynısını sensör olmadan yapar. Sensörü olan ve sistem logu göndermeyen
bir sunucuda bu bayraklardan biri verilmezse kurulum bunu söyler ve hiçbir şeyi değiştirmez. Var olan bir sunucuda elle:

```sh
sudo openlog-infra-agent -configure -system-log on
sudo systemctl restart openlog-infra-agent
```

`-system-log auto`, sistem logunu zaten okuyan bir yapılandırmaya dokunmaz; `off` journal'ı kapatır. Yorumlar ve dosyadaki diğer her şey yerinde kalır.

## 3. En yeni kayıtlarını kaybeden journal

journald yer gerektiğinde en eski kayıtlarını siler. Infra agent 5 dakikada bir ve açılırken, en son okuduğu kaydın hâlâ yerinde olup olmadığına bakar. Yoksa onu biri
silmiştir ve agent bunu sunucunun loguna yazar: `openlog.journal-lost` (yüksek). `openlog.journal-reset` (orta), journald'ın bir döndürme hakkında kendi yazdığını okur;
dosyaları silmek hiçbir şey yazmaz.

Bildirilmeyenler: bir günden eski kayıt (agent açıldıktan sonra bir saatten eski) ve journal'ını yalnız bellekte tutan bir sunucunun yeniden başlaması.
Infra agent'ın bu sürümü ve `logs.journald` gerekir.

## 4. Korumanın kendisi durursa

openlog, kimse değerlendirmezken de veri kabul edip saklayabilir. Bu yüzden dışarıdaki servise giden [heartbeat](../operations/server-health.md) şu durumlarda da kesilir:

- bir organizasyonun yerleşik kuralları 10 dakikadır değerlendirilmedi ya da 10 dakika geride;
- güvenlik sensörlerinin olayları 10 dakikadır değerlendirilmedi;
- gönderilecek bir güvenlik bulgusu ya da zamanı gelmiş bir bildirim 15 dakikadır bekliyor. Başarısız olup daha sonra yeniden denenecek olan ve bir susturmanın beklettiği
  sayılmaz.

Aynı durum art arda üç dakika sürerse, mesajlar hâlâ gidebiliyorsa, openlog'un kendisi hakkında bir mesaj olur ("openlog does not watch for attacks"). Konsol nedeni
**Ayarlar → Sunucu → Heartbeat** altında gösterir. `OPENLOG_SECURITY_RULES_ENABLED=false` iken yalnız bildirimlerin gönderilmesine bakılır.
