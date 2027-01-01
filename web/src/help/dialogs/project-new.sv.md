---
form: src/components/ProjectForm.vue
skip: newProject-defaultExecutionEnvironment
---

# Nytt projekt

Ett projekt samlar uppgiftsmallar, inventeringar, kodarkiv, variabelgrupper och nycklar för ett
arbetsområde, tillsammans med de personer som arbetar med det. Du blir ägare till det projekt du
skapar. Endast en administratör kan skapa ett projekt, om inte serveradministratören har tillåtit
alla användare att göra det. Alla inställningar nedan kan ändras senare på projektets
inställningssida.

## Projektnamn {#newProject-name}

Namnet som projektet visas under i projektmenyn högst upp i sidofältet. Fältet är obligatoriskt.

## Max antal parallella uppgifter {#newProject-maxParallelTasks}

Hur många uppgifter i det här projektet som får köras samtidigt. En uppgift som startas över
gränsen väntar i kön tills någon av de pågående uppgifterna avslutas.

Lämna fältet tomt eller ange `0` för ingen egen gräns. Gränsen för hela servern, som ställs in av
administratören, gäller i båda fallen.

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

## Demo {#newProject-demo}

Fyller det nya projektet med exempel för att testa Semaphore: det publika kodarkivet
`https://github.com/semaphoreui/semaphore-demo.git`, inventeringar, en nyckel för valvlösenord och
uppgiftsmallar för Ansible, OpenTofu, Terragrunt, Bash och PowerShell, sorterade i vyerna
**Bygg**, **Driftsätt** och **Tools**.

Lämna reglaget avstängt för ett projekt utan exempel: då får det bara nyckeln **Ingen** och vyn
**Alla**. Exemplen är vanliga objekt i projektet: redigera eller ta bort dem som du vill.
