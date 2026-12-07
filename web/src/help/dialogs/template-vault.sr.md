---
form: src/components/TemplateVaults.vue
---

# Vault

Vault daje Ansible-u lozinku za fajlove i promenljive šifrovane pomoću Ansible Vault-a u
repozitorijumu playbook-a. Svaki vault šablona postaje jedna `--vault-id` opcija za
`ansible-playbook`. Vault se čuva sa šablonom, kada sačuvate dijalog šablona.

## Vault ID {#templateVaultDialog-name}

Opciono. Vault ID za koji je lozinka, oznaka kojom je sadržaj šifrovan
(`ansible-vault encrypt --vault-id prod@prompt`). Ostavite prazno za vault ID `default`.

ID se čuva malim slovima. Svaki vault šablona mora imati svoj ID, a samo jedan sme biti prazan.

## Tip {#templateVaultDialog-type}

Odakle dolazi lozinka:

- **Lozinka**: ključ iz Skladišta ključeva. Semaphore unosi njegovu lozinku kada je Ansible
  zatraži, pa se nikad ne upisuje u fajl.
- **Klijentska skripta**: klijentska skripta za vault lozinku koja ispisuje lozinku; Ansible je
  pokreće.

## Vault lozinka {#templateVaultDialog-vaultKeyId}

Prikazuje se kada je tip **Lozinka**.

Ključ koji sadrži vault lozinku. Prikazuju se samo ključevi tipa **Prijava lozinkom**; Semaphore
koristi njihovu lozinku i zanemaruje korisničko ime. Polje je obavezno.

## Putanja skripte {#templateVaultDialog-script}

Prikazuje se kada je tip **Klijentska skripta**.

Putanja do skripte, na primer `scripts/vault-pass-client.py`. Relativna putanja se računa od
direktorijuma u kom Ansible radi: korena repozitorijuma ili radnog direktorijuma šablona, ako ga
ima. Polje je obavezno.

Ime fajla mora da se završava sa `-client`, sa ekstenzijom ili bez nje: samo tada Ansible
pokreće fajl kao klijentsku skriptu i prosleđuje mu vault ID sa `--vault-id`. Skripta se
izvršava na mašini koja pokreće zadatak, kao korisnik pod kojim radi Semaphore.
