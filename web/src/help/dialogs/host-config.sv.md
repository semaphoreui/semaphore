---
form: src/components/HostConfigForm.vue
---

# Redigera mappning

En mappning talar om för Semaphore vilken inloggningsuppgift från nyckelarkivet som ska användas
för en SSH-värd eller en Git-URL. Ett kodarkiv har en egen nyckel, men en uppgift kan också
behöva nå andra servrar: submoduler, roller och samlingar i `requirements.yml`, Terraform-moduler
och inventeringsarkiv. Projektets mappningar gäller för varje Git- och SSH-anslutning i dess
uppgifter samt för de Git-kommandon som Semaphore kör för projektet, till exempel kontrollen av
nya commits i ett kodarkiv. Inga filer i ditt kodarkiv ändras.

## Typ {#hostConfigForm-type}

Vad mappningen matchar:

- **Värd**: ett SSH-värdnamn. Varje SSH-anslutning i en uppgift till den värden använder
  mappningens nyckel: Git över SSH samt Ansible vid anslutning till en inventeringsvärd med det
  namnet. Mappningen har företräde framför serverns SSH-konfiguration för samma värd.
- **URL**: en Git-URL eller början av en. Git ansluter till varje kodarkiv under den URL:en med
  mappningens inloggningsuppgift.

Att växla till **Värd** rensar en **Inloggningsuppgift** som en värdmappning inte kan använda.

## Värd eller URL {#hostConfigForm-host}

Fältet är obligatoriskt. Endast en mappning av en given typ får finnas för varje värd eller URL.

För **Värd**: värdnamnet exakt som Git eller Ansible ansluter till det, till exempel `github.com`
eller `10.0.0.21`. Endast bokstäver, siffror, punkter, bindestreck och understreck: ingen användare,
ingen port och inga jokertecken.

För **URL**: en adress som börjar med `https://` eller `http://`, utan inloggningsnamn i adressen
och utan mellanslag, citattecken eller `=`. Ange ett helt kodarkiv eller ett prefix som slutar med
`/` för att täcka en grupp av kodarkiv:

```
https://github.com/acme/
https://github.com/acme/infra.git
```

När flera mappningar matchar vinner den längsta: kodarkivsmappningen ovan åsidosätter mappningen
för `acme` för just det kodarkivet.

Med en SSH-nyckel gör en URL-mappning att Git ansluter över SSH till värden i URL:en på port `22`,
oavsett vilken port som anges i URL:en.

## Inloggningsuppgift {#hostConfigForm-sshKeyId}

Nyckeln från nyckelarkivet som används för anslutningarna mappningen matchar. Fältet är
obligatoriskt.

- **Värd** accepterar endast en **SSH-nyckel**. Om nyckeln har ett inloggningsnamn ansluter SSH
  som den användaren.
- **URL** accepterar en **SSH-nyckel** eller **Inloggning med lösenord**. En SSH-nyckel ansluter
  med sitt inloggningsnamn, eller som `git` om den saknar ett. Inloggning med lösenord fungerar
  bara med en `https://`-URL; för en token lägger du in token som lösenord och lämnar
  användarnamnet tomt.

Inloggning med lösenord skickas till Git via miljön och inte på kommandoraden, och uppgiftsloggen
visar bara den ursprungliga URL:en.
