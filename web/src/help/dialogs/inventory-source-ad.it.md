---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Modifica sorgente Active Directory

Una sorgente importa gli host e i gruppi di un inventario gestito dagli account computer di un dominio Active Directory. Il dominio viene letto a ogni pressione di Sync, e gli host e i gruppi restano allineati con esso.

## Nome {#inventorySourceForm-name}

Il nome della sorgente, mostrato sulla sua scheda e accanto agli host che porta. Il campo è obbligatorio.

## Controller di dominio {#inventorySourceAd-servers}

I nomi DNS completi dei controller di dominio, ad esempio `dc01.corp.example.com`. Premi Invio dopo ogni nome. Il nome deve essere uno di quelli nel certificato del controller, quindi il nome del dominio o un indirizzo IP di solito non funziona. Si può aggiungere una porta: `dc01.corp.example.com:636`. Più controller vengono provati nell'ordine indicato, il successivo quando il precedente non risponde. Il campo è obbligatorio.

## Account {#inventorySourceAd-key}

Una chiave di tipo Accesso con password del Negozio chiavi. Contiene un normale account di dominio che può leggere gli account computer. Il nome utente deve includere il dominio: `svc@corp.example.com` oppure `CORP\svc`. Il campo è obbligatorio.

## Cartelle {#inventorySourceAd-searchBases}

I nomi distinti delle unità organizzative da leggere, ad esempio `OU=Servers,DC=corp,DC=example,DC=com`. Vengono letti anche i computer nelle cartelle interne. Ogni cartella diventa un gruppo e le cartelle interne gruppi figli, con il nome del percorso, ad esempio `servers_web`. Vuoto significa tutto il dominio.

## Connessione ai server Windows {#inventorySourceAd-windowsConnection}

Quali variabili di connessione ricevono gli host Windows. WinRM (5985) imposta `ansible_connection: winrm`, la porta 5985 e NTLM. SSH imposta `ansible_connection: ssh` con la shell `cmd`. Non impostare non scrive nulla, imposta le variabili tu stesso in un gruppo o in un host. Gli host che non sono Windows non ne ricevono. Nome utente e password per i server vengono da «Credenziali utente» dell'inventario.

## Crittografia {#inventorySourceAd-encryption}

LDAPS si connette alla porta 636. StartTLS si connette alla porta 389 e poi attiva la crittografia. Usa StartTLS quando la porta 636 è chiusa. Una connessione senza crittografia non è possibile.

## Certificato CA {#inventorySourceAd-caCert}

Il certificato radice dell'autorità di certificazione del dominio, in formato PEM. Serve quando il server Semaphore non si fida già di essa. Vuoto significa i certificati di sistema. Su una macchina del dominio, `certutil -ca.cert root.cer` lo salva. Poi `certutil -encode root.cer root.pem` lo converte in PEM.

## Includi i computer disabilitati {#inventorySourceAd-includeDisabled}

Importa anche gli account computer disabilitati nella directory. Disattivato per impostazione predefinita.

## Filtro {#inventorySourceAd-filter}

Un filtro LDAP che sceglie i record. Il valore predefinito è `(objectCategory=computer)`. Per prendere solo i server, usa `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Attributo del nome host {#inventorySourceAd-hostNameAttribute}

Il campo della directory da cui si prende il nome host. Il valore predefinito è `dNSHostName`. Un record con valore vuoto viene saltato.

## Attributi aggiuntivi {#inventorySourceAd-extraAttributes}

Altri campi della directory da copiare nelle variabili dell'host come `ad_<nome>`. Ad esempio, `description` diventa `ad_description`.

## Verifica la connessione {#inventorySourceForm-check}

Legge la directory con le impostazioni a schermo e non salva nulla. Mostra quanti host e gruppi porterebbe una sincronizzazione, i primi nomi e cosa accadrebbe agli host già presenti nell'inventario. Se la directory rifiuta, mostra il motivo.

## Sincronizza secondo una pianificazione {#inventorySourceForm-syncEnabled}

La sorgente viene sincronizzata senza premere Sync. Disattivala per sospendere la pianificazione, l'intervallo viene conservato.

## Intervallo {#inventorySourceForm-syncInterval}

Minuti tra la fine di una sincronizzazione e la successiva, da 1 a 525600. Una sincronizzazione manuale fa ripartire l'intervallo. Una sincronizzazione fallita viene ripetuta dopo l'intervallo. Dopo un rifiuto del nome utente o della password la pianificazione si ferma. Correggi l'account e avvia una sincronizzazione a mano.
