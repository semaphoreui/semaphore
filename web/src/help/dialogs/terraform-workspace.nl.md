---
form: src/components/TerraformInventoryForm.vue
---

# Nieuw Terraform Workspace

Een workspace is de inventaris van een Terraform-, OpenTofu- of Terragrunt-sjabloon: hij noemt de
workspace die een taak na `init` selecteert, en de sleutel waarmee `init` privémodules downloadt.
Een workspace hoort bij het project, niet bij één sjabloon: hij wordt op de pagina Inventaris
vermeld, en er kunnen meerdere sjablonen voor dezelfde app, Terraform of OpenTofu, tegelijk aan
worden gekoppeld. Een workspace die u in een sjabloon aanmaakt, wordt aan dat sjabloon gekoppeld
en op het tabblad **Workspaces** ervan vermeld; een workspace die u op de pagina Inventaris
aanmaakt, is aan geen enkel sjabloon gekoppeld totdat u hem aan een sjabloon koppelt. Kiest u een
workspace in het formulier van een sjabloon, dan wordt hij ook gekoppeld. Taken van een
sjabloon draaien in de standaardworkspace, de workspace waarvan de schakelaar **Default** aanstaat;
zet de schakelaar van een andere workspace aan om die de standaardworkspace te maken. De naam van
een workspace opent de pagina ervan met de aliassen en de state-geschiedenis. Hetzelfde
dialoogvenster bewerkt een workspace wanneer u het opent met de potloodknop.

Taken van de sjablonen die aan één workspace zijn gekoppeld, draaien in die workspace en lezen en
schrijven, met de HTTP-backend van Semaphore, één state. Semaphore vergrendelt de state niet, voer
dus niet tegelijk taken van twee sjablonen uit in één workspace. **Detach** ontkoppelt een
workspace alleen van één sjabloon, de andere sjablonen behouden hem; de standaardworkspace van een
sjabloon kan niet worden ontkoppeld. Een sjabloon kan een workspace niet verwijderen: verwijder
hem op de pagina Inventaris, zodra er geen sjabloon meer aan is gekoppeld.

## Workspace name {#tfWorkspace-inventory}

De naam van de Terraform-workspace, bijvoorbeeld `production`. Het veld is verplicht.

Vóór een plan voert Semaphore `workspace select -or-create=true` uit met deze naam, zodat de
workspace wordt aangemaakt wanneer hij nog niet bestaat. Wanneer `workspace list` mislukt,
bijvoorbeeld omdat de backend geen workspaces ondersteunt, slaat Semaphore de selectie over.

Het hernoemen van een workspace hernoemt hem niet in Terraform: de volgende taak selecteert, of
maakt, een workspace met de nieuwe naam.

## Display name {#tfWorkspace-name}

De naam die Semaphore voor de workspace toont: op de pagina Inventaris, in de lijst met
workspaces van een sjabloon, wanneer u de workspace aan een sjabloon koppelt en in de lijst met
inventarissen van een taak. Terraform ziet hem nooit. Geef er een op om workspaces met dezelfde
workspacenaam uit elkaar te houden, bijvoorbeeld twee workspaces met de naam `default`.

Zolang u geen naam typt, volgt het veld **Workspace name**. Een naam die u hebt getypt, blijft
ongewijzigd wanneer de workspace wordt hernoemd. Laat het veld leeg om de standaardnaam, de
workspacenaam, terug te krijgen. Begint een naam met de naam van een sjabloon, zoals in
`TEMPLATE - NAME`, dan toont de lijst in dat sjabloon hem zonder dat deel.

## SSH key for private modules {#tfWorkspace-sshKeyId}

De sleutel die `init` gebruikt om modules via SSH uit private Git-repositories te downloaden. Het
veld is in dit dialoogvenster verplicht. De lijst biedt de sleutels van het type **SSH Sleutel**,
**Inloggen met wachtwoord** en **Geen** uit de Sleutel Opslag aan.

Alleen een **SSH Sleutel** heeft effect: Semaphore laadt hem in een SSH-agent zolang `init` duurt,
en Git gebruikt hem voor modulebronnen zoals `git::ssh://git@example.com/modules/vpc.git`. Een
sleutel van het type **Inloggen met wachtwoord** geeft geen referenties aan Git door. Kies
**Geen** wanneer de modules geen sleutel nodig hebben.
