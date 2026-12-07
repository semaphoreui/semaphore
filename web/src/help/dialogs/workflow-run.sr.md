---
form: src/components/WorkflowRunDialog.vue
---

# Pokreni workflow

Pokreće workflow kada odgovorite na njegov upitnik. Dijalog se otvara samo za workflow sa
upitnikom: workflow bez upitnika odmah počinje. Posle **Run** otvara se stranica novog
pokretanja; kada server odbije vrednosti, dijalog ostaje otvoren sa vašim odgovorima.

## Promenljive {#workflowRunDialog-survey}

Po jedno polje za svaku promenljivu upitnika workflow-a, redom kao u upitniku, sa popunjenom
podrazumevanom vrednošću. Polje označeno sa `*` je obavezno, polje tipa Integer prima samo cifre,
a polje liste prima jednu vrednost ili, kada promenljiva to dozvoljava, više njih. **Run** ništa
ne pokreće dok sva polja nisu ispravna.

Vrednosti se čuvaju uz pokretanje i prikazuju na njegovoj stranici pod **Promenljive**. Zadatak
workflow-a ih ne dobija sam od sebe: promenljiva njegovog šablona dobija vrednost samo kada je
njen čvor veže za promenljivu workflow-a. Samo ime ništa ne isporučuje.

Upitnik workflow-a ne sadrži tajne, jer pokretanje čuva vrednosti kao čist tekst. Lozinke i
tokene stavite u ključ ili grupu promenljivih.
