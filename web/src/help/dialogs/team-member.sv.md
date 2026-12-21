---
form: src/components/TeamMemberForm.vue
---

# Ny teammedlem

Lägger till en användare i projektet med en roll. Rollen avgör vad medlemmen får se och göra i
projektet; inget annat på användarens konto ändras. Om administratören har aktiverat inbjudningar
får användaren i stället en inbjudan och blir medlem när den har accepterats.

## E-post eller användarnamn {#teamMember-inviteType}

Visas när användare kan bjudas in både via e-post och via användarnamn.

Hur du väljer personen: **E-post** för att bjuda in en e-postadress, eller **Användarnamn** för
att välja en användare som redan har ett konto på den här servern för Semaphore.

## E-post {#teamMember-email}

Visas när personen bjuds in via e-post.

E-postadressen till personen som ska bjudas in. Personen blir medlem i projektet när inbjudan har
accepterats.

## Användare {#teamMember-userId}

Visas när personen väljs via användarnamn.

Användaren som ska läggas till, listad med användarnamn och fullständigt namn. Fältet är
obligatoriskt. Listan visar alla användare på servern för Semaphore som ännu inte är medlemmar i
projektet: en person utan konto måste först få ett av en administratör.

## Roll {#teamMember-role}

Vad medlemmen får göra i projektet. Fältet är obligatoriskt. De inbyggda rollerna:

- **Owner**: allt, inklusive projektets inställningar, dess team och borttagning av projektet.
- **Manager**: kör uppgifter och arbetsflöden, godkänner arbetsflöden samt skapar, ändrar och tar
  bort uppgiftsmallar, inventeringar, nycklar, kodarkiv, variabelgrupper, scheman, integrationer
  och arbetsflöden. En manager kan inte ändra projektets inställningar eller dess team.
- **Task Runner**: ser projektet, kör uppgifter och arbetsflöden och godkänner arbetsflöden. En
  task runner kan inte ändra någonting i projektet.
- **Guest**: ser projektet, dess uppgifter och deras loggar och kan inte ändra någonting.

Listan visar även roller som skapats för det här projektet (**Projektroller**) och roller som
delas mellan alla projekt (**Delade roller**). En sådan roll ger de behörigheter som ställts in
för den på sidan Roller. En inbjudan kan bara innehålla en inbyggd roll.

En medlem som kan hantera teamet får tilldela vilken roll som helst, inklusive **Owner**.
Dialogrutan tilldelar en roll; lägg till fler efteråt i kolumnen **Roll** i teamlistan.
