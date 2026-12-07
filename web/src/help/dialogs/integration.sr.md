---
form: src/components/IntegrationForm.vue, src/components/TaskParamsForm.vue
---

# Izmeni integraciju

Integracija pokreće šablon zadatka, ili workflow, kada drugi servis pozove webhook URL
Semaphore-a, na primer push događaj sa GitHub-a. URL je alias, `/api/integrations/` i nasumični
kod: aliasi projekta su na stranici Integracije, a aliasi jedne integracije na njenoj stranici. Ta
stranica sadrži i uslove i vrednosti koje integracija uzima iz zahteva.

## Name {#integrationForm-name}

Ime pod kojim je integracija prikazana na stranici Integracije. Zadaci koje integracija pokrene
pripisuju se njoj u audit logu. Polje je obavezno.

## Pokreće {#integrationForm-targetToggle}

Prikazuje se kada server podržava workflow-e.

Šta integracija pokreće: **Šablon** pokreće zadatak šablona zadatka, **Workflow** pokreće
workflow. Prebacivanje na **Workflow** uklanja parametre zadatka ispod.

## Workflow koji se pokreće {#integrationForm-workflowId}

Prikazuje se kada je **Pokreće** podešeno na **Workflow**.

Workflow koji zahtev pokreće. Svaka vrednost koju integracija uzme iz zahteva prosleđuje se
workflow-u kao odgovor na njegovu istoimenu promenljivu upitnika. Workflow integracije zahtevaju
Pro izdanje: bez njega polje je isključeno i server odbija izmenu.

## Task Template to run {#integrationForm-templateId}

Prikazuje se kada je **Pokreće** podešeno na **Šablon**.

Šablon zadatka čiji zadatak zahtev pokreće. Polje je obavezno. Kada se izabere šablon, parametri
njegovih zadataka pojavljuju se ispod.

## Parametri zadatka {#integrationForm-taskParams}

Prikazuje se kada je izabran šablon zadatka.

Parametri koje dobija svaki zadatak koji ova integracija pokrene, kao da ste ga sami pokrenuli iz
šablona. Ovde su samo opcije koje šablon dozvoljava zadatku da zameni. Vrednosti uzete iz zahteva
zamenjuju ove: vrednost tipa **Variables** istoimeni odgovor, a vrednost tipa **Task Params**
istoimeni parametar.

Kada šablon dozvoljava CLI argumente u zadatku, **CLI argumenti** sadrži dodatne argumente za
komandnu liniju zadatka.

## Poruka {#taskParams-message}

Opciono. Poruka svakog zadatka koji integracija pokrene, prikazana u istoriji zadataka.

## Promenljive upitnika {#taskParams-survey}

Prikazuje se kada šablon ima promenljive upitnika.

Odgovori na upitnik šablona, isti za svaki zadatak. Vrednost tipa **Variables** uzeta iz zahteva
zamenjuje istoimeni odgovor.

Odgovori na promenljive tipa secret ne čuvaju se sa integracijom: tajnu prosledite kroz grupu
promenljivih šablona.

## Branch / tag {#taskParams-gitBranch}

Prikazuje se kada šablon dozvoljava zamenu branch-a u zadatku.

Branch ili tag repozitorijuma na koji zadaci prelaze. Ostavite kako jeste da koristite branch
šablona. Vrednost pod imenom `git_branch` tipa **Task Params**, uzeta iz zahteva, ga zamenjuje;
početni `refs/heads/` se uklanja iz te vrednosti.

## Inventory {#taskParams-inventoryId}

Prikazuje se kada šablon dozvoljava zamenu inventory-ja u zadatku.

Inventory, ili za Terraform workspace, nad kojim se zadaci izvršavaju umesto onog iz šablona.

## Ansible opcije {#taskParams-ansible}

Prikazuje se kada šablon pokreće Ansible playbook.

Opcije za `ansible-playbook` za svaki zadatak, svaka prikazana kada je šablon dozvoljava:
**Limit**, **Tagovi**, **Preskoči tagove**, **Debug**, **Probno pokretanje** (`--check`),
**Diff** i **Preskoči Galaxy instalaciju**.

## Terraform opcije {#taskParams-terraform}

Prikazuje se kada šablon pokreće Terraform, OpenTofu ili Terragrunt.

- **Plan**: zadatak pokreće plan i staje, ništa se ne primenjuje.
- **Destroy**: plan i apply uništavaju resurse.
- **Auto Approve**: plan se primenjuje bez potvrde, kada šablon dozvoljava automatsko odobrenje.
  Bez toga zadatak čeka dok ga neko ne potvrdi u Semaphore-u.
- **Upgrade** i **Reconfigure**: `init` se pokreće sa `-upgrade` i `-reconfigure`.

## Auth method {#integrationForm-authMethod}

Kako Semaphore proverava da zahtev dolazi od servisa koji očekujete. Zahtev koji ne prođe proveru
ništa ne pokreće, a webhook mu odgovara isto kao na svaki drugi zahtev.

- **None**: bez provere. Svako ko zna URL može da pokrene zadatak.
- **GitHub Webhooks**: zaglavlje `X-Hub-Signature-256` mora sadržati HMAC-SHA256 potpis tela
  napravljen tajnom, onako kako ga GitHub šalje.
- **Bitbucket Webhooks**: ista provera na zaglavlju `X-Hub-Signature`, onako kako ga Bitbucket
  šalje.
- **Token**: zaglavlje iz **Auth header** mora sadržati samu tajnu.
- **HMAC** i **HMAC (SHA-512)**: zaglavlje iz **Auth header** mora sadržati HMAC-SHA256 ili
  HMAC-SHA512 tela napravljen tajnom, heksadecimalno malim slovima, bez prefiksa kao što je
  `sha256=`.
- **BasicAuth**: zahtev mora nositi korisničko ime i lozinku ključa iz **Tajna za
  autentifikaciju** u svom `Authorization` zaglavlju.

## Auth header {#integrationForm-authHeader}

Prikazuje se kada je **Auth method** podešeno na **Token**, **HMAC** ili **HMAC (SHA-512)**.

Ime zaglavlja zahteva koje nosi token ili potpis, na primer `X-Webhook-Token`. Velika i mala
slova u imenu nisu bitna. Zahtev bez tog zaglavlja se odbija.

## Tajna za autentifikaciju {#integrationForm-authSecretId}

Prikazuje se kada **Auth method** nije **None**.

Ključ iz Skladišta ključeva prema kom se proverava zahtev. Za **BasicAuth** odgovara samo ključ
tipa **Prijava lozinkom**. Za ostale metode odgovara i ključ tipa **Tekst**: provera koristi
njegovu vrednost, ili lozinku ključa **Prijava lozinkom**.

Polje je potrebno za svaki metod osim **None**: bez ključa, ili sa praznom tajnom, svaki zahtev
se odbija.
