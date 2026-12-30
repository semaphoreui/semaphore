---
form: src/components/TaskForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Ny uppgift

Startar en uppgift från mallen: en körning av dess playbook, Terraform-kod eller skript. Mallen
avgör vilka fält som visas i den här dialogrutan, och varje avsnitt nedan anger när dess fält
visas. Knappen längst ner är **Kör**, **Bygg** eller **Driftsätt**, beroende på mallens typ.

När mallen har formulärvariabler visas frågorna som fält efter **Meddelande**. Ett fält markerat
med `*` är obligatoriskt, ett Integer-fält tar bara emot siffror och standardsvaren är ifyllda.
Semaphore skickar svaren till uppgiften som variabler: extravariabler för Ansible, `-var` för
Terraform, `name=value`-argument för ett skript eller miljövariabler för frågor som ställts in så.
Ett svar ersätter en variabel med samma namn i mallens variabelgrupper. Ett hemligt svar döljs
medan du skriver och sparas inte tillsammans med uppgiften.

## Commit {#newTask-commit}

Visas när du kör en tidigare uppgift igen och den uppgiften kördes på en känd commit.

Uppgiften checkar ut den här committen i kodarkivet i stället för grenens senaste commit. Stäng
rutan för att köra den senaste committen.

Committen används bara när mallen tillåter åsidosättning av gren, och aldrig för ett kodarkiv som
är markerat som en gemensam utcheckning (monorepo). I övriga fall kör uppgiften den senaste
committen.

## Byggversion {#newTask-buildTaskId}

Visas när mallens typ är **Driftsätt**.

Bygget som ska driftsättas: någon av de 20 senaste lyckade uppgifterna från byggmallen, listade
med version och meddelande. Den senaste är förvald. Fältet är obligatoriskt.

Byggets version når uppgiften som `semaphore_vars.task_details.incoming_version` i Ansible och som
miljövariabeln `SEMAPHORE_TASK_DETAILS_INCOMING_VERSION` i ett skript. Listan är tom om du saknar
behörighet att se byggmallen.

## Meddelande {#newTask-message}

Valfritt. En anteckning om varför uppgiften körs, till exempel `Snabbfix för inloggningssidan`.
Den visas tillsammans med uppgiften i uppgiftshistoriken och ändrar inget i körningen.

Playbooken kan läsa den som `semaphore_vars.task_details.message`, och ett skript som
miljövariabeln `SEMAPHORE_TASK_DETAILS_MESSAGE`.

## Gren / tagg {#newTask-gitBranch}

Visas när mallen tillåter åsidosättning av gren, såvida inte kodarkivet använder en gemensam
utcheckning (monorepo).

Grenen eller taggen i kodarkivet som uppgiften checkar ut. Fältet börjar med mallens gren. Om det
är tomt använder uppgiften mallens gren, eller kodarkivets gren om mallen saknar en. Ett namn som
inte är ett giltigt Git-grennamn avvisas.

## Inventering {#newTask-inventoryId}

Visas när mallen tillåter val av inventering i en uppgift och du har åtkomst att se projektet. För
en mall för Terraform, OpenTofu eller Terragrunt har fältet etiketten **Workspace**, men servern
använder valet enbart för Ansible-mallar: en uppgift för Terraform, OpenTofu eller Terragrunt körs
alltid i mallens arbetsyta oavsett vad du väljer här.

Inventeringen som uppgiften körs mot. Fältet börjar med mallens inventering och listar projektets
inventeringar för mallens app. Om den valda inventeringen har tagits bort när uppgiften startar
körs uppgiften mot mallens inventering.

## Endast på värdar som misslyckades {#newTask-retryFailed}

Visas när du kör en tidigare Ansible-uppgift igen och den uppgiften misslyckades på några
värdar eller inte kunde nå dem. Siffran inom parentes visar hur många sådana värdar uppgiften
hade.

Uppgiften körs bara på de värdarna i stället för på alla värdar i mallen, oavsett om mallen tillåter
att begränsningen åsidosätts. **Begränsning** är dold så länge rutan är ikryssad. Även ett `--limit`
bland uppgiftens CLI-argument ignoreras. Värdar som bara finns i plays som den tidigare uppgiften
inte hann till ingår inte.

## Begränsning {#taskParams-limit}

Visas för en Ansible-mall som tillåter åsidosättning av begränsning.

De värdar eller grupper i inventeringen som playbooken körs på, ett mönster per bricka, till
exempel `web` eller `10.0.0.11`. Semaphore skickar dem med `--limit` separerade av kommatecken.
Listan börjar med mallens begränsning. Ta bort alla brickor för att köra på alla värdar i
inventeringen.

## Taggar {#taskParams-tags}

Visas för en Ansible-mall som tillåter åsidosättning av taggar.

Endast uppgifter och roller i playbooken med någon av dessa taggar körs: Semaphore skickar dem med
`--tags`, en tagg per bricka. Listan börjar med mallens taggar. Ta bort alla brickor för att köra
hela playbooken.

## Hoppa över taggar {#taskParams-skipTags}

Visas för en Ansible-mall som tillåter åsidosättning av överhoppade taggar.

Uppgifter och roller i playbooken med någon av dessa taggar körs inte: Semaphore skickar dem med
`--skip-tags`, en tagg per bricka. Listan börjar med mallens överhoppade taggar.

## Felsökning {#taskParams-debug}

Visas för en Ansible-mall som tillåter felsökning.

Kör `ansible-playbook` med en flagga för utförligare utdata, så att uppgiftsloggen visar fler
detaljer. Etiketten visar flaggan: `-v` så många gånger som **Felsökningsnivå** anger.

## Felsökningsnivå {#taskParams-debugLevel}

Visas tillsammans med **Felsökning** och aktiveras när **Felsökning** är markerat.

Hur utförlig loggen är, från 1 (`-v`) till 6 (`-vvvvvv`). Standardvärdet är 4 (`-vvvv`), vilket
även visar detaljer om anslutningarna till värdarna.

## Torrkörning {#taskParams-dryRun}

Visas för en Ansible-mall om inte mallen döljer den.

Kör playbooken med `--check`: Ansible rapporterar vad som skulle ändras på värdarna utan att ändra
något.

## Diff {#taskParams-diff}

Visas för en Ansible-mall om inte mallen döljer den.

Kör playbooken med `--diff`: loggen visar ändringarna som görs i filer och mallar på värdarna.
Markera även **Torrkörning** för att se ändringarna utan att genomföra dem.

## Hoppa över Galaxy-installation {#taskParams-skipGalaxyInstall}

Visas för en Ansible-mall som tillåter åsidosättning av Galaxy-installation.

Innan playbooken körs installerar Semaphore de roller och samlingar som anges i kodarkivets
`requirements.yml`-filer när en fil har ändrats sedan senaste installationen. Markera kryssrutan
för att hoppa över det steget i den här uppgiften.

Kryssrutan är avmarkerad från början oavsett vad mallen anger, och en avmarkerad ruta installerar
beroendena.

## Plan {#taskParams-plan}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör `plan` och avslutar uppgiften där: ingenting tillämpas. Använd detta för att granska
ändringarna först. Utan detta fortsätter uppgiften med att tillämpa planen när det finns ändringar.

## Destroy {#taskParams-destroy}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Lägger till `-destroy` till `plan` och `apply`: uppgiften planerar och tillämpar borttagning av
varje resurs i arbetsytans tillstånd. Markera även **Plan** för att se vad som skulle tas bort
utan att ta bort något.

## Godkänn automatiskt {#taskParams-autoApprove}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Tillämpar planen så snart den är klar. Utan detta stannar uppgiften efter planen och väntar på att
någon bekräftar eller avvisar den på uppgiftens sida.

Kryssrutan har bara effekt när mallen tillåter automatiskt godkännande. En mall som är inställd på
att godkänna automatiskt tillämpar alltid utan att fråga, oavsett kryssrutan.

## Uppgradera {#taskParams-upgrade}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör `init` med `-upgrade`: leverantörer och moduler uppgraderas till de senaste versioner som
deras versionsvillkor tillåter.

## Konfigurera om {#taskParams-reconfigure}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör `init` med `-reconfigure`: backend konfigureras om från grunden och den sparade
backend-konfigurationen ignoreras. Utan detta kör Semaphore `init -migrate-state`, vilket flyttar
det befintliga tillståndet till en ändrad backend.

## CLI-argument {#newTask-args}

Visas när mallen tillåter åsidosättning av CLI-argument.

Extra argument till uppgiftens kommandorad, ett per bricka: `--forks=10` är en bricka, `--forks`
och `10` är två. Klicka på en bricka för att redigera den, dra den för att ändra ordning och
använd den sista brickan för att lägga till ett argument.

Listan börjar med mallens argument. Semaphore skickar alltid mallens argument och lägger till den
här listan efter dem, så när du ändrar listan kommer mallens kvarlämnade argument att skickas två
gånger. Ta bort dem och behåll bara de argument du vill lägga till.
