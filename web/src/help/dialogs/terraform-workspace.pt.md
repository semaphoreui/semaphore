---
form: src/components/TerraformInventoryForm.vue
---

# Novo Terraform Workspace

Um workspace é o inventário de um modelo Terraform, OpenTofu ou Terragrunt: indica o workspace
que uma tarefa seleciona depois de `init` e a chave com que `init` transfere os módulos privados.
Um workspace que cria num modelo pertence a esse modelo e aparece listado no seu separador
**Workspaces**; um que cria na página Inventário não pertence a nenhum modelo até o associar a um.
Um workspace partilhado também não pertence a nenhum modelo, mas podem ser-lhe associados vários
modelos ao mesmo tempo. Escolher qualquer um deles no formulário de um modelo também o associa: o
da página Inventário passa a pertencer a esse modelo, e ao partilhado é associado o modelo.
As tarefas de um modelo são executadas no seu workspace predefinido, aquele cujo interruptor
**Default** está ativado; ative o interruptor de outro workspace para que passe a ser esse o
predefinido. O nome de um workspace abre a respetiva página, com os aliases e o histórico do
estado. A mesma caixa de diálogo edita um workspace quando a abre com o botão do lápis.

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
exemplo dois workspaces partilhados chamados `default`.

Enquanto não escrever um nome, o campo acompanha **Workspace name**. Para um workspace que
pertence a um modelo, o nome predefinido é `TEMPLATE - NAME`, o nome do modelo seguido do nome do
workspace; para um workspace partilhado e para um criado na página Inventário, é apenas o nome do
workspace. Um nome que escreveu mantém-se tal como o escreveu quando o workspace muda de nome ou
é partilhado. Deixe o campo vazio para voltar a ter o nome predefinido. Se o nome começar pelo
nome do modelo, a lista nesse modelo mostra-o sem essa parte.

## SSH key for private modules {#tfWorkspace-sshKeyId}

A chave que `init` utiliza para transferir módulos de repositórios Git privados por SSH. O campo
é obrigatório nesta caixa de diálogo. A lista oferece as chaves do tipo **Chave SSH**,
**Login com senha** e **Nenhum** do Armazenamento de Chaves.

Só uma **Chave SSH** tem efeito: o Semaphore carrega-a num agente SSH durante `init`, e o Git
utiliza-a para origens de módulos como `git::ssh://git@example.com/modules/vpc.git`. Uma chave do
tipo **Login com senha** não transmite credenciais ao Git. Escolha **Nenhum** quando os módulos
não precisam de chave.

## Shared {#tfWorkspace-shared}

Partilha o workspace. Um workspace partilhado não pertence a nenhum modelo, e vários modelos do
projeto criados para a mesma aplicação, Terraform ou OpenTofu, podem ser-lhe associados ao mesmo
tempo: com **Attach existing workspace** num modelo, com o botão de associar na página
Inventário, ou escolhendo o workspace no formulário de um modelo.
As tarefas desses modelos são então executadas num só workspace e, com o backend HTTP
do Semaphore, leem e escrevem um só estado. Um workspace que partilha num modelo continua
associado a esse modelo.

A partilha não pode ser anulada: a caixa fica assinalada e um workspace partilhado nunca mais pode
pertencer a um só modelo. **Detach** desassocia-o apenas deste modelo; os outros modelos
mantêm-no. Um modelo não pode eliminar um workspace partilhado: elimine-o na página Inventário. O
Semaphore não bloqueia o estado, por isso não execute ao mesmo tempo tarefas de dois modelos num
mesmo workspace partilhado.

Deixe a caixa por assinalar para um workspace de um só modelo. **Detach** não partilha um
workspace desses: ele passa para a página Inventário, de onde o pode associar a outro modelo.
