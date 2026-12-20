---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Associa a este modelo um workspace que já existe no projeto, para que apareça entre os workspaces
do modelo com o seu estado e os seus aliases. Um workspace pode estar associado a vários modelos
em simultâneo: permanece nos outros modelos a que está associado e na página Inventário.
Associá-lo não o torna o workspace predefinido: as tarefas continuam a ser executadas
no workspace predefinido até ativar o interruptor **Default** do workspace associado.

## Workspace {#workspaceSelect-inventoryId}

O workspace a associar. O campo é obrigatório. A lista mostra os workspaces do projeto que foram
criados para a aplicação deste modelo (Terraform, OpenTofu ou Terragrunt) e que ainda não estão
associados a este modelo, quer tenham ou não outros modelos associados.

O workspace mantém o seu nome, a sua chave e o seu estado. **Detach** volta a retirá-lo deste
modelo: permanece nos outros modelos e na página Inventário.
