---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Anexa este workspace a um modelo, para que ele apareça entre os workspaces do modelo com o seu
estado e os seus aliases. Um workspace que não é compartilhado pertence a um modelo por vez:
depois de anexado, ele sai da página Inventário e passa a ser gerenciado no modelo. Um workspace
compartilhado, marcado como **Shared** na lista, pode ser anexado a vários modelos ao mesmo tempo
e permanece na página Inventário. Anexar não o torna o workspace padrão do modelo: para isso,
abra o modelo e ative o interruptor **Default** do workspace.

## Template {#inventoryAttach-templateId}

O modelo ao qual anexar o workspace. O campo é obrigatório. A lista mostra os modelos do projeto
feitos para o mesmo app do workspace, Terraform ou OpenTofu. O servidor recusa um modelo ao qual
um workspace compartilhado já está anexado.

O workspace mantém o nome, a chave e o estado. Para retirá-lo de um modelo depois, clique em
**Detach** nesse modelo: um workspace que não é compartilhado volta para a página Inventário, um
compartilhado permanece nos outros modelos. O workspace padrão de um modelo não pode ser
desanexado.
