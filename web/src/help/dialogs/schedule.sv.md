---
form: src/components/ScheduleForm.vue, src/components/TaskParamsForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Redigera schema

Ett schema startar en uppgiftsmall eller ett arbetsflöde utan att någon klickar på **Kör**:
återkommande enligt ett cron-uttryck, eller en gång vid en angiven tidpunkt. Malluppgifter får
parametrarna som sparas i den här dialogrutan. Alla tider anges i tidszonen för servern för
Semaphore, som visas bredvid tidsfälten: `UTC` om inte administratören anger `schedule.timezone`
eller `SEMAPHORE_SCHEDULE_TIMEZONE`.

## Name {#scheduleForm-name}

Namnet som schemat visas under på sidan Schema. Fältet är obligatoriskt. Det påverkar inte vad
schemat gör.

## Template {#scheduleForm-templateId}

Visas när körningsmålet är **Mall**.

Uppgiftsmallen som schemat startar. Fältet är obligatoriskt. Uppgiften körs på samma sätt som om
den startades från mallen, med mallens egen inventering, kodarkiv, variabelgrupp och övriga
inställningar samt med parametrarna nedan där mallen tillåter en uppgift att ändra dem.

## Arbetsflöde att köra {#scheduleForm-workflowId}

Visas när körningsmålet är **Arbetsflöde**. Arbetsflödet som schemat startar; fältet är
obligatoriskt. Schemaläggning av arbetsflöden kräver Semaphore Pro. Utan den funktionen är fältet
inaktiverat och **Uppgradera till PRO** öppnar prenumerationsdialogen. Uppgiftsparametrar finns
bara när målet är en mall.

## Uppgiftsparametrar {#scheduleForm-taskParams}

Visas när en mall är vald.

Parametrarna för varje uppgift som schemat startar. Vilka fält som visas beror på mallen: dess
formulärvariabler och de alternativ den tillåter en uppgift att ändra, som gren, inventering,
**Begränsning**, **Taggar**, **Hoppa över taggar** eller **CLI-argument**, samt alternativen för
Ansible eller för Terraform, OpenTofu och Terragrunt.

Servern kontrollerar mallen varje gång schemat löser ut: ett värde som sparats här ignoreras om
mallen inte längre tillåter en uppgift att ändra det.

## Meddelande {#taskParams-message}

Valfritt. En anteckning som sparas med varje uppgift som schemat startar och visas i
uppgiftshistoriken, till exempel `Nattlig driftsättning`. Det påverkar inte hur uppgiften körs.

## Formulärvariabler {#taskParams-survey}

Visas när mallen har formulärvariabler.

Värdena för mallens formulärvariabler vid schemalagda uppgifter. De når uppgiften på samma sätt
som när någon fyller i formuläret manuellt. En obligatorisk variabel måste ha ett värde innan
schemat kan sparas.

Mallens standardvärden kopieras in när dialogrutan öppnas och sparas med schemat. Ett
standardvärde som ändras i mallen senare påverkar inte ett schema som redan har sparats.

Värdet för en variabel av typen hemlighet sparas inte i schemat: den schemalagda uppgiften körs
utan det.

## Gren / tagg {#taskParams-gitBranch}

Visas när mallen tillåter en uppgift att åsidosätta grenen.

Grenen eller taggen i kodarkivet som den schemalagda uppgiften checkar ut. Fältet börjar med
mallens gren. Servern använder bara värdet så länge mallen tillåter åsidosättningen.

## Inventering {#taskParams-inventoryId}

Visas när mallen tillåter en uppgift att välja inventering.

Inventeringen som den schemalagda uppgiften körs mot i stället för mallens inventering. För en
mall för Terraform eller OpenTofu heter fältet **Workspace**, men servern tillämpar valet enbart
för Ansible-mallar och behåller mallens arbetsyta för övriga.

## Felsökning {#taskParams-debug}

Visas för en Ansible-mall som tillåter felsökning.

Kör `ansible-playbook` med mer utdata: `-v` upprepat så många gånger som **Felsökningsnivå**
anger.

## Felsökningsnivå {#taskParams-debugLevel}

Visas för en Ansible-mall som tillåter felsökning; aktivt när **Felsökning** är markerat.

Hur detaljerad utdatan är, från `1` (`-v`) till `6` (`-vvvvvv`). Standardvärdet är `4`.

## Torrkörning {#taskParams-dryRun}

Visas för en Ansible-mall om inte mallen döljer den.

Kör playbooken med `--check`: Ansible rapporterar vad som skulle ändras utan att ändra något.

## Diff {#taskParams-diff}

Visas för en Ansible-mall om inte mallen döljer den.

Kör playbooken med `--diff`: Ansible visar ändringarna som görs i filer och mallar.

## Hoppa över Galaxy-installation {#taskParams-skipGalaxyInstall}

Visas för en Ansible-mall som tillåter en uppgift att ändra detta.

Hoppar över installationen av roller och samlingar från `requirements.yml`-filer innan playbooken
körs. Markera alternativet när beroendena redan är installerade och uppgiften inte ska anropa
Ansible Galaxy.

## Plan {#taskParams-plan}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör enbart `plan`. Uppgiften avslutas efter planen och tillämpar ingenting.

## Destroy {#taskParams-destroy}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Lägger till `-destroy` till plan och apply: uppgiften tar bort arbetsytans resurser i stället för
att skapa eller uppdatera dem.

## Godkänn automatiskt {#taskParams-autoApprove}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Tillämpar planen utan att vänta på bekräftelse. Det fungerar bara när mallen tillåter automatiskt
godkännande; en mall som är inställd på att godkänna alla uppgifter tillämpar planen oavsett.

Utan automatiskt godkännande stannar en schemalagd uppgift efter planen och väntar tills någon
bekräftar eller avvisar den på uppgiftssidan.

## Uppgradera {#taskParams-upgrade}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör `init` med `-upgrade`: leverantörer och moduler uppdateras till de senaste versioner som
konfigurationen tillåter.

## Konfigurera om {#taskParams-reconfigure}

Visas för en mall för Terraform, OpenTofu eller Terragrunt.

Kör `init` med `-reconfigure` i stället för `-migrate-state`: backend konfigureras om från
grunden och det befintliga tillståndet migreras inte.

## Run at {#scheduleForm-runAt}

Visas för ett schema som körs en gång.

Datum och tid då uppgiften startar, i serverns tidszon som visas i slutet av fältet. Ett nytt
schema börjar på nästa hela timme. Tidpunkten måste ligga i framtiden: servern avvisar en tid som
redan har passerat.

När uppgiften har startat stängs schemat av, eller tas bort om **Ta bort efter körning** är
markerad. Om Semaphore inte körs vid den tidpunkten startas uppgiften inte i efterhand: vid nästa
start stängs schemat av eller tas bort utan någon körning.

## Ta bort efter körning {#scheduleForm-deleteAfterRun}

Visas för ett schema som körs en gång.

Tar bort schemat efter att dess uppgift har startat. Lämna kryssrutan avmarkerad för att behålla
schemat avstängt, så att du kan ange en ny tid och slå på det igen.

## Show cron format {#scheduleForm-rawCron}

Visas för ett cron-schema.

Växlar mellan att skriva cron-uttrycket direkt (på) och att bygga det med **Timing** och
tidskryssrutorna (av). Båda redigerar samma uttryck. Webbläsaren kommer ihåg valet.

Reglaget är låst i påslaget läge när uttrycket inte kan visas som kryssrutor: när det är ogiltigt
eller använder en form som `@daily` eller `CRON_TZ=`.

## Cron {#scheduleForm-cronFormat}

Visas för ett cron-schema när **Show cron format** är på.

Cron-uttrycket i fem fält: minut, timme, dag i månaden, månad, veckodag (`0` är söndag). Fältet
är obligatoriskt och servern kontrollerar uttrycket medan du skriver. Ett nytt schema börjar med
`* * * * *`, varje minut.

```
0 3 * * *       every day at 03:00
*/15 * * * *    every 15 minutes
30 8 * * 1-5    at 08:30 from Monday to Friday
0 0 1 * *       at midnight on the first day of every month
```

Servern accepterar också `@hourly`, `@daily`, `@weekly`, `@monthly`, `@yearly` och `@every 1h30m`,
samt ett prefix som `CRON_TZ=Europe/Stockholm` för en annan tidszon. Förhandsvisningen nedan kan
inte visa nästa körning för dessa.

## Timing {#scheduleForm-timing}

Visas för ett cron-schema när **Show cron format** är av.

Hur ofta uppgiften körs. Kryssrutorna nedan ändras efter valet:

- **Hourly**: **Minuter**.
- **Daily**: **Timmar** och **Minuter**.
- **Weekly**: **Veckodagar**, **Timmar** och **Minuter**.
- **Monthly**: **Dagar**, **Timmar** och **Minuter**.
- **Yearly**: **Månader**, **Dagar**, **Timmar** och **Minuter**.

## Månader {#scheduleForm-months}

Visas när **Timing** är **Yearly**.

Månaderna då uppgiften körs. Markera flera för att köra under var och en av dem. Om ingen är
markerad körs uppgiften varje månad.

## Veckodagar {#scheduleForm-weekdays}

Visas när **Timing** är **Weekly**.

Veckodagarna då uppgiften körs. Om ingen är markerad körs uppgiften varje dag.

## Dagar {#scheduleForm-days}

Visas när **Timing** är **Monthly** eller **Yearly**.

Dagarna i månaden då uppgiften körs. En månad som saknar dagen hoppas över: en uppgift satt till
den 31:a körs inte i april. Om ingen är markerad körs uppgiften varje dag.

## Timmar {#scheduleForm-hours}

Visas när **Timing** är **Daily**, **Weekly**, **Monthly** eller **Yearly**.

Timmarna då uppgiften körs, i tidszonen som visas till höger. Om ingen är markerad körs uppgiften
varje timme.

## Minuter {#scheduleForm-minutes}

Visas för ett cron-schema när **Show cron format** är av.

Minuterna i timmen då uppgiften körs, i steg om fem. Om ingen är markerad körs uppgiften varje
minut: markera minst en, till exempel `:00`, för en uppgift som ska köras en gång i timmen eller
en gång om dagen.

## Nästa körningstid {#scheduleForm-nextRun}

När nästa uppgift skulle starta enligt schemat i formuläret: i serverns tidszon och i din
webbläsares lokala tid. Ett tankstreck innebär att uttrycket är ogiltigt eller använder en form som
förhandsvisningen inte kan läsa, till exempel `@daily`.

## Aktiverad {#scheduleForm-active}

Om schemat ska starta uppgifter. Avmarkera för att behålla schemat utan att köra det. Reglaget i
schemalistan gör samma sak. Ett nytt schema är aktiverat.
