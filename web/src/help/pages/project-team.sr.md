---
form: src/views/project/Team.vue
skip: team-rowRolesSelect
---

# Tim

Članovi projekta i uloge koje imaju. Uloga određuje šta član sme da radi u projektu: da pokreće
zadatke, menja šablone i druge resurse, upravlja timom. Član može imati više uloga i dobija svaku
dozvolu koju daje bilo koja od njih.

- **Novi član tima** dodaje korisnika u projekat sa ulogom. Dugme vide članovi koji smeju da
  upravljaju timom.
- Kolona **Uloga** menja uloge člana odmah, bez čuvanja. Član koji ne sme da upravlja timom vidi
  uloge, ali ne može da ih menja.
- Uloga sa katancem dolazi iz grupe korisnika u LDAP-u ili OIDC-u, koju je administrator mapirao
  na tu ulogu. Ovde se ne može ukloniti: nestaje kada korisnik napusti grupu ili se mapiranje
  ukloni.
- Projekat mora imati bar jednog Owner-a. Semaphore odbija da ukloni poslednjeg Owner-a ili da mu
  oduzme ulogu Owner, osim ako to radi administrator Semaphore-a.
- **Napusti projekat** vas uklanja iz projekta. Prikazuje se samo kada administrator dozvoljava
  članovima da napuštaju projekte; ni poslednji Owner ne može da napusti projekat.
