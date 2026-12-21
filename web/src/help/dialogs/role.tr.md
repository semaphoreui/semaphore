---
form: src/components/EditRoleForm.vue
---

# Rolü düzenle

Rol, bir proje içindeki adlandırılmış bir izin kümesidir. Rolleri bir projenin üyelerine
verirsiniz; bir üye, rollerinden herhangi birinin izin verdiği her şeyi yapabilir. İletişim
kutusu bir projenin Roller sayfasından açıldığında yalnızca o projenin bir rolünü düzenler; proje
dışındaki Roller sayfasından açıldığında her projenin kullanabileceği paylaşılan bir rolü
düzenler. Owner, Manager, Task Runner ve Guest yerleşik rolleri değiştirilemez.

## Ad {#role-name}

Rolün Roller sayfasında ve bir rolün seçildiği her yerde, örneğin bir projeye üye eklediğinizde,
listelendiği ad. Alan zorunludur. Bir rolü istediğiniz zaman yeniden adlandırabilirsiniz.

## Slug {#role-slug}

Rolün tanımlayıcısı. Siz slug'ı kendiniz düzenleyene kadar Semaphore, adı yazarken onu addan
doldurur. 1 ile 100 arasında harf, rakam, alt çizgi ve kısa çizgiden oluşur, örneğin
`release-managers`.

Rol kaydedildikten sonra slug değiştirilemez: bir rolü düzenlediğinizde alan kilitlidir.

- Bir slug benzersiz olmalıdır ve denetim harflerin büyük/küçük olmasını dikkate almaz.
  Paylaşılan bir rolün slug'ı diğer tüm rollerinkinden farklı olmalıdır; bir proje rolünün slug'ı
  ise paylaşılan rollerinkinden ve projesinin diğer rollerininkinden farklı olmalıdır.
- `owner`, `manager`, `task_runner`, `guest` ve `all`, harflerin büyüklüğü ne olursa olsun
  ayrılmış adlardır.

## İzinler {#role-permissionsTitle}

Rolü taşıyan üyelerin projede neler yapabileceği. Yeni bir rolde hiçbiri işaretli değildir. Bir
üyenin taşıdığı tüm rollerin izinleri toplanır; Semaphore yöneticisi, rolleri ne olursa olsun
her projede her şeyi yapabilir.

- **Projeyi okuyabilir**: projeyi görmek: görev şablonlarını, görevleri ve günlüklerini,
  envanterleri, anahtarları, depoları, değişken gruplarını, zamanlamaları ve üyeleri. Projedeki
  her okuma işlemi bu izni gerektirir ve başka hiçbir izin bunu kapsamaz; bu yüzden neredeyse her
  rol için işaretleyin. Bu izin olmadan bir üye yalnızca role kendileri erişim veren görev
  şablonlarını ve iş akışlarını, görevleriyle birlikte görür.
- **Proje görevlerini çalıştırabilir**: görev şablonlarından görev başlatmak, görevleri
  durdurmak ve onay bekleyen bir görevi onaylamak veya reddetmek.
- **Projeyi güncelleyebilir**: projenin ayarlarını değiştirmek ve projeyi silmek.
- **Proje kaynaklarını yönetebilir**: görev şablonlarını, envanterleri, anahtarları, depoları,
  değişken gruplarını, zamanlamaları, görünümleri, entegrasyonları, gizli bilgi depolarını, proje
  runner'larını ve projenin rollerini oluşturmak, değiştirmek ve silmek; görevleri silmek; bir
  görev şablonunu hangi rollerin kullanabileceğini belirlemek.
- **Proje kullanıcılarını yönetebilir**: projeye üye eklemek, üyelerin rollerini değiştirmek ve
  üyeleri projeden çıkarmak.
- **İş akışlarını çalıştırabilir**: bir iş akışını başlatmak ve çalıştırmalarını durdurmak.
- **İş akışlarını düzenleyebilir**: iş akışlarını oluşturmak, değiştirmek ve silmek; bir iş
  akışını hangi rollerin kullanabileceğini belirlemek.
- **İş akışlarını onaylayabilir**: bir iş akışı çalıştırmasının onay bekleyen bir adımını
  onaylamak veya reddetmek.
