---
form: src/components/IntegrationMatcherForm.vue
---

# Izmeni uslov

Uslov je provera dolaznog zahteva. Uslovi određuju koju integraciju pokreće zahtev ka aliasu
projekta, pa jedan URL može da služi više integracija: integracija se pokreće samo kada su
ispunjeni svi njeni uslovi. Koriste se samo kada je za integraciju uključeno **Koristi alias
projekta**; tada se integraciji pristupa samo preko aliasa projekta.

Integracija pronađena preko aliasa projekta bez uslova nikad se ne pokreće: dodajte bar jedan.

## Name {#integrationMatcherForm-name}

Ime pod kojim je uslov prikazan na stranici integracije. Ne menja šta uslov proverava. Polje je
obavezno.

## Match on {#integrationMatcherForm-matchType}

Deo zahteva koji uslov čita:

- **Header**: vrednost zaglavlja zahteva.
- **Body**: telo zahteva.

## Body Data Format {#integrationMatcherForm-bodyDataType}

Prikazuje se kada je **Match on** podešeno na **Body**.

Kako se telo čita:

- **JSON**: telo se parsira kao JSON, a **Key** je putanja do jedne vrednosti u njemu.
- **String**: celo telo se poredi kao tekst, a **Key** se ne koristi.

## Key {#integrationMatcherForm-key}

Šta se čita iz zahteva. Polje je obavezno.

- Za **Header**: ime zaglavlja, na primer `X-GitHub-Event`. Velika i mala slova nisu bitna.
- Za **Body** u formatu **JSON**: putanja do vrednosti, delovi spojeni tačkama; element niza se
  piše kao `.[0]`, na primer `repository.full_name` ili `commits.[0].id`.
- Za **Body** u formatu **String**: ne koristi se, ali forma zahteva vrednost; upišite bilo šta.

## Comparison Method {#integrationMatcherForm-method}

Kako se vrednost pročitana iz zahteva poredi sa **Value**:

- **==**: dve vrednosti su jednake.
- **!=**: dve vrednosti se razlikuju. Zaglavlje ili ključ koji zahtev nema računa se kao različit.
- **Contains**: vrednost pročitana iz zahteva sadrži **Value**.

## Value {#integrationMatcherForm-value}

Tekst sa kojim se poredi, na primer `push` ili `refs/heads/main`. Poređenje je tačno i razlikuje
velika i mala slova. Broj ili boolean iz JSON tela poredi se u tekstualnom obliku: `42`, `true`.
Polje je obavezno.
