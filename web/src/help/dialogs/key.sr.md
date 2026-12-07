---
form: src/components/KeyForm.vue
---

# Izmeni ključ

Ključ iz Skladišta ključeva čuva kredencijal koji projekat koristi bez prikazivanja: SSH ključ ili
lozinku kojom se Ansible prijavljuje na hostove, kredencijale Git repozitorijuma, lozinku Ansible
vault-a, tajnu integracije. Inventory-ji, repozitorijumi, šabloni zadataka i integracije upućuju
na ključ po imenu. Kada se sačuva, tajna se nikad ne šalje nazad browser-u.

## Ime ključa {#key-name}

Ime pod kojim je ključ prikazan u Skladištu ključeva i u biračima ključeva inventory-ja,
repozitorijuma, šablona zadataka i integracija. Polje je obavezno. Izaberite ime koje kaže šta
ključ otvara, na primer `Deploy ključ web servera`.

## Izvor {#key-source}

Gde se čuva tajna ključa. Kartice:

- **Local**: tajna se upisuje u ovaj dijalog i čuva u bazi Semaphore-a, šifrovana kada je
  administrator podesio ključ za šifrovanje pristupnih ključeva. Ovo je podrazumevano.
- **Storage**: tajna se čuva u spoljnom skladištu tajni projekta, izabranom u **Storage** ispod.
  Kartica postoji samo u Pro izdanju. Sama skladišta podešavaju se na kartici **Storages**
  Skladišta ključeva.
- **Env**: tajna se čita iz promenljive okruženja procesa Semaphore servera. Upišite ime
  promenljive u polje ispod kartica.
- **File**: tajna se čita iz fajla na Semaphore serveru. Upišite apsolutnu putanju fajla u polje
  ispod kartica. Fajl mora biti unutar direktorijuma za tajne servera (`dirs.secrets` u njegovoj
  konfiguraciji, podrazumevano `/tmp/semaphore`); putanja van njega, ili ona sa `..`, ne uspeva
  kada se ključ koristi. Završni prelom reda u fajlu se uklanja.

Sa **Env** i **File**, Semaphore nikad ne upisuje tajnu: čita vrednost svaki put kada je zadatak
koristi, pa tajnu menjate tamo gde se nalazi. Vrednost mora odgovarati **Tipu** ključa. Ključ tipa
**Tekst** uzima vrednost kakva jeste. Ključ tipa **SSH ključ** ili **Prijava lozinkom** očekuje
JSON sa poljima tog tipa, na primer:

```json
{"login": "deploy", "password": "s3cret"}
```

```json
{"login": "deploy", "passphrase": "", "private_key": "-----BEGIN OPENSSH PRIVATE KEY-----\n..."}
```

Kada menjate ključ, kartice su zaključane dok se ne označi **Zameni**. Ključ sinhronizovan iz
skladišta tajni zadržava svoj izvor, a njegovo ime i tip se ne mogu menjati.

## Storage {#key-sourceStorageId}

Prikazuje se kada je izabrana kartica **Storage**.

Skladište tajni projekta koje čuva tajnu: HashiCorp Vault, OpenBao, Devolutions Server, AWS
Secrets Manager ili Azure Key Vault, onako kako je podešeno na kartici **Storages** Skladišta
ključeva.

- Skladište koje nije samo za čitanje prima tajnu koju upišete u ovaj dijalog: Semaphore je
  upisuje tamo kada sačuvate. Brisanje ključa briše tajnu i iz skladišta. Ključ koji se čuva u
  takvom skladištu ne može se kasnije premestiti u drugo skladište.
- Skladište samo za čitanje se samo čita. Dijalog tada ne prikazuje polja za tajnu, a Semaphore je
  čita iz skladišta svaki put kada zadatak koristi ključ.

## Source Key {#key-sourceStorageKey}

Prikazuje se kada je izabrano **Storage**.

Gde se tajna nalazi u tom skladištu, na primer putanja do tajne u HashiCorp Vault-u.

## Tip {#key-type}

Kakav kredencijal ključ čuva. Polje je obavezno, a polja ispod njega menjaju se sa tipom.

- **SSH ključ**: privatni ključ, sa opcionim korisničkim imenom i passphrase-om. Ansible se njime
  povezuje na hostove, a Git njime klonira repozitorijum sa `ssh` URL-om.
- **Prijava lozinkom**: korisničko ime i lozinka. Ansible se njima povezuje na hostove ili postaje
  drugi korisnik (**Sudo kredencijali** inventory-ja); Git njima klonira `https` repozitorijum;
  lozinka otvara Ansible vault šablona zadatka.
- **Tekst**: jedna tajna vrednost bez korisničkog imena: token, API ključ, lozinka. Koristite ga
  za tajnu integracije. Ne može biti SSH ključ, sudo kredencijal, vault lozinka ni pristupni ključ
  repozitorijuma.
- **Bez ključa**: bez kredencijala. Koristite ga za repozitorijum kom prijava nije potrebna (javni
  `https` repozitorijum, `file` URL ili lokalna putanja) i za inventory čijim hostovima nisu
  potrebni kredencijali ili sami definišu vezu.

## Korisničko ime {#key-loginPasswordLogin}

Prikazuje se kada je tip **Prijava lozinkom**. Opciono.

Korisničko ime kredencijala.

- Ansible se povezuje na hostove kao ovaj korisnik (`--user`); kao **Sudo kredencijali**
  inventory-ja, to je korisnik kojim Ansible postaje (`--become-user`). Kada je polje prazno,
  Ansible koristi korisnika kog navodi inventory ili njegova sopstvena konfiguracija.
- Za `https` repozitorijum, Git se prijavljuje ovim korisnikom i lozinkom. Ostavite prazno za
  token koji Git server prima samostalno: lozinka se tada šalje kao korisničko ime.

## Lozinka {#key-loginPasswordPassword}

Prikazuje se kada je tip **Prijava lozinkom**. Obavezno.

Lozinka kredencijala. Semaphore njome odgovara na upite Ansible-a za lozinku: SSH lozinka
(`--ask-pass`) za korisničke kredencijale, `become` lozinka (`--ask-become-pass`) za sudo
kredencijale i vault lozinka za Ansible vault. Za `https` repozitorijum to je lozinka ili
pristupni token Git servera.

## Vrednost {#key-stringValue}

Prikazuje se kada je tip **Tekst**. Obavezno.

Sama tajna vrednost, na primer token prema kom integracija proverava zahteve koje prima. Čuva se
onako kako je upisana.

## Korisničko ime {#key-sshLogin}

Prikazuje se kada je tip **SSH ključ**. Opciono.

Korisnik kojim se Ansible povezuje na hostove (`--user`). Kada je polje prazno, Ansible koristi
korisnika kog navodi inventory ili njegova sopstvena konfiguracija.

Za Git repozitorijum, stavite korisnika u URL repozitorijuma, kao u
`git@github.com:org/repo.git`.

## Passphrase {#key-sshPassphrase}

Prikazuje se kada je tip **SSH ključ**. Opciono.

Passphrase kojim je privatni ključ šifrovan. Ostavite prazno za ključ bez passphrase-a. Pogrešan
passphrase čini da svaki zadatak koji koristi ključ ne uspe kada se ključ učitava. Ključ koji je
generisao Semaphore nema passphrase: ono što ovo polje sadrži tada se odbacuje.

## Generate SSH Key {#key-generateSshKey}

Prikazuje se kada je tip **SSH ključ**.

Semaphore pravi novi par ključeva kada sačuvate: 2048-bitni RSA privatni ključ, koji ostaje u
ključu, i njegov javni ključ, koji se prikazuje jednom u dijalogu posle čuvanja, a zatim pod
**Javni ključ** svaki put kada menjate ključ. Dodajte javni ključ u `~/.ssh/authorized_keys` na
hostovima ili kao deploy ključ Git repozitorijuma.

Polje privatnog ključa je zaključano dok je polje označeno. Na postojećem ključu prvo označite
**Zameni**: stari par ključeva se zamenjuje. Ključ čija se tajna čita iz **Env**, **File** ili
skladišta samo za čitanje ne može se generisati, jer Semaphore nema gde da ga upiše.

## Privatni ključ {#key-sshPrivateKey}

Prikazuje se kada je tip **SSH ključ**. Obavezno osim ako je označeno **Generate SSH Key**.

Privatni ključ, u OpenSSH ili PEM formatu, uključujući redove `BEGIN` i `END`. Za zadatak ga
Semaphore učitava u sopstvenog SSH agenta, kog Ansible i Git koriste za vreme trajanja zadatka.

## Javni ključ {#key-publicKey}

Prikazuje se kada menjate SSH ključ koji je generisao Semaphore, dok **Zameni** nije označeno.

Javna polovina generisanog para ključeva. **Show** ga prikazuje, dugme za kopiranje ga stavlja u
clipboard. Dodajte ga u `~/.ssh/authorized_keys` na hostovima ili kao deploy ključ Git
repozitorijuma.

To je javni ključ para koji je Semaphore poslednji generisao. Kada ručno zamenite privatni ključ
opcijom **Zameni**, ključ prikazan ovde mu više ne odgovara.

## Zameni {#key-overrideSecret}

Prikazuje se kada menjate postojeći ključ.

Semaphore nikad ponovo ne prikazuje sačuvanu tajnu, pa su polja tajne prazna i zaključana.
Označite polje da zamenite tajnu: izvor, tip i polja tajne se otvaraju, i sve u njima se čuva
iznova, pa unesite celu tajnu ponovo, ne samo deo koji se menja. Bez toga, čuvanje menja samo ime
ključa.

Čuvanje ključa uklanja i kopije repozitorijuma koji ga koriste, koje Semaphore server čuva:
sledeći zadatak ih ponovo klonira.
