---
form: src/components/SurveyVars.vue
---

# Formulärvariabel

En formulärvariabel är en fråga som uppgiftsdialogen ställer varje gång du kör mallen. Svaret når
uppgiften som en variabel: en extravariabel för Ansible, ett `-var`-argument för Terraform och
OpenTofu, ett argument för ett skript eller en miljövariabel. Variabeln sparas tillsammans med
mallen när du sparar malldialogen. Samma dialogruta redigerar formulärvariablerna i ett
arbetsflöde, där typen **Secret** inte erbjuds.

## Namn {#surveyVarDialog-name}

Namnet som uppgiften tar emot svaret under: namnet på extravariabeln, Terraform-variabeln,
`name=value`-argumentet till ett skript eller miljövariabeln. Inledande och avslutande mellanslag
tas bort. Fältet är obligatoriskt.

Använd ett namn som ingen annan variabel i formuläret har och som verktyget accepterar, till
exempel `app_version`. Ett svar ersätter en variabel med samma namn från mallens variabelgrupp.

## Titel {#surveyVarDialog-title}

Fältets etikett i uppgiftsdialogen, till exempel `Version att driftsätta`. Den är också texten på
variabelns bricka i malldialogen. Fältet är obligatoriskt.

## Beskrivning {#surveyVarDialog-description}

Valfritt. En hjälptext som visas under fältet i uppgiftsdialogen när det har fokus: vad som ska
fyllas i eller ett exempel.

## Typ {#surveyVarDialog-type}

Vilken typ av svar uppgiftsdialogen frågar efter:

- **String**: en rad text. Detta är standardvalet.
- **Integer**: endast siffror; uppgiftsdialogen avvisar allt annat, inklusive minustecken. Svaret
  når ändå uppgiften som text: konvertera det i playbooken, till exempel med `| int`.
- **Secret**: text som maskeras i uppgiftsdialogen. Svaret sparas inte tillsammans med uppgiften,
  så en omkörning frågar efter det igen, och Ansible tar emot det i en valvkrypterad fil. En
  hemlighet har inget standardvärde.
- **Enum**: ett värde som väljs ur en lista du definierar nedan.
- **Text**: flera rader text.
- **Select**: flera värden som väljs ur en lista du definierar nedan. Uppgiften tar emot dem som
  en lista; i ett argument, en `-var` eller en miljövariabel skrivs listan som JSON, till exempel
  `["a","b"]`.

Att byta typ rensar standardvärdet, och en typ utan lista rensar värdena.

## Skicka variabel som {#surveyVarDialog-target}

Hur svaret når uppgiften:

- **Extra variable**: verktygets vanliga sätt. Ansible får den som en extravariabel, Terraform och
  OpenTofu som `-var name=value`, och ett Bash-, PowerShell- eller Python-skript som ett
  `name=value`-argument efter skriptet.
- **Environment variable**: en miljövariabel för processen, `name=value`, för alla typer av
  mallar. Variabeln skickas då inte på det andra sättet.

## Nyckel {#surveyVarDialog-valueName}

Visas när typen är **Enum** eller **Select**.

Texten som uppgiftsdialogen visar för det här värdet i listan. Varje värde behöver en nyckel, och
nycklarna måste vara unika: annars går det inte att spara variabeln.

## Värde {#surveyVarDialog-valueValue}

Visas när typen är **Enum** eller **Select**.

Vad uppgiften får när det här värdet väljs. Det kan skilja sig från nyckeln: nyckeln `Produktion`
kan skicka `prod`.

## Add Value {#surveyVarDialog-addValue}

Visas när typen är **Enum** eller **Select**.

Lägger till en tom rad i listan med värden. **Enum** och **Select** kräver minst ett värde.
Papperskorgsikonen på en rad tar bort den.

## Standardvärde {#surveyVarDialog-defaultValue}

Visas för alla typer utom **Secret**.

Svaret som uppgiftsdialogen fyller i när den öppnas; du kan ändra det där. För **Enum** väljer du
ett av värdena och för **Select** valfritt antal. Lämna fältet tomt för att börja med ett tomt
svar.

Standardvärdet fylls bara i av uppgiftsdialogen. En uppgift som startas på annat sätt, till
exempel via API:et, får inget standardvärde.

## Obligatoriskt {#surveyVarDialog-required}

Uppgiftsdialogen startar inte uppgiften förrän variabeln har ett svar. Precis som standardvärdet
görs kontrollen bara av uppgiftsdialogen, inte av servern.
