---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Redigera NetBox-källa

En källa importerar värdar och grupper till en hanterad inventering från enheter och virtuella maskiner i NetBox. NetBox läses varje gång du klickar på Synkronisera, och värdar samt grupper hålls synkroniserade med det.

## Namn {#inventorySourceForm-name}

Källans namn, som visas på dess kort och bredvid de värdar den importerar. Fältet är obligatoriskt.

## NetBox-URL {#inventorySourceNetbox-url}

Adressen till NetBox, till exempel `https://netbox.example.com`. Fältet är obligatoriskt.

## Token {#inventorySourceNetbox-key}

En nyckel av typen Sträng från nyckelarkivet. Den innehåller en API-token för NetBox, en token som bara får läsa räcker. Fältet är obligatoriskt.

## Vad som ska hämtas {#inventorySourceNetbox-include}

Vilka poster som ska läsas: enheter och virtuella maskiner, endast enheter eller endast virtuella maskiner.

## Filter {#inventorySourceNetbox-filterAdd}

Villkor som väljer ut posterna. Ett villkor är en parameter och ett värde som skickas till NetBox som de är skrivna, till exempel `status` = `active`. Alla parametrar som NetBox känner till kan användas, till exempel `has_primary_ip`, `tenant__n` eller `cf_env`. En upprepad parameter tar med poster som matchar något av dess värden, olika parametrar begränsar urvalet tillsammans. Parametern `tag` är ett undantag: när den upprepas måste en post ha alla taggar. En parameter som NetBox inte känner till är ett fel. Tomt innebär alla poster.

## Gruppera efter {#inventorySourceNetbox-groupBy}

Egenskaperna som bildar grupper: `site`, `role`, `platform`, `tenant`, `tag` och de övriga i listan, eller en sökväg till ett fält, till exempel `custom_fields.environment`. En grupp namnges efter egenskapen och värdet, till exempel `site_dc1`, `role_router` eller `environment_prod`. Tomt innebär värdar utan grupper.

## Verifiera certifikatet {#inventorySourceNetbox-verifyCertificate}

Kontrollerar certifikatet för NetBox. När Semaphore inte litar på certifikatet lägger du in utfärdarens certifikat i fältet nedanför och låter kontrollen vara påslagen. Utan kontrollen kan någon i nätverket utge sig för att vara NetBox och få tag på token.

## CA-certifikat {#inventorySourceNetbox-caCert}

Rotcertifikatet för den certifikatutfärdare som utfärdade certifikatet för NetBox, i PEM-format. Det behövs när servern för Semaphore inte redan litar på det. Tomt innebär systemets certifikat.

## Anslutningsadress {#inventorySourceNetbox-address}

Vilken adress hos en värd som blir `ansible_host`: den primära adressen eller out-of-band-adressen. En värd utan out-of-band-adress får den primära.

## Värdnamn {#inventorySourceNetbox-hostName}

Vad en värd heter. Som standard är det postens namn. Poster med samma namn hoppas alla över, och namnet visas på källans kort. Mellanslag, komma, hakparentes och kolon i ett namn blir `_`.

## Fältsökväg {#inventorySourceNetbox-hostNameField}

Sökvägen till det fält i posten som innehåller namnet, till exempel `custom_fields.fqdn`. En post med ett tomt fält får postens namn. Fältet är obligatoriskt.

## Skriv plattformen till ansible_network_os {#inventorySourceNetbox-networkOs}

Sätter `ansible_network_os` till det korta namnet på värdens plattform. Avstängt som standard.

## Lägg till config context {#inventorySourceNetbox-configContext}

Lägger till värdens config context som variabeln `config_context`. Avstängt som standard.

## Namn i plural {#inventorySourceNetbox-pluralNames}

Namnger grupper och variabler i plural: grupperna `sites_dc1` och `device_roles_router`, variabler som listor, `sites: [dc1]`. Avstängt som standard, då heter grupperna `site_dc1` och `role_router`, och variablerna är `site: dc1`.

## Gruppnamn utan prefix {#inventorySourceNetbox-rawGroupNames}

Namnger en grupp enbart efter värdet: `router` i stället för `role_router`. Grupper från olika egenskaper som får samma namn blir en grupp. Avstängt som standard.

## Egna variabler {#inventorySourceNetbox-variableAdd}

Lägger till en variabel med värdet från ett fält i posten. Ange namnet, till exempel `bgp_asn`, och sökvägen, till exempel `custom_fields.asn`. Värdet kan vara en sträng, ett tal, en lista eller ett objekt.

## Kontrollera anslutning {#inventorySourceForm-check}

Läser NetBox med inställningarna på skärmen utan att spara något. Visar hur många värdar och grupper en synkronisering skulle ge, de första namnen och vad som skulle hända med värdar som redan finns i inventeringen. Om NetBox nekar anslutningen visas orsaken.

## Synkronisera enligt schema {#inventorySourceForm-syncEnabled}

Synkroniserar källan automatiskt utan att du klickar på Synkronisera. Slå av det för att pausa schemat, intervallet behålls.

## Intervall {#inventorySourceForm-syncInterval}

Antal minuter mellan slutet av en synkronisering och nästa, från 1 till 525 600. En manuell synkronisering startar om intervallet. En misslyckad synkronisering provas igen efter intervallet.
