---
form: src/components/SubscriptionForm.vue
---

# Subscription & Billing

Abonelik anahtarı, bu sunucuda Semaphore PRO ve Enterprise özelliklerinin kilidini açar. İletişim
kutusu bir anahtarı etkinleştirir ve etkin anahtarın planını gösterir: sahibini, durumunu, ne
zaman sona ereceğini, kaç Pro kullanıcıya, runner'a ve diğer öğelere izin verdiğini ve bunlardan
kaçının kullanımda olduğunu. İletişim kutusunu bir yönetici, Pro sürümünün kullanıcı menüsünden
açar. Bir abonelik etkin olana kadar iletişim kutusunun adı **Upgrade to Semaphore PRO** olur.

## Enter your PRO or EE key {#subscription-key}

PRO veya Enterprise aboneliğinizle aldığınız haliyle abonelik anahtarı. Anahtarı buraya
yapıştırın ya da yükleme düğmesiyle bir dosyadan yükleyin, ardından **Activate New Key**
düğmesine basın. Etkinleştirme için alan zorunludur.

Anahtar sunucunun yapılandırmasında ayarlanmışsa (`subscription.key` veya
`subscription.key_file` ya da `SEMAPHORE_SUBSCRIPTION_KEY` ve `SEMAPHORE_SUBSCRIPTION_KEY_FILE`
değişkenleri) alan salt okunurdur: anahtar bu durumda yalnızca orada değiştirilebilir.

## Anahtar dosyasını yükle {#subscription-upload}

Henüz hiçbir abonelik etkinleştirilmemişse gösterilir.

Anahtarı bilgisayarınızdaki bir dosyadan (`.txt`, `.key`, `.pem` veya `.lic`) okuyup yukarıdaki
alana yerleştirir. **Activate New Key** düğmesine basana kadar anahtar etkinleştirilmez.

## Anahtar işlemleri {#subscription-actionsMenu}

Bir abonelik etkinse ya da süresi dolmuşsa gösterilir.

Sunucunun anahtarıyla ilgili işlemlerin menüsü:

- **Reload**: aboneliğin durumunu yeniden getirir, örneğin abonelik yenilendikten sonra.
- **Upload**: yükleme düğmesinin yaptığı gibi, yeni bir anahtarı bir dosyadan okuyup yukarıdaki
  alana yerleştirir.
- **Reset**: anahtarı onay istemeden hemen sunucudan kaldırır.

## Activate New Key {#subscription-activate}

Alandaki anahtarı bu sunucuda etkinleştirir. Anahtar geçerliyse aboneliğin planı aşağıda
gösterilir. Hesabınız henüz bir Pro kullanıcı değilse ve planda boş bir Pro kullanıcı yeri
varsa, iletişim kutusu hesabınızın Pro kullanıcı yapılıp yapılmayacağını sorar.

Zaten etkinleştirilmiş bir anahtar bir uyarı olarak bildirilir. Anahtar sunucunun
yapılandırmasında ayarlanmışsa düğme devre dışıdır.

## Buy Pro {#subscription-buy}

Semaphore portalında PRO aboneliğinin satın alındığı sayfayı tarayıcının yeni bir sekmesinde
açar.

## Get 30-day free trial {#subscription-trial}

Etkin bir abonelik olmadığı sürece gösterilir.

Semaphore portalında 30 günlük ücretsiz deneme için anahtar veren sayfayı tarayıcının yeni bir
sekmesinde açar. Aldığınız anahtarı yukarıdaki alana yapıştırın.
