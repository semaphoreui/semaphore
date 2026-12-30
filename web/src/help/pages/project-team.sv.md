---
form: src/views/project/Team.vue
skip: team-rowRolesSelect
---

# Team

Projektets medlemmar och rollerna de har. En roll avgör vad en medlem får göra i projektet: köra
uppgifter, ändra mallar och andra resurser samt hantera teamet. En medlem kan ha flera roller och
får alla behörigheter som någon av dem ger.

- **Ny teammedlem** lägger till en användare i projektet med en roll. Knappen visas för medlemmar
  som får hantera teamet.
- Kolumnen **Roll** ändrar en medlems roller direkt utan att du behöver spara. En medlem som inte
  får hantera teamet ser rollerna utan att kunna ändra dem.
- En roll med ett hänglås kommer från en grupp som användaren tillhör i LDAP eller OIDC, mappad
  till den rollen av administratören. Den kan inte tas bort här: den försvinner när användaren
  lämnar gruppen eller mappningen tas bort.
- Projektet behöver minst en Owner. Semaphore vägrar ta bort den sista Owner-medlemmen eller ta
  bort rollen Owner från den, om inte en administratör i Semaphore gör det.
- **Lämna projekt** tar dig ur projektet. Knappen visas bara när administratören tillåter
  medlemmar att lämna projekt; den sista Owner-medlemmen kan inte heller lämna.
