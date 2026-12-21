---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Koppelt een workspace die al in het project bestaat aan dit sjabloon, zodat hij tussen de
workspaces van het sjabloon verschijnt met zijn state en aliassen. Een workspace kan aan meerdere
sjablonen tegelijk zijn gekoppeld: hij blijft in de andere sjablonen waaraan hij is gekoppeld en
op de pagina Inventaris staan. Koppelen maakt de workspace niet de
standaardworkspace: taken blijven in de standaardworkspace draaien totdat u de schakelaar
**Default** van deze workspace aanzet.

## Workspace {#workspaceSelect-inventoryId}

De workspace die u koppelt. Het veld is verplicht. De lijst toont de workspaces van het project
die zijn gemaakt voor de app van dit sjabloon (Terraform, OpenTofu of Terragrunt) en nog niet aan
dit sjabloon zijn gekoppeld, ongeacht of er andere sjablonen aan zijn gekoppeld.

De workspace behoudt zijn naam, sleutel en state. **Detach** haalt hem weer van dit sjabloon af:
hij blijft in de andere sjablonen en op de pagina Inventaris staan.
