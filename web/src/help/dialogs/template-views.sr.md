---
form: src/components/EditViewsForm.vue
---

# Izmeni prikaze

Prikazi su kartice iznad liste šablona zadataka. Prikaz pokazuje šablone koje ste stavili u njega
ili sve šablone projekta. Dijalog odmah čuva svaku izmenu: nema dugmeta Sačuvaj za ceo dijalog.
Prevucite prikaz za njegovu ručku da promenite redosled kartica.

## Naslov {#viewsForm-title}

Ime kartice. Upišite ga i potvrdite kvačicom pored polja; krstić vraća sačuvani naslov. Novi
prikaz se čuva kada ima naslov i kada ga potvrdite ili promenite neko od njegovih podešavanja.
Zatvaranje dijaloga ne čuva naslov koji niste potvrdili.

Zupčanik otvara podešavanja prikaza ispod njegovog naslova.

## Brisanje {#viewsForm-viewDelete}

Ikona korpe odmah briše prikaz, bez pitanja. Šabloni prikaza se ne brišu: ostaju u projektu i više
nisu ni u jednom prikazu.

## Type {#viewsForm-type}

Koje šablone kartica prikazuje:

- **Custom**: šabloni čije polje **Prikaz**, u dijalogu šablona, navodi ovaj prikaz. Ovo je
  podrazumevano.
- **All**: svi šabloni projekta, bez obzira na prikaz.

Član vidi samo šablone koje sme da vidi, u bilo kom prikazu.

## Sort by {#viewsForm-sortColumn}

Kolona po kojoj se sortiraju šabloni kartice; **Name** je jedina. Kartica bez nje takođe se
sortira po imenu, pa polje ima smisla zajedno sa **Reverse**.

## Reverse {#viewsForm-sortReverse}

Sortira karticu opadajućim redom. Radi samo kada je **Sort by** podešeno.

## Hidden {#viewsForm-hidden}

Sakriva karticu od članova koji ne mogu da upravljaju resursima projekta. Oni koji mogu i dalje je
vide, precrtanu. Sakrivanje kartice ne sakriva njene šablone: prikaz tipa **All** ih i dalje
prikazuje.

## Show task counts {#viewsForm-showTemplateStats}

Prikazuje na kartici koliko je njenih šablona u kom stanju, kao jedan čip sa obojenim segmentima:
zeleno za poslednji zadatak koji je uspeo, crveno za neuspešan, sivo za zaustavljen ili šablon koji
nikad nije pokrenut, narandžasto za zadatak koji čeka potvrdu, plavo za zadatak u redu ili u toku.
Podrazumevano je isključeno, a brojevi se računaju samo za prikaze koji ga imaju uključeno.

## Dodaj prikaz {#viewsForm-add}

Dodaje prikaz na kraj liste, sa praznim naslovom za upis.
