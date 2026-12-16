---
form: src/views/Tokens.vue
---

# Novo token

Um token permite que um script, um serviço ou um agente de IA trabalhe no Semaphore em seu nome,
com os mesmos direitos da sua conta. Há dois tipos, escolhidos no campo **Tipo**: um token de API
para scripts e serviços que chamam a API REST do Semaphore, e um token MCP para um cliente MCP —
um agente de IA — que se liga ao servidor MCP integrado em `/api/mcp/project` ou
`/api/mcp/admin`. Envie o token no cabeçalho `Authorization` de um pedido: `Bearer` seguido do
token.

O token completo é mostrado uma única vez, logo depois de ser criado: copie-o nesse momento.
Depois, a lista de tokens mostra apenas os seus primeiros caracteres.

## Tipo {#token-type}

**API** — um token para scripts e serviços que chamam a API REST do Semaphore. **MCP** — um token
para um cliente MCP, ou seja, um agente de IA que se liga ao servidor MCP integrado; a API REST
também o aceita. Ambos atuam com os direitos da sua conta.

Um cliente MCP precisa de um token MCP: os endpoints MCP recusam um token de API.

Pode escolher o tipo **MCP** quando um administrador tiver ativado o servidor MCP e tiver um lugar
PRO ou uma licença Enterprise. Até lá não pode ser escolhido: a dica sob o campo indica o motivo.

## Nome do token {#token-name}

Opcional. Um nome que distingue o token na lista de tokens, por exemplo o nome do script que o
utiliza. Não faz parte do token e não altera o que o token pode fazer.

## Expira {#token-expires}

Quando o token deixa de funcionar. Escolha um período contado a partir de agora, **Nunca** para
um token que funciona até ser eliminado, ou **Outra data** para escolher o momento por si.

Um token que nunca expira funciona até o eliminar da lista. Prefira um período para um token
entregue a um script ou a outro serviço.

## Data de expiração {#token-expiresAt}

Apresentado quando, em **Expira**, está escolhido **Outra data**.

A data e a hora em que o token deixa de funcionar, no fuso horário do seu navegador. O momento
tem de estar no futuro: o servidor recusa um token que já estaria expirado.
