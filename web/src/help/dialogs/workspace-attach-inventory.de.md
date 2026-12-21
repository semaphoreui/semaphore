---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Ordnet dieser Vorlage einen Workspace zu, der im Projekt bereits existiert, sodass er unter den
Workspaces der Vorlage mit seinem State und seinen Aliasen erscheint. Ein Workspace kann mehreren
Vorlagen gleichzeitig zugeordnet sein: Er bleibt in den anderen Vorlagen, denen er zugeordnet
ist, und auf der Seite Inventory erhalten. Das Zuordnen macht den
Workspace nicht zum Standard: Tasks laufen weiterhin im Standard-Workspace, bis Sie den Schalter
**Default** dieses Workspace einschalten.

## Workspace {#workspaceSelect-inventoryId}

Der zuzuordnende Workspace. Das Feld ist ein Pflichtfeld. Die Liste zeigt die Workspaces des
Projekts, die für die App dieser Vorlage (Terraform, OpenTofu oder Terragrunt) gemacht sind und
dieser Vorlage noch nicht zugeordnet sind, unabhängig davon, ob ihnen andere Vorlagen zugeordnet
sind.

Der Workspace behält seinen Namen, seinen Schlüssel und seinen State. **Detach** löst ihn wieder
von dieser Vorlage: Er bleibt in den anderen Vorlagen und auf der Seite Inventory erhalten.
