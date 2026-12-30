---
form: src/components/IntegrationMatcherForm.vue
---

# Redigera matchare

En matchare är ett villkor för den inkommande begäran. En begäran som passerar integrationens
auktorisering startar en körning bara när samtliga matchare för körningen uppfylls, så att en
och samma slutpunkts-URL kan betjäna flera körningar.

En körning utan matchare startar aldrig. För att starta den vid varje begäran som integrationen
släpper igenom lägger du till en matchare med **Match on** satt till **Always**.

## Name {#integrationMatcherForm-name}

Namnet som matcharen visas under på integrationens sida. Det påverkar inte vad matcharen
kontrollerar. Fältet är obligatoriskt.

## Match on {#integrationMatcherForm-matchType}

Den del av begäran som matcharen läser:

- **Header**: värdet i ett begärandehuvud.
- **Body**: begärans innehåll.
- **Always**: valfri begäran. Matcharen läser ingenting; använd den för en körning som ska starta
  vid varje begäran som integrationen släpper igenom.

## Body Data Format {#integrationMatcherForm-bodyDataType}

Visas när **Match on** är **Body**.

Hur innehållet läses:

- **JSON**: innehållet tolkas som JSON och **Key** är sökvägen till ett värde i det.
- **String**: hela innehållet jämförs som text och **Key** används inte.

## Key {#integrationMatcherForm-key}

Visas inte när **Match on** är **Always**.

Vad som ska läsas från begäran. Fältet är obligatoriskt.

- För **Header**: namnet på huvudet, till exempel `X-GitHub-Event`. Skiftläge spelar ingen roll.
- För **Body** i **JSON**: sökvägen till värdet med delarna sammanfogade av punkter; ett element i
  en array skrivs som `.[0]`, till exempel `repository.full_name` eller `commits.[0].id`.
- För **Body** i **String**: används inte, men formuläret kräver ett värde; skriv vad som helst.

## Comparison Method {#integrationMatcherForm-method}

Visas inte när **Match on** är **Always**.

Hur värdet som läses från begäran jämförs med **Value**:

- **==**: de två värdena är lika.
- **!=**: de två värdena skiljer sig åt. Ett huvud eller en nyckel som saknas i begäran räknas som
  skilt.
- **Contains**: värdet som läses från begäran innehåller **Value**.

## Value {#integrationMatcherForm-value}

Visas inte när **Match on** är **Always**.

Texten att jämföra med, till exempel `push` eller `refs/heads/main`. Jämförelsen är exakt och
skiftlägeskänslig. Ett tal eller ett booleskt värde i JSON-innehållet jämförs i sin textform:
`42`, `true`. Fältet är obligatoriskt.
