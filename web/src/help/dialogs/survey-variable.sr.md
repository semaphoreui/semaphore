---
form: src/components/SurveyVars.vue
---

# Promenljiva upitnika

Promenljiva upitnika je pitanje koje dijalog zadatka postavlja svaki put kada pokrenete šablon.
Odgovor stiže do zadatka kao promenljiva: dodatna promenljiva za Ansible, `-var` za Terraform i
OpenTofu, argument za skriptu ili promenljiva okruženja. Promenljiva se čuva sa šablonom, kada
sačuvate dijalog šablona. Isti dijalog menja upitnik workflow-a, gde se tip **Secret** ne nudi.

## Ime {#surveyVarDialog-name}

Ime pod kojim zadatak dobija odgovor: ime dodatne promenljive, Terraform promenljive,
`name=value` argumenta skripte ili promenljive okruženja. Razmaci na krajevima se uklanjaju. Polje
je obavezno.

Koristite ime koje nema nijedna druga promenljiva upitnika i koje alat prihvata, na primer
`app_version`. Odgovor zamenjuje istoimenu promenljivu iz grupe promenljivih šablona.

## Naslov {#surveyVarDialog-title}

Oznaka polja u dijalogu zadatka, na primer `Verzija za deploy`. To je i tekst čipa promenljive u
dijalogu šablona. Polje je obavezno.

## Opis {#surveyVarDialog-description}

Opciono. Savet prikazan ispod polja dijaloga zadatka dok je polje u fokusu: šta upisati, ili
primer.

## Tip {#surveyVarDialog-type}

Kakav odgovor traži dijalog zadatka:

- **String**: jedan red teksta. Ovo je podrazumevano.
- **Integer**: samo cifre; dijalog zadatka odbija sve drugo, pa i znak minus. Odgovor ipak stiže
  do zadatka kao tekst: pretvorite ga u playbook-u, na primer sa `| int`.
- **Secret**: tekst koji dijalog zadatka maskira. Odgovor se ne čuva sa zadatkom, pa ponovno
  pokretanje ponovo traži odgovor, a Ansible ga dobija u fajlu šifrovanom vault-om. Tajna nema
  podrazumevanu vrednost.
- **Enum**: jedna vrednost izabrana iz liste koju definišete ispod.
- **Text**: više redova teksta.
- **Select**: više vrednosti izabranih iz liste koju definišete ispod. Zadatak ih dobija kao
  listu; u argumentu, `-var`-u ili promenljivoj okruženja lista se piše kao JSON, na primer
  `["a","b"]`.

Promena tipa briše podrazumevanu vrednost, a tip bez liste briše vrednosti.

## Prosledi promenljivu kao {#surveyVarDialog-target}

Kako odgovor stiže do zadatka:

- **Extra variable**: uobičajeni način alata. Ansible ga dobija kao dodatnu promenljivu,
  Terraform i OpenTofu kao `-var name=value`, Bash, PowerShell ili Python skripta kao
  `name=value` argument posle skripte.
- **Environment variable**: promenljiva okruženja procesa, `name=value`, za svaku vrstu šablona.
  Promenljiva se tada ne prosleđuje na drugi način.

## Ključ {#surveyVarDialog-valueName}

Prikazuje se kada je tip **Enum** ili **Select**.

Tekst koji dijalog zadatka prikazuje za ovu vrednost u listi. Svaka vrednost mora imati ključ, a
ključevi moraju biti različiti: u suprotnom dijalog odbija da sačuva promenljivu.

## Vrednost {#surveyVarDialog-valueValue}

Prikazuje se kada je tip **Enum** ili **Select**.

Šta zadatak dobija kada se izabere ova vrednost. Može se razlikovati od ključa: ključ
`Production` može da prosledi `prod`.

## Add Value {#surveyVarDialog-addValue}

Prikazuje se kada je tip **Enum** ili **Select**.

Dodaje prazan red u listu vrednosti. **Enum** ili **Select** mora imati bar jednu vrednost. Ikona
korpe u redu ga uklanja.

## Podrazumevana vrednost {#surveyVarDialog-defaultValue}

Prikazuje se za svaki tip osim **Secret**.

Odgovor koji dijalog zadatka popunjava kada se otvori; tamo ga možete promeniti. Za **Enum**
izaberite jednu od vrednosti, za **Select** bilo koliko njih. Ostavite polje prazno da počnete sa
praznim odgovorom.

Podrazumevanu vrednost popunjava samo dijalog zadatka. Zadatak pokrenut na drugi način, na primer
preko API-ja, ne dobija podrazumevanu vrednost.

## Obavezno {#surveyVarDialog-required}

Dijalog zadatka ne pokreće zadatak dok promenljiva nema odgovor. Kao i podrazumevanu vrednost,
proveru radi samo dijalog zadatka, ne server.
