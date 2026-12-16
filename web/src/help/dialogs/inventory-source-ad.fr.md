---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Modifier la source Active Directory

Une source importe les hôtes et les groupes d'un inventaire géré depuis les comptes d'ordinateur d'un domaine Active Directory. Le domaine est lu à chaque appui sur Sync, et les hôtes et groupes restent alignés sur lui.

## Nom {#inventorySourceForm-name}

Le nom de la source, affiché sur sa carte et à côté des hôtes qu'elle apporte. Le champ est obligatoire.

## Contrôleurs de domaine {#inventorySourceAd-servers}

Les noms DNS complets des contrôleurs de domaine, par exemple `dc01.corp.example.com`. Appuyez sur Entrée après chaque nom. Le nom doit figurer dans le certificat du contrôleur, donc le nom de domaine ou une adresse IP ne fonctionne généralement pas. Un port peut être ajouté : `dc01.corp.example.com:636`. Plusieurs contrôleurs sont essayés dans l'ordre indiqué, le suivant quand le précédent ne répond pas. Le champ est obligatoire.

## Compte {#inventorySourceAd-key}

Une clé de type Connexion avec mot de passe du Magasin de clés. Elle contient un compte de domaine ordinaire qui peut lire les comptes d'ordinateur. Le nom d'utilisateur doit inclure le domaine : `svc@corp.example.com` ou `CORP\svc`. Le champ est obligatoire.

## Dossiers {#inventorySourceAd-searchBases}

Les noms distinctifs des unités d'organisation à lire, par exemple `OU=Servers,DC=corp,DC=example,DC=com`. Les ordinateurs des dossiers internes sont lus aussi. Chaque dossier devient un groupe, et les dossiers internes des groupes enfants nommés d'après le chemin, par exemple `servers_web`. Vide signifie tout le domaine.

## Connexion aux serveurs Windows {#inventorySourceAd-windowsConnection}

Quelles variables de connexion reçoivent les hôtes Windows. WinRM (5985) définit `ansible_connection: winrm`, le port 5985 et NTLM. SSH définit `ansible_connection: ssh` avec le shell `cmd`. Ne pas définir n'écrit rien, définissez alors les variables vous-même dans un groupe ou sur un hôte. Les hôtes qui ne sont pas Windows n'en reçoivent aucune. Le nom d'utilisateur et le mot de passe pour les serveurs viennent de « Identifiants de l'utilisateur » de l'inventaire.

## Chiffrement {#inventorySourceAd-encryption}

LDAPS se connecte au port 636. StartTLS se connecte au port 389 puis active le chiffrement. Utilisez StartTLS quand le port 636 est fermé. Une connexion sans chiffrement n'est pas possible.

## Certificat d'AC {#inventorySourceAd-caCert}

Le certificat racine de l'autorité de certification du domaine, au format PEM. Il est nécessaire quand le serveur Semaphore ne lui fait pas déjà confiance. Vide signifie les certificats du système. Sur une machine du domaine, `certutil -ca.cert root.cer` l'enregistre. Ensuite, `certutil -encode root.cer root.pem` le convertit en PEM.

## Inclure les ordinateurs désactivés {#inventorySourceAd-includeDisabled}

Importe aussi les comptes d'ordinateur désactivés dans l'annuaire. Désactivé par défaut.

## Filtre {#inventorySourceAd-filter}

Un filtre LDAP qui choisit les enregistrements. La valeur par défaut est `(objectCategory=computer)`. Pour ne prendre que les serveurs, utilisez `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Attribut du nom d'hôte {#inventorySourceAd-hostNameAttribute}

Le champ de l'annuaire d'où vient le nom d'hôte. La valeur par défaut est `dNSHostName`. Un enregistrement dont la valeur est vide est ignoré.

## Attributs supplémentaires {#inventorySourceAd-extraAttributes}

D'autres champs de l'annuaire à copier dans les variables de l'hôte sous la forme `ad_<nom>`. Par exemple, `description` devient `ad_description`.

## Vérifier la connexion {#inventorySourceForm-check}

Lit l'annuaire avec les paramètres affichés et n'enregistre rien. Affiche combien d'hôtes et de groupes une synchronisation apporterait, les premiers noms et ce qui arriverait aux hôtes déjà présents dans l'inventaire. Si l'annuaire refuse, la raison est affichée.

## Synchroniser selon une planification {#inventorySourceForm-syncEnabled}

La source est synchronisée sans cliquer sur Sync. Désactivez l'option pour suspendre la planification, l'intervalle est conservé.

## Intervalle {#inventorySourceForm-syncInterval}

Minutes entre la fin d'une synchronisation et la suivante, de 1 à 525600. Une synchronisation manuelle relance l'intervalle. Une synchronisation échouée est retentée après l'intervalle. Après un refus du nom d'utilisateur ou du mot de passe, la planification s'arrête. Corrigez le compte et lancez une synchronisation à la main.
