---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Attaches this workspace to a template, so it appears among the workspaces of the template with
its state and aliases. A workspace can be attached to several templates at once, and it stays on
the Inventory page whatever it is attached to. Attaching does not make it the default workspace
of the template: open the template and turn on the **Default** switch of the workspace for that.

## Template {#inventoryAttach-templateId}

The template to attach the workspace to. The field is required. The list shows the templates of
the project made for the same app as the workspace, Terraform or OpenTofu. The server refuses a
template the workspace is already attached to.

The workspace keeps its name, key and state. To take it from a template later, press **Detach**
in that template: the workspace stays in the other templates and on the Inventory page. The
default workspace of a template can not be detached.
