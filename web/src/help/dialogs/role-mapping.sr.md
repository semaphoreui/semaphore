---
form: src/components/RoleMappingForm.vue
---

# Novo mapiranje

Mapiranje daje ulogu u projektu svakom korisniku koji se prijavljuje preko LDAP ili OpenID Connect
provajdera i pripada nekoj grupi tamo. Semaphore pri svakoj prijavi čita grupe korisnika preko
provajdera i daje ili oduzima mapirane uloge u skladu sa njima, pa korisnik koji napusti grupu
gubi ulogu pri sledećoj prijavi. Mapirana uloga čini korisnika članom projekta. Mapiranje se ne
može menjati: obrišite ga i dodajte novo.

## Provajder {#roleMapping-provider}

LDAP direktorijum ili OpenID Connect provajder iz kog dolazi grupa. Lista sadrži provajdere
podešene u konfiguraciji servera. Polje je obavezno.

Grupe se čitaju samo kada je provajder podešen za to: LDAP provajderu je potrebna baza za pretragu
grupa (`group_search_dn`), a OpenID Connect provajder navodi claim sa grupama (`groups_claim`).
Mapiranje provajdera koji je kasnije uklonjen iz konfiguracije ostaje u listi, označeno sa
**Provajder nije podešen**.

## Grupa {#roleMapping-group}

Ime grupe onako kako ga daje provajder. Polje je obavezno.

- LDAP: vrednost atributa imena grupe u zapisu grupe, podrazumevano `cn`, na primer `devops`. Pun
  DN kao što je `cn=devops,ou=groups,dc=example,dc=com` svodi se na svoj `cn`.
- OpenID Connect: jedna od vrednosti claim-a sa grupama, onako kako je provajder šalje.

## Projekat {#roleMapping-projectId}

Projekat u kom se daje uloga. Polje je obavezno. Administrator vidi sve projekte; svaki drugi
korisnik vidi samo projekte čiji je član.

## Uloga {#roleMapping-role}

Uloga koju članovi grupe dobijaju u projektu. Polje je obavezno i dostupno je kada se izabere
projekat. Lista sadrži uloge tog projekta, deljene uloge i ugrađene uloge. Kada izaberete drugi
projekat, uloga koja tamo ne postoji se briše.

Uloga **Owner** data mapiranjem ne računa se kada vas Semaphore sprečava da oduzmete ulogu
poslednjem vlasniku projekta, jer može nestati pri sledećoj prijavi. Zadržite bar jednog vlasnika
dodatog ručno.
