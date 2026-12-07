---
form: src/components/UserForm.vue, src/components/GlobalRoleAssignments.vue
---

# Izmeni korisnika

Korisnik je nalog koji se prijavljuje na Semaphore. Kartica **Settings** sadrži profil naloga i
njegove oznake; **Sačuvaj** ih upisuje. Kartica **Security** sadrži lozinku, dvofaktorsku
autentifikaciju i povezane naloge za prijavu, a kartica **Uloge** globalne uloge korisnika: obe
deluju odmah, bez **Sačuvaj**. Šta korisnik sme da radi unutar projekta podešava se na stranici
**Tim** tog projekta, ne ovde.

## Ime {#user-name}

Puno ime korisnika, prikazano na bočnoj traci i u listama korisnika i članova projekta. Polje je
obavezno.

Za korisnika označenog kao **Spoljni**, Semaphore uzima ime od provajdera identiteta pri prijavi,
kada ga provajder šalje, pa izmena napravljena ovde možda neće potrajati posle sledeće prijave.

## Korisničko ime {#user-username}

Korisničko ime za prijavu. Polje je obavezno. Korisnik se prijavljuje korisničkim imenom ili
email-om, i lozinkom.

Korisničko ime **Spoljnog** korisnika ne može se promeniti: server odbija da ga sačuva.

## Email {#user-email}

Email adresa korisnika. Polje je obavezno. Semaphore na nju šalje obaveštenja o zadacima
korisnika, a aplikacija za autentifikaciju je prikazuje kao ime naloga. Privatna je: vide je samo
korisnik i oni koji smeju da upravljaju korisnicima.

Za **Spoljnog** korisnika, email dolazi od provajdera identiteta: polje je samo za čitanje, a
Semaphore ažurira adresu pri svakoj prijavi.

## Lozinka {#user-password}

Prikazuje se kada se pravi novi korisnik.

Lozinka kojom se korisnik prijavljuje. Polje je obavezno, osim za **Spoljnog** korisnika, koji
nema lozinku u Semaphore-u. Da promenite lozinku postojećeg korisnika, koristite **Change
password** na kartici **Security**.

## Šalji obaveštenja {#user-alert}

Šalje korisniku email kada zadatak ne uspe u projektu u kom korisnik sme da vidi zadatak.
Projekat mora da dozvoljava obaveštenja, a administrator servera mora da uključi email
obaveštenja. Šablon zadatka može da spreči da njegovi neuspešni zadaci šalju obaveštenja.

Oznaka ne utiče na obaveštenja projekta koja se šalju na Telegram, Slack i druge messenger-e.

## Admin korisnik {#user-admin}

Prikazuje se kada ste administrator.

Administrator sme sve na serveru: da upravlja korisnicima, globalnim ulogama i podešavanjima
servera, i da otvori svaki projekat sa punim pravima.

Ne možete skinuti oznaku sa sopstvenog naloga, a server zadržava bar jednog administratora: odbija
da skine oznaku sa poslednjeg.

## Pro user {#user-pro}

Prikazuje se u Pro izdanju. Samo administrator može da promeni oznaku.

Daje korisniku mesto u Pro pretplati. Pretplata ima fiksan broj Pro korisnika: kada se dostigne,
server odbija da sačuva oznaku. Bez aktivne pretplate oznaka nema efekat.

## Spoljni {#user-external}

Prikazuje se kada ste administrator. Može se podesiti samo kada se korisnik pravi.

Spoljni korisnik se prijavljuje preko LDAP-a ili OpenID Connect-a, ne Semaphore lozinkom: polje
za lozinku je isključeno, a prijava lozinkom se odbija. Ime i email se uzimaju od provajdera
identiteta pri svakoj prijavi. Ostavite polje prazno za korisnika koji se prijavljuje lozinkom.

## Change password {#user-changePassword}

Prikazuje se na kartici **Security** postojećeg korisnika koji nije **Spoljni**, kada server
dozvoljava prijavu lozinkom.

Otvara dijalog koji postavlja novu lozinku. Da promenite sopstvenu lozinku, morate uneti trenutnu;
da resetujete lozinku drugog korisnika, ne morate.

## Time-based one-time password {#user-totp}

Prikazuje se na kartici **Security** kada je administrator uključio dvofaktorsku autentifikaciju
na serveru.

Uključuje dvofaktorsku autentifikaciju za ovog korisnika. Kada uključite prekidač, Semaphore odmah
pravi tajnu i prikazuje je kao QR kod: skenirajte ga aplikacijom za autentifikaciju. Od tada
prijava posle lozinke traži kod iz aplikacije.

Kada server dozvoljava oporavak, ispod QR koda prikazuje se kod za oporavak. Prikazuje se samo
jednom: kopirajte ga i čuvajte na sigurnom. Isključivanje prekidača odmah uklanja tajnu.

## LDAP provajder {#user-ldapProvider}

Prikazuje se na kartici **Security** vašeg naloga kada server ima LDAP provajdera sa kojim vaš
nalog još nije povezan.

LDAP server sa kojim povezujete nalog, kada ih ima više.

## LDAP username {#user-ldapUsername}

Prikazuje se uz **LDAP provajder**.

Vaše korisničko ime na LDAP serveru. Povezivanje vam omogućava da se na ovaj nalog prijavite i
preko LDAP-a.

## LDAP password {#user-ldapPassword}

Prikazuje se uz **LDAP provajder**.

Vaša lozinka na LDAP serveru. Semaphore je koristi jednom, da proveri da je LDAP nalog vaš, i ne
čuva je.

## Link {#user-ldapLink}

Prikazuje se uz **LDAP provajder**.

Povezuje vaš nalog sa LDAP nalogom iznad. Povezivanje se odbija kada su kredencijali pogrešni,
kada je LDAP nalog povezan sa drugim korisnikom, ili kada je vaš nalog već povezan sa tim
provajderom. Povezani nalog pojavljuje se pod **Linked accounts**; zatvorite njegov čip da ga
razvežete.

## Globalna uloga {#global-role-select}

Prikazuje se na kartici **Uloge** postojećeg korisnika, u Pro izdanju, kada smete da upravljate
globalnim ulogama.

Globalna uloga koja se daje korisniku, od uloga koje korisnik još nema. Globalna uloga daje
dozvole nad celim serverom: upravljanje korisnicima, globalnim ulogama ili podešavanjima servera,
ili čitanje audit loga. Same globalne uloge prave se na kartici **Globalne uloge** stranice
Korisnici.

## Dodeli {#globalRoleAssign-assign}

Prikazuje se uz **Globalna uloga**.

Odmah daje korisniku izabranu ulogu. Uloge koje korisnik ima navedene su ispod, svaka sa dugmetom
da se oduzme. **Važeće globalne dozvole** prikazuje šta korisnik na kraju sme da radi, i odakle
dolazi svaka dozvola.
