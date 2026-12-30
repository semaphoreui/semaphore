---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Associa este workspace a um modelo, para que apareça entre os workspaces do modelo com o seu
estado e os seus aliases. Um workspace pode ser associado a vários modelos ao mesmo tempo e
permanece na página Inventário, seja qual for o modelo a que está associado. Associá-lo não o
torna o workspace predefinido do modelo: para isso, abra o modelo e ative o interruptor
**Default** do workspace.

## Template {#inventoryAttach-templateId}

O modelo ao qual associar o workspace. O campo é obrigatório. A lista mostra os modelos do
projeto criados para a mesma aplicação que o workspace, Terraform ou OpenTofu. O servidor recusa
um modelo ao qual o workspace já está associado.

O workspace mantém o seu nome, a sua chave e o seu estado. Para o retirar mais tarde de um modelo,
prima **Detach** nesse modelo: o workspace permanece nos outros modelos e na página Inventário.
O workspace predefinido de um modelo não pode ser desassociado.
