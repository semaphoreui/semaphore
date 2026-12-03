---
form: src/components/TerraformAliasForm.vue
---

# Modifica Key

Un alias è un indirizzo del backend HTTP che Semaphore fornisce per questo workspace: Terraform o
OpenTofu, puntati su di esso, leggono, scrivono, bloccano e sbloccano lo stato del workspace in
Semaphore. Semaphore crea l'indirizzo quando crei l'alias; in questa finestra di dialogo scegli solo
la chiave che lo protegge. Gli alias sono una funzionalità di Semaphore PRO.

## Auth key {#tfAlias-authKeyId}

La chiave che protegge l'alias. L'elenco offre solo chiavi di tipo **Accesso con password** dal
Negozio chiavi del progetto; quando l'elenco è vuoto, creane prima una lì.

Dopo il salvataggio, copia l’indirizzo dell’alias nel backend `http` come nell’esempio seguente.
Nell’ambiente del processo Terraform o OpenTofu, assegna il nome utente di questa chiave a
`TF_HTTP_USERNAME` e la password a `TF_HTTP_PASSWORD`.

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

L'indirizzo risponde ai metodi predefiniti del backend `http`, quindi un solo indirizzo serve lo
stato, il blocco e lo sblocco. Scegliere un'altra chiave per un alias esistente ne mantiene
l'indirizzo: i client hanno allora bisogno del nome utente e della password della nuova chiave.
