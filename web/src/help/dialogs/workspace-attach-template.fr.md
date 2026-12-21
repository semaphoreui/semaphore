---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Rattache cet espace de travail à un modèle, afin qu'il apparaisse parmi les espaces de travail du
modèle avec son état et ses alias. Un espace de travail peut être rattaché à plusieurs modèles à
la fois, et il reste sur la page Inventaire quels que soient les modèles auxquels il est
rattaché. Le rattachement n'en fait pas l'espace de travail par
défaut du modèle : pour cela, ouvrez le modèle et activez l'interrupteur **Default** de l'espace de
travail.

## Template {#inventoryAttach-templateId}

Le modèle auquel rattacher l'espace de travail. Le champ est obligatoire. La liste affiche les
modèles du projet créés pour la même application que l'espace de travail, Terraform ou OpenTofu.
Le serveur refuse un modèle auquel l'espace de travail est déjà rattaché.

L'espace de travail conserve son nom, sa clé et son état. Pour le retirer plus tard d'un modèle,
appuyez sur **Detach** dans ce modèle : l'espace de travail reste dans les autres modèles et sur
la page Inventaire. L'espace de travail par défaut d'un modèle ne peut pas être détaché.
