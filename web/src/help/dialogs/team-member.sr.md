---
form: src/components/TeamMemberForm.vue
---

# Novi član tima

Dodaje korisnika u projekat sa ulogom. Uloga određuje šta član sme da vidi i radi u projektu;
ništa drugo na njegovom nalogu se ne menja. Kada je administrator uključio pozivnice, korisnik
umesto toga dobija pozivnicu i postaje član kada je prihvati.

## Email ili korisničko ime {#teamMember-inviteType}

Prikazuje se kada se korisnici mogu pozvati i email-om i korisničkim imenom.

Kako birate osobu: **Email** da pozovete email adresu, **Username** da izaberete korisnika koji
već ima nalog na ovom Semaphore serveru.

## Email {#teamMember-email}

Prikazuje se kada se osoba poziva email-om.

Email adresa osobe koju pozivate. Postaje član projekta kada prihvati pozivnicu.

## Korisnik {#teamMember-userId}

Prikazuje se kada se osoba bira po korisničkom imenu.

Korisnik koji se dodaje, prikazan kao korisničko ime i puno ime. Polje je obavezno. Lista sadrži
sve korisnike Semaphore servera koji još nisu članovi projekta: osoba bez naloga mora ga prvo
dobiti od administratora.

## Uloga {#teamMember-role}

Šta član sme da radi u projektu. Polje je obavezno. Ugrađene uloge:

- **Owner**: sve, uključujući podešavanja projekta, njegov tim i njegovo brisanje.
- **Manager**: pokreće zadatke i workflow-e, odobrava workflow-e i pravi, menja i briše šablone
  zadataka, inventory-je, ključeve, repozitorijume, grupe promenljivih, rasporede, integracije i
  workflow-e. Manager ne može da menja podešavanja projekta ni njegov tim.
- **Task Runner**: vidi projekat, pokreće zadatke i workflow-e i odobrava workflow-e. Task Runner
  ne može ništa da menja u projektu.
- **Guest**: vidi projekat, njegove zadatke i njihove logove, i ništa ne menja.

Lista sadrži i uloge napravljene za ovaj projekat (**Uloge projekta**) i uloge koje dele svi
projekti (**Deljene uloge**). Takva uloga daje dozvole podešene za nju na stranici Uloge. Pozivnica
može nositi samo ugrađenu ulogu.

Član koji može da upravlja timom može dati bilo koju ulogu, uključujući **Owner**. Dijalog daje
jednu ulogu; dodajte još u koloni **Uloga** liste tima nakon toga.
