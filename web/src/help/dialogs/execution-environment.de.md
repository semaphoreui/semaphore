---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ausführungsumgebung

Ein Container-Image mit den Werkzeugen, die die Tasks brauchen, unter einem Namen. Eine Vorlage
wählt eine Umgebung oder übernimmt den Standard des Projekts. Vorlagen für Claude und Codex
übernehmen den Standard nicht. Tasks laufen nur auf Runnern mit dem Docker- oder Kubernetes-Executor
in Containern.

## Name {#executionEnvironment-name}

Der Name der Umgebung in der Liste, eindeutig im Projekt. Das Feld ist erforderlich.

## Beschreibung {#executionEnvironment-description}

Wofür die Umgebung gedacht ist; steht in der Liste unter dem Namen.

## Image {#executionEnvironment-image}

Das Image, aus dem der Container des Tasks gestartet wird, zum Beispiel
`quay.io/ansible/awx-ee:24.6.1`. Das Feld ist erforderlich.

Ohne Tag und Digest gilt `latest`, das sich zwischen zwei Tasks ändern kann; geben Sie daher eine
Version an. Eine Änderung gilt nur für neue Tasks: Ein Task behält das Image, mit dem er erstellt
wurde.

## Pull policy {#executionEnvironment-pullPolicy}

Wann der Runner das Image lädt: **Always** vor jedem Task, **If not present** auf dem Runner oder
**Never**. **As set on the runner** überlässt die Wahl der Konfiguration des Runners. Bei Docker hat
`always` oder `never` in dieser Konfiguration Vorrang vor diesem Feld.

Eine Kopie eines privaten Images, die schon auf einem gemeinsamen Runner liegt, können andere
Projekte unabhängig von dieser Auswahl verwenden. Um das bei Docker zu verhindern, setzen Sie in der
Konfiguration des Runners die Richtlinie `always`.

## Registry credential {#executionEnvironment-registryKeyId}

Ein Schlüssel dieses Projekts mit Login und Passwort, mit dem sich der Runner an der Registry
anmeldet. Lassen Sie das Feld für ein öffentliches Image leer.

Wechselt das Image zu einer anderen Registry, wird der Schlüssel entfernt, damit das Passwort nicht
an einen anderen Host geht.
