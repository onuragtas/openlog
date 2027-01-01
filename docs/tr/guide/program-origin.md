# Programların CI'dan geldiğini doğrulamak

Biri sunucunuza girip programınızı değiştirirse adı ve yeri aynı kalır, hash'i değişir. CI'ınız ürettiği her şeyin hash'ini openlog'a bildirir, sunucular neyin çalıştığını söyler; hiçbir build'den çıkmamış bir program bulgu olur.

systemd servislerinin çalıştırdığı programlar ve container image'ları için çalışır. Python, Node.js, Java gibi bir yorumlayıcıyla çalışan servisler, image olarak yayınlamadığınız sürece kontrol edilmez.

## 1. Başlamadan önce {#_1-before-you-start}

- Programlar için: sunucularda [güvenlik sensörü](/tr/guide/security-sensor).
- Image'lar için: Docker, containerd ya da CRI-O'ya erişebilen infra agent.

## 2. CI için anahtar oluşturun {#_2-create-a-key-for-the-ci}

**Ayarlar → API anahtarları** altında **Build gönderici** rolünde bir anahtar oluşturun. Yalnızca ne üretildiğini bildirebilir. CI'ınızda `OPENLOG_BUILD_KEY` adıyla secret olarak saklayın.

## 3. Pipeline'a bir adım ekleyin {#_3-add-a-step-to-the-pipeline}

Adımı build'den sonra, tam olarak deploy edilen dosyalar üzerinde çalıştırın: dosyayı sonradan imzalamak, küçültmek ya da sıkıştırmak hash'ini değiştirir. **Güvenlik → Program kaynağı** sayfası bu adımları kendi openlog adresinizle gösterir.

### GitHub Actions

```yaml
- name: Tell openlog what was built
  env:
    OPENLOG_BUILD_KEY: ${{ secrets.OPENLOG_BUILD_KEY }}
  run: |
    list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
    printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$GITHUB_REPOSITORY" "$GITHUB_RUN_NUMBER" "$GITHUB_SHA" "${list%,}" |
      curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
```

### GitLab CI

```yaml
report-build:
  stage: deploy
  script:
    - |
      list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
      printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$CI_PROJECT_PATH" "$CI_PIPELINE_IID" "$CI_COMMIT_SHA" "${list%,}" |
        curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
```

### Jenkins

```groovy
stage('Tell openlog what was built') {
  steps {
    withCredentials([string(credentialsId: 'openlog-build-key', variable: 'OPENLOG_BUILD_KEY')]) {
      sh '''
        list=$(for f in dist/*; do printf '{"path":"%s","sha256":"%s"},' "$f" "$(sha256sum "$f" | cut -d ' ' -f 1)"; done)
        printf '{"job":"%s","build":"%s","commit":"%s","artifacts":[%s]}' "$JOB_NAME" "$BUILD_NUMBER" "$GIT_COMMIT" "${list%,}" |
          curl -fsS "https://apm.resoft.org/api/v1/security/builds" -H "Authorization: Bearer $OPENLOG_BUILD_KEY" -H 'Content-Type: application/json' --data-binary @-
      '''
    }
  }
}
```

### Bütün Jenkins için tek iş {#one-job-for-all-of-jenkins}

Çok sayıda pipeline'ın değişmesi gerekecekse bunun yerine Jenkins controller'ında [`report-jenkins-builds.sh`](https://github.com/onuragtas/openlog/blob/master/scripts/report-jenkins-builds.sh) çalıştırın. Her job'ın son 50 başarılı derlemesinin **arşivlenmiş artifact'larını** okur ve hash'lerini gönderir; openlog Jenkins'e erişmez. Hiçbir şey arşivlemeyen job (`archiveArtifacts`) kapsanmaz, container image'ları da kapsanmaz.

```sh
# jenkins kullanıcısının crontab'ı; dosyada OPENLOG_BUILD_KEY=... vardır ve onu yalnızca o kullanıcı okuyabilir
*/5 * * * * . /var/lib/jenkins/.openlog-build-key && export OPENLOG_BUILD_KEY && sh /usr/local/bin/report-jenkins-builds.sh --url https://apm.resoft.org
```

`--dry-run` ne göndereceğini gösterir. Her derleme bir kez gönderilir. Controller'daki arşivi değiştirebilen biri, her CI'da olduğu gibi, bir programı doğru gösterebilir.

### Container image'ları {#container-images}

`list=` ile başlayan satırın yerine şu ikisini yazın ve adımı `docker push`'tan sonra aynı makinede çalıştırın. `IMAGE`, etiketiyle birlikte image adıdır.

```sh
digest=$(docker inspect --format '{{index .RepoDigests 0}}' "$IMAGE" | cut -d @ -f 2)
list=$(printf '{"image":"%s","digest":"%s"},' "$IMAGE" "$digest")
```

## 4. Neyin CI'dan gelmesi gerektiğini söyleyin {#_4-say-what-has-to-come-from-the-ci}

**Güvenlik → Program kaynağı** altında:

- **Programlar:** `/opt/*/*` gibi yollar. `*` tek bir addır; `/srv/shop/**` altındaki her şeydir. Kendi dizinlerinizi yazın: `/opt/**` başkalarının programlarını da kapsar, openlog'un agent'ları dahil.
- **Image'lar:** kendi image'larınızın adı nasıl başlıyor, örneğin `registry.example.com/shop/`.
- **Önizleme**'yi seçip kaydedin.

Bir dakika içinde sayfa neyin çalıştığını ve neyin bulgu olacağını listeler. Henüz hiçbir şey bildirilmez.

## 5. Bulguları açın {#_5-switch-findings-on}

Şu an çalışanlar CI'ınız bildirmeye başlamadan önce üretildi, bu yüzden çoğu "hiçbir build'de yok" görünür. Ya hepsini bir kez daha deploy edin ya da gerekçe yazıp kabul edin; sonraki sürüm diğerleri gibi kontrol edilir. Liste olması gerektiği gibiyse **Açık**'ı seçin. Sayfa kaç bulgu açılacağını söyler.

## Ne elde edersiniz {#what-you-get}

| Bulgu | Önem | Anlamı |
|---|---|---|
| Program build olmadan değişti | kritik, hemen gönderilir | burada bir build'in programı çalışıyordu, şimdi başkası çalışıyor |
| Hiçbir build'den çıkmamış program ya da container image | yüksek | elle kopyalanmış, sunucuda derlenmiş ya da adımı eksik bir pipeline |

Deploy ettikten sonra bildiren pipeline'lar için bir program bulgu olmadan önce 15 dakika beklenir. Bir build'den gelen program yeniden çalışınca bulgu kendiliğinden kapanır. Bilerek elle deploy ettiğiniz bir şey mi var? Bulgusunu gerekçe ve tarihle kabul edin.

## Çalışmadığında {#when-it-does-not-work}

| Gördüğünüz | Yapılacak |
|---|---|
| Adım 403 ile hata veriyor | anahtarın rolü Build gönderici olmalı |
| Adım 400 ile hata veriyor | cevap hatalı artifact'i yazar; çoğu zaman `dist` içinde bir dizin vardır |
| Her şey "hiçbir build'de yok" kalıyor | sunucudaki dosyanın `sha256sum` çıktısını CI'dakiyle karşılaştırın. Adımdan sonra imzalanıyor, küçültülüyor ya da paketleniyor mu? |
| "digest bildirmiyor" | o sunucudaki infra agent'ı güncelleyin |
| Bir program eksik | sensör 5 dakikada bir bakar ve saniyede yaklaşık 1 MB okur; büyük programları olan bir sunucunun ilk listesi çeyrek saat sürebilir; `journalctl -u openlog-security-agent` |

Bütün ayrıntılar: [sözleşme](/tr/contracts/program-origin).
