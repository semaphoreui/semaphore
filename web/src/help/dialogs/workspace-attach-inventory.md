---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Attaches a workspace that already exists in the project to this template, so it appears among
the workspaces of the template with its state and aliases. A workspace that is not shared belongs
to one template at a time: once attached, it leaves the Inventory page. A shared workspace can be
attached to several templates at once: it stays in the other templates and on the Inventory page.
Attaching does not make the workspace the default one: tasks keep running in the default
workspace until you turn on the **Default** switch of this one.

## Workspace {#workspaceSelect-inventoryId}

The workspace to attach. The field is required. The list shows the workspaces of the project that
are made for the app of this template (Terraform, OpenTofu or Terragrunt) and belong to no
template: those created on the Inventory page or detached from their template with **Detach**,
and the shared ones that are not attached to this template yet. A workspace that belongs to
another template is not listed: press **Detach** in its template first, or tick **Shared** in its
dialog.

The workspace keeps its name, key and state. **Detach** takes it from this template again: a
shared workspace stays in the other templates, any other goes back to the Inventory page.
