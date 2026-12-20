---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Anexa a este modelo um workspace que já existe no projeto, para que ele apareça entre os
workspaces do modelo com o seu estado e os seus aliases. Um workspace pode ser anexado a vários
modelos ao mesmo tempo: ele permanece nos outros modelos aos quais está anexado e na página
Inventário. Anexar não torna o workspace o padrão: as tarefas continuam sendo
executadas no workspace padrão até você ativar o interruptor **Default** do workspace anexado.

## Workspace {#workspaceSelect-inventoryId}

O workspace a anexar. O campo é obrigatório. A lista mostra os workspaces do projeto que são
feitos para o app deste modelo (Terraform, OpenTofu ou Terragrunt) e ainda não estão anexados a
este modelo, estejam ou não anexados a outros modelos.

O workspace mantém o nome, a chave e o estado. **Detach** o retira novamente deste modelo: ele
permanece nos outros modelos e na página Inventário.
