---
form: src/components/TerraformInventoryForm.vue
---

# Nieuw Terraform Workspace

Een workspace is de inventaris van een Terraform-, OpenTofu- of Terragrunt-sjabloon: hij noemt de
workspace die een taak na `init` selecteert, en de sleutel waarmee `init` privémodules downloadt.
Een workspace die u in een sjabloon aanmaakt, hoort bij dat sjabloon en wordt boven de state
ervan vermeld; een workspace die u op de pagina Inventaris aanmaakt, hoort bij geen enkel sjabloon
totdat u hem aan een sjabloon koppelt. Een gedeelde workspace hoort ook bij geen enkel sjabloon,
maar er kunnen meerdere sjablonen tegelijk aan worden gekoppeld.
Taken van een sjabloon draaien in de standaardworkspace, die met een vinkje is gemarkeerd;
**Make default** wijzigt die. Hetzelfde dialoogvenster bewerkt een workspace wanneer u het opent
met de potloodknop.

## Workspace name {#tfWorkspace-inventory}

De naam van de Terraform-workspace, bijvoorbeeld `production`. Het veld is verplicht.

Vóór een plan voert Semaphore `workspace select -or-create=true` uit met deze naam, zodat de
workspace wordt aangemaakt wanneer hij nog niet bestaat. Wanneer `workspace list` mislukt,
bijvoorbeeld omdat de backend geen workspaces ondersteunt, slaat Semaphore de selectie over.

Semaphore slaat een workspace die bij een sjabloon hoort op als `TEMPLATE - NAME`, de naam van het
sjabloon en deze naam. Een gedeelde workspace en een workspace die op de pagina Inventaris is
aangemaakt, worden alleen onder deze naam opgeslagen. De opgeslagen naam is de naam die u ziet op
de pagina Inventaris en wanneer u de workspace aan een sjabloon koppelt. Het hernoemen van een
workspace hernoemt hem niet in Terraform: de volgende taak selecteert, of maakt, een workspace met
de nieuwe naam.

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
met **Attach existing workspace** in een sjabloon, of met de koppelknop op de pagina Inventaris.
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
