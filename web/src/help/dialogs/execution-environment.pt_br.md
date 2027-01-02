---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ambiente de execução

Uma imagem de contêiner com as ferramentas de que as tarefas precisam, com um nome. Um modelo
escolhe um ambiente ou usa o padrão do projeto. Os modelos Claude e Codex não usam o padrão. As
tarefas só rodam em contêineres em executores com Docker ou Kubernetes.

## Nome {#executionEnvironment-name}

O nome do ambiente na lista, único no projeto. O campo é obrigatório.

## Descrição {#executionEnvironment-description}

Para que serve o ambiente; aparece na lista abaixo do nome.

## Image {#executionEnvironment-image}

A imagem a partir da qual o contêiner da tarefa é iniciado, por exemplo
`quay.io/ansible/awx-ee:24.6.1`. O campo é obrigatório.

Sem tag nem digest a imagem é `latest`, que pode mudar entre duas tarefas; informe uma versão. Uma
alteração vale apenas para novas tarefas: uma tarefa mantém a imagem com que foi criada.

## Pull policy {#executionEnvironment-pullPolicy}

Quando o executor baixa a imagem: **Always** antes de cada tarefa, **If not present** no executor,
ou **Never**. **As set on the runner** deixa a escolha para a configuração do executor. No Docker,
`always` ou `never` nessa configuração prevalece sobre este campo.

A cópia de uma imagem privada já existente em um executor compartilhado pode ser usada por outros
projetos, seja qual for a escolha feita aqui. Para impedir isso no Docker, defina a política
`always` na configuração do executor.

## Registry credential {#executionEnvironment-registryKeyId}

Uma chave deste projeto com login e senha com que o executor entra no registro. Deixe o campo vazio
para uma imagem pública.

Quando a imagem muda de registro, a chave é limpa, para que a senha não vá para outro host.
