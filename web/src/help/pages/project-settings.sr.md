---
form: src/views/project/Settings.vue, src/components/ProjectForm.vue
skip: newProject-demo
---

# Podešavanja projekta

Podešavanja projekta kao celine: njegovo ime, koliko njegovih zadataka sme da radi odjednom i da
li šalje obaveštenja. Opasna zona ispod forme sadrži radnje koje se tiču celog projekta: rezervnu
kopiju, keš i brisanje. Izmene forme važe posle **Sačuvaj**.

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

Šablon zadatka može da spreči da njegovi uspešni ili neuspešni zadaci šalju obaveštenja.

## Test Alerts {#settings-testAlerts}

Šalje probno obaveštenje kroz svaki kanal koji je server uključio, da proverite da li obaveštenja
ovog projekta stižu.

Dugme radi samo kada je **Dozvoli obaveštenja za ovaj projekat** označeno i sačuvano. Prvo ga
označite i pritisnite **Sačuvaj**.

## Rezervna kopija projekta {#settings-exportProject}

Preuzima JSON fajl sa konfiguracijom projekta: šablone zadataka, inventory-je, repozitorijume,
grupe promenljivih, ključeve, rasporede, integracije i ostalo što je u njemu podešeno. Fajl se
može ponovo pretvoriti u projekat opcijom **Vrati projekat** u meniju projekata na vrhu bočne
trake.

Fajl ne sadrži tajne ključeva ni tajne na kartici **Secrets** grupa promenljivih: one se moraju
ponovo uneti posle vraćanja. Sve ostalo se kopira kakvo jeste, pa i lozinka upisana direktno u
neko drugo polje: adresa repozitorijuma sa lozinkom u njoj, tekst statičkog inventory-ja,
vrednosti običnih promenljivih i promenljivih okruženja. Proverite fajl na takve vrednosti pre
nego što ga podelite. Istorija zadataka nije deo rezervne kopije.

## Obriši keš {#settings-clearCache}

Briše fajlove koje Semaphore čuva na serveru za ovaj projekat, kao što su njegove kopije
repozitorijuma. Ponovo se preuzimaju kada sledeći zadatak počne.

Koristite ovo kada zadatak ne uspeva zbog zastarele ili oštećene kopije repozitorijuma. Radnja se
ne može poništiti i ne dira podešavanja projekta.

## Obriši projekat {#settings-deleteProject}

Briše projekat sa svim što je u njemu: šablonima zadataka, istorijom zadataka, inventory-jima,
repozitorijumima, grupama promenljivih, ključevima i rasporedima. Semaphore prvo traži potvrdu.

Obrisani projekat ne može se vratiti. Preuzmite rezervnu kopiju pre nego što obrišete projekat
koji vam može ponovo zatrebati.
