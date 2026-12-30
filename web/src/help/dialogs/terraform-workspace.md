---
form: src/components/TerraformInventoryForm.vue
---

# New Terraform Workspace

A workspace is the inventory of a Terraform, OpenTofu or Terragrunt template: it names the
workspace a task selects after `init`, and the key `init` downloads private modules with. A
workspace belongs to the project, not to one template: it is listed on the Inventory page, and
several templates made for the same app, Terraform or OpenTofu, can be attached to it at once. A
workspace you create in a template is attached to that template and listed on its **Workspaces**
tab; one you create on the Inventory page is attached to no template until you attach it to one.
Choosing a workspace in the form of a template attaches it as well.
Tasks of a template run in its default workspace, the one whose **Default** switch is on;
turn on the switch of another workspace to make that one the default. The name of a workspace
opens its page with the aliases and the state history. The same dialog edits a workspace when you
open it with the pencil button.

Tasks of the templates attached to one workspace run in that workspace and, with the HTTP backend
of Semaphore, read and write one state. Semaphore does not lock the state, so do not run tasks of
two templates in one workspace at the same time. **Detach** takes a workspace from one template
only, the other templates keep it; the default workspace of a template can not be detached. A
template can not delete a workspace: delete it on the Inventory page, once no template is attached
to it.

## Workspace name {#tfWorkspace-inventory}

The name of the Terraform workspace, for example `production`. The field is required.

Before a plan, Semaphore runs `workspace select -or-create=true` with this name, so the workspace
is created when it does not exist yet. When `workspace list` fails, for example because the
backend does not support workspaces, Semaphore skips the selection.

Renaming a workspace does not rename it in Terraform: the next task selects, or creates, a
workspace of the new name.

## Display name {#tfWorkspace-name}

The name Semaphore shows for the workspace: on the Inventory page, in the list of workspaces of a
template, when you attach the workspace to a template and in the list of inventories of a task.
Terraform never sees it. Give one to tell apart workspaces of the same workspace name, for example
two workspaces named `default`.

Until you type a name, the field follows **Workspace name**. A name you typed stays as typed when
the workspace is renamed. Leave the field empty to get the default name, the workspace name,
again. The list in a template shows a name that starts with the name of that template, as in
`TEMPLATE - NAME`, without it.

## SSH key for private modules {#tfWorkspace-sshKeyId}

The key `init` uses to download modules from private Git repositories over SSH. The field is
required in this dialog. The list offers the keys of the type **SSH Key**, **Login with password**
and **None** from the Key Store.

Only an **SSH Key** has an effect: Semaphore loads it into an SSH agent for the time of `init`,
and Git takes it for module sources such as `git::ssh://git@example.com/modules/vpc.git`. A key of
the type **Login with password** passes no credentials to Git. Choose **None** when the modules
need no key.
