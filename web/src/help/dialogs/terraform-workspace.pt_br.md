---
form: src/components/TerraformInventoryForm.vue
---

# Novo Terraform Workspace

Um workspace é o inventário de um modelo de Terraform, OpenTofu ou Terragrunt: ele indica o
workspace que uma tarefa seleciona depois do `init` e a chave com que o `init` baixa módulos
privados. Um workspace que você cria em um modelo pertence a esse modelo e é listado acima do
estado dele; um que você cria na página Inventário não pertence a nenhum modelo até que você o
anexe a um. Um workspace compartilhado também não pertence a nenhum modelo, mas vários modelos
podem ser anexados a ele ao mesmo tempo.
As tarefas de um modelo são executadas no workspace padrão dele, o marcado com um visto;
**Make default** o altera. A mesma caixa de diálogo edita um workspace quando você a abre com o
botão de lápis.

## Workspace name {#tfWorkspace-inventory}

O nome do workspace do Terraform, por exemplo `production`. O campo é obrigatório.

Antes de um plan, o Semaphore executa `workspace select -or-create=true` com este nome, então o
workspace é criado quando ainda não existe. Quando `workspace list` falha, por exemplo porque o
backend não oferece suporte a workspaces, o Semaphore pula a seleção.

O Semaphore armazena um workspace que pertence a um modelo como `TEMPLATE - NAME`, o nome do
modelo e este nome. Um workspace compartilhado e um criado na página Inventário são armazenados
apenas com este nome. O nome armazenado é o que você vê na página Inventário e quando anexa o
workspace a um modelo. Renomear um workspace não o renomeia no Terraform: a próxima tarefa
seleciona, ou cria, um workspace com o novo nome.

## SSH key for private modules {#tfWorkspace-sshKeyId}

A chave que o `init` usa para baixar módulos de repositórios Git privados por SSH. O campo é
obrigatório nesta caixa de diálogo. A lista oferece as chaves dos tipos **Chave SSH**, **Login com
senha** e **Nenhum** do Armazenamento de Chaves.

Apenas uma **Chave SSH** tem efeito: o Semaphore a carrega em um agente SSH durante o `init`, e o
Git a usa para fontes de módulos como `git::ssh://git@example.com/modules/vpc.git`. Uma chave do
tipo **Login com senha** não passa credenciais ao Git. Escolha **Nenhum** quando os módulos não
precisam de chave.

## Shared {#tfWorkspace-shared}

Compartilha o workspace. Um workspace compartilhado não pertence a nenhum modelo, e vários modelos
do projeto criados para o mesmo aplicativo, Terraform ou OpenTofu, podem ser anexados a ele ao
mesmo tempo: com **Attach existing workspace** em um modelo, ou com o botão de anexar na página
Inventário. As tarefas desses modelos são então executadas em um único workspace e, com o backend
HTTP do Semaphore, leem e gravam um único estado. Um workspace que você compartilha em um modelo
continua anexado a esse modelo.

O compartilhamento não pode ser desfeito: a caixa permanece marcada, e um workspace compartilhado
nunca mais pode pertencer a um único modelo. **Detach** o desanexa apenas deste modelo; os outros
modelos o mantêm. Um modelo não pode excluir um workspace compartilhado: exclua-o na página
Inventário. O Semaphore não bloqueia o estado, portanto não execute ao mesmo tempo tarefas de dois
modelos em um mesmo workspace compartilhado.

Deixe a caixa desmarcada para um workspace de um único modelo. **Detach** não compartilha um
workspace assim: ele vai para a página Inventário, de onde você pode anexá-lo a outro modelo.
