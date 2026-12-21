---
form: src/components/EditGlobalRoleForm.vue
---

# Genel rolü düzenle

Genel bir rol, atandığı kullanıcılara tüm Semaphore sistemi genelinde geçerli izinler verir; rolü
bir kullanıcının iletişim kutusunda atarsınız. Rol, projelerin içinde erişim sağlamaz: bu erişim
yalnızca kullanıcının bir projenin üyesi olarak sahip olduğu rollerden gelir. Bir yönetici, hangi
roller atanmış olursa olsun tüm genel izinlere sahiptir. Genel roller bir Pro özelliğidir.

## Ad {#globalRole-name}

Rolün, Kullanıcılar sayfasının Genel roller sekmesinde ve bir kullanıcının iletişim kutusunda
listelendiği ad. Alan zorunludur. Bir rolü istediğiniz zaman yeniden adlandırabilirsiniz.

## Slug {#globalRole-slug}

Rolün tanımlayıcısı. Siz slug'ı kendiniz düzenleyene kadar Semaphore, adı yazdıkça bu alanı addan
doldurur. 1 ile 100 arasında harf, rakam, alt çizgi ve kısa çizgiden oluşur, örneğin
`user-admins`.

Slug, genel roller arasında benzersiz olmalıdır; bir proje rolü aynı slug'a sahip olabilir. Rol
kaydedildikten sonra slug değiştirilemez: bir rolü düzenlerken alan kilitlidir.

## Genel izinler {#globalRole-permissionsTitle}

Bu role sahip bir kullanıcının tüm sistem genelinde yapabilecekleri. Yeni bir rolde hiçbiri
işaretli değildir. Bir kullanıcının tüm genel rollerinin izinleri toplanır.

- **Kullanıcıları yönetebilir**: kullanıcı oluşturma, kullanıcıları değiştirme ve silme,
  kullanıcı listesinde ayrıntılarını görme. Böyle bir kullanıcı, bir kullanıcıyı yönetici veya Pro
  kullanıcısı yapamaz; bir yöneticiyi ya da kendisinde olmayan bir genel izne sahip bir kullanıcıyı
  değiştiremez veya silemez.
- **Genel rolleri yönetebilir**: genel rolleri ve paylaşılan proje rollerini oluşturma, değiştirme
  ve silme; hangi kullanıcının hangi genel role sahip olacağına karar verme. Bu izni yalnızca tüm
  sistem konusunda güvendiğiniz kişilere verin.
- **Sistem ayarlarını yönetebilir**: sistemin ayarlarını, uygulamaları, genel runner'ları ve grup
  eşlemelerini değiştirme; kümeyi ve sunucuyla ilgili bilgileri görme; tüm projelerin görevlerini
  görme ve kaldırma; sunucunun önbelleğini temizleme.
- **Denetim günlüğünü okuyabilir**: sistemin denetim günlüğünü okuma ve dışa aktarma.
- **Aboneliği yönetebilir**: sistemin aboneliğini ve anahtarını görme, yeni bir anahtarı
  etkinleştirme, aboneliği yeniden yükleme ve kaldırma.
