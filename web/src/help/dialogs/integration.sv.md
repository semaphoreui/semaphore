---
form: src/components/IntegrationForm.vue, src/components/TaskParamsForm.vue
---

# Redigera körning

En körning är det som en integration startar när en annan tjänst anropar en webhook-URL i
Semaphore, till exempel en push-händelse från GitHub: antingen en uppgift från en uppgiftsmall
eller ett arbetsflöde. URL:en och kontrollen av begäran hör till integrationens slutpunkt, inte
till körningen. Körningens sida innehåller dess matchare och de värden den hämtar från begäran.

## Namn {#integrationForm-name}

Namnet som körningen visas under på sidan Integrationer. Uppgifter som integrationen startar
kopplas till den i granskningsloggen. Fältet är obligatoriskt.

## Integration {#integrationForm-groupId}

Integrationen som körningen tillhör. Körningen startar på begäranden som når integrationens
slutpunkt och passerar dess auktorisering. Fältet är obligatoriskt.

## Mål {#integrationForm-targetToggle}

Visas när servern stöder arbetsflöden.

Vad integrationen startar: **Mall** startar en uppgift från en uppgiftsmall och **Arbetsflöde**
startar en arbetsflödeskörning. Om du växlar till **Arbetsflöde** rensas uppgiftsparametrarna
nedan.

## Arbetsflöde att köra {#integrationForm-workflowId}

Visas när **Mål** är **Arbetsflöde**.

Arbetsflödet som en begäran startar. Varje värde som integrationen hämtar från begäran skickas
till arbetsflödet som svar på dess formulärvariabel med samma namn. Arbetsflödesintegrationer
kräver utgåvan Pro: utan den är fältet inaktiverat och servern avvisar ändringen.

## Uppgiftsmall att köra {#integrationForm-templateId}

Visas när **Mål** är **Mall**.

Uppgiftsmallen som en begäran startar en uppgift från. Fältet är obligatoriskt. När en mall har
valts visas parametrarna för dess uppgifter nedanför.

## Uppgiftsparametrar {#integrationForm-taskParams}

Visas när en uppgiftsmall har valts.

Parametrarna som varje uppgift från den här integrationen får, på samma sätt som om du själv
startade den från mallen. Bara de alternativ som mallen tillåter en uppgift att åsidosätta visas
här. Värden som hämtas från begäran åsidosätter dessa: ett värde av typen **Variables** ersätter
ett svar med samma namn och ett värde av typen **Task Params** ersätter en parameter med samma
namn.

När mallen tillåter CLI-argument i en uppgift innehåller **CLI-argument** extra argument till
uppgiftens kommandorad.

## Meddelande {#taskParams-message}

Valfritt. Meddelandet för varje uppgift som integrationen startar, vilket visas i
uppgiftshistoriken.

## Formulärvariabler {#taskParams-survey}

Visas när mallen har formulärvariabler.

Svaren på mallens formulärvariabler, desamma för varje uppgift. Ett värde av typen **Variables**
som hämtas från begäran ersätter svaret med samma namn.

Svar på variabler av typen hemlighet sparas inte tillsammans med integrationen: skicka hemligheter
via mallens variabelgrupp i stället.

## Gren / tagg {#taskParams-gitBranch}

Visas när mallen tillåter åsidosättning av gren i en uppgift.

Grenen eller taggen i kodarkivet som uppgifterna checkar ut. Lämna fältet som det är för att
använda mallens gren. Ett värde med namnet `git_branch` av typen **Task Params** som hämtas från
begäran åsidosätter det; ett inledande `refs/heads/` tas bort från värdet.

## Inventering {#taskParams-inventoryId}

Visas när mallen tillåter åsidosättning av inventering i en uppgift.

Inventeringen, eller för Terraform arbetsytan, som uppgifterna körs mot i stället för mallens
standardval.

## Ansible-alternativ {#taskParams-ansible}

Visas när mallen kör en Ansible-playbook.

Alternativen till `ansible-playbook` för varje uppgift, där vart och ett visas när mallen tillåter
det: **Begränsning**, **Taggar**, **Hoppa över taggar**, **Felsökning**, **Torrkörning**
(`--check`), **Diff** och **Hoppa över Galaxy-installation**.

## Terraform-alternativ {#taskParams-terraform}

Visas när mallen kör Terraform, OpenTofu eller Terragrunt.

- **Plan**: uppgiften kör planen och stannar, ingenting tillämpas.
- **Destroy**: planen och tillämpningen tar bort resurserna.
- **Auto Approve**: planen tillämpas utan bekräftelse när mallen tillåter automatiskt godkännande.
  Utan det väntar en uppgift tills någon bekräftar den i Semaphore.
- **Upgrade** och **Reconfigure**: `init` körs med `-upgrade` och `-reconfigure`.
