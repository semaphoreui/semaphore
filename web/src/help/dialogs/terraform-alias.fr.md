---
form: src/components/TerraformAliasForm.vue
---

# Modifier Key

Un alias est une adresse du backend HTTP que Semaphore fournit pour ce workspace : Terraform ou
OpenTofu configuré pour l'utiliser lit, écrit, verrouille et déverrouille l'état du workspace dans
Semaphore. Semaphore crée l'adresse lorsque vous créez l'alias ; dans cette boîte de dialogue, vous
choisissez seulement la clé qui la protège. Les alias sont une fonctionnalité de Semaphore PRO.

## Auth key {#tfAlias-authKeyId}

La clé qui protège l'alias. La liste ne propose que les clés de type **Connexion avec mot de
passe** du Magasin de clés du projet ; créez-en une d'abord lorsque la liste est vide.

Après l’enregistrement, copiez l’adresse de l’alias dans le backend `http` comme dans l’exemple
ci-dessous. Dans l’environnement du processus Terraform ou OpenTofu, affectez l’identifiant de
cette clé à `TF_HTTP_USERNAME` et son mot de passe à `TF_HTTP_PASSWORD`.

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

L'adresse répond aux méthodes par défaut du backend `http`, de sorte qu'une seule adresse sert
pour l'état, le verrouillage et le déverrouillage. Choisir une autre clé pour un alias existant
conserve son adresse : les clients ont alors besoin de l'identifiant et du mot de passe de la
nouvelle clé.
