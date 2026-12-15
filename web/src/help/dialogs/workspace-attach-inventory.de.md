---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Ordnet dieser Vorlage einen Workspace zu, der im Projekt bereits existiert, sodass er unter den
Workspaces der Vorlage mit seinem State und seinen Aliasen erscheint. Ein nicht freigegebener
Workspace gehört jeweils nur zu einer Vorlage: Sobald er zugeordnet ist, verschwindet er von der
Seite Inventory. Ein freigegebener Workspace kann mehreren Vorlagen gleichzeitig zugeordnet sein:
Er bleibt in den anderen Vorlagen und auf der Seite Inventory erhalten. Das Zuordnen macht den
Workspace nicht zum Standard: Tasks laufen weiterhin im Standard-Workspace, bis Sie den Schalter
**Default** dieses Workspace einschalten.

## Workspace {#workspaceSelect-inventoryId}

Der zuzuordnende Workspace. Das Feld ist ein Pflichtfeld. Die Liste zeigt die Workspaces des
Projekts, die für die App dieser Vorlage (Terraform, OpenTofu oder Terragrunt) gemacht sind und zu
keiner Vorlage gehören: diejenigen, die auf der Seite Inventory erstellt oder mit **Detach** von
ihrer Vorlage gelöst wurden, sowie die freigegebenen, die dieser Vorlage noch nicht zugeordnet
sind. Ein Workspace, der zu einer anderen Vorlage gehört, wird nicht aufgeführt: Klicken Sie
zuerst in seiner Vorlage auf **Detach** oder haken Sie in seinem Dialog **Shared** an.

Der Workspace behält seinen Namen, seinen Schlüssel und seinen State. **Detach** löst ihn wieder
von dieser Vorlage: Ein freigegebener Workspace bleibt in den anderen Vorlagen erhalten, jeder
andere kehrt auf die Seite Inventory zurück.
