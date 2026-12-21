---
form: src/components/RestoreProjectForm.vue
---

# Återställ projekt...

Skapar ett nytt projekt från en säkerhetskopia som gjorts med **Säkerhetskopiera projekt** på ett
projekts inställningssida. Det nya projektet får uppgiftsmallar, inventeringar, kodarkiv,
variabelgrupper, nycklar, scheman, integrationer och övriga objekt som finns i säkerhetskopian,
och du blir dess ägare. Endast en administratör kan återställa ett projekt, om inte
serveradministratören tillåter alla användare att skapa projekt.

## Projektnamn {#restoreProject-name}

Namnet på det nya projektet. Fältet är obligatoriskt och ersätter namnet som står i
säkerhetskopiefilen.

Namnet måste skilja sig från namnen på alla befintliga projekt på servern: servern avvisar en
återställning under ett namn som redan används.

## Säkerhetskopiefil {#restoreProject-file}

JSON-filen för säkerhetskopian. Välj filen innan du klickar på **Återställ**.

En säkerhetskopia utelämnar hemligheterna i nycklar och hemligheterna på fliken **Hemligheter** i
variabelgrupperna: efter återställningen visar Semaphore hur många nycklar som är tomma och
behöver få sina hemligheter ifyllda på nytt, och även variabelgruppernas hemligheter måste fyllas
i igen. Ett lösenord som skrivits in direkt i ett annat fält, till exempel i ett kodarkivs adress,
återställs som det står i filen. Projektmedlemmar och uppgiftshistorik ingår inte i
säkerhetskopian. En säkerhetskopia skapad av en nyare version av Semaphore avvisas.
