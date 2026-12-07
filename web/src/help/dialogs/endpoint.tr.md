---
form: src/components/EndpointForm.vue, src/components/IntegrationAuthForm.vue
---

# Uç noktayı düzenle

Uç nokta, webhook'lar için bir giriş noktasıdır: diğer hizmetlerin çağırdığı URL'ler ve bu
hizmetlerin isteklerinin nasıl denetlendiği. Entegrasyonlar bir uç noktaya bağlanır ve
çalıştırmalarını o uç noktanın kabul ettiği isteklerde başlatır. Bir uç noktanın URL'leri, yani
takma adları, Endpoints sekmesinde eklenir.

## Ad {#endpointForm-name}

Uç noktanın Endpoints sekmesinde ve bir entegrasyonun formunda listelendiği ad. Alan zorunludur.

## Açıklama {#endpointForm-description}

İsteğe bağlıdır. Uç noktanın ne işe yaradığına dair, adının yanında gösterilen bir not.

## Auth method {#integrationAuthForm-authMethod}

Semaphore'un bir isteğin beklediğiniz hizmetten geldiğini nasıl denetlediği. Denetimden geçemeyen
bir istek, istekleri bu uç nokta gibi denetleyen entegrasyonların hiçbirini başlatmaz. **Override
endpoint authorization** açık olan bir entegrasyon isteği kendi yöntemiyle denetler ve yine de
başlayabilir. Webhook tüm isteklere aynı şekilde yanıt verir.

- **None**: denetim yok. URL'yi bilen herkes görevi başlatabilir.
- **GitHub Webhooks**: `X-Hub-Signature-256` başlığı, gövdenin gizli değerle oluşturulan
  HMAC-SHA256 imzasını GitHub'ın gönderdiği biçimde içermelidir.
- **Bitbucket Webhooks**: Bitbucket'ın gönderdiği biçimde, `X-Hub-Signature` başlığında aynı
  denetim.
- **Token**: **Auth header** alanında belirtilen başlık, gizli değerin kendisini içermelidir.
- **HMAC** ve **HMAC (SHA-512)**: **Auth header** alanında belirtilen başlık, gövdenin gizli
  değerle oluşturulan HMAC-SHA256 veya HMAC-SHA512 değerini küçük harfli onaltılık biçimde ve
  `sha256=` gibi bir önek olmadan içermelidir.
- **BasicAuth**: istek, `Authorization` başlığında **Kimlik doğrulama gizli anahtarı** alanındaki
  anahtarın kullanıcı adını ve parolasını taşımalıdır.

## Auth header {#integrationAuthForm-authHeader}

**Auth method** için **Token**, **HMAC** veya **HMAC (SHA-512)** seçildiğinde gösterilir.

Token'ı veya imzayı taşıyan istek başlığının adı, örneğin `X-Webhook-Token`. Adda büyük/küçük
harf ayrımı yapılmaz. Bu başlığı içermeyen bir istek reddedilir.

## Kimlik doğrulama gizli anahtarı {#integrationAuthForm-authSecretId}

**Auth method** için **None** dışında bir yöntem seçildiğinde gösterilir.

İsteğin karşılaştırılarak denetlendiği, Anahtar deposundaki anahtar. **BasicAuth** için yalnızca
**Kullanıcı adı ve parola** türündeki bir anahtar uygundur. Diğer yöntemler için **Metin**
türündeki bir anahtar da uygundur: denetim bu anahtarın değerini veya bir
**Kullanıcı adı ve parola** anahtarının parolasını kullanır.

Alan, **None** dışındaki her yöntem için gereklidir: anahtar yoksa veya gizli değer boşsa her
istek reddedilir.
