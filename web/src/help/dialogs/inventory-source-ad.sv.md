---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Redigera Active Directory-källa

En källa importerar värdar och grupper till en hanterad inventering från datorkonton i en Active
Directory-domän. Domänen läses varje gång du klickar på Synkronisera, och värdar samt grupper
hålls synkroniserade med den.

## Namn {#inventorySourceForm-name}

Källans namn, som visas på dess kort och bredvid de värdar den importerar. Fältet är obligatoriskt.

## Domänkontrollanter {#inventorySourceAd-servers}

Fullständiga DNS-namn för domänkontrollanterna, till exempel `dc01.corp.example.com`. Tryck på
Enter efter varje namn. Namnet måste finnas med i kontrollantens certifikat, så domännamnet eller
en IP-adress fungerar vanligtvis inte. En port kan anges: `dc01.corp.example.com:636`. Flera
kontrollanter provas i angiven ordning, och nästa prövas om den föregående inte svarar. Fältet är
obligatoriskt.

## Konto {#inventorySourceAd-key}

En nyckel av typen Inloggning med lösenord från nyckelarkivet. Den innehåller ett vanligt
domänkonto som får läsa datorkonton. Användarnamnet måste innehålla domänen: `svc@corp.example.com`
eller `CORP\svc`. Fältet är obligatoriskt.

## Mappar {#inventorySourceAd-searchBases}

Fullständiga DN-sökvägar (distinguished names) till de organisationsenheter som ska läsas, till
exempel `OU=Servers,DC=corp,DC=example,DC=com`. Datorer i undermappar läses också in. Varje mapp
blir en grupp och undermappar blir underordnade grupper namngivna efter sökvägen, till exempel
`servers_web`. Tomt innebär hela domänen.

## Anslutning till Windows-servrar {#inventorySourceAd-windowsConnection}

Vilka anslutningsvariabler Windows-värdar ska få. WinRM (5985) sätter `ansible_connection: winrm`,
port 5985 och NTLM. SSH sätter `ansible_connection: ssh` med skalet `cmd`. Ange inte skriver
ingenting, så då sätter du variablerna själv i en grupp eller på en värd. Värdar som inte kör
Windows får inga sådana variabler. Användarnamn och lösenord för servrarna hämtas från
inventeringens Användaruppgifter.

## Kryptering {#inventorySourceAd-encryption}

LDAPS ansluter till port 636. StartTLS ansluter till port 389 och slår därefter på kryptering.
Använd StartTLS när port 636 är stängd. Anslutning utan kryptering är inte möjlig.

## CA-certifikat {#inventorySourceAd-caCert}

Rotcertifikatet för domänens certifikatutfärdare i PEM-format. Det behövs när servern för
Semaphore inte redan litar på det. Tomt innebär systemets certifikat. På en domänansluten dator
sparar `certutil -ca.cert root.cer` certifikatet, och `certutil -encode root.cer root.pem`
konverterar det till PEM.

## Inkludera inaktiverade datorer {#inventorySourceAd-includeDisabled}

Importerar även datorkonton som är inaktiverade i katalogen. Avstängt som standard.

## Filter {#inventorySourceAd-filter}

Ett LDAP-filter som väljer ut posterna. Standardvärdet är `(objectCategory=computer)`. För att
bara ta med servrar använder du `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Attribut för värdnamn {#inventorySourceAd-hostNameAttribute}

Katalogfältet som värdnamnet hämtas från. Standardvärdet är `dNSHostName`. En post med ett tomt
värde hoppas över.

## Extra attribut {#inventorySourceAd-extraAttributes}

Fler fält från katalogen som kopieras till värdvariabler som `ad_<name>`. Till exempel blir
`description` till `ad_description`.

## Kontrollera anslutning {#inventorySourceForm-check}

Läser katalogen med inställningarna på skärmen utan att spara något. Visar hur många värdar och
grupper en synkronisering skulle ge, de första namnen och vad som skulle hända med värdar som
redan finns i inventeringen. Om katalogen nekar anslutningen visas orsaken.

## Synkronisera enligt schema {#inventorySourceForm-syncEnabled}

Synkroniserar källan automatiskt utan att du klickar på Synkronisera. Slå av det för att pausa
schemat; intervallet behålls.

## Intervall {#inventorySourceForm-syncInterval}

Antal minuter mellan slutet av en synkronisering och nästa, från 1 till 525 600. En manuell
synkronisering startar om intervallet. En misslyckad synkronisering provas igen efter intervallet.
Efter ett avvisat användarnamn eller lösenord stoppas schemat. Rätta kontot och starta en
synkronisering manuellt.
