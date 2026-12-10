---
form: src/views/Tokens.vue
---

# Nowy token

Token pozwala skryptowi, usłudze lub agentowi AI pracować w Semaphore w twoim imieniu, z takimi
samymi uprawnieniami jak twoje konto. Są dwa rodzaje, wybierane w polu **Typ**: token API dla
skryptów i usług, które wywołują REST API Semaphore, oraz token MCP dla klienta MCP — agenta AI —
który łączy się z wbudowanym serwerem MCP pod adresem `/api/mcp/project` lub `/api/mcp/admin`.
Wyślij token w nagłówku `Authorization` żądania: `Bearer` i token.

Pełny token jest wyświetlany raz, zaraz po utworzeniu: skopiuj go wtedy. Później lista tokenów
pokazuje tylko jego pierwsze znaki.

## Typ {#token-type}

**API** — token dla skryptów i usług, które wywołują REST API Semaphore. **MCP** — token dla
klienta MCP, czyli agenta AI, który łączy się z wbudowanym serwerem MCP; REST API również go
przyjmuje. Oba działają z uprawnieniami twojego konta.

Klient MCP potrzebuje tokenu MCP: punkty końcowe MCP odrzucają token API.

Typ **MCP** można wybrać, gdy administrator włączył serwer MCP, a ty masz miejsce PRO lub licencję
Enterprise. Do tego czasu nie można go wybrać: podpowiedź pod polem wyjaśnia dlaczego.

## Nazwa tokenu {#token-name}

Opcjonalne. Nazwa, która odróżnia token na liście tokenów, na przykład nazwa skryptu, który go
używa. Nie jest częścią tokenu i nie zmienia tego, co token może robić.

## Ważność {#token-expires}

Kiedy token przestaje działać. Wybierz okres liczony od teraz, **Bezterminowo** dla tokenu, który
działa aż do usunięcia, lub **Własna data**, aby samodzielnie wskazać moment.

Token, który nigdy nie wygasa, działa, dopóki nie usuniesz go z listy. Dla tokenu przekazywanego
skryptowi lub innej usłudze lepiej wybrać okres.

## Data wygaśnięcia {#token-expiresAt}

Wyświetlane, gdy w polu **Ważność** wybrano **Własna data**.

Data i godzina, o której token przestaje działać, w strefie czasowej twojej przeglądarki. Moment
musi leżeć w przyszłości: serwer odrzuca token, który byłby już wygasły.
