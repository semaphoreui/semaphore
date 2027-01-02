---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ambiente de execução

Uma imagem de contentor com as ferramentas de que as tarefas precisam, com um nome. Um modelo
escolhe um ambiente ou usa o predefinido do projeto. Os modelos Claude e Codex não usam o
predefinido. As tarefas só são executadas em contentores em executores com Docker ou Kubernetes.

## Nome {#executionEnvironment-name}

O nome do ambiente na lista, único no projeto. O campo é obrigatório.

## Descrição {#executionEnvironment-description}

Para que serve o ambiente; aparece na lista por baixo do nome.

## Image {#executionEnvironment-image}

A imagem a partir da qual o contentor da tarefa é iniciado, por exemplo
`quay.io/ansible/awx-ee:24.6.1`. O campo é obrigatório.

Sem etiqueta nem digest a imagem é `latest`, que pode mudar entre duas tarefas; indique uma versão.
Uma alteração só se aplica a novas tarefas: uma tarefa mantém a imagem com que foi criada.

## Pull policy {#executionEnvironment-pullPolicy}

Quando o executor obtém a imagem: **Always** antes de cada tarefa, **If not present** no executor,
ou **Never**. **As set on the runner** deixa a escolha à configuração do executor. No Docker,
`always` ou `never` nessa configuração prevalece sobre este campo.

A cópia de uma imagem privada já existente num executor partilhado pode ser usada por outros
projetos, seja qual for a escolha feita aqui. Para o impedir no Docker, defina a política `always`
na configuração do executor.

## Registry credential {#executionEnvironment-registryKeyId}

Uma chave deste projeto com utilizador e palavra-passe com que o executor entra no registo. Deixe o
campo vazio para uma imagem pública.

Quando a imagem muda de registo, a chave é limpa, para que a palavra-passe não chegue a outro
anfitrião.
