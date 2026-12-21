---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# NetBox-Quelle bearbeiten

Eine Quelle importiert die Hosts und Gruppen eines verwalteten Inventars aus den Geräten und virtuellen Maschinen von NetBox. NetBox wird bei jedem Klick auf Sync gelesen, und die Hosts und Gruppen werden damit abgeglichen.

## Name {#inventorySourceForm-name}

Der Name der Quelle, er steht auf ihrer Karte und bei den Hosts, die sie liefert. Das Feld ist erforderlich.

## NetBox-Adresse {#inventorySourceNetbox-url}

Die Adresse von NetBox, zum Beispiel `https://netbox.example.com`. Das Feld ist erforderlich.

## Token {#inventorySourceNetbox-key}

Ein Schlüssel vom Typ Zeichenfolge aus dem Schlüsselspeicher. Er enthält ein API-Token von NetBox, ein Token nur mit Lesezugriff genügt. Das Feld ist erforderlich.

## Was übernommen wird {#inventorySourceNetbox-include}

Welche Einträge gelesen werden: Geräte und virtuelle Maschinen, nur Geräte oder nur virtuelle Maschinen.

## Filter {#inventorySourceNetbox-filterAdd}

Bedingungen, die die Einträge auswählen. Eine Bedingung besteht aus einem Parameter und einem Wert und wird so wie geschrieben an NetBox gesendet, zum Beispiel `status` = `active`. Jeder Parameter, den NetBox kennt, ist möglich, etwa `has_primary_ip`, `tenant__n` oder `cf_env`. Ein wiederholter Parameter nimmt Einträge mit einem seiner Werte, verschiedene Parameter engen die Auswahl gemeinsam ein. Der Parameter `tag` ist eine Ausnahme: Wird er wiederholt, muss ein Eintrag alle Tags haben. Ein Parameter, den NetBox nicht kennt, ist ein Fehler. Leer bedeutet alle Einträge.

## Gruppieren nach {#inventorySourceNetbox-groupBy}

Die Merkmale, aus denen Gruppen entstehen: `site`, `role`, `platform`, `tenant`, `tag` und die übrigen der Liste, oder ein Pfad zu einem Feld, zum Beispiel `custom_fields.environment`. Eine Gruppe heißt nach Merkmal und Wert, zum Beispiel `site_dc1`, `role_router` oder `environment_prod`. Leer bedeutet Hosts ohne Gruppen.

## Zertifikat prüfen {#inventorySourceNetbox-verifyCertificate}

Prüft das Zertifikat von NetBox. Wenn Semaphore dem Zertifikat nicht vertraut, fügen Sie das Zertifikat seiner Zertifizierungsstelle in das Feld darunter ein und lassen Sie die Prüfung eingeschaltet. Ohne die Prüfung kann sich jemand im Netzwerk als NetBox ausgeben und das Token erhalten.

## CA-Zertifikat {#inventorySourceNetbox-caCert}

Das Stammzertifikat der Zertifizierungsstelle, die das Zertifikat von NetBox ausgestellt hat, im PEM-Format. Es wird gebraucht, wenn der Semaphore-Server ihm noch nicht vertraut. Leer bedeutet die Systemzertifikate.

## Verbindungsadresse {#inventorySourceNetbox-address}

Welche Adresse eines Hosts zu `ansible_host` wird: die primäre oder die Out-of-Band-Adresse. Ein Host ohne Out-of-Band-Adresse erhält die primäre.

## Hostname {#inventorySourceNetbox-hostName}

Wie ein Host heißt. Standard ist der Name des Eintrags. Einträge mit gleichem Namen werden alle übersprungen, der Name wird auf der Karte der Quelle gezeigt. Leerzeichen, Komma, Klammer und Doppelpunkt in einem Namen werden zu `_`.

## Feldpfad {#inventorySourceNetbox-hostNameField}

Der Pfad zum Feld des Eintrags, das den Namen enthält, zum Beispiel `custom_fields.fqdn`. Ein Eintrag mit leerem Feld erhält den Namen des Eintrags. Das Feld ist erforderlich.

## Plattform in ansible_network_os schreiben {#inventorySourceNetbox-networkOs}

Setzt `ansible_network_os` auf den Kurznamen der Plattform des Hosts. Standardmäßig aus.

## Konfigurationskontext hinzufügen {#inventorySourceNetbox-configContext}

Fügt den Konfigurationskontext des Hosts als Variable `config_context` hinzu. Standardmäßig aus.

## Namen im Plural {#inventorySourceNetbox-pluralNames}

Benennt Gruppen und Variablen im Plural: Gruppen `sites_dc1` und `device_roles_router`, Variablen als Listen, `sites: [dc1]`. Standardmäßig aus, dann heißen Gruppen `site_dc1` und `role_router` und Variablen `site: dc1`.

## Gruppennamen ohne Präfix {#inventorySourceNetbox-rawGroupNames}

Benennt eine Gruppe nur nach dem Wert: `router` statt `role_router`. Gruppen verschiedener Merkmale mit gleichem Namen werden zu einer Gruppe. Standardmäßig aus.

## Eigene Variablen {#inventorySourceNetbox-variableAdd}

Fügt eine Variable mit dem Wert eines Feldes des Eintrags hinzu. Geben Sie den Namen an, zum Beispiel `bgp_asn`, und den Pfad, zum Beispiel `custom_fields.asn`. Der Wert kann eine Zeichenfolge, Zahl, Liste oder ein Objekt sein.

## Verbindung prüfen {#inventorySourceForm-check}

Liest NetBox mit den Einstellungen auf dem Bildschirm und speichert nichts. Es zeigt, wie viele Hosts und Gruppen eine Synchronisierung bringen würde, die ersten Namen und was mit den Hosts geschieht, die schon im Inventar sind. Lehnt NetBox ab, wird der Grund gezeigt.

## Nach Zeitplan synchronisieren {#inventorySourceForm-syncEnabled}

Die Quelle wird ohne Klick auf Sync synchronisiert. Schalten Sie die Option aus, um den Zeitplan anzuhalten, das Intervall bleibt erhalten.

## Intervall {#inventorySourceForm-syncInterval}

Minuten zwischen dem Ende einer Synchronisierung und der nächsten, von 1 bis 525600. Eine manuelle Synchronisierung startet das Intervall neu. Eine fehlgeschlagene Synchronisierung wird nach dem Intervall wiederholt.
