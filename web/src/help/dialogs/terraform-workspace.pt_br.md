---
form: src/components/TerraformInventoryForm.vue
---

# Novo Terraform Workspace

Um workspace é o inventário de um modelo de Terraform, OpenTofu ou Terragrunt: ele indica o
workspace que uma tarefa seleciona depois do `init` e a chave com que o `init` baixa módulos
privados. Um workspace pertence ao projeto, e não a um único modelo: ele é listado na página
Inventário, e vários modelos criados para o mesmo aplicativo, Terraform ou OpenTofu, podem ser
anexados a ele ao mesmo tempo. Um workspace que você cria em um modelo é anexado a esse modelo e
é listado na aba **Workspaces** dele; um que você cria na página Inventário não está anexado a
nenhum modelo até que você o anexe a um. Escolher um workspace no formulário de um modelo também
o anexa.
As tarefas de um modelo são executadas no workspace padrão dele, aquele cujo interruptor
**Default** está ativado; ative o interruptor de outro workspace para torná-lo o padrão. O nome de
um workspace abre a página dele, com os aliases e o histórico do estado. A mesma caixa de diálogo
edita um workspace quando você a abre com o botão de lápis.

As tarefas dos modelos anexados a um mesmo workspace são executadas nesse workspace e, com o
backend HTTP do Semaphore, leem e gravam um único estado. O Semaphore não bloqueia o estado,
portanto não execute ao mesmo tempo tarefas de dois modelos em um mesmo workspace. **Detach**
desanexa um workspace apenas de um modelo; os outros modelos o mantêm. O workspace padrão de um
modelo não pode ser desanexado. Um modelo não pode excluir um workspace: exclua-o na página
Inventário, quando nenhum modelo estiver mais anexado a ele.

## Workspace name {#tfWorkspace-inventory}

O nome do workspace do Terraform, por exemplo `production`. O campo é obrigatório.

Antes de um plan, o Semaphore executa `workspace select -or-create=true` com este nome, então o
workspace é criado quando ainda não existe. Quando `workspace list` falha, por exemplo porque o
backend não oferece suporte a workspaces, o Semaphore pula a seleção.

Renomear um workspace não o renomeia no Terraform: a próxima tarefa seleciona, ou cria, um
workspace com o novo nome.

## Display name {#tfWorkspace-name}

O nome que o Semaphore mostra para o workspace: na página Inventário, na lista de workspaces de
um modelo, quando você anexa o workspace a um modelo e na lista de inventários de uma tarefa. O
Terraform nunca o vê. Informe um para diferenciar workspaces com o mesmo nome de workspace, por
exemplo dois workspaces chamados `default`.

Enquanto você não digitar um nome, o campo acompanha **Workspace name**. Um nome que você digitou
permanece como foi digitado quando o workspace é renomeado. Deixe o campo vazio para voltar ao
nome padrão, o nome do workspace. Se o nome começar com o nome do modelo, como em
`TEMPLATE - NAME`, a lista nesse modelo o mostra sem essa parte.

## SSH key for private modules {#tfWorkspace-sshKeyId}

A chave que o `init` usa para baixar módulos de repositórios Git privados por SSH. O campo é
obrigatório nesta caixa de diálogo. A lista oferece as chaves dos tipos **Chave SSH**, **Login com
senha** e **Nenhum** do Armazenamento de Chaves.

Apenas uma **Chave SSH** tem efeito: o Semaphore a carrega em um agente SSH durante o `init`, e o
Git a usa para fontes de módulos como `git::ssh://git@example.com/modules/vpc.git`. Uma chave do
tipo **Login com senha** não passa credenciais ao Git. Escolha **Nenhum** quando os módulos não
precisam de chave.
