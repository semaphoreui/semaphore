---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceGitFields.vue
---

# Redigera källa

En källa importerar värdar och grupper till en hanterad inventering från en fil i ett
Git-kodarkiv. Filen läses varje gång du klickar på Synkronisera, och de värdar och grupper som den
beskriver hålls synkroniserade med den. Servern behöver Ansible och åtkomst till kodarkivet.

## Namn {#inventorySourceForm-name}

Källans namn, som visas på dess kort och bredvid de värdar den importerar. Fältet är obligatoriskt.

## Kodarkiv {#inventorySourceForm-repository}

Projektets kodarkiv som filen läses från. Fältet är obligatoriskt. Kodarkivets gren används.

## Sökväg {#inventorySourceForm-path}

Sökvägen till en inventeringsfil i kodarkivet, till exempel `inventory/prod.yml`, eller till en
katalog med inventeringsfiler. Fältet är obligatoriskt.

Filer läses som statisk YAML eller INI; skript och konfigurationsfiler för plugins avvisas. I en
katalog måste varje fil som Ansible inte hoppar över vara en giltig inventering, annars misslyckas
synkroniseringen och ingenting ändras. Ansible hoppar över vissa filändelser i en katalog, som
`.cfg`, `.md` och `.txt`. Ett kodarkiv med en länk som pekar utanför kodarkivet avvisas.

## Synkronisera enligt schema {#inventorySourceForm-syncEnabled}

Synkroniserar källan automatiskt utan att du klickar på Synkronisera. Slå av det för att pausa
schemat; intervallet behålls.

## Intervall {#inventorySourceForm-syncInterval}

Antal minuter mellan slutet av en synkronisering och nästa, från 1 till 525 600. En manuell
synkronisering startar om intervallet. En misslyckad synkronisering provas igen efter intervallet.
