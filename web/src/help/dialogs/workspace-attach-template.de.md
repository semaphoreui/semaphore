---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Ordnet diesen Workspace einer Vorlage zu, sodass er unter den Workspaces der Vorlage mit seinem
State und seinen Aliasen erscheint. Ein Workspace kann mehreren Vorlagen gleichzeitig zugeordnet
werden und bleibt auf der Seite Inventory, gleich welchen Vorlagen er zugeordnet ist. Das Zuordnen
macht ihn nicht zum Standard-Workspace der Vorlage: Öffnen Sie dafür die Vorlage und schalten Sie
den Schalter **Default** des Workspace ein.

## Template {#inventoryAttach-templateId}

Die Vorlage, der der Workspace zugeordnet wird. Das Feld ist ein Pflichtfeld. Die Liste zeigt die
Vorlagen des Projekts, die für dieselbe App wie der Workspace gemacht sind, Terraform oder
OpenTofu. Der Server lehnt eine Vorlage ab, der der Workspace bereits zugeordnet ist.

Der Workspace behält seinen Namen, seinen Schlüssel und seinen State. Um ihn später aus einer
Vorlage zu entfernen, klicken Sie in dieser Vorlage auf **Detach**: Der Workspace bleibt in den
anderen Vorlagen und auf der Seite Inventory. Der Standard-Workspace einer Vorlage kann nicht
gelöst werden.
