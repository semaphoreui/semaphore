---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Modifier la source NetBox

Une source importe les hôtes et les groupes d'un inventaire géré à partir des équipements et des machines virtuelles de NetBox. NetBox est lu à chaque appui sur Sync, et les hôtes et les groupes sont alignés sur lui.

## Nom {#inventorySourceForm-name}

Le nom de la source, affiché sur sa carte et à côté des hôtes qu'elle apporte. Le champ est obligatoire.

## Adresse de NetBox {#inventorySourceNetbox-url}

L'adresse de NetBox, par exemple `https://netbox.example.com`. Le champ est obligatoire.

## Jeton {#inventorySourceNetbox-key}

Une clé de type Chaîne du Key Store. Elle contient un jeton d'API de NetBox, un jeton en lecture seule suffit. Le champ est obligatoire.

## Ce qu'il faut prendre {#inventorySourceNetbox-include}

Quels enregistrements lire : équipements et machines virtuelles, équipements uniquement ou machines virtuelles uniquement.

## Filtre {#inventorySourceNetbox-filterAdd}

Conditions qui choisissent les enregistrements. Une condition est un paramètre et une valeur, transmis à NetBox tels qu'écrits, par exemple `status` = `active`. Tout paramètre connu de NetBox convient, comme `has_primary_ip`, `tenant__n` ou `cf_env`. Un paramètre répété prend les enregistrements qui ont l'une de ses valeurs, des paramètres différents restreignent le choix ensemble. Le paramètre `tag` est une exception : répété, il exige que l'enregistrement ait toutes les étiquettes. Un paramètre inconnu de NetBox est une erreur. Vide signifie tous les enregistrements.

## Grouper par {#inventorySourceNetbox-groupBy}

Les critères qui créent des groupes : `site`, `role`, `platform`, `tenant`, `tag` et les autres de la liste, ou un chemin vers un champ, par exemple `custom_fields.environment`. Un groupe porte le nom du critère et de la valeur, par exemple `site_dc1`, `role_router` ou `environment_prod`. Vide signifie des hôtes sans groupe.

## Vérifier le certificat {#inventorySourceNetbox-verifyCertificate}

Vérifie le certificat de NetBox. Si Semaphore ne fait pas confiance au certificat, collez le certificat de son autorité de certification dans le champ ci-dessous et laissez la vérification activée. Sans la vérification, quelqu'un sur le réseau peut se faire passer pour NetBox et obtenir le jeton.

## Certificat d'AC {#inventorySourceNetbox-caCert}

Le certificat racine de l'autorité de certification qui a émis le certificat de NetBox, au format PEM. Il est nécessaire quand le serveur Semaphore ne lui fait pas déjà confiance. Vide signifie les certificats du système.

## Adresse de connexion {#inventorySourceNetbox-address}

Quelle adresse d'un hôte devient `ansible_host` : l'adresse principale ou l'adresse hors bande. Un hôte sans adresse hors bande reçoit l'adresse principale.

## Nom d'hôte {#inventorySourceNetbox-hostName}

Comment un hôte est nommé. Par défaut, c'est le nom de l'enregistrement. Les enregistrements de même nom sont tous ignorés, et le nom est affiché sur la carte de la source. Un espace, une virgule, un crochet et un deux-points dans un nom deviennent `_`.

## Chemin du champ {#inventorySourceNetbox-hostNameField}

Le chemin du champ de l'enregistrement qui contient le nom, par exemple `custom_fields.fqdn`. Un enregistrement dont le champ est vide reçoit le nom de l'enregistrement. Le champ est obligatoire.

## Écrire la plateforme dans ansible_network_os {#inventorySourceNetbox-networkOs}

Définit `ansible_network_os` avec le nom court de la plateforme de l'hôte. Désactivé par défaut.

## Ajouter le contexte de configuration {#inventorySourceNetbox-configContext}

Ajoute le contexte de configuration de l'hôte dans la variable `config_context`. Désactivé par défaut.

## Noms au pluriel {#inventorySourceNetbox-pluralNames}

Nomme les groupes et les variables au pluriel : groupes `sites_dc1` et `device_roles_router`, variables sous forme de listes, `sites: [dc1]`. Désactivé par défaut, les groupes sont alors `site_dc1` et `role_router`, et les variables `site: dc1`.

## Noms de groupes sans préfixe {#inventorySourceNetbox-rawGroupNames}

Nomme un groupe par la seule valeur : `router` au lieu de `role_router`. Les groupes de critères différents qui reçoivent le même nom n'en forment qu'un. Désactivé par défaut.

## Variables personnalisées {#inventorySourceNetbox-variableAdd}

Ajoute une variable avec la valeur d'un champ de l'enregistrement. Indiquez le nom, par exemple `bgp_asn`, et le chemin, par exemple `custom_fields.asn`. La valeur peut être une chaîne, un nombre, une liste ou un objet.

## Vérifier la connexion {#inventorySourceForm-check}

Lit NetBox avec les paramètres affichés et n'enregistre rien. Affiche combien d'hôtes et de groupes une synchronisation apporterait, les premiers noms, et ce qu'il adviendrait des hôtes déjà présents dans l'inventaire. Si NetBox refuse, affiche la raison.

## Synchroniser selon une planification {#inventorySourceForm-syncEnabled}

La source est synchronisée sans cliquer sur Sync. Désactivez l'option pour suspendre la planification, l'intervalle est conservé.

## Intervalle {#inventorySourceForm-syncInterval}

Minutes entre la fin d'une synchronisation et la suivante, de 1 à 525600. Une synchronisation manuelle relance l'intervalle. Une synchronisation échouée est retentée après l'intervalle.
