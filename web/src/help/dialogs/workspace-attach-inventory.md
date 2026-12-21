---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Attaches a workspace that already exists in the project to this template, so it appears among
the workspaces of the template with its state and aliases. A workspace can be attached to several
templates at once: it stays in the other templates it is attached to and on the Inventory page.
Attaching does not make the workspace the default one: tasks keep running in the default
workspace until you turn on the **Default** switch of this one.

## Workspace {#workspaceSelect-inventoryId}

The workspace to attach. The field is required. The list shows the workspaces of the project that
are made for the app of this template (Terraform, OpenTofu or Terragrunt) and are not attached to
this template yet, whether or not other templates are attached to them.

The workspace keeps its name, key and state. **Detach** takes it from this template again: it
stays in the other templates and on the Inventory page.
