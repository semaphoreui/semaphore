---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ambiente de execução

Uma imagem de contêiner com as ferramentas de que as tarefas precisam, com um nome. Um modelo
escolhe um ambiente ou usa o padrão do projeto ou do sistema. As tarefas só rodam em contêineres em
executores com Docker ou Kubernetes.

## Nome {#executionEnvironment-name}

O nome do ambiente na lista, único no projeto. O campo é obrigatório.

## Descrição {#executionEnvironment-description}

Para que serve o ambiente; aparece na lista abaixo do nome.

## Image {#executionEnvironment-image}

A imagem a partir da qual o contêiner da tarefa é iniciado, por exemplo
`quay.io/ansible/awx-ee:24.6.1`. O campo é obrigatório.

Sem tag nem digest a imagem é `latest`, que pode mudar entre duas tarefas; informe uma versão. Uma alteração
vale apenas para novas tarefas: uma tarefa mantém a imagem com que foi criada.

## Pull policy {#executionEnvironment-pullPolicy}

Quando o executor baixa a imagem: **Always** antes de cada tarefa, **If not present** no executor,
ou **Never**. **As set on the runner** deixa a escolha para a configuração do executor. Para uma
imagem privada em um executor compartilhado escolha **Always**: caso contrário outro projeto
poderia usar a cópia já existente.

## Registry credential {#executionEnvironment-registryKeyId}

Uma chave deste projeto com login e senha com que o executor entra no registro. Deixe o campo vazio
para uma imagem pública.

Quando a imagem muda de registro, a chave é limpa, para que a senha não vá para outro host. Um
ambiente global não tem chave: configure o acesso ao registro nos executores.
