---
form: src/components/RunnerForm.vue
---

# Redigera runner

En runner är en separat `semaphore runner`-process som kör uppgifter på sin egen maskin i stället
för på servern för Semaphore. En uppgift skickas till en runner när servern är konfigurerad för
att köra uppgifter på runners, eller när uppgiftsmallen eller dess inventering har en runner-tagg.
Servern väljer då en runner som är aktiverad, registrerad, online och inte har nått sin gräns för
parallella uppgifter: projektets runners först, därefter globala runners, i slumpmässig ordning
inom varje grupp. Om alla matchande runners är offline eller upptagna väntar uppgiften i kön; om
ingen runner matchar alls misslyckas uppgiften.

## Namn {#runner-name}

Obligatoriskt. Namnet som runnern visas under på sidan Runners, till exempel värden den körs på.
Det påverkar inte vilka uppgifter runnern får.

## Tags {#runner-tags}

Tillgängligt i Semaphore Pro; i andra utgåvor är fältet låst.

Taggarna som styr vilka uppgifter den här runnern får. En uppgift med en runner-tagg skickas bara
till de runners som har den taggen; uppgiftsmallens tagg har företräde framför inventeringens
tagg. Skriv en tagg och tryck på Enter, eller välj en som används av andra runners. Tomma och
upprepade taggar tas bort vid sparning.

En projektrunner behöver minst en tagg om inte **Är standard** är markerad.

## Är standard {#runner-isDefault}

En uppgift utan runner-tagg skickas bara till runners som är markerade som standard. Avmarkera
kryssrutan för en runner som bara ska ta uppgifter med någon av sina taggar.

Kryssrutan är markerad för en ny global runner och avmarkerad för en ny projektrunner.

## Registrera {#runner-registered}

Visas när du skapar en runner.

- Markerad (standard): servern skapar runnern med dess token. Efter **Skapa** visar dialogrutan
  token och kommandona för att starta runnern med den.
- Avmarkerad: runnern skapas utan token. Senare klickar du på **Generera ny registreringstoken**
  (ikonen med två pilar) på runnerns rad för att få en engångstoken som gäller i en timme och
  registrerar runnern med `semaphore runner register`.

En oregistrerad runner får inga uppgifter.

## Webhook {#runner-webhook}

Valfritt. En URL som servern anropar när den tilldelar en uppgift till den här runnern, till
exempel för att starta runnern vid behov. Servern skickar en `POST`-begäran med JSON-innehåll:

```json
{"action": "start", "project_id": 1, "task_id": 42, "template_id": 7, "runner_id": 3}
```

URL:en måste svara med status 200 eller 204 inom 30 sekunder, annars misslyckas uppgiften. En
runner med webhook behandlas alltid som online, även om den inte har anropat servern nyligen.
Lämna fältet tomt för en runner som alltid är igång.

## Max antal parallella uppgifter {#runner-maxParallelTasks}

Antalet uppgifter som runnern får köra samtidigt. När gränsen nås skickas nästa uppgift till en
annan matchande runner eller väntar i kön. Lämna fältet tomt eller ange `0` för ingen gräns.

## Aktiverad {#runner-active}

Endast en aktiverad runner tar emot nya uppgifter. Avmarkera kryssrutan för att ta runnern ur
drift utan att ta bort den; reglaget i listan över runners gör samma sak.

Kryssrutan är avmarkerad för en ny runner: markera den eller aktivera runnern senare i listan.
