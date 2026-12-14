---
form: src/views/Tokens.vue
---

# Neues Token

Mit einem Token arbeitet ein Skript, ein Dienst oder ein KI-Agent in Semaphore in Ihrem Namen,
mit denselben Rechten wie Ihr Konto. Es gibt zwei Arten, die Sie im Feld **Typ** wählen: ein
API-Token für Skripte und Dienste, die die REST-API von Semaphore aufrufen, und ein MCP-Token für
einen MCP-Client — einen KI-Agenten —, der sich mit dem integrierten MCP-Server unter
`/api/mcp/project` oder `/api/mcp/admin` verbindet. Senden Sie das Token im Header
`Authorization` einer Anfrage: `Bearer` und das Token.

Das vollständige Token wird einmal angezeigt, direkt nach seiner Erstellung: Kopieren Sie es dann.
Später zeigt die Liste der Tokens nur seine ersten Zeichen.

## Typ {#token-type}

**API** — ein Token für Skripte und Dienste, die die REST-API von Semaphore aufrufen. **MCP** —
ein Token für einen MCP-Client, also einen KI-Agenten, der sich mit dem integrierten MCP-Server
verbindet; die REST-API nimmt es ebenfalls an. Beide handeln mit den Rechten Ihres Kontos.

Ein MCP-Client braucht ein MCP-Token: Die MCP-Endpunkte lehnen ein API-Token ab.

Den Typ **MCP** können Sie wählen, wenn ein Administrator den MCP-Server eingeschaltet hat und Sie
einen PRO-Platz oder eine Enterprise-Lizenz haben. Bis dahin ist er nicht wählbar: Der Grund steht
im Hinweis unter dem Feld.

## Tokenname {#token-name}

Optional. Ein Name, der das Token in der Liste der Tokens unterscheidbar macht, zum Beispiel der
Name des Skripts, das es verwendet. Er ist kein Teil des Tokens und ändert nicht, was das Token
darf.

## Läuft ab {#token-expires}

Wann das Token ungültig wird. Wählen Sie einen Zeitraum ab jetzt, **Nie** für ein Token, das bis
zum Löschen gültig bleibt, oder **Eigenes Datum**, um den Zeitpunkt selbst festzulegen.

Ein Token, das nie abläuft, funktioniert, bis Sie es aus der Liste löschen. Wählen Sie lieber
einen Zeitraum für ein Token, das Sie einem Skript oder einem anderen Dienst geben.

## Ablaufdatum {#token-expiresAt}

Wird angezeigt, wenn unter **Läuft ab** die Option **Eigenes Datum** gewählt ist.

Datum und Uhrzeit, zu denen das Token aufhört zu funktionieren, in der Zeitzone Ihres Browsers.
Der Zeitpunkt muss in der Zukunft liegen: Der Server lehnt ein Token ab, das bereits abgelaufen
wäre.
