---
form: src/components/TerraformAliasForm.vue
---

# Editar Key

Um alias é um endereço do backend HTTP que o Semaphore disponibiliza para este workspace: o
Terraform ou o OpenTofu apontado para ele lê, escreve, bloqueia e desbloqueia o estado do
workspace no Semaphore. O Semaphore cria o endereço quando cria o alias; nesta caixa de diálogo
escolhe apenas a chave que o protege. Os aliases são uma funcionalidade do Semaphore PRO.

## Auth key {#tfAlias-authKeyId}

A chave que protege o alias. A lista oferece apenas chaves do tipo **Login com senha** do
Armazenamento de Chaves do projeto; crie primeiro uma lá quando a lista estiver vazia.

Depois de guardar, copie o endereço da lista de aliases para o backend `http`, conforme o exemplo
abaixo. No ambiente do processo Terraform ou OpenTofu, atribua o nome de utilizador desta chave
a `TF_HTTP_USERNAME` e a respetiva palavra-passe a `TF_HTTP_PASSWORD`.

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

O endereço responde aos métodos predefinidos do backend `http`, pelo que um só endereço serve o
estado, o bloqueio e o desbloqueio. Escolher outra chave para um alias existente mantém o seu
endereço: os clientes passam então a precisar do nome de utilizador e da palavra-passe da nova
chave.
