---
form: src/components/EditRoleForm.vue
---

# Redigera roll

En roll är en namngiven uppsättning behörigheter i ett projekt. Du tilldelar roller till
medlemmarna i ett projekt, och en medlem får göra det som någon av medlemmens roller tillåter. När
dialogrutan öppnas från sidan Roller i ett projekt redigerar den en roll enbart för det projektet;
när den öppnas från sidan Roller utanför ett projekt redigerar den en delad roll som alla projekt
kan använda. De inbyggda rollerna Owner, Manager, Task Runner och Guest kan inte ändras.

## Namn {#role-name}

Namnet som rollen visas under på sidan Roller och överallt där en roll väljs, till exempel när du
lägger till en medlem i ett projekt. Fältet är obligatoriskt. Du kan byta namn på en roll när som
helst.

## Slug {#role-slug}

Rollens identifierare. Semaphore fyller i den utifrån namnet medan du skriver, tills du själv
redigerar sluggen. Den tar 1 till 100 bokstäver, siffror, understreck och bindestreck, till exempel
`release-managers`.

Sluggen kan inte ändras när rollen har sparats: fältet är låst när du redigerar en roll.

- En slug måste vara unik, och kontrollen är skiftlägesokänslig. Sluggen för en delad roll måste
  skilja sig från alla andra roller; sluggen för en projektroll måste skilja sig från de delade
  rollerna och från övriga roller i projektet.
- `owner`, `manager`, `task_runner`, `guest` och `all` är reserverade, oavsett skiftläge.

## Behörigheter {#role-permissionsTitle}

Vad medlemmarna som har rollen får göra i projektet. En ny roll har inget markerat. Behörigheterna
från alla roller som en medlem har läggs samman; en administratör i Semaphore får göra allt i alla
projekt oavsett roller.

- **Kan läsa projekt**: se projektet: dess uppgiftsmallar, uppgifter och loggar, inventeringar,
  nycklar, kodarkiv, variabelgrupper, scheman och medlemmar. Varje läsning i projektet kräver den
  här behörigheten och ingen annan behörighet inkluderar den, så markera den för nästan alla
  roller. Utan den ser en medlem bara de uppgiftsmallar och arbetsflöden som uttryckligen ger
  rollen åtkomst, samt deras uppgifter.
- **Kan köra projektuppgifter**: starta uppgifter från uppgiftsmallar, stoppa dem samt bekräfta
  eller avvisa uppgifter som väntar på bekräftelse.
- **Kan uppdatera projekt**: ändra projektets inställningar och ta bort det.
- **Kan hantera projektresurser**: skapa, ändra och ta bort uppgiftsmallar, inventeringar,
  nycklar, kodarkiv, variabelgrupper, scheman, vyer, integrationer, hemlighetslagringar,
  projektrunners och projektets roller; ta bort uppgifter; ange vilka roller som får använda en
  uppgiftsmall.
- **Kan hantera projektanvändare**: lägga till medlemmar i projektet, ändra deras roller och ta
  bort dem.
- **Kan köra arbetsflöden**: starta ett arbetsflöde och stoppa dess körningar.
- **Kan redigera arbetsflöden**: skapa, ändra och ta bort arbetsflöden samt ange vilka roller som
  får använda ett arbetsflöde.
- **Kan godkänna arbetsflöden**: godkänna eller avvisa ett steg i en arbetsflödeskörning som
  väntar på godkännande.
