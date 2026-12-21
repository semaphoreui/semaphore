---
form: src/views/Tokens.vue
---

# Ny token

En token låter ett skript, en tjänst eller en AI-agent arbeta i Semaphore som dig, med samma
behörigheter som ditt konto. Det finns två typer som väljs i **Typ**: en API-token för skript och
tjänster som anropar REST-API:et i Semaphore, samt en MCP-token för en MCP-klient — en AI-agent —
som ansluter till den inbyggda MCP-servern på `/api/mcp/project` eller `/api/mcp/admin`. Skicka
token i huvudet `Authorization` i begäran: `Bearer` följt av token.

Hela token visas bara en gång direkt när den har skapats: kopiera den då. Senare visar listan över
tokens bara de första tecknen.

## Typ {#token-type}

**API** — en token för skript och tjänster som anropar REST-API:et i Semaphore. **MCP** — en token
för en MCP-klient, en AI-agent som ansluter till den inbyggda MCP-servern; REST-API:et accepterar
den också. Båda agerar med ditt kontos behörigheter.

En MCP-klient kräver en MCP-token: MCP-slutpunkterna avvisar en API-token.

**MCP** kan väljas när en administratör har slagit på MCP-servern och du har en PRO-användarplats
eller Enterprise-licens. Fram till dess går det inte att välja: hjälptexten under fältet förklarar
varför.

## Tokennamn {#token-name}

Valfritt. Ett namn som gör det lätt att skilja token från andra i listan, till exempel namnet på
skriptet som använder den. Det är inte en del av token och påverkar inte vad token får göra.

## Går ut {#token-expires}

När token slutar fungera. Välj en tidsperiod räknad från nu, **Aldrig** för en token som fungerar
tills den tas bort, eller **Anpassat** för att själv välja tidpunkt.

En token som aldrig går ut fungerar tills du tar bort den från listan. Föredra en tidsbegränsning
för en token som ges till ett skript eller en annan tjänst.

## Utgångsdatum {#token-expiresAt}

Visas när **Går ut** är **Anpassat**.

Datum och tid då token slutar fungera, i din webbläsares tidszon. Tidpunkten måste ligga i
framtiden: servern avvisar en token som redan skulle ha gått ut.
