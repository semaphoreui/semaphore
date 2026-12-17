---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Active-Directory-Quelle bearbeiten

Eine Quelle importiert die Hosts und Gruppen eines verwalteten Inventorys aus den Computerkonten einer Active-Directory-Domäne. Die Domäne wird bei jedem Klick auf Sync gelesen, und die Hosts und Gruppen bleiben mit ihr abgeglichen.

## Name {#inventorySourceForm-name}

Der Name der Quelle, er steht auf ihrer Karte und bei den Hosts, die sie liefert. Das Feld ist erforderlich.

## Domänencontroller {#inventorySourceAd-servers}

Die vollständigen DNS-Namen der Domänencontroller, zum Beispiel `dc01.corp.example.com`. Drücken Sie nach jedem Namen die Eingabetaste. Der Name muss einer der Namen im Zertifikat des Controllers sein, deshalb funktionieren der Domänenname oder eine IP-Adresse meist nicht. Ein Port kann angehängt werden: `dc01.corp.example.com:636`. Mehrere Controller werden in der angegebenen Reihenfolge versucht, der nächste, wenn der vorige nicht antwortet. Das Feld ist erforderlich.

## Konto {#inventorySourceAd-key}

Ein Schlüssel vom Typ Login mit Passwort aus dem Schlüsselspeicher. Er enthält ein gewöhnliches Domänenkonto, das Computerkonten lesen darf. Der Benutzername muss die Domäne enthalten: `svc@corp.example.com` oder `CORP\svc`. Das Feld ist erforderlich.

## Ordner {#inventorySourceAd-searchBases}

Die Distinguished Names der Organisationseinheiten, die gelesen werden, zum Beispiel `OU=Servers,DC=corp,DC=example,DC=com`. Computer in inneren Ordnern werden ebenfalls gelesen. Jeder Ordner wird zu einer Gruppe, innere Ordner zu untergeordneten Gruppen, benannt nach dem Pfad, zum Beispiel `servers_web`. Leer bedeutet die ganze Domäne.

## Verbindung zu Windows-Servern {#inventorySourceAd-windowsConnection}

Welche Verbindungsvariablen Windows-Hosts erhalten. WinRM (5985) setzt `ansible_connection: winrm`, Port 5985 und NTLM. SSH setzt `ansible_connection: ssh` mit der Shell `cmd`. Nicht festlegen schreibt nichts, setzen Sie die Variablen dann selbst in einer Gruppe oder an einem Host. Hosts, die nicht Windows sind, erhalten keine. Benutzername und Kennwort für die Server stammen aus „Benutzer-Credentials“ des Inventars.

## Verschlüsselung {#inventorySourceAd-encryption}

LDAPS verbindet sich mit Port 636. StartTLS verbindet sich mit Port 389 und schaltet dann die Verschlüsselung ein. Verwenden Sie StartTLS, wenn Port 636 gesperrt ist. Eine Verbindung ohne Verschlüsselung ist nicht möglich.

## CA-Zertifikat {#inventorySourceAd-caCert}

Das Stammzertifikat der Zertifizierungsstelle der Domäne im PEM-Format. Es wird gebraucht, wenn der Semaphore-Server ihm noch nicht vertraut. Leer bedeutet die Systemzertifikate. Auf einem Domänenrechner speichert `certutil -ca.cert root.cer` es. Danach wandelt `certutil -encode root.cer root.pem` es in PEM um.

## Deaktivierte Computer einbeziehen {#inventorySourceAd-includeDisabled}

Importiert auch die Computerkonten, die im Verzeichnis deaktiviert sind. Standardmäßig aus.

## Filter {#inventorySourceAd-filter}

Ein LDAP-Filter, der die Einträge auswählt. Der Standard ist `(objectCategory=computer)`. Nur Server erhalten Sie mit `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Attribut für den Hostnamen {#inventorySourceAd-hostNameAttribute}

Das Verzeichnisfeld, aus dem der Hostname genommen wird. Der Standard ist `dNSHostName`. Ein Eintrag mit leerem Wert wird übersprungen.

## Zusätzliche Attribute {#inventorySourceAd-extraAttributes}

Weitere Verzeichnisfelder, die als `ad_<Name>` in Host-Variablen kopiert werden. Zum Beispiel wird `description` zu `ad_description`.

## Verbindung prüfen {#inventorySourceForm-check}

Liest das Verzeichnis mit den Einstellungen auf dem Bildschirm und speichert nichts. Zeigt, wie viele Hosts und Gruppen eine Synchronisierung bringt, die ersten Namen und was mit den Hosts geschieht, die schon im Inventar sind. Lehnt das Verzeichnis ab, wird der Grund angezeigt.

## Nach Zeitplan synchronisieren {#inventorySourceForm-syncEnabled}

Die Quelle wird ohne Klick auf Sync synchronisiert. Schalten Sie die Option aus, um den Zeitplan anzuhalten, das Intervall bleibt erhalten.

## Intervall {#inventorySourceForm-syncInterval}

Minuten zwischen dem Ende einer Synchronisierung und der nächsten, von 1 bis 525600. Eine manuelle Synchronisierung startet das Intervall neu. Eine fehlgeschlagene Synchronisierung wird nach dem Intervall wiederholt. Nach einem abgelehnten Benutzernamen oder Kennwort hält der Zeitplan an. Korrigieren Sie das Konto und starten Sie die Synchronisierung von Hand.
