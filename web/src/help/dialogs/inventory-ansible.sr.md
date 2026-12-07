---
form: src/components/InventoryForm.vue
---

# Izmeni Ansible Inventory

Inventory govori Ansible-u na kojim hostovima da izvrši playbook i čuva kredencijale kojima se
Semaphore povezuje na njih. Šablon zadatka upućuje na inventory i svaki zadatak tog šablona se
izvršava nad njim. Format inventory-ja opisan je u
[Ansible vodiču za inventory](https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html).

## Ime {#inventoryForm-name}

Ime pod kojim je inventory prikazan na stranici Inventory i u biraču inventory-ja šablona
zadatka. Izaberite ime po kom se hostovi razlikuju, na primer `Produkcioni web serveri`.

## Runner tag {#inventoryForm-runnerTag}

Zadaci koji koriste ovaj inventory izvršavaju se na runner-u koji nosi ovaj tag. Runner tag
podešen na šablonu zadatka ima prednost nad tagom inventory-ja. Ostavite polje prazno da bilo koji
runner može da preuzme zadatke.

## Korisnički kredencijali {#inventoryForm-sshKeyId}

Ključ iz Skladišta ključeva kojim se Ansible prijavljuje na hostove. Polje je obavezno i prihvata
tri tipa ključeva:

- **SSH ključ**: Ansible se povezuje privatnim ključem i, kada ga ključ ima, njegovim
  korisničkim imenom.
- **Prijava lozinkom**: Ansible se povezuje korisničkim imenom i lozinkom.
- **Bez ključa**: Semaphore ne prosleđuje kredencijale. Koristite ga za hostove kojima nisu
  potrebni, kao što je `localhost`, ili kada sam inventory određuje kako se povezuje.

## Sudo kredencijali {#inventoryForm-becomeKeyId}

Opciono. Ključ tipa **Prijava lozinkom** iz Skladišta ključeva, koji se koristi kada play podiže
privilegije pomoću `become`: njegovo korisničko ime je korisnik koji Ansible postaje, a njegova
lozinka je ona kojom Ansible odgovara na upit.

Ostavite polje prazno kada play-ovi ne podižu privilegije, ili kada korisniku iznad za to nije
potrebna lozinka.

## Tip {#inventoryForm-type}

Odakle dolazi inventory:

- **Static**: inventory se upisuje u ovaj dijalog u INI formatu.
- **Static YAML**: inventory se upisuje u ovaj dijalog u YAML formatu. Koristite ga i za
  konfiguraciju inventory plugin-a.
- **File**: inventory je fajl u Git repozitorijumu.
- **Managed**: hostovi i njihove promenljive čuvaju se kao zapisi. Otvorite inventory iz liste da
  ih menjate.

Polja ispod tipa menjaju se zajedno sa njim.

## Putanja do inventory fajla {#inventoryForm-inventoryPath}

Prikazuje se kada je tip **File**.

Putanja do inventory fajla od korena njegovog repozitorijuma, na primer
`inventory/production.yml`. Repozitorijum je onaj izabran u polju Repozitorijum ili, kada je to
polje prazno, repozitorijum šablona zadatka koji koristi inventory.

## Repozitorijum {#inventoryForm-repositoryId}

Prikazuje se kada je tip **File**. Opciono.

Repozitorijum koji sadrži inventory fajl. Semaphore ažurira svoju kopiju repozitorijuma pre
svakog zadatka. Ostavite polje prazno kada je fajl u istom repozitorijumu kao playbook: putanja se
tada traži u repozitorijumu šablona zadatka.

## Inventory {#inventoryForm-inventoryCode}

Prikazuje se kada je tip **Static** ili **Static YAML**.

Tekst inventory-ja. Semaphore ga čuva i upisuje u privremeni fajl za svaki zadatak. Statički
inventory u INI formatu:

```ini
[web]
10.0.0.11
10.0.0.12

[db]
10.0.0.21 ansible_port=2222
```

Isti hostovi kao **Static YAML**:

```yaml
web:
  hosts:
    10.0.0.11:
    10.0.0.12:
db:
  hosts:
    10.0.0.21:
      ansible_port: 2222
```
