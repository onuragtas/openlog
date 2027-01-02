# CI: ne nerede çalışır {#ci-what-runs-where}

Dört GitHub Actions workflow'u var. Bir commit'in release edilip edilmeyeceğine yalnızca `ci.yml` karar verir.

| Workflow | Tetikleyici | Release'i engeller mi | İçerik |
|---|---|---|---|
| `.github/workflows/ci.yml` | master'a push, pull request'ler | evet (`release-tag`, release'in içindekileri derleyen ve test eden job'ları bekler; mobile, browser, Dart, Swift, Kotlin ve Unity hariç) | Her modülün Go vet/test'i (kök, `libs/release`, `agents/infra`, `agents/infra/test/identity`: gerçek ajan gerçek ingest'e karşı, `terraform`), ajanlar (infra macOS/Windows, Go, PHP, Node, Python, Java, .NET), web typecheck/lint/Vitest/build, Helm, shellcheck/actionlint, release dry run (paketler, `install.sh`). `make e2e` master push'larında çalışır ve hata verirse release'i durdurur |
| `.github/workflows/long-tests.yml` | master'da geçen bir `ci`'dan sonra, her gece 02:17 UTC, elle | hayır | aşağıdaki uzun Docker test takımları. `ci`'ı beklerler, çünkü ikisi birlikte makine kuyruğuna girer |
| `.github/workflows/vulnerability-scan.yml` | pazartesi 04:43 UTC, elle | hayır | `scripts/vuln-scan.sh go` (her Go modülünde govulncheck, kodun ulaştığı bir açıkta başarısız olur) ve `scripts/vuln-scan.sh npm` (web konsolu, doküman sitesi, tarayıcı ve Node.js agent'ları için `npm audit --omit=dev`, high ve üstünde başarısız olur) |
| `.github/workflows/repository-scan.yml` | master'a push, pull request'ler, her gece 04:29 UTC, elle | hayır | bütün geçmişte gitleaks (`.gitleaksignore`'da olmayan bir sırda başarısız olur) ve Dockerfile, Compose ve Helm dosyalarında `trivy config` (high ve üstünde başarısız olur). Secret gerektirmez. Yanlış alarmı kaldırmak için yere bak, sonra parmak izini `.gitleaksignore`'a ekle; gerçek bir sır önce iptal edilmelidir. Başka repolar için workflow [repository-scans.md](/tr/operations/repository-scans) sayfasındadır |
| `.github/workflows/release.yml` | yeni bir tag için `release-tag` tarafından veya elle başlatılır | — | release'i derler, imzalar ve yayınlar ([releasing.md](/tr/operations/releasing)) |
| `.github/workflows/retry-runners.yml` | `ci` ya da `release` başarısız bitince | hayır | GitHub bir iş için makine veremediyse (çoğunlukla macOS: 15 dakika sonra iptal olur) eksik işleri beş dakika sonra yeniden çalıştırır, en çok beş deneme. Başka nedenle düşen iş ve artık en yeni olmayan commit'in `ci`'ı yeniden çalıştırılmaz |

macOS job'ları `macos-15-intel` üzerinde koşar: GitHub'da Apple silicon makine (`macos-latest`) azdır, onu isteyen iş saatlerce bekledi ya da iptal oldu. İki
mimari de orada derlenir; doğrudan çalıştırılarak denenen Intel olanıdır.

## long-tests.yml {#long-tests-yml}

Job'lar `ubuntu-24.04` üzerinde paralel çalışır. Daha yeni bir commit, öncekinin run'ını iptal eder; zamanlanmış ve elle
başlatılan run'lar iptal edilmez.

| Job | Çalıştırdığı | Gereken | Yaklaşık süre |
|---|---|---|---|
| `go-integration` | `test/integration/run.sh shared`, `self`, `renderer` | Docker; aşağıya bak | 25–40 dk |
| `web-playwright` | `npx playwright test` (`web/playwright.config.ts`: MSW mock'lu Vite dev sunucusu, backend yok) | Node 22, `npx playwright install` ile gelen Chromium (`package-lock.json` içindeki `@playwright/test` sürümü) | 5–10 dk |
| `infra-aptlists` | `agents/infra/test/aptlists/run.sh`: infra agent'ın kurulu paketler için söylediği (yeni sürüm, hold, artık derlenmiyor), Ubuntu 24.04 ve Debian 12'de apt'nin söylediği ve yaptığıyla karşılaştırılır | Docker | 3 dk |
| `component-update` | `agents/infra/test/update/component.sh security-agent` ve `… ebpf-profiler`: infra agent paketle kurulan güvenlik sensörünü ve tüm makine profilleyicisini gerçek systemd altında güncel tutar, ayakta kalmayan sürümü geri alır | Docker; profilleyici için, yetkili bir container'ın örneklemesine izin veren bir kernel | ikisi de 8 dk |
| `updater-acceptance` | `make updater-acceptance` (`test/autoupdate`: 0.9.0 → 0.9.1, bozuk 0.9.2 geri alınır, updater kendini günceller, eski image'lar silinir, bir yedek geri yüklenir) | Docker; imajları, yerel registry'yi ve geçici imza anahtarını test, checkout edilen commit'ten kendisi üretir | 25–35 dk |
| `mixed-version` | `make mixed-version` (`test/mixedversion`: N ve N+1 sürümleri aynı Kafka, ClickHouse ve PostgreSQL üzerinde; contract migration'lar N'in durmasını bekler) | Docker; iki image da checkout edilen commit'ten derlenir | 5–15 dk |
| `install-server-test` | `sh packaging/test/install-server.sh` (docker:dind: 0.1.6 kurulur, yeniden çalıştırılır, en son stable release'e yükseltilir, sürüm düşürme reddedilir) | GitHub release'lerine ve ghcr.io'ya internet erişimi | 15–25 dk |
| `compose-apply` | `sh packaging/test/compose-apply.sh` (docker:dind: ClickHouse dosyalarını, limitleri, portları ve servisleri değiştiren sürümleri openlog-updater uygular; iş yarıda kesilir, bozuk olanlar geri alınır) | internet erişimi; imaj, registry ve geçici imza anahtarı checkout edilen commit'ten üretilir | 15–25 dk |
| `tls-e2e` | `make tlstest` (compose `openlog-tlstest`; sertifikalar test tarafından `/tmp` altında üretilir) | Docker; `openlog:tlstest` imajını derler | 15–25 dk |
| `tiered-e2e` | `make tieredtest` (compose `openlog-tiered`: MinIO + 2×2 ClickHouse) | Docker | 15–20 dk |
| `sso-e2e` | `make ssotest` (compose `openlog-ssotest`: PostgreSQL + `test/integration/sso/realm-openlog.json` ile Keycloak; `host.docker.internal` üzerinden back-channel logout) | Docker | 5–10 dk |
| `report` | job sonuçlarının özet tablosu; zamanlanmış run'larda aşağıdaki issue | — | < 1 dk |

Her job compose projelerini `if: always()` adımında `down -v` ile kaldırır ve hata durumunda container loglarını yazdırır.
Playwright başarısız olursa `playwright-report/` ve `test-results/` (trace'ler) klasörlerini `playwright-report` artifact'i
olarak yükler.

### Entegrasyon paketleri {#integration-packages}

`test/integration/run.sh` (`make integration`, tek bir bölüm için `INTTEST_PHASE=shared|self|renderer`):

| Aşama | Paketler | Bağımlılıklar |
|---|---|---|
| `shared` | `internal/deletion`, `dataexport`, `usage`, `quota`, `oql`, `api`, `dashboard`, `savedview`, `operator`, `updatereq`, `synthetics`, `hostidentity`, `inventory`, `vuln`, `security`, `sysnotice`, `app` | `internal/usage/testdata/docker-compose.yml` dosyasından `openlog-inttest` compose projesi: PostgreSQL 16 (`127.0.0.1:27441`, paket başına bir veritabanı) ve `clickhouse` hostname'li, `deploy/compose/clickhouse/openlog-cluster.xml` kullanan ClickHouse 25.8 (`127.0.0.1:19010`, `ON CLUSTER` DDL için). Script `OPENLOG_TEST_POSTGRES_DSN` ve `OPENLOG_TEST_CLICKHOUSE_ADDR` değişkenlerini ayarlar |
| `self` | `internal/store/postgres`, `alert`, `fleet`, `processor`, `apm` | her test kendi projesini başlatır ve kaldırır (`test/integration/*` altından `openlog-pgtest`, `-alerttest`, `-fleettest`, `testdata/shardtest` altından `openlog-shardtest` / `openlog-apmshard`) |
| `renderer` | `internal/renderer/chrome` | `openlog-renderer:inttest` imajı (`docker build --target renderer`) |

Paketler teker teker çalışır. `INTTEST_KEEP=1`, `openlog-inttest` projesini ayakta tutar.

## Hata bildirimi {#failure-reporting}

- Push ve elle başlatılan run'lar: başarısız job'lar run'da ve `report` özetinde kırmızı görünür, başka bir şey olmaz.
- Zamanlanmış run'lar: `report`, run bağlantısı ve başarısız job'larla birlikte **long-tests failing** issue'sunu açar (veya
  açık olana yorum yazar) ve sonraki bir zamanlanmış run geçince issue'yu kapatır.
- long-tests hatası `release-tag`'i asla engellemez. Master'da düzelt, sonraki push veya gece run'ı yeniden kontrol eder.
- `vulnerability-scan.yml` aynısını **vulnerability-scan failing** issue'suyla yapar. Paketi güncelle (Go standart kütüphanesi için `go.mod`'daki `toolchain` satırını); bir sonraki zamanlanmış run issue'yu kapatır.

## Yerelde çalıştırmak {#running-locally}

Compose v2.17+ ile Docker, Go (`go.mod` sürümü) ve web test takımı için Node ≥ 20.19 gerekir.

```sh
make integration                 # veya INTTEST_PHASE=shared make integration
make web-e2e                     # MSW mock'larıyla Playwright
make updater-acceptance
sh packaging/test/install-server.sh [VERSION]
make tlstest
make tieredtest
make ssotest                     # 18080 doluysa SSOTEST_KEYCLOAK_PORT=27480 (e2e stack'i)
make e2e                         # E2E_UI=1, stack'e karşı Playwright aşamasını ekler (e2e.md)
```

e2e, TLS ve tiered testlerinin neyi doğruladığı: [e2e.md](/tr/operations/e2e).
