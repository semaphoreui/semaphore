---
form: src/components/EditTemplatePermissionForm.vue
---

# Dozvole workflow-a

Daje ulozi dodatne dozvole na ovom jednom workflow-u. Član koji ima ulogu dobija ih pored dozvola
koje uloga ima u celom projektu: dodela ovde samo dodaje, nikad ne oduzima dozvolu. Član sa više
uloga dobija svaku dozvolu koja je dodeljena bilo kojoj od njih.

## Uloga {#templatePerm-roleSlug}

Uloga koja dobija dozvole. Lista prikazuje uloge ovog projekta, deljene uloge i ugrađene uloge.
Polje je obavezno, a uloga može imati samo jednu dodelu na workflow-u: server odbija drugu.

Uloga sačuvane dodele ne može se promeniti. Server zadržava ulogu i čuva samo dozvole, šta god
ovde izabrali. Da dozvole date drugoj ulozi, uklonite ovu dodelu iz liste i dodajte novu.

## Dozvole {#templatePerm-permissionsTitle}

Šta član koji ima ulogu sme da radi sa ovim workflow-om:

- **Može da vidi ovaj workflow**: workflow je u listi workflow-a, sa svojim pokretanjima.
- **Može da pokreće ovaj workflow**: pokretanje workflow-a.
- **Može da menja ovaj workflow**: izmena i brisanje workflow-a i upravljanje ovim dozvolama.
- **Može da odobrava ovaj workflow**: odobravanje ili odbijanje koraka odobrenja u njegovim
  pokretanjima.

Pokretanje, izmena ili odobravanje uključuju i viđenje workflow-a: kada označite bilo koje od
njih, **Može da vidi ovaj workflow** se takođe označava i ne može se poništiti. Ostavite sva polja
neoznačena da sačuvate dodelu koja ništa ne daje.
