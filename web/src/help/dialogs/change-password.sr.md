---
form: src/components/ChangePasswordForm.vue
---

# Promena lozinke

Postavlja novu lozinku za prijavu na Semaphore korisničkim imenom i lozinkom. Nova lozinka važi
kada pritisnete **Sačuvaj**. Spoljni korisnik, koji se prijavljuje preko LDAP-a ili OpenID
Connect-a, ovde nema lozinku koju bi menjao.

## Trenutna lozinka {#changePassword-currentPassword}

Prikazuje se kada menjate sopstvenu lozinku.

Vaša lozinka kakva je sada. Polje je obavezno: Semaphore je proverava pre nego što postavi novu,
da ukradena sesija ili API token ne bi mogli da se pretvore u vašu lozinku. Server odbija izmenu
kada lozinka ne odgovara.

Administrator ili upravnik korisnika koji resetuje lozinku drugog korisnika ne vidi ovo polje.

## Lozinka {#changePassword-password}

Nova lozinka. Polje je obavezno. Kliknite na ikonu oka da vidite šta ste upisali.

Semaphore čuva samo hash lozinke.
