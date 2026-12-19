---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Upravit zdroj Active Directory

Zdroj načítá hostitele a skupiny spravovaného inventáře z účtů počítačů domény Active Directory. Doména se čte při každém stisku Sync a hostitelé i skupiny se udržují v souladu s ní.

## Název {#inventorySourceForm-name}

Název zdroje, zobrazuje se na jeho kartě a u hostitelů, které přináší. Pole je povinné.

## Řadiče domény {#inventorySourceAd-servers}

Úplné DNS názvy řadičů domény, například `dc01.corp.example.com`. Po každém názvu stiskněte Enter. Název musí být jedním z názvů v certifikátu řadiče, takže název domény nebo IP adresa obvykle nefunguje. Lze přidat port: `dc01.corp.example.com:636`. Více řadičů se zkouší v zadaném pořadí, další když předchozí neodpoví. Pole je povinné.

## Účet {#inventorySourceAd-key}

Klíč typu Přihlášení heslem z Úložiště klíčů. Obsahuje běžný doménový účet, který smí číst účty počítačů. Uživatelské jméno musí obsahovat doménu: `svc@corp.example.com` nebo `CORP\svc`. Pole je povinné.

## Složky {#inventorySourceAd-searchBases}

Rozlišovací názvy organizačních jednotek, které se mají číst, například `OU=Servers,DC=corp,DC=example,DC=com`. Počítače ve vnořených složkách se čtou také. Každá složka se stane skupinou a vnořené složky podřízenými skupinami s názvem podle cesty, například `servers_web`. Prázdné pole znamená celou doménu.

## Připojení k serverům Windows {#inventorySourceAd-windowsConnection}

Jaké proměnné připojení dostanou hostitelé s Windows. WinRM (5985) nastaví `ansible_connection: winrm`, port 5985 a NTLM. SSH nastaví `ansible_connection: ssh` s shellem `cmd`. Nenastavovat nezapíše nic, proměnné nastavte sami ve skupině nebo u hostitele. Hostitelé, kteří nejsou Windows, nedostanou žádné. Uživatelské jméno a heslo pro servery se berou z pole „Přihlašovací údaje uživatele“ inventáře.

## Šifrování {#inventorySourceAd-encryption}

LDAPS se připojuje na port 636. StartTLS se připojí na port 389 a poté zapne šifrování. StartTLS použijte, když je port 636 zavřený. Připojení bez šifrování není možné.

## Certifikát CA {#inventorySourceAd-caCert}

Kořenový certifikát certifikační autority domény ve formátu PEM. Je potřeba, když mu server Semaphore ještě nedůvěřuje. Prázdné pole znamená systémové certifikáty. Na počítači v doméně jej uloží `certutil -ca.cert root.cer`. Poté jej `certutil -encode root.cer root.pem` převede do formátu PEM.

## Zahrnout zakázané počítače {#inventorySourceAd-includeDisabled}

Importuje i účty počítačů, které jsou v adresáři zakázané. Ve výchozím stavu je vypnuto.

## Filtr {#inventorySourceAd-filter}

Filtr LDAP, který vybírá záznamy. Výchozí je `(objectCategory=computer)`. Chcete-li vzít jen servery, použijte `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Atribut názvu hostitele {#inventorySourceAd-hostNameAttribute}

Pole adresáře, ze kterého se bere název hostitele. Výchozí je `dNSHostName`. Záznam s prázdnou hodnotou se přeskočí.

## Další atributy {#inventorySourceAd-extraAttributes}

Další pole adresáře, která se zkopírují do proměnných hostitele jako `ad_<název>`. Například `description` se stane `ad_description`.

## Ověřit připojení {#inventorySourceForm-check}

Přečte adresář s nastavením na obrazovce a nic neuloží. Ukáže, kolik hostitelů a skupin synchronizace přinese, první názvy a co se stane s hostiteli, kteří už v inventáři jsou. Pokud adresář odmítne, ukáže důvod.

## Synchronizace podle plánu {#inventorySourceForm-syncEnabled}

Zdroj se synchronizuje bez stisku Sync. Vypnutím plán pozastavíte, interval zůstane uložen.

## Interval {#inventorySourceForm-syncInterval}

Počet minut od konce jedné synchronizace do další, od 1 do 525600. Ruční synchronizace spustí interval znovu. Neúspěšná synchronizace se opakuje po uplynutí intervalu. Po odmítnutí uživatelského jména nebo hesla se plán zastaví. Opravte účet a spusťte synchronizaci ručně.
