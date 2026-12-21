---
form: src/components/EditTemplatePermissionForm.vue
---

# Behörigheter för arbetsflöde

Ger en roll extra behörigheter för just det här arbetsflödet. En medlem som har rollen får dem
utöver de behörigheter som rollen har i hela projektet: en tilldelning här lägger bara till
behörigheter och tar aldrig bort någon. En medlem med flera roller får alla behörigheter som någon
av dem ger.

## Roll {#templatePerm-roleSlug}

Rollen som får behörigheterna. Listan visar projektets roller, delade roller och inbyggda roller.
Fältet är obligatoriskt och en roll kan bara ha en tilldelning på ett arbetsflöde: servern avvisar
en andra.

Rollen i en sparad tilldelning kan inte ändras. Servern behåller rollen och sparar bara
behörigheterna oavsett vad du väljer här. För att ge behörigheterna till en annan roll tar du bort
den här tilldelningen ur listan och lägger till en ny.

## Behörigheter {#templatePerm-permissionsTitle}

Vad en medlem med den här rollen får göra med arbetsflödet:

- **Kan se det här arbetsflödet**: arbetsflödet visas i listan över arbetsflöden tillsammans med
  sina körningar.
- **Kan köra det här arbetsflödet**: starta körningar av arbetsflödet.
- **Kan redigera det här arbetsflödet**: ändra och ta bort arbetsflödet samt hantera dessa
  behörigheter.
- **Kan godkänna det här arbetsflödet**: godkänna eller avvisa godkännandestegen i dess körningar.

Att köra, redigera eller godkänna inkluderar att se arbetsflödet: när du markerar någon av dem
markeras **Kan se det här arbetsflödet** automatiskt och kan inte avmarkeras. Lämna alla rutor
avmarkerade för att spara en tilldelning som inte ger någon behörighet.
