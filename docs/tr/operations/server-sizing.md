# Tek sunucuda bellek

4 CPU ve 8 GB'lık bir sunucu yaklaşık on host için openlog'u çalıştırır. ClickHouse, Kafka, PostgreSQL ve openlog bu belleği paylaşır; ClickHouse varsayılan olarak
gördüğü belleğin %90'ını alabilir. Bellek bitince Linux süreçlerden birini sonlandırır ve bu PostgreSQL de olabilir.

Bu yüzden kurulum script'i **yeni** bir kurulumda sunucunun belleğine göre sınır koyar:

| `.env` değişkeni | 12 GB altı | 12–24 GB | 24 GB ve üstü |
|---|---|---|---|
| `OPENLOG_CLICKHOUSE_MEMORY` | `3g` | `8g` | sınır yok |
| `OPENLOG_CLICKHOUSE_MAX_SERVER_MEMORY` (bayt) | `2684354560` (2,5 GB) | `7516192768` (7 GB) | |
| `OPENLOG_CLICKHOUSE_MARK_CACHE` | `268435456` | `1073741824` | |
| `OPENLOG_CLICKHOUSE_INDEX_CACHE` | `134217728` | `536870912` | |
| `OPENLOG_CLICKHOUSE_OLD_PARTS_LIFETIME` (saniye) | `60` | | |
| `OPENLOG_CLICKHOUSE_CLEANUP_MAX_DELAY` (saniye) | `60` | | |
| `OPENLOG_PROCESSOR_FLUSH_INTERVAL` | `5s` | `5s` | `5s` |
| `OPENLOG_QUERY_MAX_MEMORY_USAGE` (sorgu başına bayt) | `1073741824` | | |
| `OPENLOG_KAFKA_MEMORY`, `OPENLOG_KAFKA_HEAP_OPTS` | `768m`, `-Xmx384m -Xms384m` | `1536m`, `-Xmx1G -Xms1G` | |
| `OPENLOG_MEMORY`, `OPENLOG_GOMEMLIMIT` | `1200m`, `900MiB` | `2g`, `1600MiB` | |
| `OPENLOG_POSTGRES_MEMORY` | `768m` | `1g` | |

Boş hücre yerleşik varsayılan demektir.

## Var olan kurulumda {#on-an-existing-installation}

Kendiliğinden bir şey değişmez: bu değişkenler yoksa eskisi gibi sınır da yoktur. 24 GB altındaki bir sunucuda kurulum script'ini yeniden çalıştırınca
kullanacağı satırları yazar. Uygulamak için:

1. Satırları `/opt/openlog-server/.env` dosyasına ekleyin.
2. `install-server.sh`'ı yeniden çalıştırın. Konteynerleri yeniden oluşturur; agent'lar bu sırada gönderemediklerini saklar.

`openlog-updater` sınırları uygulamaz: güncelleme yalnızca `openlog`'un image'ını ve ortam değişkenlerini değiştirir.

## Değerler ne yapar {#what-the-values-do}

**ClickHouse'a 2,5 GB gerekir.** Daha azıyla yük altında yazmaları reddeder. İki önbelleğin varsayılanı 5'er GB'tır ve onunla birlikte küçülmelidir.

**8 GB'ta yalnızca sınır koymak yetmez.** ClickHouse, birleştirmeyle yerini başkasına bırakan her parçayı 8 dakika boyunca, kolonlarının tanımıyla birlikte
bellekte tutar ve bu belleği kendi sınırına saymaz. openlog sık sık küçük parçalar yazar ve binlercesi birikir. Yalnızca sınırlar ayarlıyken aşağıdaki test
her yazmanın reddedilmesiyle bitti ve kendiliğinden düzelmedi. Eski parçaları 60 saniye tutmak ve 2 yerine 5 saniyede bir yazmak bunu çözdü. Bedeli: yeni
veri geldikten yaklaşık 3 değil 7 saniye sonra görünür; bir birleştirmeden sonraki dakika içinde elektrik kesilirse, diske henüz yazılmamış bir parça
kaybolabilir.

**Tek bir sorgu** 2 yerine **1 GB kullanabilir**; böylece aynı anda birkaç ağır sorgu hepsini almaz. Daha fazlasına ihtiyaç duyan sorgu bir mesajla durur.

## Deneme {#tested}

8 GB değerleri, bütün konteynerler Apple silicon bir laptop'un 4 CPU'sunda, `openlog-loadgen` ile 22 dakika: 30 host, saniyede 1500 log ve 1500 span, yani on
host'un gönderdiğinin yaklaşık on katı. Ağır sorguların (bütün log, span ve metrikleri sıralayan ve gruplayan) dört döngüsü 5 dakika ara vermeden çalıştı;
sonra ClickHouse 3 dakika durduruldu ve bekleyen veriyle yeniden başlatıldı, ağır sorgular 3 dakika daha sürdü.

| | Yalnızca sınırlar ayarlı | Yukarıdaki değerler |
|---|---|---|
| Gönderilen ve yazılan | yazmalar reddedildi, yük bittikten sonra bile kuyruk büyüdü | 1.978.500 log ve 1.980.000 span, hepsi yazıldı |
| ClickHouse çalışırken reddedilen yazma | yeniden başlatılana kadar yaklaşık 690 | yok; durdurulduğu sırada 123, hepsi tekrarlandı |
| 3 dakikalık duruştan sonra kuyruk | erimedi | ağır sorgular bittiğinde bitmişti |
| Bellek yüzünden reddedilen ağır sorgu | yaklaşık sekizde bir | yaklaşık 6.900 sorguda 1 |
| En yüksek bellek | ClickHouse sınırında | ClickHouse 2,4 GB, Kafka 530 MB, openlog 340 MB, PostgreSQL 90 MB |

Hiçbir konteyner bellek yetmediği için sonlanmadı ya da yeniden başlamadı. 12–24 GB değerleri yük altında denenmedi.

Bunun göstermediği: yavaş diskli gerçek bir sunucu, günlerce birikmiş veri, yanında çalışan isteğe bağlı renderer ve tarayıcı; bunlar ayrıca 1,5 GB ve 2 GB'a
kadar ister.
