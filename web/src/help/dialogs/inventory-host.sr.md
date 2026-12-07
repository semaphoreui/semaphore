---
form: src/components/InventoryHostForm.vue
---

# Izmeni host

Host upravljanog inventory-ja. Zadatak koji koristi inventory izvršava se na njegovim hostovima
koji su uključeni u listi hostova.

Hostom uvezenim iz izvora inventory-ja upravlja taj izvor. Njegovo ime i promenljive su samo za
čitanje i ažuriraju se pri svakoj sinhronizaciji. Opis, grupe koje nisu uvezene i prekidač
Uključeno ostaju izmenljivi.

## Ime {#inventoryHostForm-name}

Ime pod kojim Ansible zna host i adresa na koju se povezuje, osim ako promenljive ne postave
`ansible_host`. Polje je obavezno. Ime je jedinstveno u svom inventory-ju i velika i mala slova se
razlikuju: `web1` i `Web1` su dva hosta. Ne sme da sadrži razmake, zareze, uglaste zagrade ni
dvotačke i može imati najviše 250 znakova.

## Opis {#inventoryHostForm-description}

Opciono. Beleška za ljude, prikazana u listi hostova. Ansible je ne dobija.

## Grupe {#inventoryHostForm-groups}

Opciono. Grupe u kojima je ovaj host. Host može biti u više grupa. Grupe se prave na kartici
Grupe.

## Promenljive {#inventoryHostForm-variables}

Opciono. Promenljive ovog hosta, napisane kao YAML ili JSON mapa:

```yaml
ansible_host: 10.0.0.11
ansible_port: 2222
```

Promenljiva hosta ima prednost nad istoimenom promenljivom inventory-ja. YAML anchor-i, aliasi i
merge ključevi nisu prihvaćeni.
