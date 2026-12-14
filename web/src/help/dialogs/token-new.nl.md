---
form: src/views/Tokens.vue
---

# Nieuw token

Met een token werkt een script, een dienst of een AI-agent in Semaphore als u, met dezelfde
rechten als uw account. Er zijn twee soorten, te kiezen in het veld **Type**: een API-token voor
scripts en diensten die de REST-API van Semaphore aanroepen, en een MCP-token voor een MCP-client —
een AI-agent — die verbinding maakt met de ingebouwde MCP-server op `/api/mcp/project` of
`/api/mcp/admin`. Stuur het token mee in de header `Authorization` van een verzoek: `Bearer` en het
token.

Het volledige token wordt één keer getoond, direct nadat het is aangemaakt: kopieer het dan. Daarna
toont de lijst met tokens alleen de eerste tekens ervan.

## Type {#token-type}

**API** — een token voor scripts en diensten die de REST-API van Semaphore aanroepen. **MCP** — een
token voor een MCP-client, dat wil zeggen een AI-agent die verbinding maakt met de ingebouwde
MCP-server; de REST-API accepteert het ook. Beide werken met de rechten van uw account.

Een MCP-client heeft een MCP-token nodig: de MCP-endpoints weigeren een API-token.

Het type **MCP** kunt u kiezen wanneer een beheerder de MCP-server heeft ingeschakeld en u een
PRO-plaats of een Enterprise-licentie hebt. Tot dan is het niet te kiezen: de hint onder het veld
vertelt waarom.

## Tokennaam {#token-name}

Optioneel. Een naam die het token onderscheidt in de lijst met tokens, bijvoorbeeld de naam van
het script dat het gebruikt. De naam maakt geen deel uit van het token en verandert niets aan wat
het token mag.

## Verloopt {#token-expires}

Wanneer het token ophoudt te werken. Kies een periode vanaf nu, **Nooit** voor een token dat werkt
totdat het wordt verwijderd, of **Eigen datum** om het moment zelf te kiezen.

Een token dat nooit verloopt, werkt totdat u het uit de lijst verwijdert. Kies bij voorkeur een
periode voor een token dat aan een script of aan een andere dienst wordt gegeven.

## Vervaldatum {#token-expiresAt}

Wordt getoond wanneer **Verloopt** op **Eigen datum** staat.

De datum en tijd waarop het token ophoudt te werken, in de tijdzone van uw browser. Het moment
moet in de toekomst liggen: de server weigert een token dat al verlopen zou zijn.
