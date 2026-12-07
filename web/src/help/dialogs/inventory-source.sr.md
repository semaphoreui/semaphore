---
form: src/components/InventorySourceForm.vue
---

# Izmeni izvor

Izvor uvozi hostove i grupe upravljanog inventory-ja iz fajla u Git repozitorijumu. Fajl se čita svaki put kada se pritisne Sinhronizuj, a hostovi i grupe koje opisuje drže se usklađenim sa njim. Serveru su potrebni Ansible i pristup repozitorijumu.

## Ime {#inventorySourceForm-name}

Ime izvora, prikazano na njegovoj kartici i pored hostova koje donosi. Polje je obavezno.

## Repozitorijum {#inventorySourceForm-repository}

Repozitorijum projekta iz kog se čita fajl. Polje je obavezno. Koristi se njegov branch.

## Putanja {#inventorySourceForm-path}

Putanja do inventory fajla u repozitorijumu, na primer `inventory/prod.yml`, ili do direktorijuma sa inventory fajlovima. Polje je obavezno.

Fajlovi se čitaju kao statički YAML ili INI, a skripte i konfiguracioni fajlovi plugin-ova se odbijaju. U direktorijumu svaki fajl koji Ansible ne preskače mora biti ispravan inventory, inače sinhronizacija ne uspeva i ništa se ne menja. Ansible u direktorijumu preskače neke ekstenzije, kao što su `.cfg`, `.md` i `.txt`. Repozitorijum sa linkom koji vodi van njega se odbija.

## Sinhronizuj po rasporedu {#inventorySourceForm-syncEnabled}

Sinhronizuje izvor bez pritiskanja dugmeta Sinhronizuj. Isključite da pauzirate raspored, interval se čuva.

## Interval {#inventorySourceForm-syncInterval}

Minuti između kraja jedne sinhronizacije i sledeće, od 1 do 525600. Ručna sinhronizacija ponovo pokreće interval. Neuspešna sinhronizacija pokušava se ponovo posle intervala.
