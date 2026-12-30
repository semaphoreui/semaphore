---
form: src/components/EditTemplatePermissionForm.vue
---

# Mallbehörigheter

Ger en roll extra behörigheter för just den här mallen. En medlem som har rollen får dem utöver de
behörigheter som rollen har i hela projektet: en tilldelning här lägger bara till behörigheter och
tar aldrig bort någon. En medlem med flera roller får alla behörigheter som någon av dem ger.

## Roll {#templatePerm-roleSlug}

Rollen som får behörigheterna. Listan visar projektets roller, delade roller och inbyggda roller.
Fältet är obligatoriskt och en roll kan bara ha en tilldelning på en mall: servern avvisar en
andra.

Rollen i en sparad tilldelning kan inte ändras. Servern behåller rollen och sparar bara
behörigheterna oavsett vad du väljer här. För att ge behörigheterna till en annan roll tar du bort
den här tilldelningen ur listan och lägger till en ny.

## Behörigheter {#templatePerm-permissionsTitle}

Vad en medlem med den här rollen får göra med mallen:

- **Kan se den här mallen**: mallen visas i mallistan tillsammans med sina uppgifter och deras
  loggar.
- **Kan köra den här mallen**: starta uppgifter från mallen samt stoppa, bekräfta eller avvisa
  dess uppgifter.
- **Kan redigera den här mallen**: ändra och ta bort mallen, stoppa alla dess uppgifter och
  hantera dessa behörigheter.

Att köra eller redigera inkluderar att se mallen: när du markerar någon av dem markeras **Kan se
den här mallen** automatiskt och kan inte avmarkeras. Lämna alla rutor avmarkerade för att spara
en tilldelning som inte ger någon behörighet.
