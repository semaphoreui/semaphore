---
form: src/views/Tokens.vue
---

# Nový token

Token umožňuje skriptu, službě nebo AI agentovi pracovat v Semaphore vaším jménem, se stejnými
oprávněními, jaká má váš účet. Existují dva druhy, které se volí v poli **Typ**: API token pro
skripty a služby, které volají REST API Semaphore, a MCP token pro MCP klienta (AI agenta), který
se připojuje k vestavěnému MCP serveru na adrese `/api/mcp/project` nebo `/api/mcp/admin`. Pošlete
token v hlavičce `Authorization` požadavku: `Bearer` a token.

Celý token se zobrazí jen jednou, hned po vytvoření: tehdy si ho zkopírujte. Později seznam tokenů
ukazuje jen jeho první znaky.

## Typ {#token-type}

**API** — token pro skripty a služby, které volají REST API Semaphore. **MCP** — token pro MCP
klienta, tedy AI agenta, který se připojuje k vestavěnému MCP serveru; REST API ho přijímá také.
Oba jednají s oprávněními vašeho účtu.

MCP klient potřebuje MCP token: adresy MCP API token odmítají.

Typ **MCP** lze zvolit, když administrátor zapnul MCP server a vy máte místo PRO nebo licenci
Enterprise. Do té doby ho zvolit nelze: nápověda pod polem uvádí proč.

## Název tokenu {#token-name}

Volitelné. Název, který token odliší v seznamu tokenů, například název skriptu, který ho používá.
Není součástí tokenu a nemění, co token smí dělat.

## Platnost {#token-expires}

Kdy token přestane fungovat. Zvolte období počítané od této chvíle, **Bez omezení** pro token,
který funguje, dokud ho neodstraníte, nebo **Vlastní datum**, chcete-li okamžik zvolit sami.

Token, jehož platnost nikdy nevyprší, funguje, dokud ho neodstraníte ze seznamu. Pro token předaný
skriptu nebo jiné službě dejte přednost období.

## Platnost do {#token-expiresAt}

Zobrazí se, když je v poli **Platnost** zvoleno **Vlastní datum**.

Datum a čas, kdy token přestane fungovat, v časovém pásmu vašeho prohlížeče. Okamžik musí být
v budoucnosti: server odmítne token, jehož platnost by už vypršela.
