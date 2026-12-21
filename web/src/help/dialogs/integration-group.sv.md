---
form: src/components/IntegrationGroupForm.vue, src/components/IntegrationAuthForm.vue
---

# Redigera integration

En integration är en uppsättning körningar som startas från en slutpunkt. När en begäran till en
URL för den slutpunkten passerar auktoriseringen startar varje körning i integrationen vars
matchare godkänner begäran.

## Namn {#integrationGroupForm-name}

Namnet som integrationen visas under på sidan Integrationer. Fältet är obligatoriskt.

## Slutpunkt {#integrationGroupForm-endpointId}

Slutpunkten vars URL:er startar körningarna i den här integrationen. Flera integrationer kan
använda samma slutpunkt. Fältet är obligatoriskt.

## Åsidosätt slutpunktens auktorisering {#integrationGroupForm-authOverride}

Lämna detta avstängt för att kontrollera begäranden på samma sätt som slutpunkten. Slå på det för
att kontrollera begäranden för den här integrationen med en egen metod och hemlighet i fälten som
visas nedan; slutpunktens inställningar gäller då inte för den här integrationen.

## Autentiseringsmetod {#integrationAuthForm-authMethod}

Hur Semaphore kontrollerar att en begäran kommer från den förväntade tjänsten. En begäran som inte
klarar kontrollen startar ingenting, och webhooken svarar på den på samma sätt som på alla andra
begäranden.

- **Ingen**: ingen kontroll. Vem som helst som känner till URL:en kan starta uppgiften.
- **GitHub Webhooks**: huvudet `X-Hub-Signature-256` måste innehålla HMAC-SHA256-signaturen för
  innehållet, skapad med hemligheten på det sätt GitHub skickar den.
- **Bitbucket Webhooks**: samma kontroll på huvudet `X-Hub-Signature`, på det sätt Bitbucket
  skickar den.
- **Token**: huvudet i **Autentiseringshuvud** måste innehålla själva hemligheten.
- **HMAC** och **HMAC (SHA-512)**: huvudet i **Autentiseringshuvud** måste innehålla HMAC-SHA256
  eller HMAC-SHA512 för innehållet, skapad med hemligheten, i gemena hexadecimala tecken utan
  prefix som `sha256=`.
- **BasicAuth**: begäran måste innehålla användarnamn och lösenord från nyckeln i
  **Autentiseringshemlighet** i huvudet `Authorization`.

## Autentiseringshuvud {#integrationAuthForm-authHeader}

Visas när **Autentiseringsmetod** är **Token**, **HMAC** eller **HMAC (SHA-512)**.

Namnet på begärandehuvudet som bär token eller signaturen, till exempel `X-Webhook-Token`.
Skiftläge spelar ingen roll. En begäran utan det huvudet avvisas.

## Autentiseringshemlighet {#integrationAuthForm-authSecretId}

Visas när **Autentiseringsmetod** inte är **Ingen**.

Nyckeln från nyckelarkivet som begäran kontrolleras mot. För **BasicAuth** passar endast en nyckel
av typen **Inloggning med lösenord**. För övriga metoder passar även en nyckel av typen **Sträng**:
kontrollen använder dess värde, eller lösenordet från en nyckel av typen **Inloggning med lösenord**.

Fältet krävs av alla metoder utom **Ingen**: utan nyckel eller med en tom hemlighet avvisas varje
begäran.
