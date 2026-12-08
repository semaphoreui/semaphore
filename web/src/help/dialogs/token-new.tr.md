---
form: src/views/Tokens.vue
---

# New Token

API token'ı, bir betiğin veya başka bir hizmetin Semaphore API'sini sizin adınıza, hesabınızla
aynı haklarla çağırmasını sağlar. Token'ı bir isteğin `Authorization` başlığında gönderin:
`Bearer` ve ardından token. Token yalnızca bir kez, oluşturulduktan hemen sonra gösterilir: o
anda kopyalayın.

## Type {#token-type}

**API** — Semaphore API'sini çağıran betikler ve servisler için bir token. **MCP** — yerleşik MCP
sunucusuna bağlanan bir yapay zekâ ajanı için bir token; API de onu kabul eder. İkisi de
hesabınızın haklarıyla çalışır.

MCP sunucusu sizin için kullanılabilir değilken **MCP** türü seçilemez: nedeni alanın altındaki
ipucunda yazar.

## Token adı {#token-name}

İsteğe bağlıdır. Token'ı token listesinde ayırt etmeye yarayan bir ad, örneğin onu kullanan
betiğin adı. Token'ın bir parçası değildir ve token'ın neler yapabileceğini değiştirmez.

## Expires {#token-expires}

Token'ın ne zaman çalışmayı bıraktığı. Şu andan itibaren sayılan bir süre, silinene kadar
çalışan bir token için **Never** veya anı kendiniz seçmek için **Custom** seçin.

Süresi hiç dolmayan bir token, siz onu listeden silene kadar çalışır. Bir betiğe veya başka bir
hizmete verilen bir token için bir süre seçmeyi tercih edin.

## Expiration date {#token-expiresAt}

**Expires** için **Custom** seçildiğinde gösterilir.

Token'ın çalışmayı bıraktığı tarih ve saat, tarayıcınızın saat diliminde. Bu an gelecekte
olmalıdır: sunucu, süresi zaten dolmuş olacak bir token'ı reddeder.
