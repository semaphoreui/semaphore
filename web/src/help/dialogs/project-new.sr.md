---
form: src/components/ProjectForm.vue
---

# Novi projekat

Projekat sadrži šablone zadataka, inventory-je, repozitorijume, grupe promenljivih i ključeve
jednog posla, kao i ljude koji rade na njemu. Postajete vlasnik projekta koji napravite. Samo
administrator može da napravi projekat, osim ako administrator servera to ne dozvoli svim
korisnicima. Svako podešavanje ispod može se kasnije promeniti na stranici Podešavanja projekta.

## Ime projekta {#newProject-name}

Ime pod kojim je projekat prikazan u meniju projekata na vrhu bočne trake. Polje je obavezno.

## Najveći broj paralelnih zadataka {#newProject-maxParallelTasks}

Koliko zadataka ovog projekta sme da radi u isto vreme. Zadatak pokrenut preko ograničenja čeka u
redu dok se jedan od zadataka u toku ne završi.

Ostavite polje prazno ili postavite `0` za bez sopstvenog ograničenja. Ograničenje celog servera,
koje postavlja njegov administrator, važi u oba slučaja.

## Telegram Chat ID {#newProject-tg}

Opciono. Telegram chat koji prima obaveštenja ovog projekta. Kada je polje prazno, obaveštenja
idu u chat podešen za ceo server.

Polje ima efekat samo kada je administrator uključio Telegram obaveštenja na serveru i kada su
obaveštenja dozvoljena za ovaj projekat.

## Dozvoli obaveštenja za ovaj projekat {#newProject-alert}

Uključuje obaveštenja za zadatke ovog projekta. Gde obaveštenja idu podešava administrator za ceo
server: email, Telegram, Slack, Rocket.Chat, Microsoft Teams, DingTalk ili Gotify.

- Email se šalje kada zadatak ne uspe, članovima projekta koji smeju da vide zadatak i imaju
  uključena obaveštenja na svom nalogu.
- Poruka u messenger-e se šalje kada zadatak uspe, ne uspe ili čeka potvrdu.

## Demo {#newProject-demo}

Popunjava novi projekat primerima za isprobavanje Semaphore-a: javni repozitorijum
`https://github.com/semaphoreui/semaphore-demo.git`, inventory-ji, ključ sa vault lozinkom i
šabloni zadataka za Ansible, OpenTofu, Terragrunt, Bash i PowerShell, raspoređeni u prikaze
**Build**, **Deploy** i **Tools**.

Ostavite prekidač isključen za projekat bez primera: dobija samo ključ **Bez ključa** i prikaz
**Sve**. Primeri su obične stavke projekta: menjajte ih ili brišite po želji.
