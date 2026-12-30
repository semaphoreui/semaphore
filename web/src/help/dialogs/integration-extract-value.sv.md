---
form: src/components/IntegrationExtractValueForm.vue
---

# Redigera extraherat värde

Ett extraherat värde plockar ut en del av den inkommande begäran, till exempel grenen i en
push-händelse, och skickar den vidare till uppgiften som integrationen startar. Varje extraherat
värde i integrationen hämtas från varje begäran som startar en uppgift.

## Name {#integrationValueForm-name}

Namnet som värdet visas under på integrationens sida. Det påverkar inte vad som hämtas eller vart
det skickas. Fältet är obligatoriskt.

## Source of the Value {#integrationValueForm-valueSource}

Den del av begäran som värdet hämtas från:

- **Header**: värdet i ett begärandehuvud.
- **Body**: begärans innehåll.

## Data Type of Body {#integrationValueForm-bodyDataType}

Visas när **Source of the Value** är **Body**.

Hur innehållet läses:

- **JSON**: innehållet tolkas som JSON och **Key** är sökvägen till ett värde i det. Värdet
  behåller sin JSON-typ: ett tal, en lista eller ett objekt når uppgiften som sådant.
- **String**: hela innehållet tas som text och **Key** används inte.

## Key {#integrationValueForm-key}

Vad som ska hämtas från begäran. Fältet är obligatoriskt.

- För **Header**: namnet på huvudet, till exempel `X-GitHub-Event`. Skiftläge spelar ingen roll.
  Ett huvud som saknas i begäran ger ett tomt värde.
- För **Body** i **JSON**: sökvägen till värdet med delarna sammanfogade av punkter; ett element i
  en array skrivs som `.[0]`, till exempel `repository.full_name` eller `commits.[0].id`. En sökväg
  som saknas i innehållet ger inget värde och uppgiften behåller värdet som angetts i integrationen.
- För **Body** i **String**: används inte, men formuläret kräver ett värde; skriv vad som helst.

## Variable Usage {#integrationValueForm-variableType}

Vart värdet skickas i en uppgift från en mall:

- **Variables**: en extravariabel i uppgiften, på samma sätt som svaret på en formulärvariabel
  skickas. Den ersätter ett svar eller en variabel med samma namn från variabelgruppen.
- **Task Params**: en parameter för uppgiften, på samma sätt som alternativen i uppgiftsdialogen
  lagras. Namnet `git_branch` sätter uppgiftens gren när mallen tillåter åsidosättning av gren; ett
  inledande `refs/heads/` tas bort.

En integration som kör ett arbetsflöde ignorerar användningstypen: varje värde blir svaret på den
formulärvariabel i arbetsflödet som anges i **Variable**.

## Variable {#integrationValueForm-variable}

Namnet som värdet skickas under, till exempel `branch` för en extravariabel som playbooken läser
som `{{ branch }}`. Fältet är obligatoriskt.
