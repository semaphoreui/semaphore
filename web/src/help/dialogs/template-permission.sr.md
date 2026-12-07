---
form: src/components/EditTemplatePermissionForm.vue
---

# Dozvole šablona

Daje ulozi dodatne dozvole na ovom jednom šablonu. Član koji ima ulogu dobija ih pored dozvola koje
uloga ima u celom projektu: dodela ovde samo dodaje, nikad ne oduzima dozvolu. Član sa više uloga
dobija svaku dozvolu koja je dodeljena bilo kojoj od njih.

## Uloga {#templatePerm-roleSlug}

Uloga koja dobija dozvole. Lista prikazuje uloge ovog projekta, deljene uloge i ugrađene uloge.
Polje je obavezno, a uloga može imati samo jednu dodelu na šablonu: server odbija drugu.

Uloga sačuvane dodele ne može se promeniti. Server zadržava ulogu i čuva samo dozvole, šta god
ovde izabrali. Da dozvole date drugoj ulozi, uklonite ovu dodelu iz liste i dodajte novu.

## Dozvole {#templatePerm-permissionsTitle}

Šta član koji ima ulogu sme da radi sa ovim šablonom:

- **Može da vidi ovaj šablon**: šablon je u listi šablona, sa svojim zadacima i njihovim
  logovima.
- **Može da pokreće ovaj šablon**: pokretanje zadataka iz šablona, kao i zaustavljanje,
  potvrđivanje ili odbijanje njegovih zadataka.
- **Može da menja ovaj šablon**: izmena i brisanje šablona, zaustavljanje svih njegovih zadataka
  i upravljanje ovim dozvolama.

Pokretanje ili izmena uključuju i viđenje šablona: kada označite bilo koje od njih, **Može da vidi
ovaj šablon** se takođe označava i ne može se poništiti. Ostavite sva polja neoznačena da sačuvate
dodelu koja ništa ne daje.
