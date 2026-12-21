---
form: src/views/project/Team.vue
skip: team-rowRolesSelect
---

# Ekip

Projenin üyeleri ve sahip oldukları roller. Bir rol, bir üyenin projede neler yapabileceğini
belirler: görev çalıştırma, şablonları ve diğer kaynakları değiştirme, ekibi yönetme. Bir üye
birden fazla role sahip olabilir ve bu rollerden herhangi birinin verdiği her izni alır.

- **Yeni ekip üyesi**, projeye bir rolle bir kullanıcı ekler. Düğme, ekibi yönetebilen üyelere
  gösterilir.
- **Rol** sütunu, bir üyenin rollerini kaydetmeye gerek kalmadan hemen değiştirir. Ekibi
  yönetemeyen bir üye rolleri görür, ancak değiştiremez.
- Kilit simgeli bir rol, kullanıcının LDAP veya OIDC'deki bir grubundan gelir; bu grup yönetici
  tarafından o role eşlenmiştir. Rol burada kaldırılamaz: kullanıcı gruptan ayrıldığında veya
  eşleme kaldırıldığında kaybolur.
- Projenin en az bir Owner'ı olmalıdır. İşlemi bir Semaphore yöneticisi yapmadıkça Semaphore, son
  Owner'ı kaldırmayı veya ondan Owner rolünü almayı reddeder.
- **Projeden ayrıl** sizi projeden çıkarır. Yalnızca yönetici üyelerin projelerden ayrılmasına
  izin veriyorsa gösterilir; son Owner da projeden ayrılamaz.
