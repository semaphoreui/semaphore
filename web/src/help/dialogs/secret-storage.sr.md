---
form: src/components/SecretStorageForm.vue, src/components/SecretSourceToggle.vue
skip: secretStorageSync-syncInterval
---

# Izmeni skladište tajni

Skladište tajni je spoljni menadžer tajni u kom Semaphore čuva tajne i iz kog ih čita: HashiCorp
Vault, OpenBao, Devolutions Server, AWS Secrets Manager ili Azure Key Vault. Grupa promenljivih
napravljena sa skladištem čuva svoje tajne tamo, a skladište sa uključenom sinhronizacijom uvozi
svoje tajne u Skladište ključeva projekta. Vrsta skladišta bira se u meniju **New Storage** i ne
može se promeniti u ovom dijalogu; polja ispod zavise od nje.

## Ime {#secretStorage-name}

Ime pod kojim je skladište prikazano na kartici **Storages** Skladišta ključeva i u biraču
**Secret storage** nove grupe promenljivih. Polje je obavezno.

## Server URL {#secretStorage-vaultURL}

Prikazuje se kada je skladište HashiCorp Vault, OpenBao ili Devolutions Server.

Adresa servera, sa šemom, na primer `https://vault.example.com:8200`. Polje je obavezno.

## Mount {#secretStorage-vaultMount}

Prikazuje se kada je skladište HashiCorp Vault ili OpenBao. Opciono.

Mount putanja secrets engine-a koji čuva tajne. Ostavite polje prazno da se koristi `secret`,
podrazumevana vrednost.

## Namespace {#secretStorage-vaultNamespace}

Prikazuje se kada je skladište HashiCorp Vault ili OpenBao. Opciono.

Namespace u kom su tajne. Namespace-ovi postoje u Vault Enterprise i HCP Vault Dedicated, i u
OpenBao od verzije 2.3. Ostavite polje prazno za server bez namespace-ova.

## Izvor tajne {#secretSource-options}

Prikazuje se za svaku vrstu skladišta, iznad tajne kojom se Semaphore prijavljuje: **Token** za
Vault ili OpenBao, app secret za Devolutions Server, secret key za AWS, client secret za Azure.

Odakle Semaphore uzima tu tajnu:

- **Store in DB**: tajnu upisujete u ovaj dijalog; Semaphore je šifruje i čuva u svojoj bazi.
- **From ENV**: upisujete ime promenljive okruženja Semaphore servera; tajna se čita iz nje svaki
  put kada se skladište koristi.
- **From File**: upisujete apsolutnu putanju fajla na Semaphore serveru; tajna se čita iz njega
  svaki put, bez završnog preloma reda. Fajl mora biti unutar direktorijuma za tajne servera
  (`dirs.secrets` u konfiguraciji, podrazumevano `/tmp/semaphore`), a putanja sa `..` se odbija.

Promena izvora briše polje ispod.

## Token {#secretStorage-vaultToken}

Prikazuje se kada je skladište HashiCorp Vault ili OpenBao i izvor tajne je **Store in DB**.

Token kojim se Semaphore autentifikuje na serveru. Mora imati dozvolu da čita tajne i, osim ako je
skladište **Read only**, da ih upisuje i briše.

Polje je obavezno za novo skladište. Kada otvorite postojeće skladište, prazno je: ostavite ga
prazno da zadržite sačuvani token, upišite novi da ga zamenite.

## Ime env promenljive / putanja do fajla {#secretStorage-vaultTokenSource}

Prikazuje se kada je skladište HashiCorp Vault ili OpenBao i izvor tajne je **From ENV** ili
**From File**.

Ime promenljive okruženja, ili putanja fajla, koji sadrži token. Polje je obavezno za novo
skladište.

## Skip TLS certificate verification {#secretStorage-dvlsInsecureTls}

Prikazuje se kada je skladište Devolutions Server.

Semaphore se povezuje na server bez provere njegovog TLS sertifikata. Svako između Semaphore-a i
servera tada može da čita tajne. Ostavite isključeno i dajte serveru sertifikat kom Semaphore
veruje.

## Vault ID {#secretStorage-dvlsKey}

Prikazuje se kada je skladište Devolutions Server.

ID vault-a Devolutions Server-a koji čuva tajne. Polje je obavezno za novo skladište.

## App Key {#secretStorage-dvlsAppKey}

Prikazuje se kada je skladište Devolutions Server.

Ključ aplikacije za identitet aplikacije kojim se Semaphore prijavljuje, onaj čija tajna ide u
**Secret**. Polje je obavezno za novo skladište.

## Secret {#secretStorage-dvlsSecret}

Prikazuje se kada je skladište Devolutions Server i izvor tajne je **Store in DB**.

App secret identiteta aplikacije iz **App Key**. Polje je obavezno za novo skladište. Kada
otvorite postojeće skladište, prazno je: ostavite ga prazno da zadržite sačuvanu tajnu, upišite
novu da je zamenite.

## Ime env promenljive / putanja do fajla {#secretStorage-dvlsEnv}

Prikazuje se kada je skladište Devolutions Server i izvor tajne je **From ENV** ili **From
File**.

Ime promenljive okruženja, ili putanja fajla, koji sadrži app secret. Polje je obavezno za novo
skladište.

## Region {#secretStorage-awsRegion}

Prikazuje se kada je skladište AWS Secrets Manager.

AWS region u kom su tajne, na primer `us-east-1`. Polje je obavezno.

## Endpoint URL {#secretStorage-awsEndpointURL}

Prikazuje se kada je skladište AWS Secrets Manager. Opciono.

Adresa Secrets Manager API-ja koji se poziva umesto podrazumevanog endpoint-a regiona, na primer
VPC endpoint. Ostavite polje prazno da se koristi podrazumevani AWS endpoint.

## Use IAM Role / Instance Profile {#secretStorage-awsUseIamRole}

Prikazuje se kada je skladište AWS Secrets Manager.

Kada je uključeno, Semaphore ne čuva pristupni ključ i uzima AWS kredencijale iz okruženja u kom
server radi, kao što je IAM rola njegove instance. Polja pristupnog ključa ispod su tada
isključena.

Uključivanje uklanja sačuvani pristupni ključ kada sačuvate. Ponovno isključivanje zahteva novi
**Secret Access Key**.

## Access Key ID {#secretStorage-awsAccessKeyId}

Prikazuje se kada je skladište AWS Secrets Manager. Isključeno kada je **Use IAM Role / Instance
Profile** uključeno.

ID pristupnog ključa kojim se Semaphore prijavljuje, na primer `AKIAIOSFODNN7EXAMPLE`. Polje je
obavezno kada je IAM rola isključena. ID nije tajna: čuva se i prikazuje kakav jeste.

## Secret Access Key {#secretStorage-awsSecretKey}

Prikazuje se kada je skladište AWS Secrets Manager i izvor tajne je **Store in DB**. Isključeno
kada je **Use IAM Role / Instance Profile** uključeno.

Tajna pristupnog ključa. Polje je obavezno za novo skladište i posle isključivanja IAM role. Inače
je prazno kada otvorite skladište: ostavite ga prazno da zadržite sačuvani ključ, upišite novi da
ga zamenite.

## Ime env promenljive / putanja do fajla {#secretStorage-awsSecretKeySource}

Prikazuje se kada je skladište AWS Secrets Manager i izvor tajne je **From ENV** ili **From
File**. Isključeno kada je **Use IAM Role / Instance Profile** uključeno.

Ime promenljive okruženja, ili putanja fajla, koji sadrži secret access key. Polje je obavezno u
istim slučajevima kao **Secret Access Key**.

## Vault URL {#secretStorage-azureVaultURL}

Prikazuje se kada je skladište Azure Key Vault.

Adresa key vault-a, na primer `https://my-vault.vault.azure.net`. Polje je obavezno.

## Tenant ID {#secretStorage-azureTenantId}

Prikazuje se kada je skladište Azure Key Vault.

ID Microsoft Entra tenant-a aplikacije kao koja se Semaphore prijavljuje. Polje je obavezno.

## Client ID {#secretStorage-azureClientId}

Prikazuje se kada je skladište Azure Key Vault.

Application (client) ID te aplikacije. Potreban joj je pristup tajnama key vault-a. Polje je
obavezno.

## Client Secret {#secretStorage-azureClientSecret}

Prikazuje se kada je skladište Azure Key Vault i izvor tajne je **Store in DB**.

Client secret aplikacije. Polje je obavezno za novo skladište. Kada otvorite postojeće skladište,
prazno je: ostavite ga prazno da zadržite sačuvanu tajnu, upišite novu da je zamenite.

## Ime env promenljive / putanja do fajla {#secretStorage-azureClientSecretSource}

Prikazuje se kada je skladište Azure Key Vault i izvor tajne je **From ENV** ili **From File**.

Ime promenljive okruženja, ili putanja fajla, koji sadrži client secret. Polje je obavezno za
novo skladište.

## Read only {#secretStorage-readonly}

Kada je uključeno, Semaphore samo čita iz skladišta. Tajna grupe promenljivih ne može se u njemu
napraviti ni promeniti: čuvanje ne uspeva. Brisanje tajne, ključa ili grupe promenljivih u
Semaphore-u ostavlja njegovu tajnu u skladištu.

Kada je isključeno, Semaphore upisuje u njega tajne grupa promenljivih koje koriste skladište i
briše ih iz njega zajedno sa grupama.

## Sync keys enabled {#secretStorage-syncEnabled}

Uključite da uvezete tajne iz skladišta u Skladište ključeva projekta, sa putanja podešenih pod
**Putanje za sinhronizaciju**. Uvoz se pokreće kada pritisnete dugme za sinhronizaciju skladišta
na kartici **Storages**, i sam od sebe u intervalu podešenom u **Putanje za sinhronizaciju**.

Uvezeni ključ označen je kao sinhronizovan: njegovo ime i tip se ne mogu menjati, a brisanje u
Semaphore-u ostavlja tajnu u skladištu. Brisanje skladišta dok je sinhronizacija uključena briše i
ključeve koje je uvezlo.

## Putanje za sinhronizaciju {#secretStorage-syncPaths}

Prikazuje se kada je **Sync keys enabled** uključeno.

Otvara dijalog sa putanjama skladišta iz kojih se uvozi i intervalom automatskog uvoza. Broj na
dugmetu je broj putanja. Dugme za sinhronizaciju skladišta ostaje isključeno dok nema bar jednu
putanju.

Dijalog ima samo **Zatvori**: ono što u njemu promenite čuva se sa skladištem, dugmetom
**Sačuvaj** ovog dijaloga (**Napravi** za novo skladište).
