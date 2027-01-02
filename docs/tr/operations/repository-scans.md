# Repoları tarama {#scan-repositories}

openlog kaynak kodunu okumaz. Reponun taramaları kendi CI'ında çalışır; openlog sonuçlarını [güvenlik bulgusu](/tr/contracts/security) olarak alır: her şey tek listede, sahibi ve düzeltme hedefiyle durur, sorunu artık görmeyen tarama da bulguyu kapatır.

Hazır script dört şeye bakar:

| Tarama | Araç | Bulduğu | Önem |
|---|---|---|---|
| `secrets` | [gitleaks](https://github.com/gitleaks/gitleaks) | **bütün geçmişteki** parola, token ve anahtarlar; sonradan silinmiş olanlar da | yüksek |
| `code` | [Opengrep](https://github.com/opengrep/opengrep) ve herkese açık kuralları | koddaki hatalar, örneğin SQL injection | kurala göre |
| `config` | [Trivy](https://github.com/aquasecurity/trivy) | Dockerfile, Compose, Kubernetes, Helm ve Terraform dosyalarındaki güvensiz ayarlar | kurala göre |
| `go` | [govulncheck](https://go.dev/doc/security/vuln/) | reponun bütün Go modüllerinde, kullandığı modüllerin ve standart kütüphanenin bilinen açıkları | kodun açığı olan fonksiyonu çağırıyorsa yüksek, yoksa düşük |

## GitHub'da kurulum {#set-it-up-on-github}

1. openlog'da **Ayarlar → API anahtarları** altında **Bulgu gönderici** rolünde bir API anahtarı oluştur. Bu anahtar sonuç gönderir; başka hiçbir şey yapamaz, okuyamaz bile.
2. Repoda ya da bir kez bütün organizasyon için `OPENLOG_FINDINGS_KEY` secret'ını ve `OPENLOG_URL` değişkenini oluştur, örneğin `https://apm.resoft.org`.
3. İki dosyayı repoya kopyala:

   ```sh
   mkdir -p .github/workflows
   curl -fsSL -o .github/openlog-scan.sh https://raw.githubusercontent.com/onuragtas/openlog/master/deploy/ci/repository-scan.sh
   curl -fsSL -o .github/workflows/openlog-scan.yml https://raw.githubusercontent.com/onuragtas/openlog/master/deploy/ci/openlog-scan.yml
   ```

4. Dosyaları oku, commit'le ve **openlog-scan** workflow'unu bir kez elle başlat. Sonra her gün çalışır.

Sonuçlar **Güvenlik → Bulgular**, taramalar **Güvenlik → Taramalar** altındadır. Gelmeyi bırakan tarama 26 saat sonra kendisi bulgu olur.

## Diğer CI'lar {#other-cis}

Script Linux, bash, git, curl, tar ve reponun bütün geçmişini ister. GitLab'da zamanlanmış pipeline olarak:

```yaml
openlog-scan:
  image: debian:12
  variables: { GIT_DEPTH: "0" }
  rules: [{ if: $CI_PIPELINE_SOURCE == "schedule" }]
  before_script: [apt-get update -qq, apt-get install -y -qq curl git ca-certificates]
  script: [bash ci/openlog-scan.sh]
```

Jenkins ve diğerlerinde `OPENLOG_URL`, `OPENLOG_FINDINGS_KEY`, `OPENLOG_REPOSITORY` (`sahip/ad`) ve `OPENLOG_RUN_ID` (build numarası) değişkenlerini ver ve günde bir kez çalıştır. `SCANS="secrets config"` yalnızca bu ikisini çalıştırır.

Script, Ubuntu 24.04 ve Debian 12 container'larında, openlog'un yerine geçen bir sunucuya karşı çalıştırıldı. GitLab işi örnektir, çalıştırılmadı.

## Go {#go}

- `go.mod` olmayan repo atlanır. `testdata` ve `vendor` içindeki modüller dışarıda kalır.
- **Bakılan standart kütüphane, taramayı çalıştıran Go'nunkidir:** makinedeki `go` ya da `go.mod` daha yenisini istiyorsa o. Build'i hangi sürümle yapıyorsan onu kullan, GitHub'da script'ten önce `actions/setup-go` ile; yoksa düzeltilmiş bir sürüm, build'lerindeki açığı gizleyebilir. Go yoksa script sabit bir sürümü indirir.
- Kod yüklenir, çalıştırılmaz. Modüller build'deki gibi indirilir; özel olanlar build'in erişimini ister (`GOPRIVATE`, git bilgileri). Yüklenemeyen modül sonucu yarım bırakır.
- govulncheck, kullandığın modüllerin duyurularını `vuln.go.dev`'e sorar.
- Bu taramadan eski bir openlog, import edilen ama çağrılmayan açığı düşük yerine orta gösterir.

## Bilmekte yarar var {#good-to-know}

- **Sırlar olduğu yerde kalır.** gitleaks bir şey yazmadan önce onları örter; ne openlog ne de CI'ın logu bir sır görür. Bulguda dosya, commit ve türü yazar.
- **Bulunan sır iptal edilmelidir.** Koddan silmek yetmez: geçmişte ve her kopyada kalır. Değersiz hâle gelince parmak izini `.gitleaksignore` dosyasına ekle; sonraki tarama bulguyu kapatır.
- **CI'dan çıkanlar** kural adları, dosya adları, satır numaraları ve `code` için eşleşen satırdır.
- **Araçlar** sürüm ve sağlama toplamıyla, kurallar commit ile sabittir. govulncheck sabit bir sürümün kaynağından derlenir; Go onu kendi sağlama toplamı veritabanıyla karşılaştırır. Güncellemek için script'in yenisini al.
- **Hata veren araç** yarım sonuç gönderir. Bu bir bulgudur ve hiçbir bulguyu kapatmaz.
- GitHub'ın kendi uyarıları için bunların hiçbiri gerekmez: onları [tarayıcı](/tr/operations/scanner#_5-github) okur.
