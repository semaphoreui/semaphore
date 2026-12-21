---
form: src/components/EnvironmentForm.vue
skip: varGroupSync-syncInterval
---

# Redigera variabelgrupp

En variabelgrupp innehåller extravariabler, miljövariabler och hemligheter som Semaphore skickar
till varje uppgift från en uppgiftsmall som använder gruppen. Ansible får extravariablerna via
`--extra-vars`, Terraform och OpenTofu via `-var`; miljövariablerna sätts för uppgiftens process.
En mall kan använda flera grupper: om två grupper definierar samma namn vinner den grupp som
kommer senare i mallen.

## Gruppnamn {#varGroup-name}

Namnet som gruppen visas under på sidan Variabelgrupper och i variabelgruppsväljaren i en
uppgiftsmall. Fältet är obligatoriskt.

## Secret storage {#varGroup-secretStorageId}

Visas när gruppen är ny och servern stöder hemlighetslagringar. Valfritt.

Hemlighetslagringen där gruppens hemligheter förvaras, till exempel HashiCorp Vault. Lämna fältet
tomt för att lagra hemligheterna krypterade i databasen för Semaphore.

Lagringen väljs en gång när gruppen skapas: en befintlig grupp behåller sin lagring och fältet
visas inte längre. En lagring markerad **Read only** tar inte emot nya hemligheter: att spara en
hemlighet dit misslyckas.

## Secret key prefix {#varGroup-secretStorageKeyPrefix}

Visas när gruppen är ny och servern stöder hemlighetslagringar. Tillgängligt när en **Secret
storage** har valts.

Början av sökvägen som varje hemlighet i den här gruppen får i lagringen. Semaphore lägger till
10 slumpmässiga tecken efter den: med prefixet `semaphore/prod/` lagras en hemlighet som
`semaphore/prod/` följt av dessa tecken. Prefixet används exakt som det skrivs, så avsluta det med
`/` om hemligheterna ska ligga under det som en mapp.

Prefixet anges en gång när gruppen skapas. Fliken **Hemligheter** visar det som mönster för
källsökvägen.

## Tabell, JSON eller YAML {#varGroup-extraVarsMode}

Hur du redigerar extravariablerna:

- **Table**: en rad per variabel, var och en med en typ. Lägg till en rad med **+**-knappen
  bredvid reglaget.
- **JSON**: alla variabler som ett enda JSON-objekt.
- **YAML**: alla variabler som en enda YAML-mappning.

Dialogrutan öppnas i **Table**. Växling konverterar det du skrivit in; om texten inte går att
tolka stannar dialogrutan kvar i nuvarande läge och visar felet. Oavsett läge sparas variablerna
som ett objekt med namn och värden.

## Extravariabler i JSON {#varGroup-extraVarsJson}

Visas när extravariablerna redigeras som **JSON**.

Extravariablerna som ett enda JSON-objekt. Ett namn får inte vara tomt; ett värde kan vara en
sträng, ett tal, en lista eller ett objekt:

```json
{
  "app_version": "1.4.2",
  "replicas": 3,
  "regions": ["eu-west-1", "us-east-1"]
}
```

## Extravariabler i YAML {#varGroup-extraVarsYaml}

Visas när extravariablerna redigeras som **YAML**.

Extravariablerna som en enda YAML-mappning. Texten läses med de typer som JSON stöder: ett
ociterat datum som `2024-01-01` förblir en sträng, och `.inf` eller `.nan` avvisas. En lista eller
skalär på toppnivån avvisas också.

```yaml
app_version: 1.4.2
replicas: 3
regions:
  - eu-west-1
  - us-east-1
```

## Variabelnamn {#varGroup-varName}

Visas på varje rad när extravariablerna redigeras i **Table**.

Variabelns namn så som playbooken eller koden i Terraform ser det, till exempel `app_version`.

## Variabeltyp {#varGroup-varType}

Visas på varje rad när extravariablerna redigeras i **Table**.

Hur radens värde tolkas:

- **String**: texten som den är.
- **Number**: ett tal, till exempel `42`.
- **List**: en JSON-array, till exempel `["a", "b"]`.
- **Dict**: ett JSON-objekt, till exempel `{"key": "value"}`.

Ett värde som inte stämmer med sin typ stoppar sparningen och visar variabelns namn.

## Variabelvärde {#varGroup-varValue}

Visas på varje rad när extravariablerna redigeras i **Table**.

Variabelns värde i det format som typen anger. För **List** eller **Dict** öppnar knappen i slutet
av fältet en större redigerare.

Semaphore skickar värdena till Ansible som data: ett `{{ … }}`-uttryck inne i ett värde utvärderas
inte, utan playbooken får texten som den är.

## Namn på miljövariabel {#varGroup-envName}

På fliken **Variabler**, under **Miljövariabler**, på varje rad. Lägg till en rad med avsnittets
**+**-knapp.

Namnet på en variabel som sätts i miljön för processen som kör uppgiften, till exempel
`AWS_REGION`.

## Värde för miljövariabel {#varGroup-envValue}

På fliken **Variabler**, under **Miljövariabler**, på varje rad.

Variabelns värde som text. Det lagras i klartext och visas för alla som öppnar gruppen: lägg
lösenord och tokens på fliken **Hemligheter** i stället.

## Sync keys enabled {#varGroup-syncEnabled}

Visas på fliken **Hemligheter** för en grupp som använder en hemlighetslagring.

Slå på detta för att importera hemligheter från lagringen till den här gruppen från de sökvägar
som angetts under **Synkroniseringssökvägar**. Importen körs när du klickar på gruppens
synkroniseringsknapp på sidan Variabelgrupper, samt automatiskt med det intervall som anges i
**Synkroniseringssökvägar**. När det är avstängt importeras ingenting.

## Synkroniseringssökvägar {#varGroup-syncPaths}

Visas när **Sync keys enabled** är påslaget.

Öppnar dialogrutan med lagringens sökvägar att importera från och intervallet för den automatiska
importen. Siffran på knappen visar antalet sökvägar. Gruppens synkroniseringsknapp på sidan
Variabelgrupper förblir inaktiverad tills gruppen har minst en sökväg.

Dialogrutan har bara **Stäng**: det du ändrar i den sparas tillsammans med gruppen när du klickar
på **Spara** i den här dialogrutan.

## Namn på hemlig variabel {#varGroup-secretVarName}

På fliken **Hemligheter**, under **Extravariabler**, på varje rad. Lägg till en rad med
avsnittets **+**-knapp.

Namnet på en extravariabel vars värde är en hemlighet. Uppgiften får den på samma sätt som
extravariablerna på fliken **Variabler**; en hemlighet har företräde framför en extravariabel med
samma namn. Ansible får hemligheterna i en fil krypterad med Ansible Vault, och Terraform samt
OpenTofu via `-var`. Som dialogrutan varnar kan en hemlighet som skickas på det här sättet ändå
synas i klartext i loggen från Ansible.

## Värde för hemlig variabel {#varGroup-secretVarValue}

På fliken **Hemligheter**, under **Extravariabler**, på varje rad.

Hemlighetens värde. Semaphore krypterar det eller skriver det till gruppens hemlighetslagring och
visar det aldrig igen: när du öppnar gruppen senare är fältet tomt. Lämna det tomt för att behålla
det sparade värdet eller skriv in ett nytt för att ersätta det. Om du tar bort raden tas
hemligheten bort när du sparar gruppen.

## Namn på hemlig miljövariabel {#varGroup-secretEnvName}

På fliken **Hemligheter**, under **Miljövariabler**, på varje rad. Lägg till en rad med avsnittets
**+**-knapp.

Namnet på en miljövariabel vars värde är en hemlighet, till exempel `DB_PASSWORD`. Den sätts i
miljön för processen som kör uppgiften, precis som miljövariablerna på fliken **Variabler**.

## Värde för hemlig miljövariabel {#varGroup-secretEnvValue}

På fliken **Hemligheter**, under **Miljövariabler**, på varje rad.

Hemlighetens värde. Precis som för en hemlig extravariabel visas det aldrig igen: lämna fältet
tomt för att behålla det sparade värdet eller skriv in ett nytt för att ersätta det.
