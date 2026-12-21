---
form: src/components/ChangePasswordForm.vue
---

# Byt lösenord

Anger ett nytt lösenord för att logga in i Semaphore med användarnamn och lösenord. Det nya
lösenordet börjar gälla när du klickar på **Spara**. En extern användare som loggar in via LDAP
eller OpenID Connect har inget lösenord att ändra här.

## Nuvarande lösenord {#changePassword-currentPassword}

Visas när du byter ditt eget lösenord.

Ditt nuvarande lösenord. Fältet är obligatoriskt: Semaphore kontrollerar det innan det nya
lösenordet sparas, så att en stulen session eller API-token inte kan användas för att ändra ditt
lösenord. Servern avvisar ändringen om lösenordet inte stämmer.

En administratör eller användarhanterare som återställer en annan användares lösenord ser inte det
här fältet.

## Lösenord {#changePassword-password}

Det nya lösenordet. Fältet är obligatoriskt. Klicka på ögonikonen för att visa vad du har skrivit.

Semaphore lagrar bara en hash av lösenordet.
