---
form: src/views/project/Settings.vue, src/components/ProjectForm.vue
skip: newProject-demo
---

# Projektinställningar

Inställningarna för projektet som helhet: dess namn, hur många av dess uppgifter som får köras
samtidigt och om det skickar aviseringar. Riskzonen nedanför formuläret innehåller åtgärder som
påverkar hela projektet: säkerhetskopiering, cache och borttagning. Ändringar i formuläret börjar
gälla efter **Spara**.

## Projektnamn {#newProject-name}

Namnet som projektet visas under i projektmenyn högst upp i sidofältet. Fältet är obligatoriskt.

## Max antal parallella uppgifter {#newProject-maxParallelTasks}

Hur många uppgifter i det här projektet som får köras samtidigt. En uppgift som startas över
gränsen väntar i kön tills någon av de pågående uppgifterna avslutas.

Lämna fältet tomt eller ange `0` för ingen egen gräns. Gränsen för hela servern, som ställs in av
administratören, gäller i båda fallen.

## Default execution environment {#newProject-defaultExecutionEnvironment}

Miljön för uppgifterna från mallar där valet **Default** är kvar. Med **Not set** körs sådana
uppgifter utan miljö.

Fältet visar projektets miljöer, som hanteras på sidan **Execution Environments**. Det visas bara
när serverns abonnemang omfattar dem.

## Chatt-ID för Telegram {#newProject-tg}

Valfritt. Telegram-chatten som tar emot aviseringar för det här projektet. Om fältet är tomt
skickas aviseringarna till chatten som är inställd för hela servern.

Fältet har bara effekt när administratören har slagit på Telegram-aviseringar för servern och
aviseringar är tillåtna för det här projektet.

## Tillåt aviseringar för det här projektet {#newProject-alert}

Slår på aviseringar för uppgifterna i det här projektet. Vart aviseringarna skickas ställs in för
hela servern av administratören: e-post, Telegram, Slack, Rocket.Chat, Microsoft Teams, DingTalk
eller Gotify.

- Ett e-postmeddelande skickas när en uppgift misslyckas, till de projektmedlemmar som får se
  uppgiften och har aviseringar påslagna på sitt konto.
- Ett meddelande till chattjänsterna skickas när en uppgift lyckas, misslyckas eller väntar på
  bekräftelse.

En uppgiftsmall kan hindra sina lyckade eller misslyckade uppgifter från att skicka aviseringar.

## Test Alerts {#settings-testAlerts}

Skickar en testavisering genom varje kanal som servern har slagit på, så att du kan kontrollera
att aviseringarna för det här projektet kommer fram.

Knappen fungerar bara när **Tillåt aviseringar för det här projektet** är markerad och sparad.
Markera den och klicka på **Spara** först.

## Säkerhetskopiera projekt {#settings-exportProject}

Laddar ner en JSON-fil med projektets konfiguration: uppgiftsmallar, inventeringar, kodarkiv,
variabelgrupper, nycklar, scheman, integrationer och övriga objekt som ställts in i det. Filen kan
återskapas som ett projekt med **Återställ projekt** i projektmenyn högst upp i sidofältet.

Filen utelämnar hemligheterna i nycklar och hemligheterna på fliken **Hemligheter** i
variabelgrupperna: de måste fyllas i igen efter en återställning. Allt annat kopieras som det är,
även lösenord som skrivits in direkt i ett annat fält: en kodarkivsadress med lösenord, texten i
en statisk inventering samt värden i vanliga variabler och miljövariabler. Kontrollera filen efter
sådana värden innan du delar den. Uppgiftshistoriken ingår inte i säkerhetskopian.

## Rensa cache {#settings-clearCache}

Tar bort filerna som Semaphore sparar på servern för det här projektet, till exempel sina kopior
av kodarkiven. De laddas ner på nytt när nästa uppgift startas.

Använd detta när en uppgift misslyckas på grund av en inaktuell eller trasig kopia av ett
kodarkiv. Åtgärden går inte att ångra och påverkar inte projektets inställningar.

## Ta bort projekt {#settings-deleteProject}

Tar bort projektet med allt innehåll: uppgiftsmallar, uppgiftshistorik, inventeringar, kodarkiv,
variabelgrupper, nycklar och scheman. Semaphore ber om bekräftelse först.

Ett borttaget projekt kan inte återställas. Ladda ner en säkerhetskopia innan du tar bort ett
projekt som du kan komma att behöva igen.
