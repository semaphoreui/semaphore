---
form: src/views/Cluster.vue
---

# Brisanje zadataka iz Redis-a

Čvorovi klastera dele stanje skupa zadataka u Redis-u: koji zadaci čekaju, koji rade i koji čvor
poseduje koji. Ovaj dijalog briše iz Redis-a grupe zapisa koje označite, radi oporavka klastera
koji je zaglavljen, na primer sa završenim zadatkom koji se i dalje prikazuje kao pokrenut. Ništa
se ne briše iz baze podataka: zadaci zadržavaju svoj status, log i istoriju.

Šta god označili, svaki čvor takođe odbacuje zadatke koje drži u memoriji i ponovo ih čita iz
Redis-a i baze. Kada se dijalog otvori, označen je samo **Red čekanja**; označite samo grupe koje
su zaglavljene. Rezultat pokazuje koliko je zapisa uklonjeno.

## Red čekanja {#clusterClearDialog-queue}

Zadaci koji čekaju da ih neki čvor pokrene. Obrisani zadaci se ne pokreću: ostaju u bazi sa
statusom Waiting. Zaustavite ih ili ponovo pokrenite njihove šablone.

## Pokrenuti {#clusterClearDialog-running}

Zadaci koje klaster računa kao pokrenute. Brisanje ih ne zaustavlja: zadatak nastavlja da radi na
svom runner-u. Ali klaster gubi trag o njemu: zadatak se više ne računa u ograničenja paralelnih
zadataka servera i njegovog runner-a, pa može da se pokrene više zadataka nego što ograničenja
dozvoljavaju, a zadatak koji runner još nije preuzeo više mu se ne predaje.

## Aktivni po projektu {#clusterClearDialog-active}

Nezavršeni zadaci svakog projekta. Oni sprovode ograničenje paralelnih zadataka projekta i
sprečavaju pokretanje drugog zadatka šablona dok jedan radi, kada šablon ne dozvoljava paralelne
zadatke. Obrišite ovu grupu kada zadaci projekta beskonačno čekaju iza zadataka koji su se
završili. Zadaci koji tada rade više se ne računaju, pa novi zadaci projekta mogu da počnu pored
njih.

## Aliasi {#clusterClearDialog-aliases}

Nasumična imena koja Terraform, OpenTofu i Terragrunt zadaci dobijaju za vreme svog trajanja,
mapirana na zadatak. Pokrenut zadatak pristupa svom Terraform stanju na serveru preko ovog imena:
posle brisanja, pokrenut zadatak ovih aplikacija više ne može da se pronađe preko njega.

## Preuzimanja {#clusterClearDialog-claims}

Koji čvor poseduje koji zadatak. Čvor obnavlja preuzimanja svojih zadataka svakog minuta;
preuzimanje koje se ne obnovi ističe posle pet minuta. Zadatak bez preuzimanja smatra se
napuštenim: zadatak koji još nije stigao do runner-a vraća se u red za drugi čvor, a zadatak koji
runner već izvršava ostavlja se da se tamo završi.

## Polja u toku rada {#clusterClearDialog-runtimeFields}

Detalji svakog zadatka koje baza ne čuva: korisnik koji ga je pokrenuo, verzija sa kojom je
pokrenut, njegov alias, runner i status, i projekat svakog zadatka. Bez njih, čvor koji nije
pokrenuo zadatak prikazuje manje o njemu, a čistač napuštenih zadataka preskače pokrenut zadatak,
pa se zaglavljen zapis više ne uklanja sam.
