---
form: src/components/TerraformInventoryForm.vue
---

# Neu Terraform Workspace

Ein Workspace ist das Inventory einer Terraform-, OpenTofu- oder Terragrunt-Vorlage: Er nennt den
Workspace, den ein Task nach `init` auswählt, und den Schlüssel, mit dem `init` private Module
herunterlädt. Ein Workspace gehört zum Projekt, nicht zu einer einzelnen Vorlage: Er wird auf der
Seite Inventory aufgeführt, und ihm können mehrere Vorlagen für dieselbe App, Terraform oder
OpenTofu, gleichzeitig zugeordnet werden. Ein Workspace, den Sie in einer Vorlage erstellen, wird
dieser Vorlage zugeordnet und auf ihrem Tab **Workspaces** aufgeführt; einer, den Sie auf der Seite
Inventory erstellen, ist keiner Vorlage zugeordnet, bis Sie ihn einer zuordnen. Wählen Sie einen
Workspace im Formular einer Vorlage aus, wird er ihr ebenfalls zugeordnet.
Tasks einer Vorlage
laufen in ihrem Standard-Workspace, dem, dessen Schalter **Default** eingeschaltet ist; schalten
Sie den Schalter eines anderen Workspace ein, um diesen zum Standard-Workspace zu machen. Der Name
eines Workspace öffnet dessen Seite mit den Aliasen und dem State-Verlauf. Derselbe Dialog
bearbeitet einen Workspace, wenn Sie ihn mit der Stift-Schaltfläche öffnen.

Tasks der Vorlagen, die einem Workspace zugeordnet sind, laufen in diesem Workspace und lesen und
schreiben mit dem HTTP-Backend von Semaphore einen State. Semaphore sperrt den State nicht, führen
Sie deshalb keine Tasks zweier Vorlagen gleichzeitig in einem Workspace aus. **Detach** löst einen
Workspace nur von einer Vorlage, die anderen Vorlagen behalten ihn; der Standard-Workspace einer
Vorlage lässt sich nicht von ihr lösen. Eine Vorlage kann einen Workspace nicht löschen: Löschen
Sie ihn auf der Seite Inventory, sobald ihm keine Vorlage mehr zugeordnet ist.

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
demselben Workspace-Namen zu unterscheiden, zum Beispiel zwei Workspaces namens `default`.

Solange Sie keinen Namen eingeben, folgt das Feld dem Feld **Workspace name**. Ein Name, den Sie
eingegeben haben, bleibt unverändert, wenn der Workspace umbenannt wird. Lassen Sie das Feld leer,
um wieder den Standardnamen, den Workspace-Namen, zu erhalten. Beginnt ein Name mit dem Namen
einer Vorlage, wie in `TEMPLATE - NAME`, zeigt die Liste in dieser Vorlage ihn ohne diesen Teil
an.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Der Schlüssel, mit dem `init` Module aus privaten Git-Repositories über SSH herunterlädt. Das Feld
ist in diesem Dialog ein Pflichtfeld. Die Liste bietet die Schlüssel vom Typ **SSH-Schlüssel**,
**Login mit Passwort** und **Keine** aus dem Schlüsselspeicher an.

Nur ein **SSH-Schlüssel** wirkt: Semaphore lädt ihn für die Dauer von `init` in einen SSH-Agenten,
und Git verwendet ihn für Modulquellen wie `git::ssh://git@example.com/modules/vpc.git`. Ein
Schlüssel vom Typ **Login mit Passwort** übergibt Git keine Credentials. Wählen Sie **Keine**, wenn
die Module keinen Schlüssel brauchen.
