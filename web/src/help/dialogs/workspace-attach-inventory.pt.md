---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Associa a este modelo um workspace que já existe no projeto, para que apareça entre os workspaces
do modelo com o seu estado e os seus aliases. Um workspace que não é partilhado pertence a um só
modelo de cada vez: depois de associado, sai da página Inventário. Um workspace partilhado pode
estar associado a vários modelos em simultâneo: permanece nos outros modelos e na página
Inventário. Associá-lo não o torna o workspace predefinido: as tarefas continuam a ser executadas
no workspace predefinido até ativar o interruptor **Default** do workspace associado.

## Workspace {#workspaceSelect-inventoryId}

O workspace a associar. O campo é obrigatório. A lista mostra os workspaces do projeto que foram
criados para a aplicação deste modelo (Terraform, OpenTofu ou Terragrunt) e que não pertencem a
nenhum modelo: os criados na página Inventário ou retirados do seu modelo com **Detach**, e os
partilhados que ainda não estão associados a este modelo. Um workspace que pertence a outro modelo
não aparece na lista: prima primeiro **Detach** no modelo dele, ou assinale **Shared** no diálogo
desse workspace.

O workspace mantém o seu nome, a sua chave e o seu estado. **Detach** volta a retirá-lo deste
modelo: um workspace partilhado permanece nos outros modelos, qualquer outro regressa à página
Inventário.
