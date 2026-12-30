---
form: src/components/WorkflowRunDialog.vue
---

# Kör arbetsflöde

Startar en körning av arbetsflödet när du har besvarat dess formulärvariabler. Dialogrutan öppnas
bara för ett arbetsflöde med formulärvariabler: ett arbetsflöde utan sådana startar omedelbart.
Efter **Kör** öppnas sidan för den nya körningen; om servern avvisar värdena förblir dialogrutan
öppen med dina svar.

## Variabler {#workflowRunDialog-survey}

Ett fält per formulärvariabel i arbetsflödet, i formulärets ordning och med standardvärdet
ifyllt. Ett fält markerat med `*` är obligatoriskt, ett Integer-fält tar bara emot siffror och ett
listfält tar emot ett värde eller, om variabeln tillåter flera, valfritt antal. **Kör** startar
ingenting förrän varje fält är giltigt.

Värdena sparas tillsammans med körningen och visas på dess sida under **Variabler**. En uppgift i
arbetsflödet får dem inte automatiskt: en variabel i dess mall tar bara emot ett värde när noden
binder den till en arbetsflödesvariabel. Namnet i sig levererar ingenting.

Ett arbetsflödesformulär innehåller inga hemligheter, eftersom körningen sparar sina värden i
klartext. Lägg lösenord och tokens i en nyckel eller en variabelgrupp i stället.
