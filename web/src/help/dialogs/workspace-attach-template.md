---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Attaches this workspace to a template, so it appears among the workspaces of the template with
its state and aliases. A workspace that is not shared belongs to one template at a time: once
attached, it leaves the Inventory page and is managed in the template. A shared workspace, marked
**Shared** in the list, can be attached to several templates at once, and it stays on the
Inventory page. Attaching does not make it the default workspace of the template: open the
template and turn on the **Default** switch of the workspace for that.

## Template {#inventoryAttach-templateId}

The template to attach the workspace to. The field is required. The list shows the templates of
the project made for the same app as the workspace, Terraform or OpenTofu. The server refuses a
template a shared workspace is already attached to.

The workspace keeps its name, key and state. To take it from a template later, press **Detach**
in that template: a workspace that is not shared comes back to the Inventory page, a shared one
stays in the other templates. The default workspace of a template can not be detached.
