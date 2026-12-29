---
form: src/components/TemplateForm.vue, src/components/SurveyVars.vue, src/components/TemplateVaults.vue
skip: surveyVarDialog-name, surveyVarDialog-title, surveyVarDialog-description, surveyVarDialog-type, surveyVarDialog-target, surveyVarDialog-valueName, surveyVarDialog-valueValue, surveyVarDialog-defaultValue, surveyVarDialog-required, templateVaultDialog-name, templateVaultDialog-type, templateVaultDialog-vaultKeyId, templateVaultDialog-script
---

# Redigera mall 'Ansible Playbook'

En uppgiftsmall anger vad Semaphore kör och hur: kodarkivet och filen i det, inventeringen och
variablerna samt vilka alternativ en användare får ändra när en uppgift startas. Varje uppgift
startas från en mall. Dialogrutans fält beror på mallens app (Ansible, Terraform, OpenTofu,
Terragrunt, Bash, Python, PowerShell och andra): ett fält som bara finns för vissa appar anger
det. Ändringar börjar gälla för uppgifter som startas efter **Spara**.

## Malltyp {#templateForm-typeTabs}

Flikarna högst upp anger vilken typ av mall det är:

- **Uppgift**: kör koden. De flesta mallar är av den här typen.
- **Bygg**: skapar en artefakt. Varje bygguppgift får en version som räknas upp från
  **Startversion**.
- **Driftsätt**: driftsätter en artefakt som skapats av ett bygge. När du startar den väljer du
  vilken bygguppgifts version som ska driftsättas.

En bygg- eller driftsättningsuppgift får variablerna `SEMAPHORE_TASK_TYPE`,
`SEMAPHORE_TASK_TARGET_VERSION` (bygg) och `SEMAPHORE_TASK_INCOMING_VERSION` (driftsättning) i
sin miljö. Ansible får samma värden i extravariabeln `semaphore_vars.task_details`.

## Startversion {#templateForm-startVersion}

Visas när typen är **Bygg**. Obligatoriskt.

Versionen för den första bygguppgiften, till exempel `1.0.0` eller `v0.1`. Varje efterföljande
bygge ökar den sista siffran i föregående version med ett och behåller omgivande text och
inledande nollor: `1.0.0`, `1.0.1`, `1.0.2`. Höj siffran här över senaste bygget för att hoppa
framåt, till exempel till `2.0.0`; en version utan siffror ändras aldrig.

## Byggmall {#templateForm-buildTemplateId}

Visas när typen är **Driftsätt**. Obligatoriskt.

Mallen vars uppgifter skapar de artefakter som den här mallen driftsätter. Listan visar projektets
byggmallar och därunder driftsättningsmallarna: en driftsättning kan följa på en annan
driftsättning och får då samma version som den driftsättningen fick från sitt bygge.

## Automatisk körning {#templateForm-autorun}

Visas när typen är **Driftsätt**.

Startar automatiskt en uppgift från den här mallen varje gång en uppgift från **Byggmall**
lyckas, med den version som den uppgiften skapade. Ett misslyckat bygge startar ingenting.

## Namn {#templateForm-name}

Namnet som mallen visas under på sidan Uppgiftsmallar. Fältet är obligatoriskt.

## Kodarkiv {#templateForm-repositoryId}

Projektets kodarkiv som innehåller koden som ska köras. Fältet är obligatoriskt. Före varje
uppgift uppdaterar Semaphore sin kopia av kodarkivet och kör koden därifrån.

Etiketten till höger om fältet visar vilken gren uppgifterna checkar ut. Klicka på den för att
öppna fältet **Gren / tagg**.

## Gren / tagg {#templateForm-gitBranch}

Visas efter ett klick på grenetiketten till höger om **Kodarkiv**.

Grenen eller taggen som uppgifterna i den här mallen checkar ut i stället för den gren som satts
på kodarkivet. Lämna fältet tomt för att använda kodarkivets gren. När Semaphore kan läsa
kodarkivets grenar listas de i fältet.

Fältet är inaktiverat när kodarkivet använder en gemensam utcheckning (monorepo): alla mallar
delar en enda utcheckning på kodarkivets gren.

## Sökväg till playbook-fil {#templateForm-playbook}

Vad som ska köras, som en sökväg från kodarkivets rot, till exempel `deploy/site.yml`. Sökvägen
får inte vara absolut och inte peka utanför kodarkivet. Listan erbjuder filerna i kodarkivet; du
kan också skriva in en sökväg som inte finns i listan. Knappen till höger om fältet läser in listan
på nytt.

Etiketten och innebörden varierar beroende på app:

- **Ansible**: playbooken. Obligatoriskt; listan erbjuder `.yml`- och `.yaml`-filer.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Subdirectory path**, katalogen med koden. Lämna
  tomt för att köra koden i kodarkivets rot. Skriv `/` för att lista innehållet i en katalog.
- **Bash**, **Python**, **PowerShell** och andra appar: **Script Filename**, skriptet som ska
  köras. Obligatoriskt. Skriptet körs i kodarkivets rot.

## Annan arbetskatalog {#templateForm-workingDirectoryToggle}

Visas för Ansible-mallar.

Kör `ansible-playbook` i en annan katalog än kodarkivets rot. Markera rutan för att visa fältet
**Arbetskatalog**. Avmarkera den för att köra i roten igen.

## Arbetskatalog {#templateForm-workingDirectory}

Visas när **Annan arbetskatalog** är markerad. Obligatoriskt.

Katalogen där `ansible-playbook` och `ansible-galaxy` körs, som en sökväg från kodarkivets rot,
till exempel `ansible`. Använd detta när projektets `ansible.cfg` ligger i en underkatalog,
eftersom Ansible läser filen från aktuell katalog. Sökvägen till playbooken förblir relativ till
kodarkivets rot. Sökvägen får inte vara absolut och inte peka utanför kodarkivet.

## Inventering {#templateForm-inventoryId}

Visas för mallar för Ansible, Terraform, OpenTofu och Terragrunt.

- **Ansible**: inventeringen som playbooken körs mot, inklusive inloggningsuppgifter för värdarna.
  Fältet är obligatoriskt.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Workspace**, arbetsytan som koden körs i.
  Semaphore väljer den före plan och skapar den om den inte finns. En ny mall som sparas utan
  arbetsyta får en med namnet `default`.

Listan visar projektets inventeringar som skapats för mallens app.

## Variabelgrupper {#templateForm-environmentIds}

Valfritt. De variabelgrupper vars variabler, miljövariabler och hemligheter varje uppgift från den
här mallen får. Du kan välja flera: de slås samman i den ordning de ligger i fältet, och en senare
grupp har företräde framför en tidigare när båda definierar samma namn.

Hur variablerna når koden beror på appen: extravariabler för Ansible, `-var` för Terraform och
OpenTofu, och `name=value`-argument för ett skript. Miljövariabler sätts för alla appar.

## Vy {#templateForm-viewId}

Valfritt. Vyn som mallen visas i: vyer är flikarna på sidan Uppgiftsmallar som grupperar ett
projekts mallar. Lämna fältet tomt för att inte placera mallen i någon vy.

## Runner-tagg {#templateForm-runnerTag}

Visas när projektrunners är tillgängliga.

Uppgifter från den här mallen körs bara på en runner som har den här taggen, även om servern
skulle kunna köra dem själv. Taggen åsidosätter inventeringens runner-tagg. Lämna fältet tomt för
att använda inventeringens tagg eller ingen alls.

## Körningsavbildning {#templateForm-executorImage}

Containeravbildningen som runnern startar för uppgifter från den här mallen, till exempel
`semaphoreui/job:latest`. Lämna fältet tomt för att använda avbildningen i runnerns konfiguration.

Endast exekverarna för Docker och Kubernetes kör uppgifter i en container, så fältet är bara
aktiverat när en av dem är tillgänglig. En uppgift som körs utan container ignorerar det.

## Formulärvariabler {#surveyVars}

Värdena som en användare ombeds ange när en uppgift från den här mallen startas. Klicka på **+**
för att lägga till en variabel, på en bricka för att ändra den och på krysset på en bricka för att
ta bort den; dra brickorna för att bestämma i vilken ordning frågorna ställs.

Svaren når koden på samma sätt som variabler i en variabelgrupp, eller som miljövariabler, enligt
varje variabels inställning. De har företräde framför en variabelgrupp som definierar samma namn.

## Tillåt parallella uppgifter {#templateForm-allowParallelTasks}

Låter uppgifter från den här mallen köras samtidigt. Utan detta väntar en ny uppgift för mallen i
kön tills den pågående har avslutats. Projektets och serverns gränser för parallella uppgifter
gäller i båda fallen.

## Utfärda JWT till uppgiftsrunner {#templateForm-jwtEnabled}

Visas när administratören har slagit på JWT-utfärdande för servern.

Ger varje uppgift från den här mallen en JSON Web Token signerad av Semaphore i miljövariabeln
`SEMAPHORE_JWT`. Koden kan visa upp token för en annan tjänst för att styrka vilken uppgift det
är: token anger uppgiften, projektet, mallen och användaren som startade den. Tjänsten verifierar
signaturen med de publika nycklarna på `/.well-known/jwks.json` på servern för Semaphore.

## JWT-målgrupp {#templateForm-jwtAudience}

Visas när **Utfärda JWT till uppgiftsrunner** är markerad. Valfritt.

Tjänsterna som token är avsedd för, skrivna i dess `aud`-claim, till exempel
`https://vault.example.com`. Tryck på Enter efter varje värde. Upp till 32 värden; lämna fältet
tomt för en token utan målgrupp.

## JWT-TTL {#templateForm-jwtTtl}

Visas när **Utfärda JWT till uppgiftsrunner** är markerad. Valfritt.

Hur länge token är giltig från uppgiftens start, angivet som en varaktighet som `30s`, `15m` eller
`1h`. Lämna fältet tomt för att använda serverns standardvärde, en timme om administratören inte
angett annat. Värdet får inte överstiga serverns maxgräns, 24 timmar om inget annat angetts.

## Kör uppgiften automatiskt om en ny Git-commit hittas {#templateForm-cronVisible}

Startar en uppgift från den här mallen när en ny commit dyker upp i ett kodarkiv. Semaphore frågar
kodarkivet efter dess senaste commit med det valda intervallet och startar en uppgift bara när
committen har ändrats sedan senaste kontrollen.

Att markera kryssrutan och spara skapar schemat för kontrollen; att avmarkera den och spara tar
bort det schemat. Mallens övriga scheman behålls.

## Kodarkiv {#templateForm-cronRepositoryId}

Visas när **Kör uppgiften automatiskt om en ny Git-commit hittas** är markerad. Obligatoriskt.

Kodarkivet som övervakas efter nya commits. Semaphore övervakar den gren som är inställd på det
kodarkivet, inte mallens **Gren / tagg**.

## Kontrollintervall {#templateForm-cronFormat}

Visas när **Kör uppgiften automatiskt om en ny Git-commit hittas** är markerad.

Hur ofta Semaphore kontrollerar kodarkivet efter en ny commit: från varje minut till en gång om
dagen. Standardvärdet är varje minut.

## Dölj aviseringar vid lyckad körning {#templateForm-suppressSuccessAlerts}

Hindrar lyckade uppgifter från den här mallen från att skicka aviseringar. Aviseringar för
misslyckade uppgifter skickas fortfarande. Har bara effekt när aviseringar är påslagna för
projektet.

## Dölj aviseringar vid fel {#templateForm-suppressErrorAlerts}

Hindrar misslyckade uppgifter från den här mallen från att skicka aviseringar. Aviseringar för
lyckade uppgifter skickas fortfarande. Har bara effekt när aviseringar är påslagna för projektet.

## CLI-argument {#templateForm-args}

Argument som läggs till i kommandot för varje uppgift. Varje bricka är ett argument som skickas
som det är utan skal: lägg `--forks=10` i en bricka, eller `--forks` och `10` i två. Dra brickorna
för att ändra ordning. Knappen till höger om listan öppnar argumenten som en JSON-array:

```json
["--forks=10", "-e", "env=staging"]
```

- **Ansible**: läggs till i `ansible-playbook` före playbooken.
- **Terraform**, **OpenTofu**, **Terragrunt**: läggs till i `plan` och `apply`, inte i `init`.
- Ett skript: läggs till efter skriptnamnet.

## CLI-argument {#templateForm-allowOverrideArgsInTask}

Under **Frågor**. Låter användaren lägga till egna argument när en uppgift startas. De läggs till
efter mallens argument.

## Gren {#templateForm-allowOverrideBranchInTask}

Under **Frågor**. Låter användaren välja en annan gren, tagg eller commit när en uppgift startas i
stället för mallens gren. Utan detta checkar uppgiften alltid ut mallens gren.

Kryssrutan är inaktiverad när kodarkivet använder en gemensam utcheckning (monorepo).

## Inventering {#templateForm-allowOverrideInventory}

Under **Frågor**. Visas för mallar för Ansible, Terraform, OpenTofu och Terragrunt.

Låter användaren välja en annan inventering när en uppgift startas. Bara Ansible-mallar använder
den inventering som väljs där: en uppgift för Terraform, OpenTofu eller Terragrunt körs i mallens
arbetsyta även om kryssrutan är markerad.

## Begränsning {#templateForm-limit}

Visas för Ansible-mallar.

Värdarna eller grupperna i inventeringen som playbooken ska köras på, skickade med `--limit`.
Varje bricka är ett mönster, till exempel `web` eller `db01`; lämna listan tom för att köra på
alla värdar.

## Taggar {#templateForm-tags}

Visas för Ansible-mallar.

Kör bara uppgifter och roller med dessa taggar, skickade med `--tags`. Lämna listan tom för att
köra allt.

## Hoppa över taggar {#templateForm-skipTags}

Visas för Ansible-mallar.

Hoppar över uppgifter och roller med dessa taggar, skickade med `--skip-tags`.

## Valv {#templateVaults}

Visas för Ansible-mallar.

Lösenorden för Ansible Vault som playbooken behöver för att dekryptera sina filer. Klicka på **+**
för att lägga till ett, på en bricka för att ändra det och på krysset på en bricka för att ta bort
det. Varje valv har ett namn, sitt valv-ID, och hämtar lösenordet från en nyckel i nyckelarkivet
eller från ett klientskript i kodarkivet.

## Godkänn automatiskt {#templateForm-autoApprove}

Visas för mallar för Terraform, OpenTofu och Terragrunt.

Tillämpar planen utan att fråga. Utan detta stannar en uppgift efter planen och väntar tills en
användare bekräftar eller avvisar den; en plan utan ändringar avslutar uppgiften utan att tillämpa
något.

## Åsidosätt backend-inställningar {#templateForm-overrideBackend}

Visas för mallar för Terraform och OpenTofu. Märket **PRO** betyder att du kan se den sparade
inställningen men behöver en Pro-användarplats eller Enterprise-licens för att ändra den.

Lagrar kodens tillstånd i Semaphore. Före `init` skriver Semaphore en fil som konfigurerar
`http`-backend i kodkatalogen och tar bort den efter uppgiften:

```hcl
terraform {
  backend "http" {
  }
}
```

## Filnamn för backend {#templateForm-backendFilename}

Det här valfria fältet visas när du har åtkomst till backend. Markera **Åsidosätt
backend-inställningar** för att redigera det.

Namnet på filen som Semaphore skriver backend-konfigurationen till, till exempel
`semaphore_backend.tf`. Standardvärdet är `backend.tf`. Namnet måste sluta på `.tf` och får bara
innehålla bokstäver, siffror, `_`, `-` och `.`. Välj ett namn som ingen fil i din kod använder:
Semaphore skriver över den filen och tar bort den efter uppgiften.

## Hoppa över Galaxy-installation {#templateForm-skipGalaxyInstall}

Under **Alternativ för Ansible**: markera detta för att köra playbooken med redan installerade
roller och samlingar. Använd det om du hanterar beroenden separat.

Som standard letar Semaphore efter `requirements.yml`, `roles/requirements.yml` och
`collections/requirements.yml` bredvid playbooken och i kodarkivets rot. Om en fil har ändrats
sedan senaste uppgiften kör Semaphore `ansible-galaxy` innan playbooken startar.

## Använd Semaphores Galaxy-server {#templateForm-useGalaxyServer}

Välj detta under **Alternativ för Ansible** för att bara installera samlingar från Galaxy-servern som är inbyggd i Semaphore. Den tillhandahåller samlingar som en administratör har laddat upp och sparar en kopia av varje publik samling den hämtar, så en samling som använts tidigare installeras även när den publika servern ligger nere.

Detta ersätter Galaxy-servrarna i din `ansible.cfg`. Roller installeras fortfarande från sin vanliga server. Alternativet visas när din plan innehåller Galaxy-servern. Servern måste vara påslagen i konfigurationen för Semaphore.

Ett krav med egen `source` eller en Git-adress hämtas fortfarande därifrån. En uppladdad samling döljer alla publika versioner med samma namn. Uppdatera fjärr-runners först: äldre ignorerar alternativet.

## Argument för rollinstallation {#templateForm-galaxyRoleArgs}

Under **Alternativ för Ansible**: ange ett argument per bricka för `ansible-galaxy role install`,
till exempel `--ignore-certs` eller `--server=https://galaxy.example.com`. Semaphore avvisar
okända flaggor samt `--token`, `--api-key`, `-p` och `--roles-path` när du sparar mallen.

## Argument för samlingsinstallation {#templateForm-galaxyCollectionArgs}

Under **Alternativ för Ansible**: ange ett argument per bricka för
`ansible-galaxy collection install`, till exempel `--pre` eller `--upgrade`. Semaphore avvisar
okända flaggor samt `--token`, `--api-key`, `-p` och `--collections-path` när du sparar mallen.

## Prompt {#templateForm-agentPrompt}

Visas för mallar för Claude Code och Codex.

Vad agenten ombeds göra. Fältet är obligatoriskt, om inte **Prompt** under agentens frågor är
markerad.

Prompten kan hänvisa till värden från mallens variabelgrupper och uppgiftens formulärvariabler. De
sätts in i prompten när en uppgift startar:

- `${{ vars.extra.NAME }}`: en extravariabel eller en formulärvariabel.
- `${{ vars.env.NAME }}`: en miljövariabel.
- `${{ secrets.extra.NAME }}`: en hemlig extravariabel eller en hemlig formulärvariabel.
- `${{ secrets.env.NAME }}`: en hemlig miljövariabel.

En uppgift misslyckas om prompten hänvisar till en variabel som inte finns. En mall med ett
felaktigt uttryck, som `${{ vars.NAME }}`, sparas inte. Alla andra `${{ … }}`, som
`${{ github.sha }}`, lämnas som de är, och `$${{ … }}` ger ett bokstavligt `${{ … }}`.

Värdet för en hemlighet som sätts in i prompten maskeras i uppgiftsloggen, men skickas till
modellen tillsammans med prompten.

## Begränsning {#templateForm-allowOverrideLimit}

Under **Frågor för Ansible**. Låter användaren ange vilka värdar som ska köras när en uppgift
startas i stället för mallens **Begränsning**.

## Taggar {#templateForm-allowOverrideTags}

Under **Frågor för Ansible**. Låter användaren ange taggar när en uppgift startas i stället för
mallens **Taggar**.

## Hoppa över taggar {#templateForm-allowOverrideSkipTags}

Under **Frågor för Ansible**. Låter användaren ange vilka taggar som ska hoppas över när en
uppgift startas i stället för mallens **Hoppa över taggar**.

## Felsökning {#templateForm-allowDebug}

Under **Frågor för Ansible**. Låter användaren slå på utförligare utdata när en uppgift startas,
från `-v` till `-vvvvvv`.

## Torrkörning {#templateForm-showDryRun}

Under **Frågor för Ansible**. Markerad som standard. Erbjuder alternativet **Torrkörning** när en
uppgift startas, vilket kör playbooken med `--check`: Ansible rapporterar vad som skulle ändras
utan att ändra något. Avmarkera rutan för att ta bort alternativet.

## Diff {#templateForm-showDiff}

Under **Frågor för Ansible**. Markerad som standard. Erbjuder alternativet **Diff** när en uppgift
startas, vilket kör playbooken med `--diff` för att visa ändringar i filer. Avmarkera rutan för att
ta bort alternativet.

## Godkänn automatiskt {#templateForm-allowAutoApprove}

Under frågorna för Terraform, OpenTofu och Terragrunt. Låter användaren markera **Godkänn
automatiskt** när en uppgift startas för att tillämpa planen utan bekräftelse. Uppgiftsdialogen
visar alltid alternativet, men utan den här kryssrutan ignorerar Semaphore det: uppgiften väntar
på bekräftelse efter planen om inte mallens **Godkänn automatiskt** är markerad.

## Prompt {#templateForm-allowOverridePrompt}

Under frågorna för Claude Code och Codex. Låter användaren ange en annan prompt när en uppgift
startas i stället för mallens prompt. Uppgiftsdialogen börjar med mallens prompt.

En prompt som anges i en uppgift skickas till agenten exakt som den är skriven: dess `${{ … }}`-uttryck
ersätts inte med värden.

Med kryssrutan markerad får mallens prompt lämnas tom; en uppgift utan egen prompt avvisas då.
Utan kryssrutan avvisas en uppgift som skickar med en egen prompt.

## Hoppa över Galaxy-installation {#templateForm-allowOverrideSkipGalaxyInstall}

Under **Frågor för Ansible**: markera detta för att låta användare välja om Galaxy-installationen
ska hoppas över när en uppgift startas. Deras val åsidosätter **Hoppa över Galaxy-installation**
under **Alternativ för Ansible**.
