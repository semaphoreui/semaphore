---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Rattache à ce modèle un espace de travail qui existe déjà dans le projet, afin qu'il apparaisse
parmi les espaces de travail du modèle avec son état et ses alias. Un espace de travail peut être
rattaché à plusieurs modèles à la fois : il reste dans les autres modèles auxquels il est
rattaché et sur la page Inventaire. Le rattachement ne fait pas de l'espace
de travail celui par défaut : les tâches continuent de s'exécuter dans l'espace de travail par
défaut jusqu'à ce que vous activiez l'interrupteur **Default** de l'espace de travail rattaché.

## Workspace {#workspaceSelect-inventoryId}

L'espace de travail à rattacher. Le champ est obligatoire. La liste affiche les espaces de travail
du projet créés pour l'application de ce modèle (Terraform, OpenTofu ou Terragrunt) et qui ne
sont pas encore rattachés à ce modèle, que d'autres modèles y soient rattachés ou non.

L'espace de travail conserve son nom, sa clé et son état. **Detach** le retire de nouveau de ce
modèle : il reste dans les autres modèles et sur la page Inventaire.
