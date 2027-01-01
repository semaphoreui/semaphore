---
form: src/components/EditTemplatePermissionForm.vue
---

# Permissões do workflow

Concede a uma função permissões extras sobre este workflow específico. Um membro que tem a função
as recebe além das permissões que a função tem no projeto inteiro: uma concessão aqui apenas
acrescenta, nunca retira uma permissão. Um membro com várias funções recebe todas as permissões
concedidas a qualquer uma delas.

## Função {#templatePerm-roleSlug}

A função que recebe as permissões. A lista mostra as funções deste projeto, as funções
compartilhadas e as funções incorporadas. O campo é obrigatório, e uma função pode ter apenas uma
concessão em um workflow: o servidor recusa uma segunda.

A função de uma concessão salva não pode ser alterada. O servidor mantém a função e salva apenas
as permissões, seja qual for a sua escolha aqui. Para dar as permissões a outra função, remova
esta concessão da lista e adicione uma nova.

## Permissões {#templatePerm-permissionsTitle}

O que um membro que tem a função pode fazer com este workflow:

- **Pode ver este workflow**: o workflow aparece na lista de workflows, com as execuções dele.
- **Pode executar este workflow**: iniciar execuções do workflow.
- **Pode editar este workflow**: alterar e excluir o workflow e gerenciar estas permissões.
- **Pode aprovar este workflow**: aprovar ou rejeitar as etapas de aprovação das execuções dele.

Executar, editar ou aprovar inclui ver o workflow: quando você marca qualquer um deles, **Pode
ver este workflow** também é marcado e não pode ser desmarcado. Deixe todas as caixas desmarcadas
para salvar uma concessão que não dá nada.
