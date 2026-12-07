---
form: src/components/InventoryGroupForm.vue
---

# Izmeni grupu

Grupa hostova u upravljanom inventory-ju. Playbook se izvršava na delu hostova po imenu grupe, a
promenljiva grupe se postavlja jednom za sve njene hostove. Hostovi se stavljaju u grupu na
kartici Hostovi, u dijalogu hosta ili radnjama nad izborom.

Grupom uvezenom iz izvora inventory-ja upravlja taj izvor. Sva njena polja su samo za čitanje i
ažuriraju se pri svakoj sinhronizaciji.

## Ime {#inventoryGroupForm-name}

Ime pod kojim Ansible zna grupu, na primer u `hosts: web` u playbook-u. Polje je obavezno. Ime je
jedinstveno u svom inventory-ju i velika i mala slova se razlikuju: `web` i `Web` su dve grupe. Ne
sme da sadrži razmake, zareze, uglaste zagrade ni dvotačke, može imati najviše 250 znakova i ne
sme biti `all` ni `ungrouped`. Ansible upozorava na imena sa znakovima osim slova, cifara i donje
crte, kao što je `web-eu`, ali ime i dalje radi. Znakovi `*`, `?`, `!`, `&`, `~` i `@` takođe nisu
dozvoljeni, jer ih Ansible čita kao šablon.

## Opis {#inventoryGroupForm-description}

Opciono. Beleška za ljude, prikazana u listi grupa. Ansible je ne dobija.

## Podgrupe {#inventoryGroupForm-children}

Opciono. Grupe unutar ove grupe. Hostovi podgrupe pripadaju i ovoj grupi. Grupa ne može biti
sopstveni predak.

## Promenljive {#inventoryGroupForm-variables}

Opciono. Promenljive ove grupe, napisane kao YAML ili JSON mapa:

```yaml
http_port: 8080
ntp_server: ntp.example.com
```

Dobija ih svaki host grupe. Promenljiva hosta ima prednost nad istoimenom promenljivom grupe, a
promenljiva grupe ima prednost nad promenljivom inventory-ja. YAML anchor-i, aliasi i merge
ključevi nisu prihvaćeni.
