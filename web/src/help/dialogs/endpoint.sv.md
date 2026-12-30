---
form: src/components/EndpointForm.vue, src/components/IntegrationAuthForm.vue
---

# Redigera slutpunkt

En slutpunkt är en ingång för webhooks: de URL:er som andra tjänster anropar och det sätt som
deras begäranden kontrolleras på. Integrationer kopplas till en slutpunkt och startar sina
körningar vid de begäranden som den godkänner. Slutpunktens URL:er, dess alias, läggs till på
fliken Slutpunkter.

## Namn {#endpointForm-name}

Namnet som slutpunkten visas under på fliken Slutpunkter och i formuläret för en integration.
Fältet är obligatoriskt.

## Beskrivning {#endpointForm-description}

Valfritt. En anteckning om vad slutpunkten används till, som visas bredvid dess namn.

## Autentiseringsmetod {#integrationAuthForm-authMethod}

Hur Semaphore kontrollerar att en begäran kommer från den förväntade tjänsten. En begäran som
inte klarar kontrollen startar ingen av de integrationer som kontrollerar begäranden på samma sätt
som den här slutpunkten. En integration med **Åsidosätt slutpunktens auktorisering** aktiverat
kontrollerar begäran med sin egen metod i stället och kan ändå starta. Webhooken svarar på varje
begäran på samma sätt.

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
