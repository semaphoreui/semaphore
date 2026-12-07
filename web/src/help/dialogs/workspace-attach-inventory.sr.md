---
form: src/components/InventorySelectForm.vue
---

# Izaberite workspace za povezivanje

Povezuje workspace koji već postoji u projektu sa ovim šablonom, tako da se pojavi među
workspace-ovima šablona sa svojim stanjem i aliasima. Workspace pripada jednom šablonu u jednom
trenutku. Povezivanje ne čini workspace podrazumevanim: zadaci se i dalje pokreću u
podrazumevanom workspace-u dok ne pritisnete **Make default**.

## Workspace {#workspaceSelect-inventoryId}

Workspace koji se povezuje. Polje je obavezno. Lista prikazuje workspace-ove projekta koji su
napravljeni za aplikaciju ovog šablona (Terraform, OpenTofu ili Terragrunt) i nisu povezani ni sa
jednim šablonom; workspace odvojen od svog šablona dugmetom **Detach** ponovo se pojavljuje ovde.

Workspace zadržava svoje ime, ključ i stanje. Server odbija workspace koji je u međuvremenu
preuzeo drugi šablon.
