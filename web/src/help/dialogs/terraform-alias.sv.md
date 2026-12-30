---
form: src/components/TerraformAliasForm.vue
---

# Redigera nyckel

Ett alias är en adress till den HTTP-backend som Semaphore tillhandahåller för den här arbetsytan:
Terraform eller OpenTofu som pekas mot den läser, skriver, låser och låser upp arbetsytans
tillstånd i Semaphore. Semaphore skapar adressen när du skapar aliaset; i den här dialogrutan
väljer du bara vilken nyckel som skyddar den. Alias är en funktion i Semaphore PRO.

## Auth key {#tfAlias-authKeyId}

Nyckeln som skyddar aliaset. Listan erbjuder bara nycklar av typen **Inloggning med lösenord**
från projektets nyckelarkiv; skapa en där först om listan är tom.

En klient som anropar aliaset skickar användarnamnet och lösenordet från den här nyckeln. Efter
att du har sparat kopierar du adressen från aliaslistan och lägger in den i `http`-backend i din
konfiguration tillsammans med nyckelns användarnamn och lösenord:

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
    username       = "LOGIN"
    password       = "PASSWORD"
  }
}
```

Adressen svarar på standardmetoderna för `http`-backend, så en enda adress hanterar tillståndet,
låsningen och upplåsningen. Om du väljer en annan nyckel för ett befintligt alias behålls dess
adress: klienter behöver då den nya nyckelns användarnamn och lösenord.
