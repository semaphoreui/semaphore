---
form: src/components/TerraformInventoryForm.vue
---

# Novi Terraform workspace

Workspace je inventory Terraform, OpenTofu ili Terragrunt šablona: određuje workspace koji zadatak
bira posle `init`, i ključ kojim `init` preuzima privatne module. Workspace koji ovde napravite
povezuje se sa ovim šablonom i prikazuje iznad njegovog stanja. Zadaci šablona izvršavaju se u
njegovom podrazumevanom workspace-u, onom označenom kvačicom; **Make default** ga menja. Isti
dijalog menja workspace kada ga otvorite dugmetom sa olovkom.

## Workspace name {#tfWorkspace-inventory}

Ime Terraform workspace-a, na primer `production`. Polje je obavezno.

Pre plana Semaphore pokreće `workspace select -or-create=true` sa ovim imenom, pa se workspace
pravi ako još ne postoji. Kada `workspace list` ne uspe, na primer zato što backend ne podržava
workspace-ove, Semaphore preskače izbor.

Semaphore čuva workspace kao `TEMPLATE - NAME`, ime šablona i ovo ime: to puno ime vidite na
stranici Inventory i kada povezujete workspace sa šablonom. Promena imena workspace-a ne menja ime
u Terraform-u: sledeći zadatak bira, ili pravi, workspace sa novim imenom.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Ključ koji `init` koristi za preuzimanje modula iz privatnih Git repozitorijuma preko SSH-a. Polje
je obavezno u ovom dijalogu. Lista nudi ključeve tipa **SSH ključ**, **Prijava lozinkom** i **Bez
ključa** iz Skladišta ključeva.

Efekat ima samo **SSH ključ**: Semaphore ga učitava u SSH agenta za vreme `init`-a, a Git ga
koristi za izvore modula kao što je `git::ssh://git@example.com/modules/vpc.git`. Ključ tipa
**Prijava lozinkom** ne prosleđuje kredencijale Git-u. Izaberite **Bez ključa** kada modulima ključ
nije potreban.
