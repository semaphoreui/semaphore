---
form: src/views/Tokens.vue
---

# Yeni token

Token, bir betiğin, bir hizmetin veya bir yapay zekâ ajanının Semaphore'da sizin adınıza,
hesabınızla aynı haklarla çalışmasını sağlar. **Tür** alanında seçilen iki çeşidi vardır: Semaphore
REST API'sini çağıran betikler ve hizmetler için API token'ı ve yerleşik MCP sunucusuna
`/api/mcp/project` veya `/api/mcp/admin` adresinden bağlanan bir MCP istemcisi, yani bir yapay
zekâ ajanı için MCP token'ı. Token'ı bir isteğin `Authorization` başlığında gönderin: `Bearer` ve
ardından token.

Token'ın tamamı yalnızca bir kez, oluşturulduktan hemen sonra gösterilir: o anda kopyalayın. Daha
sonra token listesinde yalnızca ilk karakterleri görünür.

## Tür {#token-type}

**API** — Semaphore REST API'sini çağıran betikler ve servisler için bir token. **MCP** — bir MCP
istemcisi, yani yerleşik MCP sunucusuna bağlanan bir yapay zekâ ajanı için bir token; REST API de
onu kabul eder. İkisi de hesabınızın haklarıyla çalışır.

Bir MCP istemcisinin MCP token'ına ihtiyacı vardır: MCP uç noktaları API token'ını reddeder.

**MCP** türü, bir yönetici MCP sunucusunu açtığında ve sizin bir PRO koltuğunuz ya da Enterprise
lisansınız olduğunda seçilebilir. O zamana kadar seçilemez: nedeni alanın altındaki ipucunda
yazar.

## Token adı {#token-name}

İsteğe bağlıdır. Token'ı token listesinde ayırt etmeye yarayan bir ad, örneğin onu kullanan
betiğin adı. Token'ın bir parçası değildir ve token'ın neler yapabileceğini değiştirmez.

## Geçerlilik süresi {#token-expires}

Token'ın ne zaman çalışmayı bırakacağı. Şu andan itibaren sayılan bir süre, silinene kadar
çalışan bir token için **Süresiz** ya da tarihi kendiniz belirlemek için **Özel tarih**
seçeneğini seçin.

Süresi hiç dolmayan bir token, siz onu listeden silene kadar çalışır. Bir betiğe veya başka bir
hizmete verilen bir token için bir süre seçmeyi tercih edin.

## Bitiş tarihi {#token-expiresAt}

**Geçerlilik süresi** alanında **Özel tarih** seçildiğinde gösterilir.

Token'ın çalışmayı bıraktığı tarih ve saat, tarayıcınızın saat diliminde. Bu an gelecekte
olmalıdır: sunucu, süresi zaten dolmuş olacak bir token'ı reddeder.
