---
form: src/components/UserForm.vue, src/components/GlobalRoleAssignments.vue
---

# Kullanıcıyı düzenle

Kullanıcı, Semaphore'a giriş yapan bir hesaptır. **Settings** sekmesi hesabın profilini ve
seçeneklerini içerir; **Kaydet** bunları kaydeder. **Security** sekmesi parolayı, iki faktörlü
kimlik doğrulamayı ve bağlı giriş hesaplarını, **Roller** sekmesi ise kullanıcının genel rollerini
içerir: bu iki sekmedeki değişiklikler **Kaydet** düğmesine gerek kalmadan hemen uygulanır. Bir
kullanıcının bir projenin içinde neler yapabileceği burada değil, o projenin **Ekip** sayfasında
belirlenir.

## Ad {#user-name}

Kullanıcının tam adı; kenar çubuğunda, kullanıcı listelerinde ve proje üyesi listelerinde
gösterilir. Alan zorunludur.

**Harici** bir kullanıcı için Semaphore, sağlayıcı bir ad gönderiyorsa adı giriş sırasında kimlik
sağlayıcıdan alır; bu nedenle burada yapılan bir değişiklik bir sonraki girişten sonra
korunmayabilir.

## Kullanıcı adı {#user-username}

Kullanıcının giriş adı. Alan zorunludur. Kullanıcı, kullanıcı adı veya e-posta adresiyle ve
parolayla giriş yapar.

**Harici** bir kullanıcının kullanıcı adı değiştirilemez: sunucu kaydetmeyi reddeder.

## E-posta {#user-email}

Kullanıcının e-posta adresi. Alan zorunludur. Semaphore kullanıcının görev uyarılarını bu adrese
gönderir; kimlik doğrulayıcı uygulama da adresi hesabın adı olarak gösterir. Adres gizlidir:
yalnızca kullanıcının kendisi ve kullanıcıları yönetme izni olanlar görebilir.

**Harici** bir kullanıcının e-posta adresi kimlik sağlayıcıdan gelir: alan salt okunurdur ve
Semaphore adresi her girişte günceller.

## Parola {#user-password}

Yeni bir kullanıcı oluşturulurken gösterilir.

Kullanıcının giriş yaparken kullandığı parola. Alan zorunludur; yalnızca Semaphore'da parolası
olmayan **Harici** bir kullanıcı için zorunlu değildir. Mevcut bir kullanıcının parolasını
değiştirmek için **Security** sekmesindeki **Change password** düğmesini kullanın.

## Uyarı gönder {#user-alert}

Kullanıcının görevi görebildiği bir projede bir görev başarısız olduğunda kullanıcıya bir e-posta
gönderir. Projenin uyarılara izin vermesi ve sunucu yöneticisinin e-posta uyarılarını açmış olması
gerekir. Bir görev şablonu, başarısız görevlerinin uyarı göndermesini engelleyebilir.

Bu seçenek, bir projenin Telegram'a, Slack'e ve diğer mesajlaşma uygulamalarına gönderilen
uyarılarını etkilemez.

## Yönetici kullanıcı {#user-admin}

Yöneticiyseniz gösterilir.

Bir yönetici sunucuda her şeyi yapabilir: kullanıcıları, genel rolleri ve sunucu ayarlarını
yönetebilir, her projeyi tam yetkiyle açabilir.

Bu seçeneği kendi hesabınızdan kaldıramazsınız; sunucu da en az bir yöneticiyi korur: seçeneği son
yöneticiden kaldırmayı reddeder.

## Pro user {#user-pro}

Pro sürümünde gösterilir. Bu seçeneği yalnızca bir yönetici değiştirebilir.

Kullanıcıya Pro aboneliğinden bir kullanıcı hakkı verir. Abonelikteki Pro kullanıcısı sayısı
sabittir: bu sayıya ulaşıldığında sunucu seçeneği kaydetmeyi reddeder. Etkin bir abonelik yoksa
seçeneğin hiçbir etkisi olmaz.

## Harici {#user-external}

Yöneticiyseniz gösterilir. Yalnızca kullanıcı oluşturulurken ayarlanabilir.

Harici bir kullanıcı, Semaphore parolasıyla değil, LDAP veya OpenID Connect üzerinden giriş yapar:
parola alanı devre dışıdır ve parolayla giriş reddedilir. Ad ve e-posta her girişte kimlik
sağlayıcıdan alınır. Parolayla giriş yapan bir kullanıcı için onay kutusunu işaretlemeyin.

## Change password {#user-changePassword}

Sunucu parolayla girişe izin veriyorsa, **Harici** olmayan mevcut bir kullanıcının **Security**
sekmesinde gösterilir.

Yeni bir parola belirleyen bir iletişim kutusu açar. Kendi parolanızı değiştirmek için mevcut
parolanızı girmeniz gerekir; başka bir kullanıcının parolasını sıfırlamak için gerekmez.

## Time-based one-time password {#user-totp}

Yönetici sunucu için iki faktörlü kimlik doğrulamayı açtıysa **Security** sekmesinde gösterilir.

Bu kullanıcı için iki faktörlü kimlik doğrulamayı açar. Açma/kapatma düğmesini açtığınızda
Semaphore hemen bir gizli değer oluşturur ve bunu bir QR kodu olarak gösterir: kodu bir kimlik
doğrulayıcı uygulamayla tarayın. Bundan sonra her girişte paroladan sonra uygulamanın kodu sorulur.

Sunucu kurtarmaya izin veriyorsa QR kodunun altında bir kurtarma kodu gösterilir. Bu kod yalnızca
bir kez gösterilir: kopyalayın ve güvenli bir yerde saklayın. Açma/kapatma düğmesini kapatmak gizli
değeri hemen kaldırır.

## LDAP sağlayıcısı {#user-ldapProvider}

Sunucuda hesabınızın henüz bağlanmadığı bir LDAP sağlayıcısı varsa, kendi hesabınızın
**Security** sekmesinde gösterilir.

Birden fazla LDAP sunucusu olduğunda, hesabınızı bağlayacağınız LDAP sunucusu.

## LDAP username {#user-ldapUsername}

**LDAP sağlayıcısı** ile birlikte gösterilir.

LDAP sunucusundaki kullanıcı adınız. Bağlama, bu hesaba LDAP üzerinden de giriş yapmanızı sağlar.

## LDAP password {#user-ldapPassword}

**LDAP sağlayıcısı** ile birlikte gösterilir.

LDAP sunucusundaki parolanız. Semaphore bu parolayı, LDAP hesabının size ait olduğunu doğrulamak
için bir kez kullanır ve saklamaz.

## Link {#user-ldapLink}

**LDAP sağlayıcısı** ile birlikte gösterilir.

Hesabınızı yukarıdaki LDAP hesabına bağlar. Kimlik bilgileri yanlışsa, LDAP hesabı başka bir
kullanıcıya bağlıysa veya hesabınız o sağlayıcıya zaten bağlıysa bağlama reddedilir. Bağlı bir
hesap **Linked accounts** altında görünür; bağlantısını kaldırmak için hesabın çipini kapatın.

## Genel rol {#global-role-select}

Pro sürümünde, genel rolleri yönetme izniniz varsa mevcut bir kullanıcının **Roller** sekmesinde
gösterilir.

Kullanıcıya verilecek genel rol; kullanıcının henüz sahip olmadığı roller arasından seçilir. Genel
bir rol, sunucunun tamamı üzerinde izinler verir: kullanıcıları, genel rolleri veya sunucu
ayarlarını yönetme ya da denetim günlüğünü okuma. Genel rollerin kendileri Kullanıcılar sayfasının
**Genel roller** sekmesinde oluşturulur.

## Ata {#globalRoleAssign-assign}

**Genel rol** ile birlikte gösterilir.

Seçilen rolü kullanıcıya hemen verir. Kullanıcının sahip olduğu roller aşağıda listelenir; her
birinin yanında rolü geri almak için bir düğme bulunur. **Geçerli genel izinler**, kullanıcının
sonuçta neler yapabileceğini ve her iznin nereden geldiğini gösterir.
