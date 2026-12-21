---
form: src/views/Tokens.vue
---

# New Token

A token lets a script, a service or an AI agent work in Semaphore as you, with the same rights as
your account. There are two kinds, chosen in **Type**: an API token for scripts and services that
call the Semaphore REST API, and an MCP token for an MCP client — an AI agent — that connects to
the built-in MCP server at `/api/mcp/project` or `/api/mcp/admin`. Send the token in the
`Authorization` header of a request: `Bearer` and the token.

The full token is shown once, right after it is created: copy it then. Later the list of tokens
shows only its first characters.

## Type {#token-type}

**API** — a token for scripts and services that call the Semaphore REST API. **MCP** — a token for
an MCP client, an AI agent that connects to the built-in MCP server; the REST API accepts it as
well. Both act with the rights of your account.

An MCP client needs an MCP token: the MCP endpoints refuse an API token.

**MCP** can be chosen when an administrator has switched the MCP server on and you have a PRO seat
or an Enterprise license. Until then it cannot be chosen: the hint under the field says why.

## Token Name {#token-name}

Optional. A name that tells the token apart in the list of tokens, for example the name of the
script that uses it. It is not a part of the token and does not change what the token may do.

## Expires {#token-expires}

When the token stops working. Choose a period counted from now, **Never** for a token that works
until it is deleted, or **Custom** to pick the moment yourself.

A token that never expires works until you delete it from the list. Prefer a period for a token
given to a script or to another service.

## Expiration date {#token-expiresAt}

Shown when **Expires** is **Custom**.

The date and time the token stops working, in the time zone of your browser. The moment must be
in the future: the server refuses a token that would be expired already.
