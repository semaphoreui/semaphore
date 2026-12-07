---
form: src/components/EditRoleForm.vue
---

# Izmeni ulogu

Uloga je imenovani skup dozvola unutar projekta. Uloge dajete članovima projekta, a član sme da
radi ono što dozvoljava bilo koja od njegovih uloga. Otvoren sa stranice Uloge projekta, dijalog
menja samo ulogu tog projekta; otvoren sa stranice Uloge van projekta, menja deljenu ulogu koju
može da koristi svaki projekat. Ugrađene uloge Owner, Manager, Task Runner i Guest ne mogu se
menjati.

## Ime {#role-name}

Ime pod kojim je uloga prikazana na stranici Uloge i svuda gde se uloga bira, na primer kada
dodajete člana u projekat. Polje je obavezno. Ulogu možete preimenovati u bilo kom trenutku.

## Slug {#role-slug}

Identifikator uloge. Semaphore ga popunjava iz imena dok kucate ime, sve dok sami ne izmenite
slug. Prima od 1 do 100 slova, cifara, donjih crta i crtica, na primer `release-managers`.

Slug se ne može promeniti kada se uloga sačuva: polje je zaključano kada menjate ulogu.

- Slug mora biti jedinstven, a provera ne razlikuje velika i mala slova. Slug deljene uloge mora
  se razlikovati od svake druge uloge; slug uloge projekta mora se razlikovati od deljenih uloga i
  od ostalih uloga njegovog projekta.
- `owner`, `manager`, `task_runner`, `guest` i `all` su rezervisani, bez obzira na velika i mala
  slova.

## Dozvole {#role-permissionsTitle}

Šta članovi koji imaju ulogu smeju da rade u projektu. Nova uloga nema nijednu označenu. Dozvole
svih uloga člana se sabiraju; administrator Semaphore-a sme sve u svakom projektu bez obzira na
uloge.

- **Može da čita projekat**: pregled projekta: šablona zadataka, zadataka i njihovih logova,
  inventory-ja, ključeva, repozitorijuma, grupa promenljivih, rasporeda i članova. Svako čitanje u
  projektu traži ovu dozvolu, a nijedna druga dozvola je ne uključuje, pa je označite za skoro
  svaku ulogu. Bez nje član vidi samo šablone zadataka i workflow-e koji ulozi daju sopstveni
  pristup, sa njihovim zadacima.
- **Može da pokreće zadatke projekta**: pokretanje zadataka iz šablona, njihovo zaustavljanje, i
  potvrđivanje ili odbijanje zadatka koji čeka potvrdu.
- **Može da menja projekat**: izmena podešavanja projekta i njegovo brisanje.
- **Može da upravlja resursima projekta**: pravljenje, izmena i brisanje šablona zadataka,
  inventory-ja, ključeva, repozitorijuma, grupa promenljivih, rasporeda, prikaza, integracija,
  skladišta tajni, runner-a projekta i uloga projekta; brisanje zadataka; podešavanje koje uloge
  smeju da koriste šablon zadatka.
- **Može da upravlja korisnicima projekta**: dodavanje članova u projekat, promena njihovih uloga
  i njihovo uklanjanje.
- **Može da pokreće workflow-e**: pokretanje workflow-a i zaustavljanje njegovih pokretanja.
- **Može da menja workflow-e**: pravljenje, izmena i brisanje workflow-a, i podešavanje koje uloge
  smeju da koriste workflow.
- **Može da odobrava workflow-e**: odobravanje ili odbijanje koraka pokretanja workflow-a koji
  čeka odobrenje.
