---
form: src/components/TemplateForm.vue, src/components/SurveyVars.vue, src/components/TemplateVaults.vue
skip: surveyVarDialog-name, surveyVarDialog-title, surveyVarDialog-description, surveyVarDialog-type, surveyVarDialog-target, surveyVarDialog-valueName, surveyVarDialog-valueValue, surveyVarDialog-defaultValue, surveyVarDialog-required, templateVaultDialog-name, templateVaultDialog-type, templateVaultDialog-vaultKeyId, templateVaultDialog-script
---

# Izmeni šablon 'Ansible Playbook'

Šablon zadatka kaže šta Semaphore pokreće i kako: repozitorijum i fajl u njemu, inventory i
promenljive, i koje opcije korisnik sme da promeni kada zadatak počne. Svaki zadatak se pokreće iz
šablona. Polja dijaloga zavise od aplikacije šablona (Ansible, Terraform, OpenTofu, Terragrunt,
Bash, Python, PowerShell i druge): polje koje imaju samo neke aplikacije to i navodi. Izmene važe
za zadatke pokrenute posle **Sačuvaj**.

## Tip šablona {#templateForm-typeTabs}

Kartice na vrhu određuju vrstu šablona:

- **Task**: izvršava kod. Većina šablona je ove vrste.
- **Build**: pravi artefakt. Svaki build zadatak dobija verziju, računato od **Početna verzija**.
- **Deploy**: postavlja artefakt napravljen build-om. Kada ga pokrenete, birate build zadatak
  čiju verziju postavlja.

Build ili deploy zadatak dobija promenljive `SEMAPHORE_TASK_TYPE`, `SEMAPHORE_TASK_TARGET_VERSION`
(build) i `SEMAPHORE_TASK_INCOMING_VERSION` (deploy) u svom okruženju. Ansible dobija iste
vrednosti u dodatnoj promenljivoj `semaphore_vars.task_details`.

## Početna verzija {#templateForm-startVersion}

Prikazuje se kada je tip **Build**. Obavezno.

Verzija prvog build zadatka, na primer `1.0.0` ili `v0.1`. Svaki sledeći build povećava poslednji
broj prethodne verzije za jedan i zadržava tekst oko njega i vodeće nule: `1.0.0`, `1.0.1`,
`1.0.2`. Povećajte broj ovde iznad poslednjeg build-a da preskočite unapred, na primer na
`2.0.0`; verzija bez broja nikad se ne menja.

## Build šablon {#templateForm-buildTemplateId}

Prikazuje se kada je tip **Deploy**. Obavezno.

Šablon čiji zadaci prave artefakte koje ovaj šablon postavlja. Lista sadrži build šablone
projekta i, ispod njih, deploy šablone: deploy može da sledi drugi deploy, i tada dobija verziju
koju je taj deploy dobio od svog build-a.

## Automatsko pokretanje {#templateForm-autorun}

Prikazuje se kada je tip **Deploy**.

Sam pokreće zadatak ovog šablona svaki put kada zadatak iz **Build šablon** uspe, sa verzijom koju
je taj zadatak napravio. Neuspešan build ništa ne pokreće.

## Ime {#templateForm-name}

Ime pod kojim je šablon prikazan na stranici Šabloni zadataka. Polje je obavezno.

## Repozitorijum {#templateForm-repositoryId}

Repozitorijum projekta koji sadrži kod za izvršavanje. Polje je obavezno. Pre svakog zadatka
Semaphore ažurira svoju kopiju repozitorijuma i izvršava kod odande.

Oznaka desno od polja prikazuje branch na koji zadaci prelaze. Kliknite na nju da otvorite polje
**Branch / tag**.

## Branch / tag {#templateForm-gitBranch}

Prikazuje se posle klika na oznaku branch-a desno od **Repozitorijum**.

Branch ili tag na koji prelaze zadaci ovog šablona, umesto branch-a podešenog na repozitorijumu.
Ostavite polje prazno da se koristi branch repozitorijuma. Kada Semaphore može da pročita
branch-eve repozitorijuma, polje ih prikazuje.

Polje je isključeno kada je repozitorijum monorepo: svi šabloni dele jedan njegov checkout, na
branch-u repozitorijuma.

## Putanja do playbook fajla {#templateForm-playbook}

Šta se izvršava, kao putanja od korena repozitorijuma, na primer `deploy/site.yml`. Putanja ne sme
biti apsolutna i ne sme voditi van repozitorijuma. Lista nudi fajlove repozitorijuma; možete
upisati i putanju koje nema u listi. Dugme desno od polja ponovo čita listu.

Oznaka i značenje menjaju se sa aplikacijom:

- **Ansible**: playbook. Obavezan je; lista nudi `.yml` i `.yaml` fajlove.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Subdirectory path**, direktorijum sa kodom.
  Ostavite prazno da se kod izvršava u korenu repozitorijuma. Upišite `/` da vidite šta
  direktorijum sadrži.
- **Bash**, **Python**, **PowerShell** i druge aplikacije: **Script Filename**, skripta koja se
  izvršava. Obavezna je. Skripta se izvršava u korenu repozitorijuma.

## Drugi radni direktorijum {#templateForm-workingDirectoryToggle}

Prikazuje se za Ansible šablone.

Pokreće `ansible-playbook` u direktorijumu koji nije koren repozitorijuma. Označite da se prikaže
polje **Radni direktorijum**. Poništite da se ponovo izvršava u korenu.

## Radni direktorijum {#templateForm-workingDirectory}

Prikazuje se kada je označeno **Drugi radni direktorijum**. Obavezno.

Direktorijum u kom rade `ansible-playbook` i `ansible-galaxy`, kao putanja od korena
repozitorijuma, na primer `ansible`. Koristite ga kada je `ansible.cfg` projekta u
poddirektorijumu, jer Ansible čita taj fajl iz trenutnog direktorijuma. Putanja playbook-a ostaje
relativna u odnosu na koren repozitorijuma. Putanja ne sme biti apsolutna i ne sme voditi van
repozitorijuma.

## Inventory {#templateForm-inventoryId}

Prikazuje se za Ansible, Terraform, OpenTofu i Terragrunt šablone.

- **Ansible**: inventory nad kojim se playbook izvršava, sa kredencijalima za hostove. Polje je
  obavezno.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Workspace**, workspace u kom se kod izvršava.
  Semaphore ga bira pre plana i pravi ga ako ne postoji. Novi šablon sačuvan bez workspace-a
  dobija jedan pod imenom `default`.

Lista sadrži inventory-je projekta napravljene za aplikaciju šablona.

## Grupe promenljivih {#templateForm-environmentIds}

Opciono. Grupe promenljivih čije promenljive, promenljive okruženja i tajne dobija svaki zadatak
ovog šablona. Možete izabrati više: spajaju se redom kao u polju, a kasnija grupa pobeđuje raniju
kada obe postavljaju isto ime.

Kako promenljive stižu do koda zavisi od aplikacije: dodatne promenljive za Ansible, `-var` za
Terraform i OpenTofu, `name=value` argumenti za skriptu. Promenljive okruženja postavljaju se za
svaku aplikaciju.

## Prikaz {#templateForm-viewId}

Opciono. Prikaz u kom je šablon naveden: prikazi su kartice stranice Šabloni zadataka, koje
grupišu šablone projekta. Ostavite polje prazno da šablon ne bude ni u jednom prikazu.

## Runner tag {#templateForm-runnerTag}

Prikazuje se kada su runner-i projekta dostupni.

Zadaci ovog šablona izvršavaju se samo na runner-u koji nosi ovaj tag, čak i kada bi server mogao
sam da ih izvrši. Tag zamenjuje runner tag inventory-ja. Ostavite polje prazno da se koristi tag
inventory-ja, ili nijedan.

## Executor image {#templateForm-executorImage}

Container image koji runner pokreće za zadatke ovog šablona, na primer `semaphoreui/job:latest`.
Ostavite polje prazno da se koristi image iz konfiguracije runner-a.

Samo Docker i Kubernetes executor-i izvršavaju zadatke u container-u, pa je polje uključeno samo
kada je neki od njih dostupan. Zadatak koji radi bez container-a ga zanemaruje.

## Promenljive upitnika {#surveyVars}

Vrednosti koje se traže od korisnika kada zadatak ovog šablona počne. Kliknite **+** da dodate
promenljivu, na čip da je izmenite, na krstić na čipu da je uklonite; prevucite čipove da odredite
redosled pitanja.

Odgovori stižu do koda kao promenljive grupe promenljivih, ili kao promenljive okruženja, kako
svaka promenljiva podesi. Pobeđuju grupu promenljivih koja postavlja isto ime.

## Dozvoli paralelne zadatke {#templateForm-allowParallelTasks}

Dozvoljava zadacima ovog šablona da rade u isto vreme. Bez toga zadatak šablona čeka u redu dok se
pokrenuti ne završi. Ograničenja paralelnih zadataka projekta i servera važe u oba slučaja.

## Izdaj JWT runner-u zadatka {#templateForm-jwtEnabled}

Prikazuje se kada je administrator uključio izdavanje JWT-a na serveru.

Daje svakom zadatku ovog šablona JSON Web Token koji je potpisao Semaphore, u promenljivoj
okruženja `SEMAPHORE_JWT`. Kod može da pokaže token drugom servisu da dokaže koji je zadatak:
token navodi zadatak, projekat, šablon i korisnika koji ga je pokrenuo. Servis proverava potpis
javnim ključevima na `/.well-known/jwks.json` Semaphore servera.

## JWT audience {#templateForm-jwtAudience}

Prikazuje se kada je označeno **Izdaj JWT runner-u zadatka**. Opciono.

Servisi kojima je token namenjen, upisani u njegov `aud` claim, na primer
`https://vault.example.com`. Pritisnite Enter posle svake vrednosti. Do 32 vrednosti; ostavite
polje prazno za token bez audience-a.

## JWT TTL {#templateForm-jwtTtl}

Prikazuje se kada je označeno **Izdaj JWT runner-u zadatka**. Opciono.

Koliko dugo token važi od početka zadatka, kao trajanje kao što je `30s`, `15m` ili `1h`. Ostavite
polje prazno da se koristi podrazumevana vrednost servera, jedan sat osim ako administrator nije
podesio drugu. Vrednost ne sme preći maksimum servera, 24 sata osim ako nije drugačije podešeno.

## Automatski pokreni zadatak ako je pronađen novi git commit {#templateForm-cronVisible}

Pokreće zadatak ovog šablona kada se u repozitorijumu pojavi novi commit. Semaphore u izabranom
intervalu pita repozitorijum za poslednji commit i pokreće zadatak samo kada se commit promenio od
poslednje provere.

Označavanje polja i čuvanje pravi raspored provere; poništavanje i čuvanje briše taj raspored.
Ostali rasporedi šablona se zadržavaju.

## Repozitorijum {#templateForm-cronRepositoryId}

Prikazuje se kada je označeno **Automatski pokreni zadatak ako je pronađen novi git commit**.
Obavezno.

Repozitorijum koji se prati zbog novih commit-ova. Semaphore prati branch podešen na tom
repozitorijumu, ne **Branch / tag** šablona.

## Interval provere {#templateForm-cronFormat}

Prikazuje se kada je označeno **Automatski pokreni zadatak ako je pronađen novi git commit**.

Koliko često Semaphore proverava repozitorijum zbog novog commit-a: od svakog minuta do jednom
dnevno. Podrazumevano je svakog minuta.

## Isključi obaveštenja o uspehu {#templateForm-suppressSuccessAlerts}

Sprečava da zadaci ovog šablona koji uspeju šalju obaveštenja. Obaveštenja o neuspešnim zadacima
se i dalje šalju. Ima efekat samo kada su obaveštenja uključena za projekat.

## Isključi obaveštenja o grešci {#templateForm-suppressErrorAlerts}

Sprečava da zadaci ovog šablona koji ne uspeju šalju obaveštenja. Obaveštenja o uspešnim zadacima
se i dalje šalju. Ima efekat samo kada su obaveštenja uključena za projekat.

## CLI argumenti {#templateForm-args}

Argumenti dodati komandi svakog zadatka. Svaki čip je jedan argument, prosleđen kakav jeste, bez
shell-a: stavite `--forks=10` u jedan čip, ili `--forks` i `10` u dva. Prevucite čipove da
promenite redosled. Dugme desno od liste otvara argumente kao JSON niz:

```json
["--forks=10", "-e", "env=staging"]
```

- **Ansible**: dodaju se u `ansible-playbook`, pre playbook-a.
- **Terraform**, **OpenTofu**, **Terragrunt**: dodaju se u `plan` i `apply`, ne u `init`.
- Skripta: dodaju se posle imena skripte.

## CLI argumenti {#templateForm-allowOverrideArgsInTask}

Pod **Upiti**. Dozvoljava korisniku da doda svoje argumente kada zadatak počne. Dodaju se posle
argumenata šablona.

## Branch {#templateForm-allowOverrideBranchInTask}

Pod **Upiti**. Dozvoljava korisniku da izabere drugi branch, tag ili commit kada zadatak počne,
umesto branch-a šablona. Bez toga zadatak uvek prelazi na branch šablona.

Polje je isključeno kada je repozitorijum monorepo.

## Inventory {#templateForm-allowOverrideInventory}

Pod **Upiti**. Prikazuje se za Ansible, Terraform, OpenTofu i Terragrunt šablone.

Dozvoljava korisniku da izabere drugi inventory kada zadatak počne. Samo Ansible šabloni koriste
tamo izabran inventory: Terraform, OpenTofu ili Terragrunt zadatak radi u workspace-u šablona čak
i kada je polje označeno.

## Limit {#templateForm-limit}

Prikazuje se za Ansible šablone.

Hostovi ili grupe iz inventory-ja na kojima se playbook izvršava, prosleđeni kao `--limit`. Svaki
čip je jedan šablon, na primer `web` ili `db01`; ostavite listu praznu da se izvršava na svakom
hostu.

## Tagovi {#templateForm-tags}

Prikazuje se za Ansible šablone.

Izvršava samo task-ove i role sa ovim tagovima, prosleđenim kao `--tags`. Ostavite listu praznu da
se izvrši sve.

## Preskoči tagove {#templateForm-skipTags}

Prikazuje se za Ansible šablone.

Preskače task-ove i role sa ovim tagovima, prosleđenim kao `--skip-tags`.

## Vault-ovi {#templateVaults}

Prikazuje se za Ansible šablone.

Ansible Vault lozinke koje su playbook-u potrebne da dešifruje svoje fajlove. Kliknite **+** da
dodate jednu, na čip da je izmenite, na krstić na čipu da je uklonite. Svaki vault ima ime, svoj
vault ID, i daje lozinku iz ključa Skladišta ključeva ili iz klijentske skripte repozitorijuma.

## Automatsko odobrenje {#templateForm-autoApprove}

Prikazuje se za Terraform, OpenTofu i Terragrunt šablone.

Primenjuje plan bez pitanja. Bez toga zadatak staje posle plana i čeka da ga korisnik potvrdi ili
odbije; plan bez izmena završava zadatak bez ičega za primenu.

## Zameni podešavanja backend-a {#templateForm-overrideBackend}

Prikazuje se za Terraform, OpenTofu i Terragrunt šablone kada Semaphore može da čuva Terraform
stanje.

Čuva stanje koda u Semaphore-u. Pre `init`-a, Semaphore upisuje fajl koji postavlja `http`
backend u direktorijum koda, i briše ga posle zadatka:

```hcl
terraform {
  backend "http" {
  }
}
```

## Ime backend fajla {#templateForm-backendFilename}

Prikazuje se uz **Zameni podešavanja backend-a**; uključeno kada je to polje označeno. Opciono.

Ime fajla u koji Semaphore upisuje backend, na primer `semaphore_backend.tf`. Podrazumevano je
`backend.tf`. Ime mora da se završava sa `.tf` i sadrži samo slova, cifre, `_`, `-` i `.`.
Izaberite ime koje nema nijedan fajl vašeg koda: Semaphore prepisuje taj fajl i briše ga posle
zadatka.

## Prompt {#templateForm-agentPrompt}

Prikazuje se za Claude Code i Codex šablone.

Šta se traži od agenta. Obavezno je, osim ako je označeno **Prompt** pod upitima agenta.

Prompt može da navede vrednosti iz grupa promenljivih šablona i promenljive upitnika zadatka. One
se ubacuju u prompt kada zadatak počne:

- `${{ vars.extra.NAME }}`: dodatna promenljiva, ili promenljiva upitnika.
- `${{ vars.env.NAME }}`: promenljiva okruženja.
- `${{ secrets.extra.NAME }}`: tajna dodatna promenljiva, ili tajna promenljiva upitnika.
- `${{ secrets.env.NAME }}`: tajna promenljiva okruženja.

Zadatak ne uspeva kada prompt navede promenljivu koja ne postoji. Šablon sa neispravnim izrazom,
kao što je `${{ vars.NAME }}`, ne čuva se. Svaki drugi `${{ … }}`, kao što je `${{ github.sha }}`,
ostaje kako je napisan, a `$${{ … }}` daje doslovno `${{ … }}`.

Vrednost tajne ubačene u prompt maskira se u logu zadatka, ali se šalje modelu zajedno sa
promptom.

## Limit {#templateForm-allowOverrideLimit}

Pod **Ansible upiti**. Dozvoljava korisniku da podesi hostove kada zadatak počne, umesto
**Limit** iz šablona.

## Tagovi {#templateForm-allowOverrideTags}

Pod **Ansible upiti**. Dozvoljava korisniku da podesi tagove kada zadatak počne, umesto
**Tagovi** iz šablona.

## Preskoči tagove {#templateForm-allowOverrideSkipTags}

Pod **Ansible upiti**. Dozvoljava korisniku da podesi tagove za preskakanje kada zadatak počne,
umesto **Preskoči tagove** iz šablona.

## Debug {#templateForm-allowDebug}

Pod **Ansible upiti**. Dozvoljava korisniku da uključi opširan ispis kada zadatak počne, od `-v`
do `-vvvvvv`.

## Probno pokretanje {#templateForm-showDryRun}

Pod **Ansible upiti**. Podrazumevano označeno. Nudi opciju **Probno pokretanje** kada zadatak
počne, koja pokreće playbook sa `--check`: Ansible prijavljuje šta bi promenio i ništa ne menja.
Poništite polje da uklonite opciju.

## Diff {#templateForm-showDiff}

Pod **Ansible upiti**. Podrazumevano označeno. Nudi opciju **Diff** kada zadatak počne, koja
pokreće playbook sa `--diff` da prikaže izmene fajlova. Poništite polje da uklonite opciju.

## Automatsko odobrenje {#templateForm-allowAutoApprove}

Pod upitima za Terraform, OpenTofu i Terragrunt. Dozvoljava korisniku da označi **Automatsko
odobrenje** kada zadatak počne, da primeni plan bez potvrde. Dijalog zadatka nudi tu opciju u
svakom slučaju, ali bez ovog polja Semaphore je zanemaruje: zadatak čeka potvrdu posle plana, osim
ako je označeno **Automatsko odobrenje** šablona.

## Prompt {#templateForm-allowOverridePrompt}

Pod upitima za Claude Code i Codex. Dozvoljava korisniku da da drugi prompt kada zadatak počne,
umesto prompta šablona. Dijalog zadatka počinje sa promptom šablona.

Prompt koji da zadatak ide agentu onako kako je napisan: njegovi `${{ … }}` izrazi se ne
zamenjuju vrednostima.

Kada je polje označeno, prompt šablona može ostati prazan; zadatak bez sopstvenog prompta se tada
odbija. Bez polja, zadatak koji donosi sopstveni prompt se odbija.

## Opcije Galaxy instalacije {#templateForm-galaxy}

Prikazuje se za Ansible šablone. Kliknite da prikažete opcije Galaxy instalacije; oznaka broji
opcije koje se razlikuju od podrazumevanih.

Pre nego što se playbook pokrene, Semaphore instalira role i kolekcije koje repozitorijum traži
pomoću `ansible-galaxy`. Traži `requirements.yml`, `roles/requirements.yml` i
`collections/requirements.yml` pored playbook-a i u korenu repozitorijuma, i pokreće instalaciju
samo kada se fajl promenio od poslednjeg zadatka.

## Preskoči Galaxy instalaciju {#templateForm-skipGalaxyInstall}

Pod **Opcije Galaxy instalacije**. Preskače Galaxy instalaciju: playbook radi sa rolama i
kolekcijama instaliranim ranije. Koristite kada su zavisnosti instalirane na drugi način ili je
instalacija spora i nepotrebna.

## Argumenti instalacije rola {#templateForm-galaxyRoleArgs}

Pod **Opcije Galaxy instalacije**. Argumenti dodati komandi `ansible-galaxy role install`, po
jedan u svakom čipu, na primer `--ignore-certs` ili `--server=https://galaxy.example.com`.
Semaphore prihvata samo opcije instalacije koje je bezbedno proslediti: nepoznata opcija,
`--token`, `--api-key`, `-p` ili `--roles-path` čine da šablon ne može da se sačuva.

## Argumenti instalacije kolekcija {#templateForm-galaxyCollectionArgs}

Pod **Opcije Galaxy instalacije**. Argumenti dodati komandi `ansible-galaxy collection install`,
po jedan u svakom čipu, na primer `--pre` ili `--upgrade`. Važi isto pravilo kao za **Argumenti
instalacije rola**: `--token`, `--api-key`, `-p` i `--collections-path` nisu prihvaćeni.

## Preskoči Galaxy instalaciju {#templateForm-allowOverrideSkipGalaxyInstall}

Pod **Opcije Galaxy instalacije**, u **Upiti**. Dozvoljava korisniku da pri pokretanju zadatka
izabere da li da preskoči Galaxy instalaciju. Izbor zadatka pobeđuje **Preskoči Galaxy
instalaciju** iz šablona.
