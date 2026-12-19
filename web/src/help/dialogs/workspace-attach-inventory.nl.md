---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Koppelt een workspace die al in het project bestaat aan dit sjabloon, zodat hij tussen de
workspaces van het sjabloon verschijnt met zijn state en aliassen. Een workspace die niet gedeeld
is, hoort bij één sjabloon tegelijk: zodra hij is gekoppeld, verdwijnt hij van de pagina
Inventaris. Een gedeelde workspace kan aan meerdere sjablonen tegelijk zijn gekoppeld: hij blijft
in de andere sjablonen en op de pagina Inventaris staan. Koppelen maakt de workspace niet de
standaardworkspace: taken blijven in de standaardworkspace draaien totdat u de schakelaar
**Default** van deze workspace aanzet.

## Workspace {#workspaceSelect-inventoryId}

De workspace die u koppelt. Het veld is verplicht. De lijst toont de workspaces van het project
die zijn gemaakt voor de app van dit sjabloon (Terraform, OpenTofu of Terragrunt) en bij geen
enkel sjabloon horen: de workspaces die op de pagina Inventaris zijn aangemaakt of met **Detach**
van hun sjabloon zijn afgehaald, en de gedeelde workspaces die nog niet aan dit sjabloon zijn
gekoppeld. Een workspace die bij een ander sjabloon hoort, staat niet in de lijst: druk eerst op
**Detach** in zijn sjabloon, of vink **Shared** aan in zijn dialoogvenster.

De workspace behoudt zijn naam, sleutel en state. **Detach** haalt hem weer van dit sjabloon af:
een gedeelde workspace blijft in de andere sjablonen staan, elke andere gaat terug naar de pagina
Inventaris.
