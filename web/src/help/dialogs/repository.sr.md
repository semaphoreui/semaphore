---
form: src/components/RepositoryForm.vue
---

# Izmeni repozitorijum

Repozitorijum je mesto odakle dolaze playbook-ovi, Terraform kod ili skripte šablona zadatka: Git
repozitorijum ili direktorijum na mašini koja izvršava zadatke. Pre svakog zadatka Semaphore
klonira Git repozitorijum, ili ažurira kopiju koju je ranije klonirao, prelazi na branch i
izvršava zadatak u toj kopiji.

## Ime {#repository-name}

Ime pod kojim je repozitorijum prikazan na stranici Repozitorijumi i u biraču repozitorijuma
šablona zadatka i inventory-ja. Polje je obavezno.

## URL ili putanja {#repository-gitUrl}

Gde se nalazi kod. Polje je obavezno. Čipovi ispod njega prikazuju vrstu adrese koju ste upisali,
a klik na čip prepisuje adresu u tu vrstu.

- **ssh**: `git@github.com:org/repo.git` ili `ssh://git@github.com/org/repo.git`. Git se
  prijavljuje korisnikom iz adrese i **SSH ključem** izabranim u **Pristupni ključ**.
- **https** i **http**: `https://github.com/org/repo.git`. Privatnom repozitorijumu je potreban
  ključ **Prijava lozinkom**; javnom **Bez ključa**. Izbegavajte `http`: korisničko ime i lozinka
  tada putuju nešifrovani.
- **git**: `git://host/org/repo.git`, Git protokol samo za čitanje, koji nema prijavu.
- **file**: `file:///srv/git/repo.git`, Git repozitorijum na disku mašine koja izvršava zadatak,
  kloniran kao udaljeni.
- **aps. putanja**: apsolutna putanja kao što je `/srv/playbooks` ili `D:\playbooks`. Semaphore
  je ne klonira: zadatak se izvršava direktno u tom direktorijumu, koji mora postojati na mašini
  koja izvršava zadatak (Semaphore server ili runner). Branch se na nju ne primenjuje.

Promena adrese uklanja kopije koje je Semaphore server klonirao sa stare adrese.

## Branch / tag {#repository-gitBranch}

Branch koji Semaphore klonira i održava ažurnim, na primer `main`. Polje je obavezno, osim za
apsolutnu putanju, za koju je zaključano.

Šablon zadatka može da navede svoj branch, koji ima prednost nad ovim, a šablon može da dozvoli
svojim zadacima da izaberu branch pri pokretanju. Tag takođe radi, ali tag se ne može pull-ovati,
pa Semaphore klonira repozitorijum iznova pre svakog zadatka.

## Jedan checkout za sve šablone {#repository-monorepo}

Podrazumevano isključeno: svaki šablon zadatka dobija svoju kopiju repozitorijuma. Označite polje
da klonirate repozitorijum jednom i delite tu kopiju između svih šablona koji ga koriste, za
repozitorijum prevelik da bi se čuvala kopija po šablonu.

Deljena kopija ostaje na branch-u ovog repozitorijuma: šabloni koji je koriste ne mogu imati svoj
branch, a njihovi zadaci ne mogu izabrati drugi branch ili commit. Zaključano za apsolutnu
putanju.

## Pristupni ključ {#repository-sshKeyId}

Ključ iz Skladišta ključeva kojim se Git prijavljuje na repozitorijum. Polje je obavezno. Nudi
ključeve tri tipa, a koji birate zavisi od URL-a:

- **SSH ključ** za `ssh` URL. Semaphore učitava privatni ključ u SSH agenta za vreme kloniranja
  ili ažuriranja. Korisnik je onaj iz URL-a, kao `git` u `git@github.com:org/repo.git`.
- **Prijava lozinkom** za `https` URL: korisničko ime i lozinka, ili pristupni token Git servera.
  Sa praznim korisničkim imenom lozinka se šalje sama, kao korisničko ime, što neki serveri
  očekuju za token. Isti kredencijali se daju `ansible-galaxy`-ju za role i kolekcije na istom
  serveru.
- **Bez ključa** za javni repozitorijum, `git` ili `file` URL, ili apsolutnu putanju.

Ključ koji ne odgovara URL-u ne daje Git-u kredencijale, pa kloniranje privatnog repozitorijuma
tada ne uspeva.
