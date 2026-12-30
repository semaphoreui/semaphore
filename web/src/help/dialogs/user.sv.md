---
form: src/components/UserForm.vue, src/components/GlobalRoleAssignments.vue
---

# Redigera användare

En användare är ett konto som loggar in i Semaphore. Fliken **Inställningar** innehåller kontots
profil och flaggor; **Spara** skriver dem. Fliken **Säkerhet** innehåller lösenord,
tvåfaktorsautentisering och kopplade inloggningskonton, och fliken **Roller** innehåller
användarens globala roller: båda träder i kraft omedelbart utan **Spara**. Vad en användare får
göra inne i ett projekt ställs in på projektets sida **Team**, inte här.

## Namn {#user-name}

Användarens fullständiga namn, som visas i sidofältet och i listorna över användare och
projektmedlemmar. Fältet är obligatoriskt.

För en **Extern** användare hämtar Semaphore namnet från identitetsleverantören vid inloggning om
leverantören skickar ett, så en ändring här kan skrivas över vid nästa inloggning.

## Användarnamn {#user-username}

Användarens inloggningsnamn. Fältet är obligatoriskt. Användaren loggar in med användarnamnet
eller e-postadressen och lösenordet.

Användarnamnet för en **Extern** användare kan inte ändras: servern vägrar spara ändringen.

## E-post {#user-email}

Användarens e-postadress. Fältet är obligatoriskt. Semaphore skickar användarens
uppgiftsaviseringar dit, och en autentiseringsapp visar den som kontots namn. Den är privat: bara
användaren och de som får hantera användare ser den.

För en **Extern** användare kommer e-postadressen från identitetsleverantören: fältet är
skrivskyddat och Semaphore uppdaterar adressen vid varje inloggning.

## Lösenord {#user-password}

Visas när en ny användare skapas.

Lösenordet som användaren loggar in med. Fältet är obligatoriskt, utom för en **Extern** användare
som inte har något lösenord i Semaphore. För att byta lösenord för en befintlig användare använder
du **Change password** på fliken **Säkerhet**.

## Skicka aviseringar {#user-alert}

Skickar ett e-postmeddelande till användaren när en uppgift misslyckas i ett projekt där användaren
får se uppgiften. Projektet måste tillåta aviseringar och serveradministratören måste ha slagit på
e-postaviseringar. En uppgiftsmall kan hindra sina misslyckade uppgifter från att skicka
aviseringar.

Flaggan påverkar inte projektets aviseringar till Telegram, Slack och övriga chattjänster.

## Administratör {#user-admin}

Visas när du är administratör.

En administratör får göra allt på servern: hantera användare, globala roller och
serverinställningar samt öppna alla projekt med fulla rättigheter.

Du kan inte ta bort flaggan från ditt eget konto, och servern behåller alltid minst en
administratör: den vägrar ta bort flaggan från den sista.

## Pro user {#user-pro}

Visas i Pro-utgåvan. Endast en administratör kan ändra flaggan.

Ger användaren en användarplats i Pro-prenumerationen. Prenumerationen har ett fast antal
Pro-användare: när gränsen är nådd vägrar servern spara flaggan. Utan en aktiv prenumeration har
flaggan ingen effekt.

## Extern {#user-external}

Visas när du är administratör. Kan bara anges när användaren skapas.

En extern användare loggar in via LDAP eller OpenID Connect, inte med ett lösenord i Semaphore:
lösenordsfältet är inaktiverat och inloggning med lösenord avvisas. Namn och e-post hämtas från
identitetsleverantören vid varje inloggning. Lämna rutan avmarkerad för en användare som loggar in
med lösenord.

## Change password {#user-changePassword}

Visas på fliken **Säkerhet** för en befintlig användare som inte är **Extern**, när servern
tillåter inloggning med lösenord.

Öppnar en dialogruta för att ange ett nytt lösenord. För att byta ditt eget lösenord måste du ange
det nuvarande; för att återställa en annan användares lösenord behöver du inte göra det.

## Time-based one-time password {#user-totp}

Visas på fliken **Säkerhet** när administratören har slagit på tvåfaktorsautentisering för
servern.

Slår på tvåfaktorsautentisering för den här användaren. När du slår på reglaget skapar Semaphore
omedelbart en hemlighet och visar den som en QR-kod: skanna den med en autentiseringsapp. Därefter
kräver inloggningen koden från appen efter lösenordet.

När servern tillåter återställning visas en återställningskod under QR-koden. Den visas bara en
gång: kopiera den och förvara den säkert. Att slå av reglaget tar bort hemligheten omedelbart.

## LDAP-leverantör {#user-ldapProvider}

Visas på fliken **Säkerhet** för ditt eget konto när servern har en LDAP-leverantör som ditt konto
ännu inte är kopplat till.

LDAP-servern att koppla ditt konto till när det finns flera.

## LDAP username {#user-ldapUsername}

Visas tillsammans med **LDAP-leverantör**.

Ditt användarnamn på LDAP-servern. Kopplingen låter dig logga in på det här kontot även via LDAP.

## LDAP password {#user-ldapPassword}

Visas tillsammans med **LDAP-leverantör**.

Ditt lösenord på LDAP-servern. Semaphore använder det en gång för att kontrollera att LDAP-kontot
är ditt och sparar det inte.

## Link {#user-ldapLink}

Visas tillsammans med **LDAP-leverantör**.

Kopplar ditt konto till LDAP-kontot ovan. Kopplingen avvisas om inloggningsuppgifterna är fel, om
LDAP-kontot redan är kopplat till en annan användare eller om ditt konto redan är kopplat till den
leverantören. Ett kopplat konto visas under **Kopplade konton**; stäng dess bricka för att koppla
bort det.

## Global roll {#global-role-select}

Visas på fliken **Roller** för en befintlig användare i Pro-utgåvan när du får hantera globala
roller.

En global roll att tilldela användaren, bland de roller som användaren ännu inte har. En global
roll ger behörigheter över hela servern: att hantera användare, globala roller eller
serverinställningar, eller att läsa granskningsloggen. Globala roller skapas på fliken **Globala
roller** på sidan Användare.

## Tilldela {#globalRoleAssign-assign}

Visas tillsammans med **Global roll**.

Tilldelar användaren den valda rollen omedelbart. Rollerna som användaren har listas nedanför,
var och en med en knapp för att ta bort den. **Effektiva globala behörigheter** visar vad
användaren i slutändan får göra och var varje behörighet kommer ifrån.
