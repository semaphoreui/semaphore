---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Upravit zdroj NetBox

Zdroj importuje hostitele a skupiny spravovaného inventáře ze zařízení a virtuálních strojů NetBox. NetBox se čte při každém stisknutí Sync a hostitelé a skupiny s ním zůstávají v souladu.

## Název {#inventorySourceForm-name}

Název zdroje, zobrazuje se na jeho kartě a u hostitelů, které přináší. Pole je povinné.

## Adresa NetBox {#inventorySourceNetbox-url}

Adresa NetBox, například `https://netbox.example.com`. Pole je povinné.

## Token {#inventorySourceNetbox-key}

Klíč typu Řetězec z úložiště klíčů. Obsahuje API token NetBox, stačí token jen pro čtení. Pole je povinné.

## Co načítat {#inventorySourceNetbox-include}

Které záznamy číst: zařízení a virtuální stroje, jen zařízení, nebo jen virtuální stroje.

## Filtr {#inventorySourceNetbox-filterAdd}

Podmínky, které vybírají záznamy. Podmínka je parametr a hodnota, do NetBox jdou tak, jak jsou napsané, například `status` = `active`. Lze použít jakýkoli parametr, který NetBox zná, například `has_primary_ip`, `tenant__n` nebo `cf_env`. Opakovaný parametr vezme záznamy s kteroukoli z jeho hodnot, různé parametry zužují výběr společně. Výjimkou je parametr `tag`: při opakování musí záznam mít všechny štítky. Parametr, který NetBox nezná, je chyba. Prázdné znamená všechny záznamy.

## Seskupit podle {#inventorySourceNetbox-groupBy}

Znaky, ze kterých vznikají skupiny: `site`, `role`, `platform`, `tenant`, `tag` a další ze seznamu, nebo cesta k poli, například `custom_fields.environment`. Skupina se jmenuje podle znaku a hodnoty, například `site_dc1`, `role_router` nebo `environment_prod`. Prázdné znamená hostitele bez skupin.

## Ověřovat certifikát {#inventorySourceNetbox-verifyCertificate}

Ověřuje certifikát NetBoxu. Pokud Semaphore certifikátu nedůvěřuje, vložte certifikát jeho certifikační autority do pole níže a ověřování nechte zapnuté. Bez ověřování se někdo v síti může vydávat za NetBox a získat token.

## Certifikát CA {#inventorySourceNetbox-caCert}

Kořenový certifikát certifikační autority, která vydala certifikát NetBoxu, ve formátu PEM. Je potřeba, když mu server Semaphore ještě nedůvěřuje. Prázdné pole znamená systémové certifikáty.

## Adresa připojení {#inventorySourceNetbox-address}

Která adresa hostitele se stane `ansible_host`: primární, nebo out-of-band. Hostitel bez out-of-band adresy dostane primární.

## Název hostitele {#inventorySourceNetbox-hostName}

Jak se hostitel jmenuje. Ve výchozím stavu je to název záznamu. Záznamy se stejným názvem se přeskočí všechny a název je vidět na kartě zdroje. Mezera, čárka, závorka a dvojtečka v názvu se změní na `_`.

## Cesta k poli {#inventorySourceNetbox-hostNameField}

Cesta k poli záznamu, ve kterém je název, například `custom_fields.fqdn`. Záznam s prázdným polem dostane název záznamu. Pole je povinné.

## Zapisovat platformu do ansible_network_os {#inventorySourceNetbox-networkOs}

Zapíše do `ansible_network_os` krátký název platformy hostitele. Ve výchozím stavu vypnuto.

## Přidat kontext konfigurace {#inventorySourceNetbox-configContext}

Přidá kontext konfigurace hostitele do proměnné `config_context`. Ve výchozím stavu vypnuto.

## Názvy v množném čísle {#inventorySourceNetbox-pluralNames}

Pojmenuje skupiny a proměnné v množném čísle: skupiny `sites_dc1` a `device_roles_router`, proměnné jako seznamy, `sites: [dc1]`. Ve výchozím stavu vypnuto, pak se skupiny jmenují `site_dc1` a `role_router` a proměnné `site: dc1`.

## Názvy skupin bez předpony {#inventorySourceNetbox-rawGroupNames}

Pojmenuje skupinu samotnou hodnotou: `router` místo `role_router`. Skupiny různých znaků se stejným názvem se stanou jednou skupinou. Ve výchozím stavu vypnuto.

## Vlastní proměnné {#inventorySourceNetbox-variableAdd}

Přidá proměnnou s hodnotou pole záznamu. Zadejte název, například `bgp_asn`, a cestu, například `custom_fields.asn`. Hodnotou může být řetězec, číslo, seznam nebo objekt.

## Ověřit připojení {#inventorySourceForm-check}

Přečte NetBox s nastavením na obrazovce a nic neukládá. Ukáže, kolik hostitelů a skupin by synchronizace přinesla, první názvy a co se stane s hostiteli, kteří už v inventáři jsou. Pokud NetBox odmítne, ukáže důvod.

## Synchronizace podle plánu {#inventorySourceForm-syncEnabled}

Zdroj se synchronizuje bez stisku Sync. Vypnutím plán pozastavíte, interval zůstane uložen.

## Interval {#inventorySourceForm-syncInterval}

Počet minut od konce jedné synchronizace do další, od 1 do 525600. Ruční synchronizace spustí interval znovu. Neúspěšná synchronizace se opakuje po uplynutí intervalu.
