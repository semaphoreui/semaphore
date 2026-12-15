---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Anexa a este modelo um workspace que já existe no projeto, para que ele apareça entre os
workspaces do modelo com o seu estado e os seus aliases. Um workspace que não é compartilhado
pertence a um modelo por vez: depois de anexado, ele sai da página Inventário. Um workspace
compartilhado pode ser anexado a vários modelos ao mesmo tempo: ele permanece nos outros modelos
e na página Inventário. Anexar não torna o workspace o padrão: as tarefas continuam sendo
executadas no workspace padrão até você ativar o interruptor **Default** do workspace anexado.

## Workspace {#workspaceSelect-inventoryId}

O workspace a anexar. O campo é obrigatório. A lista mostra os workspaces do projeto que são
feitos para o app deste modelo (Terraform, OpenTofu ou Terragrunt) e não pertencem a nenhum
modelo: os criados na página Inventário ou retirados do modelo deles com **Detach**, e os
compartilhados que ainda não estão anexados a este modelo. Um workspace que pertence a outro
modelo não é listado: primeiro clique em **Detach** no modelo dele ou marque **Shared** no diálogo
dele.

O workspace mantém o nome, a chave e o estado. **Detach** o retira novamente deste modelo: um
workspace compartilhado permanece nos outros modelos, qualquer outro volta para a página
Inventário.
