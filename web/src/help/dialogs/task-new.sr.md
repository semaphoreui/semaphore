---
form: src/components/TaskForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Novi zadatak

Pokreće zadatak šablona: jedno izvršavanje njegovog playbook-a, Terraform koda ili skripte. Šablon
određuje koja polja ovaj dijalog prikazuje, a svaka sekcija ispod kaže kada je njeno polje tu.
Dugme na dnu je **Pokreni**, **Build** ili **Deploy**, prema tipu šablona.

Kada šablon ima upitnik, njegova pitanja su polja posle **Poruka**. Polje označeno sa `*` je
obavezno, polje tipa Integer prima samo cifre, a podrazumevani odgovori su popunjeni. Semaphore
prosleđuje odgovore zadatku kao promenljive: extra vars za Ansible, `-var` za Terraform,
`name=value` argumente za skriptu ili promenljive okruženja za pitanje tako podešeno. Odgovor
zamenjuje istoimenu promenljivu u grupama promenljivih šablona. Tajni odgovor je skriven dok
kucate i ne čuva se sa zadatkom.

## Commit {#newTask-commit}

Prikazuje se kada ponovo pokrećete raniji zadatak, a taj zadatak je radio na poznatom commit-u.

Zadatak prelazi na ovaj commit repozitorijuma umesto na najnoviji commit branch-a. Zatvorite polje
da pokrenete najnoviji commit.

Commit se koristi samo kada šablon dozvoljava zamenu branch-a, i nikad za repozitorijum označen
kao monorepo. U suprotnom zadatak pokreće najnoviji commit.

## Verzija build-a {#newTask-buildTaskId}

Prikazuje se kada je tip šablona **Deploy**.

Build koji se postavlja: jedan od poslednjih 20 uspešnih zadataka build šablona, prikazanih po
verziji i poruci. Izabran je najnoviji. Polje je obavezno.

Verzija build-a stiže do zadatka: kao `semaphore_vars.task_details.incoming_version` u Ansible-u,
kao promenljiva okruženja `SEMAPHORE_TASK_DETAILS_INCOMING_VERSION` u skripti. Lista je prazna
kada ne smete da vidite build šablon.

## Poruka {#newTask-message}

Opciono. Beleška zašto se zadatak pokreće, na primer `Hotfix za stranicu za prijavu`. Prikazuje
se uz zadatak u istoriji zadataka i ništa ne menja u izvršavanju.

Playbook je može pročitati kao `semaphore_vars.task_details.message`, a skripta kao promenljivu
okruženja `SEMAPHORE_TASK_DETAILS_MESSAGE`.

## Branch / tag {#newTask-gitBranch}

Prikazuje se kada šablon dozvoljava zamenu branch-a, osim ako je repozitorijum monorepo.

Branch ili tag repozitorijuma na koji zadatak prelazi. Polje počinje sa branch-om šablona. Kada je
prazno, zadatak koristi branch šablona, ili branch repozitorijuma kada ga šablon nema. Ime koje
nije ispravno ime Git branch-a se odbija.

## Inventory {#newTask-inventoryId}

Prikazuje se kada šablon dozvoljava izbor inventory-ja u zadatku i smete da vidite projekat. Za
Terraform, OpenTofu ili Terragrunt šablon polje se zove **Workspace**, ali server koristi izbor
samo za Ansible šablone: Terraform, OpenTofu ili Terragrunt zadatak radi u workspace-u šablona,
šta god ovde izabrali.

Inventory nad kojim se zadatak izvršava. Polje počinje sa inventory-jem šablona i prikazuje
inventory-je projekta napravljene za aplikaciju šablona. Kada izabrani inventory nestane do
početka zadatka, zadatak se izvršava nad inventory-jem šablona.

## Limit {#taskParams-limit}

Prikazuje se za Ansible šablon koji dozvoljava zamenu limita.

Hostovi ili grupe inventory-ja na kojima se playbook izvršava, po jedan šablon u svakom čipu, na
primer `web` ili `10.0.0.11`. Semaphore ih prosleđuje kao `--limit` spojene zarezima. Lista
počinje sa limitom šablona. Uklonite sve čipove da izvršite na svim hostovima inventory-ja.

## Tagovi {#taskParams-tags}

Prikazuje se za Ansible šablon koji dozvoljava zamenu tagova.

Izvršavaju se samo task-ovi i role playbook-a sa nekim od ovih tagova: Semaphore ih prosleđuje
kao `--tags`, po jedan tag u svakom čipu. Lista počinje sa tagovima šablona. Uklonite sve čipove
da izvršite ceo playbook.

## Preskoči tagove {#taskParams-skipTags}

Prikazuje se za Ansible šablon koji dozvoljava zamenu preskočenih tagova.

Task-ovi i role playbook-a sa nekim od ovih tagova se ne izvršavaju: Semaphore ih prosleđuje kao
`--skip-tags`, po jedan tag u svakom čipu. Lista počinje sa preskočenim tagovima šablona.

## Debug {#taskParams-debug}

Prikazuje se za Ansible šablon koji dozvoljava debug.

Pokreće `ansible-playbook` sa opcijom za opširniji ispis, pa log zadatka prikazuje više detalja.
Oznaka prikazuje opciju: `-v` onoliko puta koliko kaže **Nivo debug-a**.

## Nivo debug-a {#taskParams-debugLevel}

Prikazuje se uz **Debug** i uključeno je kada je **Debug** označeno.

Koliko je log opširan, od 1 (`-v`) do 6 (`-vvvvvv`). Podrazumevano je 4 (`-vvvv`), što prikazuje i
detalje veza ka hostovima.

## Probno pokretanje {#taskParams-dryRun}

Prikazuje se za Ansible šablon, osim ako ga šablon sakriva.

Pokreće playbook sa `--check`: Ansible prijavljuje šta bi promenio na hostovima i ništa ne menja.

## Diff {#taskParams-diff}

Prikazuje se za Ansible šablon, osim ako ga šablon sakriva.

Pokreće playbook sa `--diff`: log prikazuje izmene fajlova i šablona na hostovima. Označite i
**Probno pokretanje** da vidite izmene bez njihovog pravljenja.

## Preskoči Galaxy instalaciju {#taskParams-skipGalaxyInstall}

Prikazuje se za Ansible šablon koji dozvoljava zamenu Galaxy instalacije.

Pre nego što se playbook pokrene, Semaphore instalira role i kolekcije navedene u
`requirements.yml` fajlovima repozitorijuma, kada se fajl promenio od poslednje instalacije.
Označite polje da preskočite taj korak za ovaj zadatak.

Polje počinje neoznačeno šta god šablon podesio, a neoznačeno polje instalira zavisnosti.

## Plan {#taskParams-plan}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće `plan` i tu završava zadatak: ništa se ne primenjuje. Koristite ga da prvo pregledate
izmene. Bez njega, zadatak nastavlja da primeni plan kada ima izmena.

## Destroy {#taskParams-destroy}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Dodaje `-destroy` u `plan` i `apply`: zadatak planira, a zatim primenjuje, uklanjanje svakog
resursa u stanju workspace-a. Označite i **Plan** da vidite šta bi bilo uništeno bez uništavanja.

## Automatsko odobrenje {#taskParams-autoApprove}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Primenjuje plan čim se napravi. Bez toga, zadatak staje posle plana i čeka da ga neko potvrdi ili
odbije na stranici zadatka.

Polje ima efekat samo kada šablon dozvoljava automatsko odobrenje. Šablon podešen da uvek odobrava
primenjuje bez pitanja, šta god polje kaže.

## Upgrade {#taskParams-upgrade}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće `init` sa `-upgrade`: provajderi i moduli se nadograđuju na najnovije verzije koje
dozvoljavaju njihova ograničenja verzija.

## Reconfigure {#taskParams-reconfigure}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće `init` sa `-reconfigure`: backend se podešava iznova, a sačuvana konfiguracija backend-a
se zanemaruje. Bez toga, Semaphore pokreće `init -migrate-state`, koji premešta postojeće stanje
u promenjeni backend.

## CLI argumenti {#newTask-args}

Prikazuje se kada šablon dozvoljava zamenu CLI argumenata.

Dodatni argumenti za komandnu liniju zadatka, po jedan u svakom čipu: `--forks=10` je jedan čip,
`--forks` i `10` su dva. Kliknite na čip da ga izmenite, prevucite ga da promenite redosled, a
poslednji čip koristite da dodate novi.

Lista počinje sa argumentima šablona. Semaphore uvek prosleđuje argumente šablona i dodaje ovu
listu posle njih, pa kada promenite listu, argumenti šablona koji su ostali u njoj prosleđuju se
dva puta. Uklonite ih i zadržite samo argumente koje dodajete.
