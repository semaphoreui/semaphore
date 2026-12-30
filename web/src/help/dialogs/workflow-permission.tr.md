---
form: src/components/EditTemplatePermissionForm.vue
---

# İş akışı izinleri

Bir role yalnızca bu iş akışı üzerinde ek izinler verir. Rolü taşıyan bir üye bu izinleri, rolün
tüm projede sahip olduğu izinlere ek olarak alır: buradaki bir izin ataması yalnızca izin ekler,
hiçbir zaman bir izni geri almaz. Birden fazla rolü olan bir üye, bu rollerden herhangi birine
verilen her izni alır.

## Rol {#templatePerm-roleSlug}

İzinleri alan rol. Liste bu projenin rollerini, paylaşılan rolleri ve yerleşik rolleri gösterir.
Alan zorunludur ve bir rolün bir iş akışında yalnızca bir izin ataması olabilir: sunucu ikincisini
reddeder.

Kaydedilmiş bir izin atamasının rolü değiştirilemez. Burada ne seçerseniz seçin sunucu rolü korur
ve yalnızca izinleri kaydeder. İzinleri başka bir role vermek için bu izin atamasını listeden
kaldırın ve yeni bir tane ekleyin.

## İzinler {#templatePerm-permissionsTitle}

Rolü taşıyan bir üyenin bu iş akışıyla neler yapabileceği:

- **Bu iş akışını görebilir**: iş akışı, çalıştırmalarıyla birlikte iş akışları listesinde yer
  alır.
- **Bu iş akışını çalıştırabilir**: iş akışının çalıştırmalarını başlatmak.
- **Bu iş akışını düzenleyebilir**: iş akışını değiştirmek ve silmek, bu izinleri yönetmek.
- **Bu iş akışını onaylayabilir**: çalıştırmalarının onay adımlarını onaylamak veya reddetmek.

Çalıştırma, düzenleme veya onaylama, iş akışını görmeyi de kapsar: bunlardan herhangi birini
işaretlediğinizde **Bu iş akışını görebilir** de işaretlenir ve işareti kaldırılamaz. Hiçbir şey
vermeyen bir izin ataması kaydetmek için tüm kutuları işaretsiz bırakın.
