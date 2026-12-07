---
form: src/components/ScheduleForm.vue, src/components/TaskParamsForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Izmeni raspored

Raspored pokreće šablon zadatka ili workflow a da niko ne pritisne **Pokreni**: iznova po cron
izrazu, ili jednom u zadatom trenutku. Zadaci šablona dobijaju parametre sačuvane u ovom
dijalogu. Sva vremena su u vremenskoj zoni Semaphore servera, prikazanoj pored polja za vreme:
`UTC` osim ako administrator ne postavi `schedule.timezone` ili `SEMAPHORE_SCHEDULE_TIMEZONE`.

## Name {#scheduleForm-name}

Ime pod kojim je raspored prikazan na stranici Raspored. Polje je obavezno. Ne menja šta raspored
radi.

## Template {#scheduleForm-templateId}

Prikazuje se kada je cilj pokretanja **Šablon**.

Šablon zadatka koji raspored pokreće. Polje je obavezno. Zadatak radi kao da je pokrenut iz
šablona, sa inventory-jem, repozitorijumom, grupom promenljivih i ostalim podešavanjima šablona, i
sa parametrima ispod tamo gde šablon dozvoljava zadatku da ih promeni.

## Workflow koji se pokreće {#scheduleForm-workflowId}

Prikazuje se kada je cilj pokretanja **Workflow**. Workflow koji raspored pokreće; ovo polje je
obavezno. Raspoređivanje workflow-a zahteva Semaphore Pro. Bez te mogućnosti polje je isključeno,
a **Upgrade to PRO** otvara dijalog pretplate. Parametri zadatka dostupni su samo za šablone kao
cilj.

## Parametri zadatka {#scheduleForm-taskParams}

Prikazuje se kada je izabran šablon.

Parametri svakog zadatka koji raspored pokrene. Koja polja se pojavljuju zavisi od šablona: od
njegovih promenljivih upitnika i opcija koje dozvoljava zadatku da promeni, kao što su branch,
inventory, **Limit**, **Tagovi**, **Preskoči tagove** ili **CLI argumenti**, i opcija Ansible-a
ili Terraform-a, OpenTofu-a i Terragrunt-a.

Server proverava šablon svaki put kada se raspored aktivira: vrednost sačuvana ovde zanemaruje se
čim šablon više ne dozvoljava zadatku da je promeni.

## Poruka {#taskParams-message}

Opciono. Beleška sačuvana uz svaki zadatak koji raspored pokrene i prikazana u istoriji zadataka,
na primer `Noćni deploy`. Ne menja kako zadatak radi.

## Promenljive upitnika {#taskParams-survey}

Prikazuje se kada šablon ima promenljive upitnika.

Vrednosti promenljivih upitnika šablona za zakazane zadatke. Do zadatka stižu na isti način kao
kada neko ručno popuni upitnik. Obavezna promenljiva mora imati vrednost pre nego što se raspored
može sačuvati.

Podrazumevane vrednosti šablona kopiraju se kada se dijalog otvori i čuvaju se sa rasporedom.
Podrazumevana vrednost kasnije promenjena u šablonu ne stiže do rasporeda sačuvanog ranije.

Vrednost promenljive tipa secret ne čuva se sa rasporedom: zakazani zadatak radi bez nje.

## Branch / tag {#taskParams-gitBranch}

Prikazuje se kada šablon dozvoljava zadatku da zameni branch.

Branch ili tag repozitorijuma na koji zakazani zadatak prelazi. Polje počinje sa branch-om
šablona. Server koristi vrednost samo dok šablon dozvoljava zamenu.

## Inventory {#taskParams-inventoryId}

Prikazuje se kada šablon dozvoljava zadatku da izabere inventory.

Inventory nad kojim se zakazani zadatak izvršava, umesto inventory-ja šablona. Za Terraform ili
OpenTofu šablon polje se zove **Workspace**, ali server primenjuje izbor samo na Ansible šablone,
a za ostale zadržava workspace šablona.

## Debug {#taskParams-debug}

Prikazuje se za Ansible šablon koji dozvoljava debug.

Pokreće `ansible-playbook` sa opširnijim ispisom: `-v` ponovljeno onoliko puta koliko podesi
**Nivo debug-a**.

## Nivo debug-a {#taskParams-debugLevel}

Prikazuje se za Ansible šablon koji dozvoljava debug; aktivno kada je **Debug** označeno.

Koliko je ispis opširan, od `1` (`-v`) do `6` (`-vvvvvv`). Podrazumevano je `4`.

## Probno pokretanje {#taskParams-dryRun}

Prikazuje se za Ansible šablon osim ako ga šablon sakriva.

Pokreće playbook sa `--check`: Ansible prijavljuje šta bi promenio i ništa ne menja.

## Diff {#taskParams-diff}

Prikazuje se za Ansible šablon osim ako ga šablon sakriva.

Pokreće playbook sa `--diff`: Ansible prikazuje izmene koje pravi na fajlovima i šablonima.

## Preskoči Galaxy instalaciju {#taskParams-skipGalaxyInstall}

Prikazuje se za Ansible šablon koji dozvoljava zadatku da to promeni.

Preskače instalaciju rola i kolekcija iz `requirements.yml` fajlova pre pokretanja playbook-a.
Označite kada su zavisnosti već instalirane i zadatak ne treba da pristupa Ansible Galaxy-ju.

## Plan {#taskParams-plan}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće samo `plan`. Zadatak se završava posle plana i ništa ne primenjuje.

## Destroy {#taskParams-destroy}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Dodaje `-destroy` u plan i apply: zadatak uništava resurse workspace-a umesto da ih pravi ili
ažurira.

## Automatsko odobrenje {#taskParams-autoApprove}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Primenjuje plan bez čekanja na potvrdu. Radi samo kada šablon dozvoljava automatsko odobrenje;
šablon podešen da odobrava svaki zadatak primenjuje plan u oba slučaja.

Bez automatskog odobrenja zakazani zadatak staje posle plana i čeka da ga neko potvrdi ili odbije
na stranici zadatka.

## Upgrade {#taskParams-upgrade}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće `init` sa `-upgrade`: provajderi i moduli se ažuriraju na najnovije verzije koje
konfiguracija dozvoljava.

## Reconfigure {#taskParams-reconfigure}

Prikazuje se za Terraform, OpenTofu ili Terragrunt šablon.

Pokreće `init` sa `-reconfigure` umesto `-migrate-state`: backend se podešava iznova, a postojeće
stanje se ne migrira.

## Run at {#scheduleForm-runAt}

Prikazuje se za raspored koji se pokreće jednom.

Datum i vreme kada zadatak počinje, u vremenskoj zoni servera prikazanoj na kraju polja. Novi
raspored počinje sa sledećim punim satom. Trenutak mora biti u budućnosti: server odbija vreme
koje je prošlo.

Kada zadatak počne, raspored se isključuje, ili briše kada je označeno **Obriši posle
pokretanja**. Kada Semaphore u tom trenutku ne radi, zadatak se ne pokreće kasnije: pri sledećem
pokretanju raspored se isključuje, ili briše, bez izvršavanja.

## Obriši posle pokretanja {#scheduleForm-deleteAfterRun}

Prikazuje se za raspored koji se pokreće jednom.

Briše raspored kada njegov zadatak počne. Ostavite neoznačeno da zadržite raspored, isključen,
kako biste mogli da podesite novo vreme i ponovo ga uključite.

## Show cron format {#scheduleForm-rawCron}

Prikazuje se za cron raspored.

Prebacuje između kucanja cron izraza (uključeno) i sastavljanja izraza iz **Timing** i polja za
vreme (isključeno). Oba menjaju isti izraz. Browser pamti izbor.

Prekidač je zaključan na uključeno kada izraz ne može da se prikaže kao polja: kada je
neispravan ili koristi oblik kao što je `@daily` ili `CRON_TZ=`.

## Cron {#scheduleForm-cronFormat}

Prikazuje se za cron raspored kada je **Show cron format** uključeno.

Cron izraz u pet polja: minut, sat, dan u mesecu, mesec, dan u nedelji (`0` je nedelja). Polje je
obavezno, a server proverava izraz dok kucate. Novi raspored počinje sa `* * * * *`, svakog
minuta.

```
0 3 * * *       every day at 03:00
*/15 * * * *    every 15 minutes
30 8 * * 1-5    at 08:30 from Monday to Friday
0 0 1 * *       at midnight on the first day of every month
```

Server prihvata i `@hourly`, `@daily`, `@weekly`, `@monthly`, `@yearly` i `@every 1h30m`, kao i
prefiks kao što je `CRON_TZ=Europe/Berlin` za drugu vremensku zonu. Pregled ispod ne može da
prikaže sledeće pokretanje za ove oblike.

## Timing {#scheduleForm-timing}

Prikazuje se za cron raspored kada je **Show cron format** isključeno.

Koliko često se zadatak pokreće. Polja ispod menjaju se sa njim:

- **Hourly**: **Minuti**.
- **Daily**: **Sati** i **Minuti**.
- **Weekly**: **Dani u nedelji**, **Sati** i **Minuti**.
- **Monthly**: **Dani**, **Sati** i **Minuti**.
- **Yearly**: **Meseci**, **Dani**, **Sati** i **Minuti**.

## Meseci {#scheduleForm-months}

Prikazuje se kada je **Timing** podešeno na **Yearly**.

Meseci u kojima se zadatak pokreće. Označite više da se pokreće u svakom od njih. Kada nijedan
nije označen, zadatak se pokreće svakog meseca.

## Dani u nedelji {#scheduleForm-weekdays}

Prikazuje se kada je **Timing** podešeno na **Weekly**.

Dani u nedelji kada se zadatak pokreće. Kada nijedan nije označen, zadatak se pokreće svakog
dana.

## Dani {#scheduleForm-days}

Prikazuje se kada je **Timing** podešeno na **Monthly** ili **Yearly**.

Dani u mesecu kada se zadatak pokreće. Mesec bez tog dana se preskače: zadatak podešen na 31. se
ne pokreće u aprilu. Kada nijedan nije označen, zadatak se pokreće svakog dana.

## Sati {#scheduleForm-hours}

Prikazuje se kada je **Timing** podešeno na **Daily**, **Weekly**, **Monthly** ili **Yearly**.

Sati u kojima se zadatak pokreće, u vremenskoj zoni prikazanoj desno. Kada nijedan nije označen,
zadatak se pokreće svakog sata.

## Minuti {#scheduleForm-minutes}

Prikazuje se za cron raspored kada je **Show cron format** isključeno.

Minuti u satu kada se zadatak pokreće, u koracima od pet. Kada nijedan nije označen, zadatak se
pokreće svakog minuta: označite bar jedan, na primer `:00`, za zadatak koji treba da se pokreće
jednom na sat ili jednom dnevno.

## Vreme sledećeg pokretanja {#scheduleForm-nextRun}

Kada bi sledeći zadatak počeo, po rasporedu kakav je u formi: u vremenskoj zoni servera i u
lokalnom vremenu vašeg browser-a. Crtica znači da je izraz neispravan, ili je oblik koji pregled
ne može da pročita, kao što je `@daily`.

## Uključeno {#scheduleForm-active}

Da li raspored pokreće zadatke. Poništite da zadržite raspored bez pokretanja. Prekidač u listi
rasporeda radi isto. Novi raspored je uključen.
