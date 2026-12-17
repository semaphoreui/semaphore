---
form: src/components/TerraformInventoryForm.vue
---

# Nouveau Terraform Workspace

Un workspace est l'inventaire d'un modèle Terraform, OpenTofu ou Terragrunt : il indique le
workspace qu'une tâche sélectionne après `init`, et la clé avec laquelle `init` télécharge les
modules privés. Un workspace que vous créez dans un modèle appartient à ce modèle et apparaît
dans son onglet **Workspaces** ; celui que vous créez sur la page Inventaire n'appartient à aucun
modèle tant que vous ne le rattachez pas à l'un d'eux. Un workspace partagé n'appartient à aucun
modèle non plus, mais plusieurs modèles peuvent y être rattachés en même temps. Choisir l'un ou
l'autre dans le formulaire d'un modèle le rattache aussi : celui de la page Inventaire devient le
workspace de ce modèle, et le modèle est rattaché au workspace partagé. Les tâches d'un
modèle s'exécutent dans son workspace par défaut, celui dont l'interrupteur **Default** est
activé ; activez l'interrupteur d'un autre workspace pour en faire le workspace par défaut. Le nom
d'un workspace ouvre sa page avec les alias et l'historique de l'état. La même boîte de dialogue
modifie un workspace lorsque vous l'ouvrez avec le bouton crayon.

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
portant le même nom de workspace, par exemple deux workspaces partagés nommés `default`.

Tant que vous n'avez pas saisi de nom, le champ suit **Workspace name**. Pour un workspace qui
appartient à un modèle, la valeur par défaut est `TEMPLATE - NAME`, le nom du modèle suivi du nom
du workspace ; pour un workspace partagé et pour un workspace créé sur la page Inventaire, c'est
le nom du workspace seul. Un nom que vous avez saisi reste tel quel lorsque le workspace est
renommé ou partagé. Laissez le champ vide pour retrouver le nom par défaut. Lorsqu'un nom commence
par le nom d'un modèle, la liste de ce modèle l'affiche sans celui-ci.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La clé qu'utilise `init` pour télécharger des modules depuis des dépôts Git privés via SSH. Le
champ est obligatoire dans cette boîte de dialogue. La liste propose les clés de type **Clé SSH**,
**Connexion avec mot de passe** et **Aucun** du Magasin de clés.

Seule une **Clé SSH** a un effet : Semaphore la charge dans un agent SSH pendant `init`, et Git
l'utilise pour des sources de modules comme `git::ssh://git@example.com/modules/vpc.git`. Une clé
de type **Connexion avec mot de passe** ne transmet aucun identifiant à Git. Choisissez **Aucun**
lorsque les modules n'ont besoin d'aucune clé.

## Shared {#tfWorkspace-shared}

Partage le workspace. Un workspace partagé n'appartient à aucun modèle, et plusieurs modèles du
projet créés pour la même application, Terraform ou OpenTofu, peuvent y être rattachés en même
temps : avec **Attach existing workspace** dans un modèle, avec le bouton de rattachement sur
la page Inventaire, ou en choisissant le workspace dans le formulaire d'un modèle.
Les tâches de ces modèles s'exécutent alors dans un même workspace et, avec le
backend HTTP de Semaphore, lisent et écrivent un même état. Un workspace que vous partagez dans un
modèle reste rattaché à ce modèle.

Le partage est irréversible : la case reste cochée, et un workspace partagé ne peut plus jamais
appartenir à un seul modèle. **Detach** ne le retire que de ce modèle, les autres modèles le
conservent. Un modèle ne peut pas supprimer un workspace partagé : supprimez-le sur la page
Inventaire. Semaphore ne verrouille pas l'état : n'exécutez donc pas en même temps les tâches de
deux modèles dans un même workspace partagé.

Laissez la case décochée pour un workspace d'un seul modèle. **Detach** ne partage pas un tel
workspace : il rejoint la page Inventaire, d'où vous pouvez le rattacher à un autre modèle.
