# Kendi verinizde kontroller

Bazı saldırılar sistem loglarında iz bırakmaz: biri SQL ile bir bakiyeyi değiştirir, kendine ödeme yapar ya da kendini yönetici yapar. Verinizde neyin her zaman doğru olması
gerektiğini yalnız siz bilirsiniz. Bunu openlog'a söyleyin; doğru olmadığında bir [güvenlik bulgusu](/tr/contracts/security) açar.

İki tür vardır, ikisi de **Güvenlik → Özel kontroller** altındadır:

| | Sorgu | Veritabanı izlemesi |
|---|---|---|
| Söylediği | veride bir şeyin yanlış olduğu ve hangi satırlar olduğu | kimin yazdığı, yetki değiştirdiği ya da bağlandığı, bir iki dakika içinde |
| İstediği | veritabanında salt okunur bir hesap | veritabanının denetim logu, openlog'un topladığı |
| Çalıştığı yer | PostgreSQL, MySQL 8, MariaDB | PostgreSQL (pgaudit), MariaDB (server_audit) |

Örnekler cüzdanı ve ödemesi olan bir mağaza içindir. Kendi adlarınızı yazın. Bir kuralı yalnız *kaç* satırın bozduğunu, metrik olarak bilmek istiyorsanız [İş kuralı alarmları](/tr/guide/business-rules) yeter.

## Sorgular {#queries}

### 1. Yalnız kontrollerin ihtiyacını okuyabilen bir hesap oluşturun {#_1-create-an-account-that-can-read-only-what-the-checks-need}

```sql
-- PostgreSQL
CREATE ROLE openlog_check LOGIN PASSWORD '<password>';
GRANT SELECT (id, balance) ON wallet TO openlog_check;
GRANT SELECT (wallet_id, amount) ON wallet_transaction TO openlog_check;

-- MySQL, MariaDB
CREATE USER 'openlog_check'@'127.0.0.1' IDENTIFIED BY '<password>';
GRANT SELECT (id, balance) ON shop.wallet TO 'openlog_check'@'127.0.0.1';
GRANT SELECT (wallet_id, amount) ON shop.wallet_transaction TO 'openlog_check'@'127.0.0.1';
```

Adları, e-posta adreslerini, IBAN'ları ve parolaları dışarıda bırakın: bu hesabın okuyamadığını openlog üzerinden kimse okuyamaz. Yönetici hesabı reddedilir.

### 2. Bir sunucu veritabanını sunsun {#_2-let-a-host-offer-the-database}

Veritabanına ulaşan bir sunucunun `/etc/openlog-infra-agent/config.yaml` dosyasında:

```yaml
custom_checks:
  databases:
    - name: shop                      # openlog'da göreceğiniz ad
      engine: postgresql              # ya da mysql (MariaDB için de)
      endpoint: 127.0.0.1:5432        # ya da unix:/var/run/postgresql/.s.PGSQL.5432
      database: shop
      username: openlog_check
      password: file:/etc/openlog-infra-agent/check.password   # ya da env:AD
      sql_from_openlog: true          # openlog'da yazdığınız sorgular burada çalışabilir
```

Agent'ı yeniden başlatın: `sudo systemctl restart openlog-infra-agent`. Sunucu henüz onaylı değilse openlog'da onaylayın (sunucunun sayfası → **Sunucu kimliği**; parmak izini karşılaştırın).

::: warning `sql_from_openlog` ne demek
openlog'da bir yönetici hesabına giren kişi, veritabanı hesabının okuyabildiği her şeyi okuyabilir. Hiçbir şeyi değiştiremez. Bu satır yoksa openlog veritabanına hiç sorgu
göndermez; onun yerine sunucudaki bir dosyayı kullanın (aşağıda).
:::

### 3. Kontrolü yazın {#_3-write-the-check}

**Güvenlik → Özel kontroller → Yeni sorgu**. Bir şablondan başlayın, kendi tablolarınızı yazın ve **Şimdi dene**'ye basın: sunucu sorguyu bir kez çalıştırır ve bulgu açmadan satırları gösterir.

| Tür | Ne için | Örnek |
|---|---|---|
| Olmaması gereken satırlar | hiçbir zaman öyle olmaması gereken bir şey | işlemlerinin toplamı olmayan bir bakiye |
| Sınırla karşılaştırılan sayı | çok fazla, çok az | bir saatte 200'den fazla kayıt |
| Yeni olaylar | olmuş ve birinin bakması gereken bir şey | yeni bir yönetici |

- Kanıt olarak sunucudan çıkabilecek kolonları yazın; örneğin bir id ve bir tutar. Diğerleri veritabanında kalır. Bir kolon maskelenebilir.
- Zaman aralığını daraltın ki sorgu index kullanabilsin; iki satır art arda yazılıyorsa son dakikaları dışarıda bırakın.
- Yeni olaylar için `created_at > '{since}'` yazın. Agent son çalışmasının zamanını koyar (UTC).
- Sorgunun her kolonunun bir adı olmalı; `count(*) AS sign_ups` yazın. PostgreSQL'de küçük harfli adlar kullanın.

Sorgu yeniden temiz olunca bulgu kendiliğinden kapanır. Bir olayı insan kapatır.

### Ya da: sorgular sunucuda kalsın {#or-keep-the-queries-on-the-host}

O zaman SQL openlog'a hiç ulaşmaz ve dosya sürüm denetiminizde durabilir. openlog kontrolü ve sonuçlarını gösterir, değiştiremez.

```yaml
# config.yaml
custom_checks:
  databases:
    - {name: shop, engine: postgresql, endpoint: "127.0.0.1:5432", database: shop, username: openlog_check, password: "file:/etc/openlog-infra-agent/check.password"}
  definitions: /etc/openlog-infra-agent/custom-checks.yaml
```

```yaml
# custom-checks.yaml
checks:
  - name: payout-without-request      # a-z 0-9 . _ -
    title: Onaylı talebi olmayan ödeme
    severity: critical                # critical, high, medium, low, info
    remediation: Ödemeyi durdurun ve ödeme ekibine sorun.
    kind: rows                        # varsayılan; ya da number (operator, threshold), events ({since})
    database: shop
    columns: [{name: id}, {name: iban, mask: partial}]   # mask: partial ya da hash
    interval: 5m                      # varsayılan, en az 1m
    timeout: 5s                       # varsayılan, en çok 30s
    allowed_rows: 0                   # bildiğiniz ve kabul ettiğiniz satırlar
    query: |
      SELECT p.id, p.iban FROM payout p
      LEFT JOIN payout_request r ON r.id = p.request_id AND r.status = 'approved' AND r.amount = p.amount
      WHERE r.id IS NULL
```

## Veritabanı izlemesi {#database-watch}

Sorgu, bir şeyin yanlış olduğunu dakikalar sonra söyler. İzleme kimin yaptığını söyler. Veritabanının denetim logunu okur ve şunları bildirir:

- hassas bir tabloya uygulamanızdan başkasının yazması,
- şemanın, yetkilerin ya da hesapların değişmesi,
- adını vermediğiniz bir istemciden bağlantı,
- yeme her dokunuş: yalnız yem olarak duran bir hesap ya da tablo,
- ve denetimin kendisinin kapatılması ya da susması.

### PostgreSQL

Sürümünüzün paketini kurun; örneğin Debian ve Ubuntu'da `postgresql-17-pgaudit`, RHEL'de `pgaudit_17` (PostgreSQL'in deposundan). Sonra `/etc/postgresql/17/main/conf.d/90-openlog-audit.conf` içinde ya da `postgresql.conf`'un sonunda:

```ini
shared_preload_libraries = 'pgaudit'     # var olanı koruyun: 'pg_stat_statements, pgaudit'
pgaudit.log = 'ddl, role'                # şema, yetki ve hesap değişiklikleri
pgaudit.role = 'openlog_audit'           # bu rolün yetkisi olan tablolar denetlenir
pgaudit.log_statement = off              # logda sorgu metni, dolayısıyla değer yok
pgaudit.log_parameter = off
log_connections = on
log_line_prefix = '%m [%p] %q%u@%d %h '  # kim, hangi veritabanı, nereden
```

PostgreSQL'i sakin bir dakikada bir kez yeniden başlatın. Sonra veritabanınızda yönetici olarak:

```sql
CREATE EXTENSION pgaudit;
CREATE ROLE openlog_audit NOLOGIN;      -- kimse bununla giriş yapmaz; yetkileri yalnız tabloları işaretler
GRANT INSERT, UPDATE, DELETE ON wallet, wallet_transaction, payout TO openlog_audit;
```

pgaudit bu kipte `TRUNCATE`'i denetlemez. Bu yetkinin yalnız tabloların sahibinde olduğundan emin olun.

### MariaDB

Sunucunun ayarında, ardından yeniden başlatın:

```ini
[mariadb]
plugin_load_add = server_audit
server_audit_logging = ON
server_audit_events = CONNECT,TABLE       # sorgu metni, dolayısıyla değer yok
server_audit_output_type = file
server_audit_file_path = /var/log/mysql/server_audit.log
server_audit_excl_users = shop_app        # uygulamanız: okuma ve yazmaları logu doldururdu. Bağlantıları yine loglanır
```

MySQL'in kendisinde openlog'un okuduğu ücretsiz bir denetim logu yoktur. Orada sorguları kullanın.

### Logu openlog'a gönderin {#send-the-log-to-openlog}

Veritabanının sunucusunda, agent'ın `config.yaml` dosyasında:

```yaml
logs:
  enabled: true
  files:
    - path: /var/log/postgresql/*.log     # MariaDB: /var/log/mysql/server_audit.log
```

Böyle bir log openlog'un gerekenden fazlasını içerebilir: hata veren sorgunun metnini, yani bir müşterinin verisini. Onu sunucuda bırakın:

```yaml
    - path: /var/log/postgresql/*.log
      include_lines:                     # shop, veritabanının adı
        - '@shop .*(AUDIT: |connection authorized: |FATAL: )'
        - 'LOG:  parameter "'
```

Veritabanı journal'a yazıyorsa `logs.journald.enabled: true` kullanın. Bir container'da çalışıp logunu çıktısına yazıyorsa bir şey gerekmez: izlemede container'ın adını verin. Connection pool'u olmayan yoğun bir uygulama, her bağlantı için bir satır yazar.

### Yemler {#decoys}

İsteğe bağlıdır ve en iyi alarmdır: kimsenin onlara dokunmak için bir nedeni yoktur. Sisteminize uyan adlar kullanın.

```sql
-- Hiçbir yetkisi olmayan bir hesap. Parolasını bir saldırganın bakacağı yere bırakın: eski bir .env dosyası, bir not, unutulmuş bir iş.
CREATE ROLE reporting_old LOGIN PASSWORD '<password>';

-- Çalınmaya değer görünen, uydurma satırlı bir tablo. Herkes okuyabilir, çünkü reddedilen okuma loga düşmez.
CREATE TABLE bank_accounts_old (id int, holder text, iban text);
GRANT SELECT ON bank_accounts_old TO PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON bank_accounts_old TO openlog_audit;
```

MariaDB'de hesabı ve tabloyu oluşturun, son iki satırı atlayın; orada yetkisiz bir hesap tabloyu okuyamaz, ama uygulamanızınki okuyabilir.

### İzlemeyi oluşturun {#create-the-watch}

**Güvenlik → Özel kontroller → Yeni veritabanı izlemesi**. Önemli alanlar:

- **Kim yazabilir:** uygulamanız, `rol@istemci` olarak; örneğin `shop_app@192.0.2.10`, `shop_app@192.0.2.0/24` ya da unix socket için `shop_app@local`. Migration'larınızın hesabını da yazın.
- **Kim yalnız bağlanabilir:** yedekler, izleme, agent'ın kendi hesabı `openlog_check@127.0.0.1`.
- **Denetim ayarlarına bak:** `custom_checks`'teki veritabanını seçin. Agent o zaman beş dakikada bir denetimin açık ve tam olduğuna, yemlerin yerinde olduğuna bakar. `sql_from_openlog` olmadan da çalışır.
- **Sessizliği bildir:** üstteki ayar verildiyse 30 dakika.

Logun ilk satırı gelene kadar izleme **Log gelmiyor** der: denetimin kendisi düzgün olsa bile henüz hiçbir şey izlenmiyordur.

İlk günlerde unuttuğunuz hesapları göreceksiniz. Bildiklerinizi ekleyin; kalanların her biri sorulmaya değer bir sorudur.

## Kontrol çalışmadığında {#when-a-check-does-not-run}

Hiçbir zaman temiz sayılmaz. Art arda iki hatadan sonra ya da iki aralık boyunca bir şey gelmezse bir bulgu alırsınız ve listede nedeni yazar:

| Kod | Ne yapmalı |
|---|---|
| `not_allowed` | sunucuda bu veritabanı için `sql_from_openlog: true` yok |
| `sqlstate_42501`, `mysql_1142`, `mysql_1143` | hesabın bir tabloda ya da kolonda `SELECT` yetkisi yok |
| `sqlstate_42P01`, `mysql_1146` | bir tablo yok; şemasını da yazın |
| `sqlstate_57014`, `mysql_1969`, `mysql_3024`, `timeout` | sorgu çok yavaş; `EXPLAIN` ile bakın |
| `superuser_refused`, `privileged_role_refused` | yalnız okuyabilen bir hesap kullanın |
| `not_one_row`, `no_value` | sayı kontrolü, içinde sayı olan tam bir satır ister; `coalesce(…, 0)` kullanın |
| `host_not_approved` (agent'ın logunda) | sunucuyu openlog'da onaylayın |

## Sınırlar {#limits}

- Sorgu bir şeyin yanlış olduğunu gösterir, kimin yaptığını değil; zeki bir saldırgan sorguyu geçen satırlar yazabilir. İzlemeyle birlikte bu çok daha zordur.
- Bir veritabanı superuser'ı kendi oturumunda yaptıklarını gizleyebilir. Bağlantısı yine bildirilir.
- Kontrol yazmak ve denemek mobil uygulamada da mümkündür; uygulama önce parolanı sorar. Kapatmak parola istemez.
- PostgreSQL 17 ve MariaDB 11.4 ile denendi. RDS gibi, logun size başka yoldan ulaştığı yönetilen servislerle denenmedi.

Ayrıntılar [sözleşmede](/tr/contracts/custom-checks).
