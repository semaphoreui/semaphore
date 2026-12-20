---
form: src/components/TerraformInventoryForm.vue
---

# Nouveau Terraform Workspace

Un workspace est l'inventaire d'un modèle Terraform, OpenTofu ou Terragrunt : il indique le
workspace qu'une tâche sélectionne après `init`, et la clé avec laquelle `init` télécharge les
modules privés. Un workspace appartient au projet, et non à un seul modèle : il apparaît sur la
page Inventaire, et plusieurs modèles créés pour la même application, Terraform ou OpenTofu,
peuvent y être rattachés en même temps. Un workspace que vous créez dans un modèle est rattaché à
ce modèle et apparaît dans son onglet **Workspaces** ; celui que vous créez sur la page Inventaire
n'est rattaché à aucun modèle tant que vous ne le rattachez pas à l'un d'eux. Choisir un workspace
dans le formulaire d'un modèle le rattache aussi. Les tâches d'un
modèle s'exécutent dans son workspace par défaut, celui dont l'interrupteur **Default** est
activé ; activez l'interrupteur d'un autre workspace pour en faire le workspace par défaut. Le nom
d'un workspace ouvre sa page avec les alias et l'historique de l'état. La même boîte de dialogue
modifie un workspace lorsque vous l'ouvrez avec le bouton crayon.

Les tâches des modèles rattachés à un même workspace s'exécutent dans ce workspace et, avec le
backend HTTP de Semaphore, lisent et écrivent un même état. Semaphore ne verrouille pas l'état :
n'exécutez donc pas en même temps les tâches de deux modèles dans un même workspace. **Detach** ne
retire un workspace que d'un seul modèle, les autres modèles le conservent ; le workspace par
défaut d'un modèle ne peut pas en être détaché. Un modèle ne peut pas supprimer un workspace :
supprimez-le sur la page Inventaire, une fois qu'aucun modèle n'y est plus rattaché.

## Workspace name {#tfWorkspace-inventory}

Le nom du workspace Terraform, par exemple `production`. Le champ est obligatoire.

Avant un plan, Semaphore exécute `workspace select -or-create=true` avec ce nom, de sorte que le
workspace est créé s'il n'existe pas encore. Lorsque `workspace list` échoue, par exemple parce que
le backend ne prend pas en charge les workspaces, Semaphore ignore la sélection.

Renommer un workspace ne le renomme pas dans Terraform : la tâche suivante sélectionne, ou crée,
un workspace portant le nouveau nom.

## Display name {#tfWorkspace-name}

Le nom que Semaphore affiche pour le workspace : sur la page Inventaire, dans la liste des
workspaces d'un modèle, lorsque vous rattachez le workspace à un modèle et dans la liste des
inventaires d'une tâche. Terraform ne le voit jamais. Donnez-en un pour distinguer des workspaces
portant le même nom de workspace, par exemple deux workspaces nommés `default`.

Tant que vous n'avez pas saisi de nom, le champ suit **Workspace name**. Un nom que vous avez
saisi reste tel quel lorsque le workspace est renommé. Laissez le champ vide pour retrouver le nom
par défaut, le nom du workspace. Lorsqu'un nom commence par le nom d'un modèle, comme dans
`TEMPLATE - NAME`, la liste de ce modèle l'affiche sans celui-ci.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La clé qu'utilise `init` pour télécharger des modules depuis des dépôts Git privés via SSH. Le
champ est obligatoire dans cette boîte de dialogue. La liste propose les clés de type **Clé SSH**,
**Connexion avec mot de passe** et **Aucun** du Magasin de clés.

Seule une **Clé SSH** a un effet : Semaphore la charge dans un agent SSH pendant `init`, et Git
l'utilise pour des sources de modules comme `git::ssh://git@example.com/modules/vpc.git`. Une clé
de type **Connexion avec mot de passe** ne transmet aucun identifiant à Git. Choisissez **Aucun**
lorsque les modules n'ont besoin d'aucune clé.
