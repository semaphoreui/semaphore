---
form: src/components/IntegrationExtractValueForm.vue
---

# Izmeni izdvojenu vrednost

Izdvojena vrednost uzima deo dolaznog zahteva, na primer branch iz push događaja, i prosleđuje ga
zadatku koji integracija pokreće. Svaka vrednost integracije uzima se iz svakog zahteva koji
pokreće zadatak.

## Name {#integrationValueForm-name}

Ime pod kojim je vrednost prikazana na stranici integracije. Ne menja šta se uzima ni gde ide.
Polje je obavezno.

## Source of the Value {#integrationValueForm-valueSource}

Deo zahteva iz kog se uzima vrednost:

- **Header**: vrednost zaglavlja zahteva.
- **Body**: telo zahteva.

## Data Type of Body {#integrationValueForm-bodyDataType}

Prikazuje se kada je **Source of the Value** podešeno na **Body**.

Kako se telo čita:

- **JSON**: telo se parsira kao JSON, a **Key** je putanja do jedne vrednosti u njemu. Vrednost
  zadržava svoj JSON tip: broj, lista ili objekat stižu do zadatka kao takvi.
- **String**: celo telo se uzima kao tekst, a **Key** se ne koristi.

## Key {#integrationValueForm-key}

Šta se uzima iz zahteva. Polje je obavezno.

- Za **Header**: ime zaglavlja, na primer `X-GitHub-Event`. Velika i mala slova nisu bitna.
  Zaglavlje koje zahtev nema daje praznu vrednost.
- Za **Body** u formatu **JSON**: putanja do vrednosti, delovi spojeni tačkama; element niza se
  piše kao `.[0]`, na primer `repository.full_name` ili `commits.[0].id`. Putanja koju telo nema
  ne daje vrednost, a zadatak zadržava onu podešenu u integraciji.
- Za **Body** u formatu **String**: ne koristi se, ali forma zahteva vrednost; upišite bilo šta.

## Variable Usage {#integrationValueForm-variableType}

Gde vrednost ide u zadatku šablona:

- **Variables**: dodatna promenljiva zadatka, na isti način kako se prosleđuje odgovor na
  promenljivu upitnika. Zamenjuje odgovor ili promenljivu grupe promenljivih sa istim imenom.
- **Task Params**: parametar zadatka, na isti način kako se čuvaju opcije dijaloga zadatka. Ime
  `git_branch` postavlja branch zadatka kada šablon dozvoljava zamenu branch-a; početni
  `refs/heads/` se uklanja.

Integracija koja pokreće workflow zanemaruje ovu upotrebu: svaka vrednost postaje odgovor na
promenljivu upitnika workflow-a navedenu u **Variable**.

## Variable {#integrationValueForm-variable}

Ime pod kojim se vrednost prosleđuje, na primer `branch` za dodatnu promenljivu koju playbook čita
kao `{{ branch }}`. Polje je obavezno.
