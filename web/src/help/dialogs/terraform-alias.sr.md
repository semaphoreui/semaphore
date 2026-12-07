---
form: src/components/TerraformAliasForm.vue
---

# Izmeni ključ

Alias je adresa HTTP backend-a koji Semaphore poslužuje za ovaj workspace: Terraform ili OpenTofu
usmeren na njega čita, upisuje, zaključava i otključava stanje workspace-a u Semaphore-u.
Semaphore pravi adresu kada napravite alias; u ovom dijalogu birate samo ključ koji je štiti.
Aliasi su mogućnost Semaphore PRO verzije.

## Auth key {#tfAlias-authKeyId}

Ključ koji štiti alias. Lista nudi samo ključeve tipa **Prijava lozinkom** iz Skladišta ključeva
projekta; ako je lista prazna, prvo napravite jedan tamo.

Klijent aliasa šalje korisničko ime i lozinku ovog ključa. Posle čuvanja kopirajte adresu iz
liste aliasa i stavite je u `http` backend vaše konfiguracije, sa korisničkim imenom i lozinkom
ključa:

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
    username       = "LOGIN"
    password       = "PASSWORD"
  }
}
```

Adresa odgovara na podrazumevane metode `http` backend-a, pa jedna adresa služi za stanje,
zaključavanje i otključavanje. Izbor drugog ključa za postojeći alias zadržava njegovu adresu:
klijentima su tada potrebni korisničko ime i lozinka novog ključa.
