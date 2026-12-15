---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Rattache à ce modèle un espace de travail qui existe déjà dans le projet, afin qu'il apparaisse
parmi les espaces de travail du modèle avec son état et ses alias. Un espace de travail non
partagé n'appartient qu'à un seul modèle à la fois : une fois rattaché, il quitte la page
Inventaire. Un espace de travail partagé peut être rattaché à plusieurs modèles à la fois : il
reste dans les autres modèles et sur la page Inventaire. Le rattachement ne fait pas de l'espace
de travail celui par défaut : les tâches continuent de s'exécuter dans l'espace de travail par
défaut jusqu'à ce que vous activiez l'interrupteur **Default** de l'espace de travail rattaché.

## Workspace {#workspaceSelect-inventoryId}

L'espace de travail à rattacher. Le champ est obligatoire. La liste affiche les espaces de travail
du projet créés pour l'application de ce modèle (Terraform, OpenTofu ou Terragrunt) et qui
n'appartiennent à aucun modèle : ceux créés sur la page Inventaire ou retirés de leur modèle avec
**Detach**, et les espaces de travail partagés qui ne sont pas encore rattachés à ce modèle. Un
espace de travail qui appartient à un autre modèle n'y figure pas : appuyez d'abord sur **Detach**
dans son modèle, ou cochez **Shared** dans sa boîte de dialogue.

L'espace de travail conserve son nom, sa clé et son état. **Detach** le retire de nouveau de ce
modèle : un espace de travail partagé reste dans les autres modèles, tout autre retourne sur la
page Inventaire.
