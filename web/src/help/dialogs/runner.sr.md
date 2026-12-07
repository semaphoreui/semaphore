---
form: src/components/RunnerForm.vue
---

# Izmeni Runner

Runner je poseban `semaphore runner` proces koji izvršava zadatke na svojoj mašini umesto na
Semaphore serveru. Zadatak ide runner-u kada je server podešen da zadatke izvršava na runner-ima,
ili kada šablon zadatka ili njegov inventory ima runner tag. Server tada bira runner koji je
uključen, registrovan, na mreži i nije dostigao svoje ograničenje paralelnih zadataka: prvo
runner-e projekta, pa globalne runner-e, nasumičnim redom unutar svake grupe. Kada su svi
odgovarajući runner-i van mreže ili zauzeti, zadatak čeka u redu; kada nijedan runner ne
odgovara, zadatak ne uspeva.

## Ime {#runner-name}

Obavezno. Ime pod kojim je runner prikazan na stranici Runner-i, na primer host na kom radi. Ne
menja koje zadatke runner dobija.

## Tags {#runner-tags}

Dostupno u Semaphore Pro verziji; u drugim izdanjima polje je zaključano.

Tagovi koji biraju zadatke ovog runner-a. Zadatak sa runner tagom ide samo runner-ima koji nose
taj tag; tag šablona zadatka ima prednost nad tagom inventory-ja. Upišite tag i pritisnite Enter,
ili izaberite neki koji koriste drugi runner-i. Prazni i ponovljeni tagovi se uklanjaju pri
čuvanju.

Runner projekta mora imati bar jedan tag osim ako je označeno **Podrazumevani**.

## Podrazumevani {#runner-isDefault}

Zadatak bez runner taga ide samo runner-ima označenim kao podrazumevani. Poništite polje za
runner koji treba da preuzima samo zadatke sa nekim od svojih tagova.

Polje je označeno za novi globalni runner, a neoznačeno za novi runner projekta.

## Registracija {#runner-registered}

Prikazuje se kada pravite runner.

- Označeno (podrazumevano): server pravi runner sa njegovim tokenom. Posle **Napravi** dijalog
  prikazuje token i komande koje pokreću runner sa njim.
- Neoznačeno: runner se pravi bez tokena. Kasnije kliknite **Generiši novi token za registraciju**
  (ikona sa dve strelice) u redu runner-a da dobijete jednokratni token za registraciju, koji važi
  jedan sat, i registrujte runner komandom `semaphore runner register`.

Neregistrovan runner ne dobija zadatke.

## Webhook {#runner-webhook}

Opciono. URL koji server poziva kada da zadatak ovom runner-u, na primer da pokrene runner na
zahtev. Server šalje `POST` zahtev sa JSON telom:

```json
{"action": "start", "project_id": 1, "task_id": 42, "template_id": 7, "runner_id": 3}
```

URL mora da odgovori statusom 200 ili 204 u roku od 30 sekundi; u suprotnom zadatak ne uspeva.
Runner sa webhook-om uvek se smatra da je na mreži, čak i kada se skoro nije javio serveru.
Ostavite polje prazno za runner koji radi stalno.

## Najveći broj paralelnih zadataka {#runner-maxParallelTasks}

Broj zadataka koje runner sme da izvršava odjednom. Kada se dostigne ograničenje, sledeći zadatak
ide drugom odgovarajućem runner-u ili čeka u redu. Ostavite polje prazno ili postavite `0` za bez
ograničenja.

## Uključeno {#runner-active}

Samo uključen runner dobija nove zadatke. Poništite polje da izvadite runner iz upotrebe bez
brisanja; prekidač u listi runner-a radi isto.

Polje je neoznačeno za novi runner: označite ga ili uključite runner kasnije u listi.
