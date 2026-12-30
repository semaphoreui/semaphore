---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Koppelt deze workspace aan een sjabloon, zodat hij tussen de workspaces van het sjabloon verschijnt
met zijn state en aliassen. Een workspace kan aan meerdere sjablonen tegelijk worden gekoppeld en
blijft op de pagina Inventaris staan, aan welk sjabloon hij ook is gekoppeld. Koppelen maakt hem
niet de standaardworkspace van het sjabloon: open daarvoor het sjabloon en zet de schakelaar
**Default** van de workspace aan.

## Template {#inventoryAttach-templateId}

Het sjabloon waaraan u de workspace koppelt. Het veld is verplicht. De lijst toont de sjablonen van
het project die voor dezelfde app als de workspace zijn gemaakt, Terraform of OpenTofu. De server
weigert een sjabloon waaraan de workspace al is gekoppeld.

De workspace behoudt zijn naam, sleutel en state. Om hem later uit een sjabloon te halen, drukt u
in dat sjabloon op **Detach**: de workspace blijft in de andere sjablonen en op de pagina
Inventaris staan. De standaardworkspace van een sjabloon kan niet worden losgekoppeld.
