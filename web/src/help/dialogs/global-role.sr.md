---
form: src/components/EditGlobalRoleForm.vue
---

# Izmeni globalnu ulogu

Globalna uloga daje dozvole nad celom Semaphore instancom korisnicima kojima je dodeljena;
dodeljujete je u dijalogu korisnika. Ne daje pristup unutar projekata: on dolazi samo iz uloga koje
korisnik ima kao član projekta. Administrator ima sve globalne dozvole bez obzira na dodeljene
uloge. Globalne uloge su Pro mogućnost.

## Ime {#globalRole-name}

Ime pod kojim je uloga prikazana na kartici Globalne uloge stranice Korisnici i u dijalogu
korisnika. Polje je obavezno. Ulogu možete preimenovati u bilo kom trenutku.

## Slug {#globalRole-slug}

Identifikator uloge. Semaphore ga popunjava iz imena dok kucate ime, sve dok sami ne izmenite
slug. Prima od 1 do 100 slova, cifara, donjih crta i crtica, na primer `user-admins`.

Slug mora biti jedinstven među globalnim ulogama; uloga projekta može imati isti slug. Ne može se
promeniti kada se uloga sačuva: polje je zaključano kada menjate ulogu.

## Globalne dozvole {#globalRole-permissionsTitle}

Šta korisnik koji ima ulogu sme da radi na celoj instanci. Nova uloga nema nijednu označenu.
Dozvole svih globalnih uloga korisnika se sabiraju.

- **Može da upravlja korisnicima**: pravljenje, izmena i brisanje korisnika i pregled njihovih
  detalja u listi korisnika. Takav korisnik ne može nekoga da učini administratorom ili Pro
  korisnikom, i ne može da menja ili briše administratora ili korisnika koji ima globalnu dozvolu
  koju on sam nema.
- **Može da upravlja globalnim ulogama**: pravljenje, izmena i brisanje globalnih uloga i deljenih
  uloga projekata, i odlučivanje koji korisnici imaju koju globalnu ulogu. Dajte je samo ljudima
  kojima poveravate celu instancu.
- **Može da upravlja sistemskim podešavanjima**: izmena podešavanja instance, aplikacija,
  globalnih runner-a i mapiranja grupa; pregled klastera i informacija o serveru; pregled i
  uklanjanje zadataka svih projekata; brisanje keša servera.
- **Može da čita audit log**: čitanje i izvoz audit loga instance.
