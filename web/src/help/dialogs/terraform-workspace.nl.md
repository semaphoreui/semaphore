---
form: src/components/TerraformInventoryForm.vue
---

# Nieuw Terraform Workspace

Een workspace is de inventaris van een Terraform-, OpenTofu- of Terragrunt-sjabloon: hij noemt de
workspace die een taak na `init` selecteert, en de sleutel waarmee `init` privémodules downloadt.
Een workspace die u in een sjabloon aanmaakt, hoort bij dat sjabloon en wordt op het tabblad
**Workspaces** ervan vermeld; een workspace die u op de pagina Inventaris aanmaakt, hoort bij geen
enkel sjabloon totdat u hem aan een sjabloon koppelt. Een gedeelde workspace hoort ook bij geen
enkel sjabloon, maar er kunnen meerdere sjablonen tegelijk aan worden gekoppeld. Kiest u een van
beide in het formulier van een sjabloon, dan wordt hij ook gekoppeld: de workspace van de pagina
Inventaris gaat bij dat sjabloon horen, aan de gedeelde wordt het sjabloon gekoppeld. Taken van een
sjabloon draaien in de standaardworkspace, de workspace waarvan de schakelaar **Default** aanstaat;
zet de schakelaar van een andere workspace aan om die de standaardworkspace te maken. De naam van
een workspace opent de pagina ervan met de aliassen en de state-geschiedenis. Hetzelfde
dialoogvenster bewerkt een workspace wanneer u het opent met de potloodknop.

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
workspacenaam uit elkaar te houden, bijvoorbeeld twee gedeelde workspaces met de naam `default`.

Zolang u geen naam typt, volgt het veld **Workspace name**. Voor een workspace die bij een
sjabloon hoort, is de standaardnaam `TEMPLATE - NAME`, de naam van het sjabloon en de
workspacenaam; voor een gedeelde workspace en voor een workspace die op de pagina Inventaris is
aangemaakt, is het alleen de workspacenaam. Een naam die u hebt getypt, blijft ongewijzigd wanneer
de workspace wordt hernoemd of gedeeld. Laat het veld leeg om de standaardnaam terug te krijgen.
Begint een naam met de naam van een sjabloon, dan toont de lijst in dat sjabloon hem zonder dat
deel.

## SSH key for private modules {#tfWorkspace-sshKeyId}

De sleutel die `init` gebruikt om modules via SSH uit private Git-repositories te downloaden. Het
veld is in dit dialoogvenster verplicht. De lijst biedt de sleutels van het type **SSH Sleutel**,
**Inloggen met wachtwoord** en **Geen** uit de Sleutel Opslag aan.

Alleen een **SSH Sleutel** heeft effect: Semaphore laadt hem in een SSH-agent zolang `init` duurt,
en Git gebruikt hem voor modulebronnen zoals `git::ssh://git@example.com/modules/vpc.git`. Een
sleutel van het type **Inloggen met wachtwoord** geeft geen referenties aan Git door. Kies
**Geen** wanneer de modules geen sleutel nodig hebben.

## Shared {#tfWorkspace-shared}

Deelt de workspace. Een gedeelde workspace hoort bij geen enkel sjabloon, en er kunnen meerdere
sjablonen van het project voor dezelfde app, Terraform of OpenTofu, tegelijk aan worden gekoppeld:
met **Attach existing workspace** in een sjabloon, met de koppelknop op de pagina Inventaris, of
door de workspace in het formulier van een sjabloon te kiezen.
Taken van die sjablonen draaien dan in één workspace en lezen en schrijven, met de HTTP-backend
van Semaphore, één state. Een workspace die u in een sjabloon deelt, blijft aan dat sjabloon
gekoppeld.

Delen kan niet ongedaan worden gemaakt: het vakje blijft aangevinkt en een gedeelde workspace kan
nooit meer bij één sjabloon horen. **Detach** ontkoppelt hem alleen van dit sjabloon, de andere
sjablonen behouden hem. Een sjabloon kan een gedeelde workspace niet verwijderen: verwijder hem op
de pagina Inventaris. Semaphore vergrendelt de state niet, voer dus niet tegelijk taken van twee
sjablonen uit in één gedeelde workspace.

Laat het vakje leeg voor een workspace van één sjabloon. **Detach** deelt zo'n workspace niet:
hij gaat naar de pagina Inventaris, vanwaar u hem aan een ander sjabloon kunt koppelen.
