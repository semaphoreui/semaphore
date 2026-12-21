---
form: src/views/Tokens.vue
---

# Nuevo token

Un token permite que un script, un servicio o un agente de IA trabaje en Semaphore en su nombre,
con los mismos derechos que su cuenta. Hay dos clases, que se eligen en el campo **Tipo**: un token
de API para scripts y servicios que llaman a la API REST de Semaphore, y un token MCP para un
cliente MCP —un agente de IA— que se conecta al servidor MCP integrado en `/api/mcp/project` o
`/api/mcp/admin`. Envíe el token en el encabezado `Authorization` de una solicitud: `Bearer` y el
token.

El token completo se muestra una sola vez, justo después de crearlo: cópielo en ese momento. Más
tarde la lista de tokens solo muestra sus primeros caracteres.

## Tipo {#token-type}

**API** — un token para scripts y servicios que llaman a la API REST de Semaphore. **MCP** — un
token para un cliente MCP, es decir, un agente de IA que se conecta al servidor MCP integrado; la
API REST también lo acepta. Ambos actúan con los permisos de su cuenta.

Un cliente MCP necesita un token MCP: los endpoints MCP rechazan un token de API.

Puede elegir el tipo **MCP** cuando un administrador ha activado el servidor MCP y usted tiene una
plaza PRO o una licencia Enterprise. Hasta entonces no se puede elegir: la indicación bajo el campo
explica el motivo.

## Nombre del token {#token-name}

Opcional. Un nombre que distingue el token en la lista de tokens, por ejemplo el nombre del script
que lo usa. No forma parte del token y no cambia lo que el token puede hacer.

## Caducidad {#token-expires}

Cuándo deja de funcionar el token. Elija un periodo contado desde ahora, **Nunca** para un token
que funciona hasta que se elimina, o **Fecha personalizada** para elegir usted mismo el momento.

Un token que nunca caduca funciona hasta que lo elimine de la lista. Prefiera un periodo para un
token que se entrega a un script o a otro servicio.

## Fecha de caducidad {#token-expiresAt}

Se muestra cuando en **Caducidad** se elige **Fecha personalizada**.

La fecha y la hora en que el token deja de funcionar, en la zona horaria de su navegador. El momento
debe estar en el futuro: el servidor rechaza un token que ya estaría caducado.
