---
form: src/components/ExecutionEnvironmentForm.vue
---

# Environnement d’exécution

Une image de conteneur avec les outils dont les tâches ont besoin, sous un nom. Un modèle choisit un
environnement ou prend celui par défaut du projet. Les modèles Claude et Codex ne prennent pas celui
par défaut. Les tâches ne s'exécutent dans des conteneurs que sur les exécuteurs Docker ou
Kubernetes.

## Nom {#executionEnvironment-name}

Le nom de l'environnement dans la liste, unique dans le projet. Le champ est obligatoire.

## Description {#executionEnvironment-description}

À quoi sert l'environnement ; affiché dans la liste sous son nom.

## Image {#executionEnvironment-image}

L'image à partir de laquelle le conteneur de la tâche est démarré, par exemple
`quay.io/ansible/awx-ee:24.6.1`. Le champ est obligatoire.

Sans tag ni digest, l'image est `latest`, qui peut changer entre deux tâches ; indiquez donc une
version. Une modification ne s'applique qu'aux nouvelles tâches : une tâche garde l'image avec
laquelle elle a été créée.

## Pull policy {#executionEnvironment-pullPolicy}

Quand l'exécuteur télécharge l'image : **Always** avant chaque tâche, **If not present** sur
l'exécuteur, ou **Never**. **As set on the runner** laisse le choix à la configuration de
l'exécuteur. Avec Docker, `always` ou `never` dans cette configuration l'emporte sur ce champ.

La copie d'une image privée déjà présente sur un exécuteur partagé peut servir à d'autres projets,
quel que soit le choix fait ici. Pour l'empêcher avec Docker, définissez la politique `always` dans
la configuration de l'exécuteur.

## Registry credential {#executionEnvironment-registryKeyId}

Une clé de ce projet avec identifiant et mot de passe, avec laquelle l'exécuteur se connecte au
registre. Laissez le champ vide pour une image publique.

Quand l'image change de registre, la clé est effacée, pour que le mot de passe ne parte pas vers un
autre hôte.
