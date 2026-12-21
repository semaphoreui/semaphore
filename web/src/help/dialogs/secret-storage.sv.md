---
form: src/components/SecretStorageForm.vue, src/components/SecretSourceToggle.vue
skip: secretStorageSync-syncInterval
---

# Redigera hemlighetslagring

En hemlighetslagring är en extern hemlighetshanterare som Semaphore sparar hemligheter i och
läser dem från: HashiCorp Vault, OpenBao, Devolutions Server, AWS Secrets Manager eller Azure Key
Vault. En variabelgrupp som skapas med en lagring förvarar sina hemligheter där, och en lagring
med synkronisering påslagen importerar sina hemligheter till projektets nyckelarkiv. Typen av
lagring väljs i menyn **Ny lagring** och kan inte ändras i den här dialogrutan; fälten nedan beror
på valet.

## Namn {#secretStorage-name}

Namnet som lagringen visas under på fliken **Lagringar** i nyckelarkivet och i väljaren
**Secret storage** för en ny variabelgrupp. Fältet är obligatoriskt.

## Server URL {#secretStorage-vaultURL}

Visas när lagringen är HashiCorp Vault, OpenBao eller Devolutions Server.

Serverns adress inklusive protokoll, till exempel `https://vault.example.com:8200`. Fältet är
obligatoriskt.

## Mount {#secretStorage-vaultMount}

Visas när lagringen är HashiCorp Vault eller OpenBao. Valfritt.

Monteringssökvägen för den hemlighetsmotor som förvarar hemligheterna. Lämna fältet tomt för att
använda standardvärdet `secret`.

## Namespace {#secretStorage-vaultNamespace}

Visas när lagringen är HashiCorp Vault eller OpenBao. Valfritt.

Namnrymden där hemligheterna ligger. Namnrymder finns i Vault Enterprise och HCP Vault Dedicated
samt i OpenBao från version 2.3. Lämna fältet tomt för en server utan namnrymder.

## Hemlighetskälla {#secretSource-options}

Visas för alla typer av lagring ovanför den hemlighet som Semaphore loggar in med: **Token** för
Vault eller OpenBao, apphemligheten för Devolutions Server, den hemliga nyckeln för AWS eller
klienthemligheten för Azure.

Varifrån Semaphore hämtar den hemligheten:

- **Store in DB**: du skriver in hemligheten i den här dialogrutan; Semaphore krypterar den och
  lagrar den i sin databas.
- **From ENV**: du anger namnet på en miljövariabel på servern för Semaphore; hemligheten läses
  från den varje gång lagringen används.
- **From File**: du anger den absoluta sökvägen till en fil på servern för Semaphore; hemligheten
  läses från den varje gång, utan avslutande radbrytning. Filen måste ligga inne i serverns
  hemlighetskatalog (`dirs.secrets` i konfigurationen, `/tmp/semaphore` som standard), och en
  sökväg med `..` avvisas.

Att byta källa rensar fältet nedanför.

## Token {#secretStorage-vaultToken}

Visas när lagringen är HashiCorp Vault eller OpenBao och hemlighetskällan är **Store in DB**.

Den token som Semaphore autentiserar sig mot servern med. Den måste ha behörighet att läsa
hemligheterna och, om inte lagringen är **Read only**, att skriva och ta bort dem.

Fältet är obligatoriskt för en ny lagring. När du öppnar en befintlig lagring är det tomt: lämna
det tomt för att behålla den sparade token, skriv in en ny för att ersätta den.

## Miljövariabel / Sökväg till fil {#secretStorage-vaultTokenSource}

Visas när lagringen är HashiCorp Vault eller OpenBao och hemlighetskällan är **From ENV** eller
**From File**.

Namnet på miljövariabeln eller sökvägen till filen som innehåller token. Fältet är obligatoriskt
för en ny lagring.

## Skip TLS certificate verification {#secretStorage-dvlsInsecureTls}

Visas när lagringen är Devolutions Server.

Semaphore ansluter till servern utan att kontrollera dess TLS-certifikat. Vem som helst mellan
Semaphore och servern kan då läsa hemligheterna. Lämna detta avstängt och ge servern ett
certifikat som Semaphore litar på i stället.

## Vault ID {#secretStorage-dvlsKey}

Visas när lagringen är Devolutions Server.

ID för det valv i Devolutions Server som innehåller hemligheterna. Fältet är obligatoriskt för en
ny lagring.

## App Key {#secretStorage-dvlsAppKey}

Visas när lagringen är Devolutions Server.

Applikationsnyckeln för den applikationsidentitet som Semaphore loggar in med, vars hemlighet
anges i **Secret**. Fältet är obligatoriskt för en ny lagring.

## Secret {#secretStorage-dvlsSecret}

Visas när lagringen är Devolutions Server och hemlighetskällan är **Store in DB**.

Apphemligheten för applikationsidentiteten i **App Key**. Fältet är obligatoriskt för en ny
lagring. När du öppnar en befintlig lagring är det tomt: lämna det tomt för att behålla den
sparade hemligheten, skriv in en ny för att ersätta den.

## Miljövariabel / Sökväg till fil {#secretStorage-dvlsEnv}

Visas när lagringen är Devolutions Server och hemlighetskällan är **From ENV** eller **From File**.

Namnet på miljövariabeln eller sökvägen till filen som innehåller apphemligheten. Fältet är
obligatoriskt för en ny lagring.

## Region {#secretStorage-awsRegion}

Visas när lagringen är AWS Secrets Manager.

Den AWS-region där hemligheterna finns, till exempel `us-east-1`. Fältet är obligatoriskt.

## Endpoint URL {#secretStorage-awsEndpointURL}

Visas när lagringen är AWS Secrets Manager. Valfritt.

Adressen till API:et för Secrets Manager som ska anropas i stället för regionens standardslutpunkt,
till exempel en VPC-slutpunkt. Lämna fältet tomt för att använda standardslutpunkten hos AWS.

## Use IAM Role / Instance Profile {#secretStorage-awsUseIamRole}

Visas när lagringen är AWS Secrets Manager.

När detta är påslaget sparar Semaphore ingen åtkomstnyckel utan hämtar AWS-uppgifterna från miljön
där servern körs, till exempel instansens IAM-roll. Fälten för åtkomstnyckeln nedan inaktiveras då.

Att slå på detta tar bort den sparade åtkomstnyckeln när du sparar. Om du slår av det igen krävs
en ny **Secret Access Key**.

## Access Key ID {#secretStorage-awsAccessKeyId}

Visas när lagringen är AWS Secrets Manager. Inaktiverat när **Use IAM Role / Instance Profile** är
påslaget.

ID för åtkomstnyckeln som Semaphore loggar in med, till exempel `AKIAIOSFODNN7EXAMPLE`. Fältet är
obligatoriskt när IAM-rollen är avstängd. ID:t är ingen hemlighet: det lagras och visas som det är.

## Secret Access Key {#secretStorage-awsSecretKey}

Visas när lagringen är AWS Secrets Manager och hemlighetskällan är **Store in DB**. Inaktiverat
när **Use IAM Role / Instance Profile** är påslaget.

Åtkomstnyckelns hemlighet. Fältet är obligatoriskt för en ny lagring och efter att IAM-rollen har
slagits av. I övrigt är det tomt när du öppnar lagringen: lämna det tomt för att behålla den
sparade nyckeln, skriv in en ny för att ersätta den.

## Miljövariabel / Sökväg till fil {#secretStorage-awsSecretKeySource}

Visas när lagringen är AWS Secrets Manager och hemlighetskällan är **From ENV** eller
**From File**. Inaktiverat när **Use IAM Role / Instance Profile** är påslaget.

Namnet på miljövariabeln eller sökvägen till filen som innehåller den hemliga åtkomstnyckeln.
Fältet är obligatoriskt i samma fall som **Secret Access Key**.

## Vault URL {#secretStorage-azureVaultURL}

Visas när lagringen är Azure Key Vault.

Adressen till nyckelvalvet, till exempel `https://my-vault.vault.azure.net`. Fältet är
obligatoriskt.

## Tenant ID {#secretStorage-azureTenantId}

Visas när lagringen är Azure Key Vault.

ID för den klientorganisation i Microsoft Entra som applikationen som Semaphore loggar in som
tillhör. Fältet är obligatoriskt.

## Client ID {#secretStorage-azureClientId}

Visas när lagringen är Azure Key Vault.

Applikations-ID (klient-ID) för den applikationen. Den behöver åtkomst till nyckelvalvets
hemligheter. Fältet är obligatoriskt.

## Client Secret {#secretStorage-azureClientSecret}

Visas när lagringen är Azure Key Vault och hemlighetskällan är **Store in DB**.

Applikationens klienthemlighet. Fältet är obligatoriskt för en ny lagring. När du öppnar en
befintlig lagring är det tomt: lämna det tomt för att behålla den sparade hemligheten, skriv in en
ny för att ersätta den.

## Miljövariabel / Sökväg till fil {#secretStorage-azureClientSecretSource}

Visas när lagringen är Azure Key Vault och hemlighetskällan är **From ENV** eller **From File**.

Namnet på miljövariabeln eller sökvägen till filen som innehåller klienthemligheten. Fältet är
obligatoriskt för en ny lagring.

## Read only {#secretStorage-readonly}

När detta är påslaget läser Semaphore bara från lagringen. En hemlighet i en variabelgrupp kan inte
skapas eller ändras i den: sparningen misslyckas. Om du tar bort en hemlighet, nyckel eller
variabelgrupp i Semaphore ligger dess hemlighet kvar i lagringen.

När detta är avstängt skriver Semaphore hemligheterna från de variabelgrupper som använder
lagringen dit och tar bort dem därifrån tillsammans med grupperna.

## Sync keys enabled {#secretStorage-syncEnabled}

Slå på detta för att importera hemligheter från lagringen till projektets nyckelarkiv från de
sökvägar som angetts under **Synkroniseringssökvägar**. Importen körs när du klickar på lagringens
synkroniseringsknapp på fliken **Lagringar**, samt automatiskt med det intervall som anges i
**Synkroniseringssökvägar**.

En importerad nyckel markeras som synkroniserad: dess namn och typ kan inte ändras, och att ta
bort den i Semaphore lämnar hemligheten kvar i lagringen. Om du tar bort lagringen medan
synkronisering är påslagen tas även de importerade nycklarna bort.

## Synkroniseringssökvägar {#secretStorage-syncPaths}

Visas när **Sync keys enabled** är påslaget.

Öppnar dialogrutan med lagringens sökvägar att importera från och intervallet för den automatiska
importen. Siffran på knappen visar antalet sökvägar. Lagringens synkroniseringsknapp förblir
inaktiverad tills minst en sökväg har lagts till.

Dialogrutan har bara **Stäng**: det du ändrar i den sparas tillsammans med lagringen när du
klickar på **Spara** i den här dialogrutan (**Skapa** för en ny lagring).
