---
form: src/views/Tokens.vue
---

# Nuovo token

Un token consente a uno script, a un servizio o a un agente IA di lavorare in Semaphore a tuo nome,
con gli stessi diritti del tuo account. Ne esistono due tipi, da scegliere nel campo **Tipo**: un
token API per script e servizi che chiamano l'API REST di Semaphore, e un token MCP per un client
MCP — un agente IA — che si collega al server MCP integrato all'indirizzo `/api/mcp/project` o
`/api/mcp/admin`. Invia il token nell'intestazione `Authorization` di una richiesta: `Bearer` e il
token.

Il token completo viene mostrato una sola volta, subito dopo la sua creazione: copialo in quel
momento. In seguito l'elenco dei token ne mostra solo i primi caratteri.

## Tipo {#token-type}

**API** — un token per script e servizi che chiamano l'API REST di Semaphore. **MCP** — un token
per un client MCP, cioè un agente IA che si collega al server MCP integrato; anche l'API REST lo
accetta. Entrambi agiscono con i diritti del tuo account.

Un client MCP ha bisogno di un token MCP: gli endpoint MCP rifiutano un token API.

Il tipo **MCP** si può scegliere quando un amministratore ha attivato il server MCP e hai un posto
PRO o una licenza Enterprise. Fino ad allora non si può scegliere: il suggerimento sotto il campo
ne indica il motivo.

## Nome token {#token-name}

Opzionale. Un nome che distingue il token nell'elenco dei token, ad esempio il nome dello script che
lo usa. Non fa parte del token e non cambia ciò che il token può fare.

## Scadenza {#token-expires}

Quando il token smette di funzionare. Scegli un periodo a partire da adesso, **Nessuna scadenza**
per un token che funziona finché non viene eliminato, oppure **Data personalizzata** per scegliere
tu stesso il momento.

Un token che non scade mai funziona finché non lo elimini dall'elenco. Preferisci un periodo per un
token dato a uno script o a un altro servizio.

## Data di scadenza {#token-expiresAt}

Compare quando nel campo **Scadenza** si sceglie **Data personalizzata**.

La data e l'ora in cui il token smette di funzionare, nel fuso orario del tuo browser. Il momento
deve essere nel futuro: il server rifiuta un token che sarebbe già scaduto.
