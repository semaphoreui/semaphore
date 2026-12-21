---
form: src/components/TerraformInventoryForm.vue
---

# Novo Terraform Workspace

Um workspace é o inventário de um modelo Terraform, OpenTofu ou Terragrunt: indica o workspace
que uma tarefa seleciona depois de `init` e a chave com que `init` transfere os módulos privados.
Um workspace pertence ao projeto, e não a um só modelo: aparece listado na página Inventário, e
vários modelos criados para a mesma aplicação, Terraform ou OpenTofu, podem ser-lhe associados ao
mesmo tempo. Um workspace que cria num modelo fica associado a esse modelo e aparece listado no
seu separador **Workspaces**; um que cria na página Inventário não está associado a nenhum modelo
até o associar a um. Escolher um workspace no formulário de um modelo também o associa.
As tarefas de um modelo são executadas no seu workspace predefinido, aquele cujo interruptor
**Default** está ativado; ative o interruptor de outro workspace para que passe a ser esse o
predefinido. O nome de um workspace abre a respetiva página, com os aliases e o histórico do
estado. A mesma caixa de diálogo edita um workspace quando a abre com o botão do lápis.

As tarefas dos modelos associados a um mesmo workspace são executadas nesse workspace e, com o
backend HTTP do Semaphore, leem e escrevem um só estado. O Semaphore não bloqueia o estado, por
isso não execute ao mesmo tempo tarefas de dois modelos num mesmo workspace. **Detach** desassocia
um workspace apenas de um modelo; os outros modelos mantêm-no. O workspace predefinido de um
modelo não pode ser desassociado. Um modelo não pode eliminar um workspace: elimine-o na página
Inventário, quando já não tiver nenhum modelo associado.

## Workspace name {#tfWorkspace-inventory}

O nome do workspace do Terraform, por exemplo `production`. O campo é obrigatório.

Antes de um plano, o Semaphore executa `workspace select -or-create=true` com este nome, pelo que
o workspace é criado quando ainda não existe. Quando `workspace list` falha, por exemplo porque o
backend não suporta workspaces, o Semaphore salta a seleção.

Mudar o nome de um workspace não lhe muda o nome no Terraform: a tarefa seguinte seleciona, ou
cria, um workspace com o novo nome.

## Display name {#tfWorkspace-name}

O nome que o Semaphore mostra para o workspace: na página Inventário, na lista de workspaces de
um modelo, quando associa o workspace a um modelo e na lista de inventários de uma tarefa. O
Terraform nunca o vê. Indique um para distinguir workspaces com o mesmo nome de workspace, por
exemplo dois workspaces chamados `default`.

Enquanto não escrever um nome, o campo acompanha **Workspace name**. Um nome que escreveu
mantém-se tal como o escreveu quando o workspace muda de nome. Deixe o campo vazio para voltar a
ter o nome predefinido, o nome do workspace. Se o nome começar pelo nome do modelo, como em
`TEMPLATE - NAME`, a lista nesse modelo mostra-o sem essa parte.

## SSH key for private modules {#tfWorkspace-sshKeyId}

A chave que `init` utiliza para transferir módulos de repositórios Git privados por SSH. O campo
é obrigatório nesta caixa de diálogo. A lista oferece as chaves do tipo **Chave SSH**,
**Login com senha** e **Nenhum** do Armazenamento de Chaves.

Só uma **Chave SSH** tem efeito: o Semaphore carrega-a num agente SSH durante `init`, e o Git
utiliza-a para origens de módulos como `git::ssh://git@example.com/modules/vpc.git`. Uma chave do
tipo **Login com senha** não transmite credenciais ao Git. Escolha **Nenhum** quando os módulos
não precisam de chave.
