---
form: src/components/EditGlobalRoleForm.vue
---

# Redigera global roll

En global roll ger behörigheter över hela instansen av Semaphore till de användare som tilldelas
den; du tilldelar den i dialogrutan för en användare. Den ger ingen åtkomst inne i projekt: det
kommer enbart från de roller som en användare har som projektmedlem. En administratör har alla
globala behörigheter oavsett vilka roller som är tilldelade. Globala roller är en Pro-funktion.

## Namn {#globalRole-name}

Namnet som rollen visas under på fliken Globala roller på sidan Användare och i dialogrutan för en
användare. Fältet är obligatoriskt. Du kan byta namn på en roll när som helst.

## Slug {#globalRole-slug}

Rollens identifierare. Semaphore fyller i den utifrån namnet medan du skriver, tills du själv
redigerar sluggen. Den tar 1 till 100 bokstäver, siffror, understreck och bindestreck, till exempel
`user-admins`.

Sluggen måste vara unik bland globala roller; en projektroll kan ha samma slug. Den kan inte
ändras när rollen har sparats: fältet är låst när du redigerar en roll.

## Globala behörigheter {#globalRole-permissionsTitle}

Vad en användare med den här rollen får göra i hela instansen. En ny roll har inget markerat.
Behörigheterna från alla globala roller som en användare har läggs samman.

- **Kan hantera användare**: skapa, ändra och ta bort användare samt se deras uppgifter i
  användarlistan. En sådan användare kan inte göra någon till administratör eller Pro-användare,
  och kan inte ändra eller ta bort en administratör eller en användare som har en global behörighet
  som användaren själv saknar.
- **Kan hantera globala roller**: skapa, ändra och ta bort globala roller och delade projektroller
  samt bestämma vilka användare som har vilken global roll. Ge bara behörigheten till personer du
  litar på med hela instansen.
- **Kan hantera systeminställningar**: ändra instansens inställningar, appar, globala runners och
  gruppmappningar; visa klustret och serverinformationen; visa och ta bort uppgifter i alla projekt;
  rensa serverns cache.
- **Kan läsa granskningsloggen**: läsa instansens granskningslogg och exportera den.
- **Kan hantera prenumerationen**: se instansens prenumeration och nyckel, aktivera en ny nyckel,
  ladda om prenumerationen och ta bort den.
