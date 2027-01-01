# İş kuralı alarmları {#alerts-on-business-rules}

En kötü arızaların bir kısmı sağlıklı görünür: hata yoktur, yavaş istek yoktur ama para tutmaz. Her zaman doğru olması gerekeni tanımla, doğru olmadığında
openlog haber versin.

Burada iki yol var. Önce ilkini düşün, çünkü veritabanına erişim istemez. Üçüncüsü, [kendi verinizde kontroller](/tr/guide/custom-checks), satırların adını veren bir güvenlik bulgusu açar ve
veritabanına kimin yazdığını da söyler.

| | Uygulama bildirir | Sorgu kontrol eder |
|---|---|---|
| Uygun olduğu şey | bir olay: "siparişi aşan iade", "30 dakikadır sipariş yok" | bir durum: "ödendi görünüyor ama ödemesi yok" |
| Gereken | zaten gönderdiğin trace, log ya da metrikler | bir host'ta salt okunur bir veritabanı rolü |
| Kurulan | openlog'da bir OQL alarmı | infra agent'ın `config.yaml` dosyasında birkaç satır ve bir alarm |

## OQL ile {#with-oql}

**OQL** türündeki alarm, sonucu tek sayı olan herhangi bir [OQL](/tr/contracts/oql) sorgusunu son dakikalar üzerinde çalıştırır. Örnekler:

```sql
-- siparişler durdu: 30 dakikada değer 1'in altındaysa alarm
SELECT count(*) FROM Transaction WHERE service.name = 'shop' AND transaction.name = 'POST /orders'

-- kural bozulunca kodunun yazdığı log: 0'ın üstündeyse alarm
SELECT count(*) FROM Log WHERE service.name = 'billing' AND body LIKE '%refund exceeds order%'
```

Hiç olay yokken ilk sorgu `0` verir, yani servis kapalıyken de alarm üretir. Trace'leri örnekliyorsan transaction yerine bir metrik ya da log say.

## SQL kontrolü ile {#with-a-sql-check}

Infra agent, **hiç satır döndürmemesi gereken** bir sorguyu çalıştırır ve kaç satır döndüğünü gönderir. Her satır bir ihlaldir. PostgreSQL, MySQL 8 ve MariaDB
desteklenir.

### 1. Yalnızca sorgunun gerektirdiğini okuyabilen bir rol oluştur {#_1-create-a-role-that-can-read-only-what-the-query-needs}

```sql
-- PostgreSQL
CREATE ROLE openlog_check LOGIN PASSWORD '<password>';
GRANT SELECT (id, paid, created_at) ON orders TO openlog_check;
GRANT SELECT (id, order_id) ON payments TO openlog_check;

-- MySQL, MariaDB
CREATE USER 'openlog_check'@'127.0.0.1' IDENTIFIED BY '<password>';
GRANT SELECT (id, paid, created_at) ON shop.orders TO 'openlog_check'@'127.0.0.1';
GRANT SELECT (id, order_id) ON shop.payments TO 'openlog_check'@'127.0.0.1';
```

Bu rolü başka hiçbir şey için kullanma. Agent, PostgreSQL superuser'ını, sunucudaki dosyaları okuyan ya da başkalarının oturumunu kapatabilen rollerin üyelerini
(`pg_read_server_files`, `pg_signal_backend`…) ve `root` gibi `SUPER`, `FILE` ya da yönetim yetkisi olan MySQL kullanıcısını reddeder.

### 2. Kontrolü host'ta tanımla {#_2-describe-the-check-on-the-host}

Veritabanına ulaşan tek bir host'ta, `/etc/openlog-infra-agent/config.yaml` içinde:

```yaml
sql_checks:
  - name: paid-without-payment
    engine: postgresql              # ya da mysql
    endpoint: 127.0.0.1:5432        # ya da unix:/var/run/postgresql/.s.PGSQL.5432
    database: shop
    username: openlog_check
    password: file:/etc/openlog-infra-agent/check.password   # ya da env:NAME
    interval: 5m                    # varsayılan, en az 30s
    timeout: 5s                     # varsayılan, en çok 1m
    max_rows: 1000                  # varsayılan; sayma burada durur
    query: |
      SELECT o.id FROM orders o
      LEFT JOIN payments p ON p.order_id = o.id
      WHERE o.paid AND p.id IS NULL
        AND o.created_at > now() - interval '1 day'
        AND o.created_at < now() - interval '10 minutes'
```

Sorguyu bir index karşılayabilsin diye zaman aralığını sınırla; o sırada ödenmekte olan sipariş ihlal sayılmasın diye son dakikaları dışarıda bırak. MySQL'de
sorgunun her sütununun ayrı bir adı olmalıdır; `SELECT 1` yeter.

Sonra agent'ı yeniden başlat: `sudo systemctl restart openlog-infra-agent`.

### 3. İki alarm oluştur {#_3-create-two-alerts}

İkisi de **metrik eşiği** türündedir; `attr.openlog.check.name` ile gruplanır, toplama `last`, pencere üç aralıktır (burada 15 dakika):

| Metrik | Koşul | Söylediği |
|---|---|---|
| `openlog.check.violations` | `0`'ın üstünde | kural bozuk ve kaç kez |
| `openlog.check.up` | `1`'in altında | kontrol çalışamadı. Bu alarm yoksa değişen bir tablo ya da parola "her şey yolunda" gibi görünür |

Başarısız olan kontrol ihlal sayısı göndermez, çünkü `0` yalan olurdu. Nedenini `error.type` söyler: `sqlstate_42501` (PostgreSQL'in kodu), `mysql_1142` (MySQL'in
hata numarası), `timeout`, `connection`, `password_unavailable`, `superuser_refused` ya da `privileged_role_refused`.

## Host'tan çıkan {#what-leaves-the-host}

Bir sayı, kontrolün adı ve veritabanının adı. Başka hiçbir şey:

- Satırları veritabanı sayar. İçerikleri ne openlog'a ne de agent'a ulaşır.
- Sorgu, kullanıcı ve parola o host'taki `config.yaml`'dan okunur. openlog'a gönderilmez ve openlog'dan ayarlanamaz; böylece openlog'u ele geçiren biri
  veritabanlarında SQL çalıştıramaz. ([Özel kontroller](/tr/guide/custom-checks) openlog'da yazılabilir, ama yalnız host'un ayarının izin verdiği yerde.)
- Veritabanı hatası kodu olarak bildirilir, çünkü metni verinden bir değeri içerebilir.

## Sınırlar {#limits}

- Sorgu salt okunur bir transaction'da, sorgu ve kilit zaman aşımıyla, sonunda kapatılan tek bir bağlantıda çalışır. Aynı anda en çok iki kontrol çalışır.
- Salt okunur transaction veriyi değiştirmeyi reddeder. Veritabanının dışında iş yapan bir fonksiyonu durdurmaz; kontrolü asıl sınırlayan rolün yetkileridir.
- Büyük bir tabloyu okuyan sorgu, her aralıkta veritabanına o kadar iş çıkarır. Önce `EXPLAIN` ile dene ya da kontrolü bir replikada çalıştır.
- Alarm kuralı kaç satırın bozduğunu söyler, hangilerinin bozduğunu söylemez. Görmek için sorguyu kendin çalıştır ya da bir [özel kontrol](/tr/guide/custom-checks) kullan.
- PostgreSQL 16, MySQL 8.4 ve MariaDB 11.4 ile test edildi.
