---
form: src/components/RepositoryForm.vue
---

# Redigera kodarkiv

Ett kodarkiv är platsen där en uppgiftsmalls playbooks, Terraform-kod eller skript finns: ett
Git-kodarkiv eller en katalog på maskinen som kör uppgifterna. Före varje uppgift klonar
Semaphore Git-kodarkivet, eller uppdaterar kopian det klonat tidigare, checkar ut grenen och kör
uppgiften i den kopian.

## Namn {#repository-name}

Namnet som kodarkivet visas under på sidan Kodarkiv samt i kodarkivsväljaren för en uppgiftsmall
och en inventering. Fältet är obligatoriskt.

## URL eller sökväg {#repository-gitUrl}

Var koden finns. Fältet är obligatoriskt. Brickorna under fältet visar vilken typ av adress du har
skrivit in, och ett klick på en bricka skriver om adressen till den typen.

- **ssh**: `git@github.com:org/repo.git` eller `ssh://git@github.com/org/repo.git`. Git loggar in
  med användaren i adressen och den **SSH-nyckel** som valts i **Åtkomstnyckel**.
- **https** och **http**: `https://github.com/org/repo.git`. Ett privat kodarkiv kräver en nyckel
  av typen **Inloggning med lösenord**; ett publikt kräver **Ingen**. Undvik `http`: användarnamn
  och lösenord skickas då okrypterade.
- **git**: `git://host/org/repo.git`, det skrivskyddade Git-protokollet som saknar inloggning.
- **file**: `file:///srv/git/repo.git`, ett Git-kodarkiv på disken på maskinen som kör uppgiften,
  som klonas på samma sätt som ett fjärrarkiv.
- **abs. sökväg**: en absolut sökväg som `/srv/playbooks` eller `D:\playbooks`. Semaphore klonar
  den inte: uppgiften körs direkt i den katalogen, som måste finnas på maskinen som kör uppgiften
  (servern för Semaphore eller en runner). Grenen används inte för denna typ.

Om du ändrar adressen tas de kopior bort som servern för Semaphore klonat från den gamla adressen.

## Åtkomstnyckel {#repository-sshKeyId}

Nyckeln från nyckelarkivet som Git loggar in i kodarkivet med. Fältet är obligatoriskt. Det
erbjuder nycklar av tre typer, och valet beror på URL:en:

- **SSH-nyckel** för en `ssh`-URL. Semaphore laddar den privata nyckeln i en SSH-agent under
  kloningen eller uppdateringen. Användaren är den som anges i URL:en, som `git` i
  `git@github.com:org/repo.git`.
- **Inloggning med lösenord** för en `https`-URL: användarnamn och lösenord, eller åtkomsttoken
  för Git-servern. Om användarnamnet lämnas tomt skickas lösenordet ensamt som användarnamn, vilket
  vissa servrar förväntar sig för en token. Samma inloggningsuppgifter ges till `ansible-galaxy`
  för roller och samlingar på samma server.
- **Ingen** för ett publikt kodarkiv, en `git`- eller `file`-URL eller en absolut sökväg.

En nyckel som inte matchar URL:en ger inte Git några inloggningsuppgifter, och ett privat kodarkiv
misslyckas då med att klonas.

## Gren / tagg {#repository-gitBranch}

Grenen som Semaphore klonar och håller uppdaterad, till exempel `main`. Fältet är obligatoriskt,
utom för en absolut sökväg där det är låst.

En uppgiftsmall kan ange en egen gren som har företräde framför den här, och en mall kan låta sina
uppgifter välja gren när de startas. En tagg fungerar också, men en tagg kan inte uppdateras med
pull, så Semaphore klonar kodarkivet på nytt före varje uppgift.

När du öppnar fältet ansluter Semaphore-servern till kodarkivet och erbjuder dess grenar och
taggar. Du kan också skriva namnet, till exempel när bara en runner kan nå kodarkivet.

## En gemensam utcheckning för alla mallar {#repository-monorepo}

Avstängt som standard: varje uppgiftsmall får en egen kopia av kodarkivet. Markera kryssrutan för
att klona kodarkivet en gång och dela den kopian mellan alla mallar som använder det, avsett för
kodarkiv som är för stora för att ha en kopia per mall.

Den delade kopian stannar på kodarkivets gren: mallar som använder den kan inte ha en egen gren,
och deras uppgifter kan inte välja en annan gren eller commit. Låst för en absolut sökväg.

## Testa anslutning {#repository-testConnection}

Ansluter till kodarkivet med adressen, grenen eller taggen och nyckeln i formuläret och visar om det
fungerar. Inget sparas eller klonas, och ett misslyckat test hindrar inte att du sparar.

Testet körs på Semaphore-servern. En runner på en annan maskin kan ha annan nätverksåtkomst. Knappen
visas inte för en `file`-URL eller en absolut sökväg, som kanske bara finns på maskinen som kör
uppgiften.
