---
form: src/views/Tokens.vue
---

# Nouveau jeton

Un jeton permet à un script, à un service ou à un agent IA de travailler dans Semaphore en votre
nom, avec les mêmes droits que votre compte. Il en existe deux sortes, à choisir dans le champ
**Type** : un jeton API pour les scripts et les services qui appellent l'API REST de Semaphore, et
un jeton MCP pour un client MCP — un agent IA — qui se connecte au serveur MCP intégré à l'adresse
`/api/mcp/project` ou `/api/mcp/admin`. Envoyez le jeton dans l'en-tête `Authorization` d'une
requête : `Bearer` suivi du jeton.

Le jeton complet n'est affiché qu'une fois, juste après sa création : copiez-le à ce moment-là.
Ensuite, la liste des jetons n'en montre que les premiers caractères.

## Type {#token-type}

**API** — un jeton pour les scripts et les services qui appellent l'API REST de Semaphore.
**MCP** — un jeton pour un client MCP, c'est-à-dire un agent IA qui se connecte au serveur MCP
intégré ; l'API REST l'accepte aussi. Les deux agissent avec les droits de votre compte.

Un client MCP a besoin d'un jeton MCP : les points de terminaison MCP refusent un jeton API.

Le type **MCP** peut être choisi lorsqu'un administrateur a activé le serveur MCP et que vous avez
une place PRO ou une licence Enterprise. D'ici là, il ne peut pas être choisi : l'indication sous
le champ en donne la raison.

## Nom du jeton {#token-name}

Optionnel. Un nom qui distingue le jeton dans la liste des jetons, par exemple le nom du script qui
l'utilise. Il ne fait pas partie du jeton et ne change pas ce que le jeton peut faire.

## Expiration {#token-expires}

Le moment où le jeton cesse de fonctionner. Choisissez une durée comptée à partir de maintenant,
**Jamais** pour un jeton qui fonctionne jusqu'à sa suppression, ou **Date personnalisée** pour
choisir vous-même le moment.

Un jeton qui n'expire jamais fonctionne jusqu'à ce que vous le supprimiez de la liste. Préférez une
durée pour un jeton confié à un script ou à un autre service.

## Date d'expiration {#token-expiresAt}

Affiché lorsque **Date personnalisée** est choisi dans **Expiration**.

La date et l'heure auxquelles le jeton cesse de fonctionner, dans le fuseau horaire de votre
navigateur. Le moment doit être dans le futur : le serveur refuse un jeton qui serait déjà expiré.
