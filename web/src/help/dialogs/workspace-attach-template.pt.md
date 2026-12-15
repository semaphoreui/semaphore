---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Associa este workspace a um modelo, para que apareça entre os workspaces do modelo com o seu
estado e os seus aliases. Um workspace que não é partilhado pertence a um único modelo de cada
vez: depois de associado, sai da página Inventário e passa a ser gerido no modelo. Um workspace
partilhado, assinalado com **Shared** na lista, pode ser associado a vários modelos ao mesmo
tempo e permanece na página Inventário. Associá-lo não o torna o workspace predefinido do modelo:
para isso, abra o modelo e ative o interruptor **Default** do workspace.

## Template {#inventoryAttach-templateId}

O modelo ao qual associar o workspace. O campo é obrigatório. A lista mostra os modelos do
projeto criados para a mesma aplicação que o workspace, Terraform ou OpenTofu. O servidor recusa
um modelo ao qual um workspace partilhado já está associado.

O workspace mantém o seu nome, a sua chave e o seu estado. Para o retirar mais tarde de um modelo,
prima **Detach** nesse modelo: um workspace que não é partilhado volta à página Inventário, um
partilhado permanece nos outros modelos. O workspace predefinido de um modelo não pode ser
desassociado.
