---
form: src/components/EnvironmentForm.vue
skip: varGroupSync-syncInterval
---

# Izmeni grupu promenljivih

Grupa promenljivih sadrži dodatne promenljive, promenljive okruženja i tajne koje Semaphore
prosleđuje svakom zadatku šablona koji koristi grupu. Ansible dobija dodatne promenljive kao
`--extra-vars`, Terraform i OpenTofu kao `-var`; promenljive okruženja postavljaju se za proces
zadatka. Šablon može koristiti više grupa: kada dve definišu isto ime, pobeđuje grupa koja dolazi
kasnije u šablonu.

## Ime grupe {#varGroup-name}

Ime pod kojim je grupa prikazana na stranici Grupe promenljivih i u biraču grupa promenljivih
šablona zadatka. Polje je obavezno.

## Secret storage {#varGroup-secretStorageId}

Prikazuje se kada je grupa nova i server podržava skladišta tajni. Opciono.

Skladište tajni u kom se čuvaju tajne ove grupe, na primer HashiCorp Vault. Ostavite polje prazno
da se tajne čuvaju šifrovane u bazi Semaphore-a.

Skladište se bira jednom, kada se grupa pravi: postojeća grupa zadržava svoje skladište, a polje
se više ne prikazuje. Skladište označeno kao **Read only** ne prima nove tajne: čuvanje tajne u
njemu ne uspeva.

## Secret key prefix {#varGroup-secretStorageKeyPrefix}

Prikazuje se kada je grupa nova i server podržava skladišta tajni. Dostupno kada se izabere
**Secret storage**.

Početak putanje koju svaka tajna ove grupe dobija u skladištu. Semaphore mu dodaje 10 nasumičnih
znakova: sa prefiksom `semaphore/prod/` tajna se čuva kao `semaphore/prod/` iza čega slede ti
znakovi. Prefiks se uzima kakav jeste, pa ga završite sa `/` kada tajne treba da budu ispod njega
kao u folderu.

Prefiks se postavlja jednom, kada se grupa pravi. Kartica **Secrets** ga prikazuje kao šablon
izvorne putanje.

## Tabela, JSON ili YAML {#varGroup-extraVarsMode}

Kako menjate dodatne promenljive:

- **Table**: jedan red po promenljivoj, svaki sa tipom. Red dodajete dugmetom **+** pored
  prekidača.
- **JSON**: sve promenljive kao jedan JSON objekat.
- **YAML**: sve promenljive kao jedna YAML mapa.

Dijalog se otvara u režimu **Table**. Prekidač pretvara ono što ste upisali; kada to ne može da
se pročita, dijalog ostaje u režimu u kom ste bili i prikazuje grešku. U bilo kom režimu,
promenljive se čuvaju kao jedan objekat imena i vrednosti.

## Dodatne promenljive u JSON-u {#varGroup-extraVarsJson}

Prikazuje se kada se dodatne promenljive menjaju kao **JSON**.

Dodatne promenljive kao jedan JSON objekat. Ime ne sme biti prazno; vrednost može biti string,
broj, lista ili objekat:

```json
{
  "app_version": "1.4.2",
  "replicas": 3,
  "regions": ["eu-west-1", "us-east-1"]
}
```

## Dodatne promenljive u YAML-u {#varGroup-extraVarsYaml}

Prikazuje se kada se dodatne promenljive menjaju kao **YAML**.

Dodatne promenljive kao jedna YAML mapa. Tekst se čita sa tipovima koje JSON poznaje: datum bez
navodnika kao što je `2024-01-01` ostaje string, a `.inf` ili `.nan` se odbijaju. Lista ili skalar
na najvišem nivou takođe se odbijaju.

```yaml
app_version: 1.4.2
replicas: 3
regions:
  - eu-west-1
  - us-east-1
```

## Ime promenljive {#varGroup-varName}

Prikazuje se kada se dodatne promenljive menjaju kao **Table**, u svakom redu.

Ime promenljive onako kako ga vidi playbook ili Terraform kod, na primer `app_version`.

## Tip promenljive {#varGroup-varType}

Prikazuje se kada se dodatne promenljive menjaju kao **Table**, u svakom redu.

Kako se čita vrednost reda:

- **String**: tekst kakav jeste.
- **Number**: broj, na primer `42`.
- **List**: JSON niz, na primer `["a", "b"]`.
- **Dict**: JSON objekat, na primer `{"key": "value"}`.

Vrednost koja ne odgovara svom tipu zaustavlja čuvanje uz ime promenljive.

## Vrednost promenljive {#varGroup-varValue}

Prikazuje se kada se dodatne promenljive menjaju kao **Table**, u svakom redu.

Vrednost promenljive, u formatu njenog tipa. Za **List** ili **Dict**, dugme na kraju polja
otvara veći editor.

Semaphore prosleđuje vrednosti Ansible-u kao podatke: `{{ … }}` izraz unutar vrednosti se ne
izračunava, playbook dobija tekst kakav jeste.

## Ime promenljive okruženja {#varGroup-envName}

Na kartici **Variables**, pod **Promenljive okruženja**, u svakom redu. Red dodajete dugmetom
**+** te sekcije.

Ime promenljive postavljene u okruženju procesa koji izvršava zadatak, na primer `AWS_REGION`.

## Vrednost promenljive okruženja {#varGroup-envValue}

Na kartici **Variables**, pod **Promenljive okruženja**, u svakom redu.

Vrednost promenljive, kao tekst. Čuva se kao čist tekst i prikazuje se svima koji otvore grupu:
lozinke i tokene stavite na karticu **Secrets**.

## Sync keys enabled {#varGroup-syncEnabled}

Prikazuje se na kartici **Secrets** grupe koja ima skladište tajni.

Uključite da uvezete tajne iz skladišta u ovu grupu, sa putanja podešenih pod **Putanje za
sinhronizaciju**. Uvoz se pokreće kada pritisnete dugme za sinhronizaciju grupe na stranici Grupe
promenljivih, i sam od sebe u intervalu podešenom u **Putanje za sinhronizaciju**. Kada je
isključeno, ništa se ne uvozi.

## Putanje za sinhronizaciju {#varGroup-syncPaths}

Prikazuje se kada je **Sync keys enabled** uključeno.

Otvara dijalog sa putanjama skladišta iz kojih se uvozi i intervalom automatskog uvoza. Broj na
dugmetu je broj putanja. Dugme za sinhronizaciju grupe na stranici Grupe promenljivih ostaje
isključeno dok grupa nema bar jednu putanju.

Dijalog ima samo **Zatvori**: ono što u njemu promenite čuva se sa grupom, dugmetom **Sačuvaj**
ovog dijaloga.

## Ime tajne promenljive {#varGroup-secretVarName}

Na kartici **Secrets**, pod **Dodatne promenljive**, u svakom redu. Red dodajete dugmetom **+**
te sekcije.

Ime dodatne promenljive čija je vrednost tajna. Zadatak je dobija kao što dobija dodatne
promenljive sa kartice **Variables**; tajna pobeđuje istoimenu dodatnu promenljivu. Ansible dobija
tajne u fajlu šifrovanom pomoću Ansible Vault-a, Terraform i OpenTofu kao `-var`. Kao što dijalog
upozorava, tajna prosleđena na ovaj način i dalje se može pojaviti kao čist tekst u logu
Ansible-a.

## Vrednost tajne promenljive {#varGroup-secretVarValue}

Na kartici **Secrets**, pod **Dodatne promenljive**, u svakom redu.

Vrednost tajne. Semaphore je šifruje, ili upisuje u skladište tajni grupe, i nikad je više ne
prikazuje: kada kasnije otvorite grupu, polje je prazno. Ostavite prazno da zadržite sačuvanu
vrednost, upišite novu da je zamenite. Brisanje reda briše tajnu kada sačuvate grupu.

## Ime tajne promenljive okruženja {#varGroup-secretEnvName}

Na kartici **Secrets**, pod **Promenljive okruženja**, u svakom redu. Red dodajete dugmetom **+**
te sekcije.

Ime promenljive okruženja čija je vrednost tajna, na primer `DB_PASSWORD`. Postavlja se u
okruženju procesa koji izvršava zadatak, kao promenljive okruženja sa kartice **Variables**.

## Vrednost tajne promenljive okruženja {#varGroup-secretEnvValue}

Na kartici **Secrets**, pod **Promenljive okruženja**, u svakom redu.

Vrednost tajne. Kao kod tajne dodatne promenljive, nikad se više ne prikazuje: ostavite polje
prazno da zadržite sačuvanu vrednost, upišite novu da je zamenite.
