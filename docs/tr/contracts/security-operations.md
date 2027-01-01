# Sözleşme: Koruyanı izlemek (D-185)

openlog'un kendi koruması kimse fark etmeden bozulmasın ya da kapatılmasın diye yaptıkları ve [security.md](security.md) kurallarının ayarları.
`migrations/postgres/0156_security_operations.sql` için bağlayıcıdır.

## 1. Yem SSH hesapları

**Güvenlik → Ayarlar** altında, hiçbir yerde olmayan en çok 20 hesap adı yazın. Adı yalnız bir saldırganın okuyacağı bir yere bırakın: eski bir
`~/.ssh/config` dosyasına, bir betiğe, dosya sunucusundaki bir nota. Bu adla giriş denemesi, başarısız olsa da olmasa da, `openlog.ssh-decoy-account`
bulgusunu açar (kritik, hemen bildirilir). Hesabı hiçbir sunucuda oluşturmayın.

Tarayıcıların zaten denediği bir ad (`admin`, `backup`, `oracle`…) kabul edilmez, çünkü internetin gürültüsünü bildirirdi.
Sunucuların sistem logu gerekir (§2).
