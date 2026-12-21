---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# NetBox-bron bewerken

Een bron importeert de hosts en groepen van een beheerde inventaris uit de apparaten en virtuele machines van NetBox. NetBox wordt gelezen telkens wanneer op Sync wordt gedrukt, en de hosts en groepen blijven gelijk aan NetBox.

## Naam {#inventorySourceForm-name}

De naam van de bron, getoond op de kaart en naast de hosts die de bron aanlevert. Het veld is verplicht.

## NetBox-adres {#inventorySourceNetbox-url}

Het adres van NetBox, bijvoorbeeld `https://netbox.example.com`. Het veld is verplicht.

## Token {#inventorySourceNetbox-key}

Een sleutel van het type Tekenreeks uit de sleutelopslag. Hij bevat een API-token van NetBox, een token met alleen leesrechten is genoeg. Het veld is verplicht.

## Wat op te halen {#inventorySourceNetbox-include}

Welke records worden gelezen: apparaten en virtuele machines, alleen apparaten of alleen virtuele machines.

## Filter {#inventorySourceNetbox-filterAdd}

Voorwaarden die de records kiezen. Een voorwaarde is een parameter en een waarde, ze gaan zoals geschreven naar NetBox, bijvoorbeeld `status` = `active`. Elke parameter die NetBox kent kan, zoals `has_primary_ip`, `tenant__n` of `cf_env`. Een herhaalde parameter neemt records met een van zijn waarden, verschillende parameters beperken de keuze samen. De parameter `tag` is een uitzondering: bij herhaling moet een record alle tags hebben. Een parameter die NetBox niet kent is een fout. Leeg betekent alle records.

## Groeperen op {#inventorySourceNetbox-groupBy}

De kenmerken die groepen maken: `site`, `role`, `platform`, `tenant`, `tag` en de andere uit de lijst, of een pad naar een veld, bijvoorbeeld `custom_fields.environment`. Een groep heet naar het kenmerk en de waarde, bijvoorbeeld `site_dc1`, `role_router` of `environment_prod`. Leeg betekent hosts zonder groepen.

## Certificaat controleren {#inventorySourceNetbox-verifyCertificate}

Controleert het certificaat van NetBox. Als Semaphore het certificaat niet vertrouwt, plak dan het certificaat van de certificeringsinstantie in het veld hieronder en laat de controle aan staan. Zonder de controle kan iemand op het netwerk zich voordoen als NetBox en het token krijgen.

## CA-certificaat {#inventorySourceNetbox-caCert}

Het basiscertificaat van de certificeringsinstantie die het certificaat van NetBox heeft uitgegeven, in PEM-vorm. Het is nodig als de Semaphore-server het nog niet vertrouwt. Leeg betekent de systeemcertificaten.

## Verbindingsadres {#inventorySourceNetbox-address}

Welk adres van een host `ansible_host` wordt: het primaire adres of het out-of-band-adres. Een host zonder out-of-band-adres krijgt het primaire.

## Hostnaam {#inventorySourceNetbox-hostName}

Hoe een host heet. Standaard is dat de naam van het record. Records met dezelfde naam worden allemaal overgeslagen en de naam staat op de kaart van de bron. Een spatie, komma, haakje en dubbele punt in een naam worden `_`.

## Veldpad {#inventorySourceNetbox-hostNameField}

Het pad naar het veld van het record dat de naam bevat, bijvoorbeeld `custom_fields.fqdn`. Een record met een leeg veld krijgt de naam van het record. Het veld is verplicht.

## Platform naar ansible_network_os schrijven {#inventorySourceNetbox-networkOs}

Zet `ansible_network_os` op de korte naam van het platform van de host. Standaard uit.

## Configuratiecontext toevoegen {#inventorySourceNetbox-configContext}

Voegt de configuratiecontext van de host toe als variabele `config_context`. Standaard uit.

## Namen in meervoud {#inventorySourceNetbox-pluralNames}

Noemt groepen en variabelen in het meervoud: groepen `sites_dc1` en `device_roles_router`, variabelen als lijsten, `sites: [dc1]`. Standaard uit, dan heten groepen `site_dc1` en `role_router` en variabelen `site: dc1`.

## Groepsnamen zonder voorvoegsel {#inventorySourceNetbox-rawGroupNames}

Noemt een groep alleen naar de waarde: `router` in plaats van `role_router`. Groepen van verschillende kenmerken met dezelfde naam worden één groep. Standaard uit.

## Eigen variabelen {#inventorySourceNetbox-variableAdd}

Voegt een variabele toe met de waarde van een veld van het record. Geef de naam, bijvoorbeeld `bgp_asn`, en het pad, bijvoorbeeld `custom_fields.asn`. De waarde kan een tekenreeks, getal, lijst of object zijn.

## Verbinding controleren {#inventorySourceForm-check}

Leest NetBox met de instellingen op het scherm en bewaart niets. Het toont hoeveel hosts en groepen een synchronisatie zou opleveren, de eerste namen en wat er gebeurt met de hosts die al in de inventaris staan. Als NetBox weigert, toont het de reden.

## Synchroniseren volgens een schema {#inventorySourceForm-syncEnabled}

De bron wordt gesynchroniseerd zonder op Sync te drukken. Zet de optie uit om het schema te pauzeren, het interval blijft bewaard.

## Interval {#inventorySourceForm-syncInterval}

Minuten tussen het einde van een synchronisatie en de volgende, van 1 tot 525600. Een handmatige synchronisatie start het interval opnieuw. Een mislukte synchronisatie wordt na het interval herhaald.
