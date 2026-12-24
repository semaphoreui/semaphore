---
form: src/components/RoleMappingForm.vue
---

# Yeni eşleme

Bir eşleme, bir LDAP veya OpenID Connect sağlayıcısı üzerinden giriş yapan ve orada bir gruba ait
olan her kullanıcıya bir projede bir rol verir. Semaphore, sağlayıcı üzerinden yapılan her girişte
kullanıcının gruplarını okur ve eşlenen rolleri buna göre verir veya geri alır; böylece gruptan
ayrılan bir kullanıcı bir sonraki girişinde rolü kaybeder. Eşlenen bir rol, kullanıcıyı projenin
üyesi yapar.

Yeni bir eşleme, sağlayıcı üzerinden son girişinde bu grup bildirilen kullanıcılar için hemen
geçerli olur: yeniden giriş yapmadan rolü alırlar. Bir eşlemenin yalnızca rolü değiştirilebilir
ve değişiklik hemen geçerli olur. Sağlayıcıyı, grubu veya projeyi değiştirmek için eşlemeyi silin
ve yenisini ekleyin.

## Sağlayıcı {#roleMapping-provider}

Grubun geldiği LDAP dizini veya OpenID Connect sağlayıcısı. Liste, sunucunun yapılandırmasında
tanımlanmış sağlayıcıları içerir. Alan zorunludur.

Gruplar yalnızca sağlayıcı bunun için yapılandırılmışsa okunur: bir LDAP sağlayıcısının bir grup
arama tabanına (`group_search_dn`) ihtiyacı vardır, bir OpenID Connect sağlayıcısı ise grupları
içeren claim'i (`groups_claim`) belirtir. Daha sonra yapılandırmadan kaldırılan bir sağlayıcının
eşlemesi listede kalır ve **Sağlayıcı yapılandırılmamış** olarak işaretlenir.

## Grup {#roleMapping-group}

Grubun, sağlayıcının verdiği haliyle adı. Alan zorunludur.

- LDAP: grup kaydındaki grup adı özniteliğinin değeri (varsayılan olarak `cn`), örneğin `devops`.
  `cn=devops,ou=groups,dc=example,dc=com` gibi tam bir DN, kendi `cn` değerine indirgenir.
- OpenID Connect: grup claim'inin değerlerinden biri, sağlayıcının gönderdiği haliyle.

Alan, sağlayıcının kullanıcılarının girişlerinde bildirdiği grupları önerir. Listede olmayan bir
ad da yazılabilir.

## Proje {#roleMapping-projectId}

Rolün verildiği proje. Alan zorunludur. Bir yönetici tüm projeleri görür; diğer kullanıcılar
yalnızca üyesi oldukları projeleri görür.

## Rol {#roleMapping-role}

Grubun üyelerinin projede aldığı rol. Alan zorunludur ve bir proje seçildiğinde kullanılabilir
hale gelir. Liste, o projenin rollerini, paylaşılan rolleri ve yerleşik rolleri içerir. Başka bir
proje seçtiğinizde, orada bulunmayan bir rol temizlenir.

Semaphore, bir projenin son sahibinden rolün alınmasını engellerken bir eşlemeyle verilen
**Owner** rolünü saymaz, çünkü bu rol bir sonraki girişte kaybolabilir. Elle eklenmiş en az bir
sahip bulundurun.
