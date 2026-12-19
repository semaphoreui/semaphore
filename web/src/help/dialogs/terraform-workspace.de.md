---
form: src/components/TerraformInventoryForm.vue
---

# Neu Terraform Workspace

Ein Workspace ist das Inventory einer Terraform-, OpenTofu- oder Terragrunt-Vorlage: Er nennt den
Workspace, den ein Task nach `init` auswählt, und den Schlüssel, mit dem `init` private Module
herunterlädt. Ein Workspace, den Sie in einer Vorlage erstellen, gehört zu dieser Vorlage und wird
auf ihrem Tab **Workspaces** aufgeführt; einer, den Sie auf der Seite Inventory erstellen, gehört
zu keiner Vorlage, bis Sie ihn einer zuordnen. Auch ein freigegebener Workspace gehört zu keiner
Vorlage, ihm können aber mehrere Vorlagen gleichzeitig zugeordnet werden. Wählen Sie einen von
beiden im Formular einer Vorlage aus, wird er ihr ebenfalls zugeordnet: Der Workspace von der Seite
Inventory gehört dann zu dieser Vorlage, dem freigegebenen wird die Vorlage zugeordnet.
Tasks einer Vorlage
laufen in ihrem Standard-Workspace, dem, dessen Schalter **Default** eingeschaltet ist; schalten
Sie den Schalter eines anderen Workspace ein, um diesen zum Standard-Workspace zu machen. Der Name
eines Workspace öffnet dessen Seite mit den Aliasen und dem State-Verlauf. Derselbe Dialog
bearbeitet einen Workspace, wenn Sie ihn mit der Stift-Schaltfläche öffnen.

## Workspace name {#tfWorkspace-inventory}

Der Name des Terraform-Workspace, zum Beispiel `production`. Das Feld ist ein Pflichtfeld.

Vor einem Plan führt Semaphore `workspace select -or-create=true` mit diesem Namen aus, sodass der
Workspace erstellt wird, wenn er noch nicht existiert. Wenn `workspace list` fehlschlägt, zum
Beispiel weil das Backend keine Workspaces unterstützt, überspringt Semaphore die Auswahl.

Das Umbenennen eines Workspace benennt ihn in Terraform nicht um: Der nächste Task wählt einen
Workspace mit dem neuen Namen aus oder erstellt ihn.

## Display name {#tfWorkspace-name}

Der Name, unter dem Semaphore den Workspace anzeigt: auf der Seite Inventory, in der
Workspace-Liste einer Vorlage, wenn Sie den Workspace einer Vorlage zuordnen, und in der
Inventory-Liste eines Tasks. Terraform sieht ihn nie. Vergeben Sie einen, um Workspaces mit
demselben Workspace-Namen zu unterscheiden, zum Beispiel zwei freigegebene Workspaces namens
`default`.

Solange Sie keinen Namen eingeben, folgt das Feld dem Feld **Workspace name**. Für einen
Workspace, der zu einer Vorlage gehört, ist der Standard `TEMPLATE - NAME`, der Name der Vorlage
und der Workspace-Name; für einen freigegebenen Workspace und für einen, der auf der Seite
Inventory erstellt wurde, ist es der Workspace-Name allein. Ein Name, den Sie eingegeben haben,
bleibt unverändert, wenn der Workspace umbenannt oder freigegeben wird. Lassen Sie das Feld leer,
um wieder den Standardnamen zu erhalten. Beginnt ein Name mit dem Namen einer Vorlage, zeigt die
Liste in dieser Vorlage ihn ohne diesen Teil an.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Der Schlüssel, mit dem `init` Module aus privaten Git-Repositories über SSH herunterlädt. Das Feld
ist in diesem Dialog ein Pflichtfeld. Die Liste bietet die Schlüssel vom Typ **SSH-Schlüssel**,
**Login mit Passwort** und **Keine** aus dem Schlüsselspeicher an.

Nur ein **SSH-Schlüssel** wirkt: Semaphore lädt ihn für die Dauer von `init` in einen SSH-Agenten,
und Git verwendet ihn für Modulquellen wie `git::ssh://git@example.com/modules/vpc.git`. Ein
Schlüssel vom Typ **Login mit Passwort** übergibt Git keine Credentials. Wählen Sie **Keine**, wenn
die Module keinen Schlüssel brauchen.

## Shared {#tfWorkspace-shared}

Gibt den Workspace frei. Ein freigegebener Workspace gehört zu keiner Vorlage, und ihm können
mehrere Vorlagen des Projekts für dieselbe App, Terraform oder OpenTofu, gleichzeitig zugeordnet
werden: mit **Attach existing workspace** in einer Vorlage, mit der Schaltfläche zum Zuordnen
auf der Seite Inventory oder indem Sie den Workspace im Formular einer Vorlage auswählen.
Tasks dieser Vorlagen laufen dann in einem Workspace und lesen und
schreiben mit dem HTTP-Backend von Semaphore einen State. Ein Workspace, den Sie in einer Vorlage
freigeben, bleibt dieser Vorlage zugeordnet.

Die Freigabe lässt sich nicht rückgängig machen: Das Kästchen bleibt angehakt, und ein
freigegebener Workspace kann nie wieder zu einer einzelnen Vorlage gehören. **Detach** löst ihn
nur von dieser Vorlage, die anderen Vorlagen behalten ihn. Eine Vorlage kann einen freigegebenen
Workspace nicht löschen: Löschen Sie ihn auf der Seite Inventory. Semaphore sperrt den State
nicht, führen Sie deshalb keine Tasks zweier Vorlagen gleichzeitig in einem freigegebenen
Workspace aus.

Lassen Sie das Kästchen für einen Workspace einer einzelnen Vorlage leer. **Detach** gibt einen
solchen Workspace nicht frei: Er wandert auf die Seite Inventory, von wo aus Sie ihn einer anderen
Vorlage zuordnen können.
