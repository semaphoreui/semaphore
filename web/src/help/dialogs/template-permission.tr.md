---
form: src/components/EditTemplatePermissionForm.vue
---

# Şablon izinleri

Bir role yalnızca bu şablon üzerinde ek izinler verir. Rolü taşıyan bir üye bu izinleri, rolün
projenin tamamındaki izinlerine ek olarak alır: buradaki bir atama yalnızca izin ekler, hiçbir zaman
bir izni geri almaz. Birden fazla rolü olan bir üye, rollerinden herhangi birine verilen her izni
alır.

## Rol {#templatePerm-roleSlug}

İzinleri alan rol. Liste bu projenin rollerini, paylaşılan rolleri ve yerleşik rolleri gösterir.
Alan zorunludur ve bir rolün bir şablon üzerinde yalnızca bir ataması olabilir: sunucu ikincisini
reddeder.

Kaydedilmiş bir atamanın rolü değiştirilemez. Burada ne seçerseniz seçin, sunucu rolü korur ve
yalnızca izinleri kaydeder. İzinleri başka bir role vermek için bu atamayı listeden kaldırın ve
yeni bir atama ekleyin.

## İzinler {#templatePerm-permissionsTitle}

Rolü taşıyan bir üyenin bu şablonla neler yapabileceği:

- **Bu şablonu görebilir**: şablon, görevleri ve görevlerin günlükleriyle birlikte şablon
  listesinde yer alır.
- **Bu şablonu çalıştırabilir**: şablondan görev başlatma ve şablonun görevlerini durdurma,
  onaylama veya reddetme.
- **Bu şablonu düzenleyebilir**: şablonu değiştirme ve silme, tüm görevlerini durdurma ve bu
  izinleri yönetme.

Çalıştırma veya düzenleme, şablonu görmeyi de kapsar: bunlardan birini işaretlediğinizde
**Bu şablonu görebilir** de işaretlenir ve işareti kaldırılamaz. Hiçbir şey vermeyen bir atama
kaydetmek için tüm kutuları işaretsiz bırakın.
