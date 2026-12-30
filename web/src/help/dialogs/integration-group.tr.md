---
form: src/components/IntegrationGroupForm.vue, src/components/IntegrationAuthForm.vue
---

# Entegrasyonu düzenle

Entegrasyon, tek bir uç noktadan başlayan çalıştırmaların kümesidir. O uç noktanın bir URL'sine
gelen bir istek yetkilendirmeden geçtiğinde, entegrasyonun eşleştiricileri isteği kabul eden her
çalıştırması başlar.

## Ad {#integrationGroupForm-name}

Entegrasyonun Entegrasyonlar sayfasında listelendiği ad. Alan zorunludur.

## Endpoint {#integrationGroupForm-endpointId}

URL'leri bu entegrasyonun çalıştırmalarını başlatan uç nokta. Birden çok entegrasyon aynı uç
noktayı kullanabilir. Alan zorunludur.

## Override endpoint authorization {#integrationGroupForm-authOverride}

İstekleri uç noktanın denetlediği şekilde denetlemek için kapalı bırakın. Bu entegrasyonun
isteklerini kendi yöntemi ve kendi gizli değeriyle denetlemek için açın; bunlar aşağıda beliren
alanlarda ayarlanır ve uç noktanın ayarları artık bu entegrasyon için geçerli olmaz.

## Auth method {#integrationAuthForm-authMethod}

Semaphore'un bir isteğin beklediğiniz hizmetten geldiğini nasıl denetlediği. Denetimden geçemeyen
bir istek hiçbir şey başlatmaz ve webhook bu isteği diğer tüm isteklerle aynı şekilde yanıtlar.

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
