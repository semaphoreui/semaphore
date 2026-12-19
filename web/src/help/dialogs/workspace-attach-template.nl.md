---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Koppelt deze workspace aan een sjabloon, zodat hij tussen de workspaces van het sjabloon verschijnt
met zijn state en aliassen. Een workspace die niet gedeeld is, hoort bij één sjabloon tegelijk:
zodra hij is gekoppeld, verdwijnt hij van de pagina Inventaris en wordt hij in het sjabloon
beheerd. Een gedeelde workspace, in de lijst gemarkeerd met **Shared**, kan aan meerdere sjablonen
tegelijk worden gekoppeld en blijft op de pagina Inventaris staan. Koppelen maakt hem niet de
standaardworkspace van het sjabloon: open daarvoor het sjabloon en zet de schakelaar **Default**
van de workspace aan.

## Template {#inventoryAttach-templateId}

Het sjabloon waaraan u de workspace koppelt. Het veld is verplicht. De lijst toont de sjablonen van
het project die voor dezelfde app als de workspace zijn gemaakt, Terraform of OpenTofu. De server
weigert een sjabloon waaraan een gedeelde workspace al is gekoppeld.

De workspace behoudt zijn naam, sleutel en state. Om hem later uit een sjabloon te halen, drukt u
in dat sjabloon op **Detach**: een workspace die niet gedeeld is, keert terug naar de pagina
Inventaris, een gedeelde blijft in de andere sjablonen. De standaardworkspace van een sjabloon kan
niet worden losgekoppeld.
