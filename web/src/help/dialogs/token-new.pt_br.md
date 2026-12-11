---
form: src/views/Tokens.vue
---

# Novo Token

Um token permite que um script, um serviço ou um agente de IA trabalhe no Semaphore em seu nome,
com os mesmos direitos da sua conta. Há dois tipos, escolhidos no campo **Tipo**: um token de API
para scripts e serviços que chamam a API REST do Semaphore, e um token MCP para um cliente MCP —
um agente de IA — que se conecta ao servidor MCP integrado em `/api/mcp/project` ou
`/api/mcp/admin`. Envie o token no cabeçalho `Authorization` de uma requisição: `Bearer` e o
token.

O token completo é exibido uma única vez, logo depois de ser criado: copie-o nesse momento. Depois,
a lista de tokens mostra apenas os primeiros caracteres dele.

## Tipo {#token-type}

**API** — um token para scripts e serviços que chamam a API REST do Semaphore. **MCP** — um token
para um cliente MCP, ou seja, um agente de IA que se conecta ao servidor MCP integrado; a API REST
também o aceita. Ambos agem com as permissões da sua conta.

Um cliente MCP precisa de um token MCP: os endpoints MCP recusam um token de API.

Você pode escolher o tipo **MCP** quando um administrador tiver ativado o servidor MCP e você tiver
um assento PRO ou uma licença Enterprise. Até lá ele não pode ser escolhido: a dica abaixo do campo
informa o motivo.

## Nome do Token {#token-name}

Opcional. Um nome que diferencia o token na lista de tokens, por exemplo o nome do script que o
usa. Ele não faz parte do token e não altera o que o token pode fazer.

## Expiração {#token-expires}

Quando o token deixa de funcionar. Escolha um período contado a partir de agora, **Sem expiração**
para um token que funciona até ser excluído, ou **Personalizada** para escolher você mesmo o
momento.

Um token que nunca expira funciona até você excluí-lo da lista. Prefira um período para um token
entregue a um script ou a outro serviço.

## Data de expiração {#token-expiresAt}

Exibido quando o campo **Expiração** está definido como **Personalizada**.

A data e a hora em que o token deixa de funcionar, no fuso horário do seu navegador. O momento
precisa estar no futuro: o servidor recusa um token que já estaria expirado.
