---
form: src/components/TeamMemberForm.vue
---

# Ekip üyesi (Yeni)

Projeye bir rolle bir kullanıcı ekler. Rol, üyenin projede neleri görebileceğini ve
yapabileceğini belirler; hesabında başka hiçbir şey değişmez. Yönetici davetleri açtıysa,
kullanıcı bunun yerine bir davet alır ve daveti kabul ettiğinde üye olur.

## E-posta veya kullanıcı adı {#teamMember-inviteType}

Kullanıcılar hem e-postayla hem de kullanıcı adıyla davet edilebiliyorsa gösterilir.

Kişiyi nasıl seçeceğiniz: bir e-posta adresini davet etmek için **Email**, bu Semaphore
sunucusunda zaten hesabı olan bir kullanıcıyı seçmek için **Username**.

## E-posta {#teamMember-email}

Kişi e-postayla davet edildiğinde gösterilir.

Davet edilecek kişinin e-posta adresi. Kişi daveti kabul ettiğinde projenin üyesi olur.

## Kullanıcı {#teamMember-userId}

Kişi kullanıcı adıyla seçildiğinde gösterilir.

Eklenecek kullanıcı; kullanıcı adı ve tam adıyla listelenir. Alan zorunludur. Liste, Semaphore
sunucusunun henüz projenin üyesi olmayan tüm kullanıcılarını içerir: hesabı olmayan bir kişinin
önce bir yöneticiden hesap alması gerekir.

## Rol {#teamMember-role}

Üyenin projede neler yapabileceği. Alan zorunludur. Yerleşik roller:

- **Owner**: projenin ayarları, ekibi ve projenin silinmesi dahil her şey.
- **Manager**: görevleri ve iş akışlarını çalıştırır, iş akışlarını onaylar; görev şablonlarını,
  envanterleri, anahtarları, depoları, değişken gruplarını, zamanlamaları, entegrasyonları ve iş
  akışlarını oluşturur, değiştirir ve siler. Manager rolündeki bir üye projenin ayarlarını veya
  ekibini değiştiremez.
- **Task Runner**: projeyi görür, görevleri ve iş akışlarını çalıştırır ve iş akışlarını onaylar.
  Task Runner rolündeki bir üye projede hiçbir şeyi değiştiremez.
- **Guest**: projeyi, görevlerini ve görevlerin günlüklerini görür; hiçbir şeyi değiştirmez.

Liste ayrıca bu proje için oluşturulan rolleri (**Proje rolleri**) ve tüm projelerin paylaştığı
rolleri (**Paylaşılan roller**) içerir. Böyle bir rol, Roller sayfasında kendisi için belirlenen
izinleri verir. Bir davet yalnızca yerleşik bir rol taşıyabilir.

Ekibi yönetebilen bir üye, **Owner** dahil herhangi bir rolü verebilir. İletişim kutusu tek bir
rol verir; daha fazlasını sonradan ekip listesinin **Rol** sütununda ekleyin.
