---
form: src/components/TemplateVaults.vue
---

# Valv

Ett valv ger Ansible lösenordet till filer och variabler som är krypterade med Ansible Vault i
playbookens kodarkiv. Varje valv i mallen blir en `--vault-id`-flagga till `ansible-playbook`.
Valvet sparas tillsammans med mallen när du sparar malldialogen.

## Valv-ID {#templateVaultDialog-name}

Valfritt. Det valv-ID som lösenordet gäller för, alltså etiketten som innehållet krypterades med
(`ansible-vault encrypt --vault-id prod@prompt`). Lämna fältet tomt för valv-ID:t `default`.

ID:t sparas med gemener. Varje valv i mallen måste ha ett eget ID och endast ett får vara tomt.

## Typ {#templateVaultDialog-type}

Varifrån lösenordet hämtas:

- **Lösenord**: en nyckel från nyckelarkivet. Semaphore matar in lösenordet när Ansible frågar
  efter det, så det skrivs aldrig till en fil.
- **Klientskript**: ett klientskript för valvlösenord som skriver ut lösenordet; Ansible kör det.

## Valvlösenord {#templateVaultDialog-vaultKeyId}

Visas när typen är **Lösenord**.

Nyckeln som innehåller valvlösenordet. Endast nycklar av typen **Inloggning med lösenord** visas;
Semaphore använder lösenordet och ignorerar användarnamnet. Fältet är obligatoriskt.

## Skriptsökväg {#templateVaultDialog-script}

Visas när typen är **Klientskript**.

Sökvägen till skriptet, till exempel `scripts/vault-pass-client.py`. En relativ sökväg utgår från
katalogen som Ansible körs i: kodarkivets rot, eller mallens arbetskatalog om en sådan är angiven.
Fältet är obligatoriskt.

Filnamnet måste sluta på `-client`, med eller utan filändelse: endast då kör Ansible filen som ett
klientskript och skickar valv-ID:t via `--vault-id`. Skriptet körs på maskinen som kör uppgiften,
som den användare som Semaphore körs som.
