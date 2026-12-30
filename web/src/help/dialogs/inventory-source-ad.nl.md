---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Active Directory-bron bewerken

Een bron importeert de hosts en groepen van een beheerde inventaris uit de computeraccounts van een Active Directory-domein. Het domein wordt bij elke druk op Sync gelezen, en de hosts en groepen blijven in lijn met het domein.

## Naam {#inventorySourceForm-name}

De naam van de bron, getoond op de kaart en naast de hosts die de bron aanlevert. Het veld is verplicht.

## Domeincontrollers {#inventorySourceAd-servers}

De volledige DNS-namen van de domeincontrollers, bijvoorbeeld `dc01.corp.example.com`. Druk na elke naam op Enter. De naam moet een van de namen in het certificaat van de controller zijn, dus de domeinnaam of een IP-adres werkt meestal niet. Een poort kan worden toegevoegd: `dc01.corp.example.com:636`. Meerdere controllers worden in de opgegeven volgorde geprobeerd, de volgende als de vorige niet antwoordt. Het veld is verplicht.

## Account {#inventorySourceAd-key}

Een sleutel van het type Inloggen met wachtwoord uit de Sleutel Opslag. Hij bevat een gewoon domeinaccount dat computeraccounts mag lezen. De gebruikersnaam moet het domein bevatten: `svc@corp.example.com` of `CORP\svc`. Het veld is verplicht.

## Mappen {#inventorySourceAd-searchBases}

De distinguished names van de organisatie-eenheden die worden gelezen, bijvoorbeeld `OU=Servers,DC=corp,DC=example,DC=com`. Computers in binnenste mappen worden ook gelezen. Elke map wordt een groep en binnenste mappen worden onderliggende groepen, genoemd naar het pad, bijvoorbeeld `servers_web`. Leeg betekent het hele domein.

## Verbinding met Windows-servers {#inventorySourceAd-windowsConnection}

Welke verbindingsvariabelen Windows-hosts krijgen. WinRM (5985) stelt `ansible_connection: winrm`, poort 5985 en NTLM in. SSH stelt `ansible_connection: ssh` in met de shell `cmd`. Niet instellen schrijft niets, stel de variabelen dan zelf in bij een groep of host. Hosts die geen Windows zijn, krijgen er geen. De gebruikersnaam en het wachtwoord voor de servers komen uit 'Gebruikersreferenties' van de inventaris.

## Versleuteling {#inventorySourceAd-encryption}

LDAPS maakt verbinding met poort 636. StartTLS maakt verbinding met poort 389 en schakelt daarna de versleuteling in. Gebruik StartTLS als poort 636 dicht is. Een verbinding zonder versleuteling is niet mogelijk.

## CA-certificaat {#inventorySourceAd-caCert}

Het basiscertificaat van de certificeringsinstantie van het domein, in PEM-vorm. Het is nodig als de Semaphore-server het nog niet vertrouwt. Leeg betekent de systeemcertificaten. Op een domeincomputer slaat `certutil -ca.cert root.cer` het op. Daarna zet `certutil -encode root.cer root.pem` het om naar PEM.

## Uitgeschakelde computers opnemen {#inventorySourceAd-includeDisabled}

Importeert ook de computeraccounts die in de directory zijn uitgeschakeld. Standaard uit.

## Filter {#inventorySourceAd-filter}

Een LDAP-filter dat de records kiest. De standaardwaarde is `(objectCategory=computer)`. Om alleen servers te nemen, gebruikt u `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Attribuut voor de hostnaam {#inventorySourceAd-hostNameAttribute}

Het veld van de directory waaruit de hostnaam wordt gehaald. De standaardwaarde is `dNSHostName`. Een record met een lege waarde wordt overgeslagen.

## Extra attributen {#inventorySourceAd-extraAttributes}

Meer velden van de directory die als `ad_<naam>` in hostvariabelen worden gekopieerd. `description` wordt bijvoorbeeld `ad_description`.

## Verbinding controleren {#inventorySourceForm-check}

Leest de directory met de instellingen op het scherm en slaat niets op. Toont hoeveel hosts en groepen een synchronisatie zou opleveren, de eerste namen en wat er gebeurt met hosts die al in de inventaris staan. Als de directory weigert, wordt de reden getoond.

## Synchroniseren volgens een schema {#inventorySourceForm-syncEnabled}

De bron wordt gesynchroniseerd zonder op Sync te drukken. Zet de optie uit om het schema te pauzeren, het interval blijft bewaard.

## Interval {#inventorySourceForm-syncInterval}

Minuten tussen het einde van een synchronisatie en de volgende, van 1 tot 525600. Een handmatige synchronisatie start het interval opnieuw. Een mislukte synchronisatie wordt na het interval herhaald. Na een geweigerde gebruikersnaam of een geweigerd wachtwoord stopt het schema. Corrigeer het account en start een synchronisatie met de hand.
