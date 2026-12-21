---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Modifica sorgente NetBox

Una sorgente importa gli host e i gruppi di un inventario gestito dai dispositivi e dalle macchine virtuali di NetBox. NetBox viene letto a ogni pressione di Sync, e gli host e i gruppi restano allineati con esso.

## Nome {#inventorySourceForm-name}

Il nome della sorgente, mostrato sulla sua scheda e accanto agli host che porta. Il campo è obbligatorio.

## Indirizzo di NetBox {#inventorySourceNetbox-url}

L'indirizzo di NetBox, ad esempio `https://netbox.example.com`. Il campo è obbligatorio.

## Token {#inventorySourceNetbox-key}

Una chiave di tipo Stringa dell'archivio chiavi. Contiene un token API di NetBox, basta un token di sola lettura. Il campo è obbligatorio.

## Cosa prendere {#inventorySourceNetbox-include}

Quali record leggere: dispositivi e macchine virtuali, solo dispositivi o solo macchine virtuali.

## Filtro {#inventorySourceNetbox-filterAdd}

Condizioni che scelgono i record. Una condizione è un parametro e un valore, inviati a NetBox così come scritti, ad esempio `status` = `active`. Va bene qualsiasi parametro noto a NetBox, come `has_primary_ip`, `tenant__n` o `cf_env`. Un parametro ripetuto prende i record con uno qualsiasi dei suoi valori, parametri diversi restringono la scelta insieme. Il parametro `tag` è un'eccezione: se ripetuto, il record deve avere tutti i tag. Un parametro che NetBox non conosce è un errore. Vuoto significa tutti i record.

## Raggruppa per {#inventorySourceNetbox-groupBy}

Le caratteristiche che creano gruppi: `site`, `role`, `platform`, `tenant`, `tag` e le altre dell'elenco, oppure un percorso a un campo, ad esempio `custom_fields.environment`. Un gruppo si chiama come la caratteristica e il valore, ad esempio `site_dc1`, `role_router` o `environment_prod`. Vuoto significa host senza gruppi.

## Verifica il certificato {#inventorySourceNetbox-verifyCertificate}

Verifica il certificato di NetBox. Se Semaphore non si fida del certificato, incolla il certificato della sua autorità di certificazione nel campo sottostante e lascia la verifica attiva. Senza la verifica, qualcuno in rete può fingersi NetBox e ottenere il token.

## Certificato CA {#inventorySourceNetbox-caCert}

Il certificato radice dell'autorità di certificazione che ha emesso il certificato di NetBox, in formato PEM. Serve quando il server Semaphore non si fida già di essa. Vuoto significa i certificati di sistema.

## Indirizzo di connessione {#inventorySourceNetbox-address}

Quale indirizzo di un host diventa `ansible_host`: quello primario o quello out-of-band. Un host senza indirizzo out-of-band riceve quello primario.

## Nome host {#inventorySourceNetbox-hostName}

Come si chiama un host. Per impostazione predefinita è il nome del record. I record con lo stesso nome vengono saltati tutti e il nome è mostrato sulla scheda della sorgente. Uno spazio, una virgola, una parentesi e i due punti in un nome diventano `_`.

## Percorso del campo {#inventorySourceNetbox-hostNameField}

Il percorso del campo del record che contiene il nome, ad esempio `custom_fields.fqdn`. Un record con il campo vuoto riceve il nome del record. Il campo è obbligatorio.

## Scrivi la piattaforma in ansible_network_os {#inventorySourceNetbox-networkOs}

Scrive in `ansible_network_os` il nome breve della piattaforma dell'host. Disattivato per impostazione predefinita.

## Aggiungi il contesto di configurazione {#inventorySourceNetbox-configContext}

Aggiunge il contesto di configurazione dell'host nella variabile `config_context`. Disattivato per impostazione predefinita.

## Nomi al plurale {#inventorySourceNetbox-pluralNames}

Nomina gruppi e variabili al plurale: gruppi `sites_dc1` e `device_roles_router`, variabili come elenchi, `sites: [dc1]`. Disattivato per impostazione predefinita, allora i gruppi sono `site_dc1` e `role_router`, e le variabili `site: dc1`.

## Nomi dei gruppi senza prefisso {#inventorySourceNetbox-rawGroupNames}

Nomina un gruppo solo con il valore: `router` invece di `role_router`. I gruppi di caratteristiche diverse con lo stesso nome diventano un solo gruppo. Disattivato per impostazione predefinita.

## Variabili personalizzate {#inventorySourceNetbox-variableAdd}

Aggiunge una variabile con il valore di un campo del record. Indica il nome, ad esempio `bgp_asn`, e il percorso, ad esempio `custom_fields.asn`. Il valore può essere una stringa, un numero, un elenco o un oggetto.

## Verifica la connessione {#inventorySourceForm-check}

Legge NetBox con le impostazioni sullo schermo e non salva nulla. Mostra quanti host e gruppi porterebbe una sincronizzazione, i primi nomi e cosa succederebbe agli host già presenti nell'inventario. Se NetBox rifiuta, mostra il motivo.

## Sincronizza secondo una pianificazione {#inventorySourceForm-syncEnabled}

La sorgente viene sincronizzata senza premere Sync. Disattivala per sospendere la pianificazione, l'intervallo viene conservato.

## Intervallo {#inventorySourceForm-syncInterval}

Minuti tra la fine di una sincronizzazione e la successiva, da 1 a 525600. Una sincronizzazione manuale fa ripartire l'intervallo. Una sincronizzazione fallita viene ripetuta dopo l'intervallo.
