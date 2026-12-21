---
form: src/components/KeyForm.vue
---

# Redigera nyckel

En nyckel i nyckelarkivet innehåller en inloggningsuppgift som projektet använder utan att visa
den: SSH-nyckeln eller lösenordet som Ansible loggar in på värdar med, inloggningsuppgifterna för
ett Git-kodarkiv, lösenordet för ett Ansible-valv eller hemligheten för en integration.
Inventeringar, kodarkiv, uppgiftsmallar och integrationer hänvisar till en nyckel via dess namn.
När hemligheten har sparats skickas den aldrig tillbaka till webbläsaren.

## Nyckelnamn {#key-name}

Namnet som nyckeln visas under i nyckelarkivet och i nyckelväljarna för inventeringar, kodarkiv,
uppgiftsmallar och integrationer. Fältet är obligatoriskt. Välj ett namn som visar vad nyckeln ger
åtkomst till, till exempel `Driftsättningsnyckel för webbservrar`.

## Källa {#key-source}

Var nyckelns hemlighet lagras. Flikarna:

- **Local**: hemligheten skrivs in i den här dialogrutan och lagras i databasen för Semaphore,
  krypterad om administratören har angett en krypteringsnyckel för åtkomstnycklar. Det här är
  standardvalet.
- **Storage**: hemligheten lagras i en extern hemlighetslagring för projektet, vald under
  **Storage** nedan. Fliken finns endast i utgåvan Pro. Lagringarna konfigureras på fliken
  **Lagringar** i nyckelarkivet.
- **Env**: hemligheten läses från en miljövariabel i serverprocessen för Semaphore. Skriv
  variabelns namn i fältet under flikarna.
- **File**: hemligheten läses från en fil på servern för Semaphore. Skriv den absoluta sökvägen
  till filen i fältet under flikarna. Filen måste ligga inne i serverns hemlighetskatalog
  (`dirs.secrets` i konfigurationen, `/tmp/semaphore` som standard); en sökväg utanför den eller
  en sökväg med `..` misslyckas när nyckeln används. En avslutande radbrytning i filen tas bort.

Med **Env** och **File** skriver Semaphore aldrig hemligheten: värdet läses varje gång en uppgift
använder nyckeln, så du ändrar hemligheten där den lagras. Värdet måste passa nyckelns **Typ**. En
nyckel av typen **Sträng** tar värdet som det är. En nyckel av typen **SSH-nyckel** eller
**Inloggning med lösenord** förväntar sig JSON med fälten för den typen, till exempel:

```json
{"login": "deploy", "password": "s3cret"}
```

```json
{"login": "deploy", "passphrase": "", "private_key": "-----BEGIN OPENSSH PRIVATE KEY-----\n..."}
```

När du redigerar en nyckel är flikarna låsta tills **Åsidosätt** markeras. En nyckel som
synkroniserats från en hemlighetslagring behåller sin källa, och dess namn och typ kan inte
ändras.

## Storage {#key-sourceStorageId}

Visas när fliken **Storage** är vald.

Projektets hemlighetslagring som förvarar hemligheten: HashiCorp Vault, OpenBao, Devolutions
Server, AWS Secrets Manager eller Azure Key Vault, konfigurerad på fliken **Lagringar** i
nyckelarkivet.

- En lagring som inte är skrivskyddad tar emot hemligheten du skriver in i den här dialogrutan:
  Semaphore skriver den dit när du sparar. Om du tar bort nyckeln tas hemligheten bort från
  lagringen också. En nyckel i en sådan lagring kan inte flyttas till en annan lagring senare.
- En skrivskyddad lagring läses bara. Dialogrutan visar då inga fält för hemligheten, och
  Semaphore läser den från lagringen varje gång en uppgift använder nyckeln.

## Source Key {#key-sourceStorageKey}

Visas när en **Storage** har valts.

Var hemligheten finns i den lagringen, till exempel sökvägen till hemligheten i HashiCorp Vault.

## Typ {#key-type}

Vilken typ av inloggningsuppgift nyckeln innehåller. Fältet är obligatoriskt och fälten nedanför
ändras beroende på typ.

- **SSH-nyckel**: en privat nyckel, med valfritt inloggningsnamn och lösenfras. Ansible ansluter
  till värdarna med den och Git klonar kodarkiv med en `ssh`-URL med den.
- **Inloggning med lösenord**: ett användarnamn och ett lösenord. Ansible ansluter till värdarna
  eller byter användare med dem (**Sudo-uppgifter** i en inventering); Git klonar ett
  `https`-kodarkiv med dem; lösenordet öppnar ett Ansible-valv i en uppgiftsmall.
- **Sträng**: ett enskilt hemligt värde utan användarnamn: en token, en API-nyckel eller ett
  lösenord. Använd det för en integrationshemlighet. Det kan inte användas som SSH-nyckel,
  sudo-uppgifter, valvlösenord eller åtkomstnyckel till ett kodarkiv.
- **Ingen**: inga inloggningsuppgifter. Använd det för ett kodarkiv som inte kräver inloggning
  (ett publikt `https`-kodarkiv, en `file`-URL eller en lokal sökväg) och för en inventering vars
  värdar inte behöver några inloggningsuppgifter eller definierar anslutningen själva.

## Användarnamn {#key-loginPasswordLogin}

Visas när typen är **Inloggning med lösenord**. Valfritt.

Inloggningsuppgiftens användarnamn.

- Ansible ansluter till värdarna som den här användaren (`--user`); som **Sudo-uppgifter** i en
  inventering är det användaren som Ansible byter till (`--become-user`). Om fältet är tomt
  använder Ansible användaren som anges i inventeringen eller i dess egen konfiguration.
- För ett `https`-kodarkiv loggar Git in med det här användarnamnet och lösenordet. Lämna det tomt
  för en token som Git-servern tar emot ensam: lösenordet skickas då som användarnamn.

## Lösenord {#key-loginPasswordPassword}

Visas när typen är **Inloggning med lösenord**. Obligatoriskt.

Inloggningsuppgiftens lösenord. Semaphore besvarar lösenordsfrågorna i Ansible med det:
SSH-lösenordet (`--ask-pass`) för användaruppgifter, `become`-lösenordet (`--ask-become-pass`) för
sudo-uppgifter och valvlösenordet för ett Ansible-valv. För ett `https`-kodarkiv är det lösenordet
eller åtkomsttoken för Git-servern.

## Värde {#key-stringValue}

Visas när typen är **Sträng**. Obligatoriskt.

Själva det hemliga värdet, till exempel token som en integration kontrollerar inkommande begäranden
mot. Det lagras exakt som det skrivs in.

## Användarnamn {#key-sshLogin}

Visas när typen är **SSH-nyckel**. Valfritt.

Användaren som Ansible ansluter till värdarna som (`--user`). Om fältet är tomt använder Ansible
användaren som anges i inventeringen eller i dess egen konfiguration.

För ett Git-kodarkiv anger du användaren i kodarkivets URL i stället, som i
`git@github.com:org/repo.git`.

## Passphrase {#key-sshPassphrase}

Visas när typen är **SSH-nyckel**. Valfritt.

Lösenfrasen som den privata nyckeln är krypterad med. Lämna fältet tomt för en nyckel utan
lösenfras. En felaktig lösenfras gör att varje uppgift som använder nyckeln misslyckas när nyckeln
läses in. En nyckel som genereras av Semaphore har ingen lösenfras: det som står i det här fältet
ignoreras då.

## Generate SSH Key {#key-generateSshKey}

Visas när typen är **SSH-nyckel**.

Semaphore skapar ett nytt nyckelpar när du sparar: en 2048-bitars privat RSA-nyckel som sparas i
nyckeln, och dess publika nyckel som visas en gång i en dialogruta efter sparning och därefter
under **Publik nyckel** varje gång du redigerar nyckeln. Lägg till den publika nyckeln i
`~/.ssh/authorized_keys` på värdarna, eller som driftsättningsnyckel för Git-kodarkivet.

Fältet för den privata nyckeln är låst medan kryssrutan är markerad. På en befintlig nyckel
markerar du **Åsidosätt** först: det gamla nyckelparet ersätts. En nyckel vars hemlighet läses från
**Env**, **File** eller en skrivskyddad lagring kan inte genereras, eftersom Semaphore inte har
någonstans att skriva den.

## Privat nyckel {#key-sshPrivateKey}

Visas när typen är **SSH-nyckel**. Obligatoriskt om inte **Generate SSH Key** är markerad.

Den privata nyckeln i OpenSSH- eller PEM-format, inklusive raderna `BEGIN` och `END`. För en
uppgift laddar Semaphore in den i en egen SSH-agent som Ansible och Git använder under uppgiftens
gång.

## Publik nyckel {#key-publicKey}

Visas när du redigerar en SSH-nyckel som Semaphore har genererat, medan **Åsidosätt** inte är
markerad.

Den publika delen av det genererade nyckelparet. **Visa** fäller ut den och kopieringsknappen
lägger den i urklipp. Lägg till den i `~/.ssh/authorized_keys` på värdarna, eller som
driftsättningsnyckel för Git-kodarkivet.

Det är den publika nyckeln för det par som Semaphore genererade senast. När du ersätter den
privata nyckeln manuellt med **Åsidosätt** stämmer den visade nyckeln inte längre överens med den.

## Åsidosätt {#key-overrideSecret}

Visas när du redigerar en befintlig nyckel.

Semaphore visar aldrig en sparad hemlighet igen, så fälten för hemligheten är tomma och låsta.
Markera kryssrutan för att ersätta hemligheten: källan, typen och fälten för hemligheten öppnas
och allt i dem sparas på nytt, så fyll i hela hemligheten igen, inte bara den del som ändras. Utan
den ändrar sparningen bara nyckelns namn.

Att spara en nyckel tar också bort de kopior som servern för Semaphore lagrar av de kodarkiv som
använder nyckeln: nästa uppgift klonar dem på nytt.
