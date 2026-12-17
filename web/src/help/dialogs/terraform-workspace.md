---
form: src/components/TerraformInventoryForm.vue
---

# New Terraform Workspace

A workspace is the inventory of a Terraform, OpenTofu or Terragrunt template: it names the
workspace a task selects after `init`, and the key `init` downloads private modules with. A
workspace you create in a template belongs to that template and is listed on its **Workspaces**
tab; one you create on the Inventory page belongs to no template until you attach it to one. A
shared workspace belongs to no template either, but several templates can be attached to it at
once. Choosing either of them in the form of a template attaches it as well: the one from the
Inventory page becomes the workspace of that template, the shared one gets the template attached.
Tasks of a template run in its default workspace, the one whose **Default** switch is on;
turn on the switch of another workspace to make that one the default. The name of a workspace
opens its page with the aliases and the state history. The same dialog edits a workspace when you
open it with the pencil button.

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
two shared workspaces named `default`.

Until you type a name, the field follows **Workspace name**. For a workspace that belongs to a
template the default is `TEMPLATE - NAME`, the name of the template and the workspace name; for a
shared workspace and for one created on the Inventory page it is the workspace name alone. A name
you typed stays as typed when the workspace is renamed or shared. Leave the field empty to get the
default name again. The list in a template shows a name that starts with the name of that
template without it.

## SSH key for private modules {#tfWorkspace-sshKeyId}

The key `init` uses to download modules from private Git repositories over SSH. The field is
required in this dialog. The list offers the keys of the type **SSH Key**, **Login with password**
and **None** from the Key Store.

Only an **SSH Key** has an effect: Semaphore loads it into an SSH agent for the time of `init`,
and Git takes it for module sources such as `git::ssh://git@example.com/modules/vpc.git`. A key of
the type **Login with password** passes no credentials to Git. Choose **None** when the modules
need no key.

## Shared {#tfWorkspace-shared}

Makes the workspace shared. A shared workspace belongs to no template, and several templates of
the project made for the same app, Terraform or OpenTofu, can be attached to it at once: with
**Attach existing workspace** in a template, with the attach button on the Inventory page, or by
choosing the workspace in the form of a template.
Tasks of those templates then run in one workspace and, with the HTTP backend of Semaphore, read
and write one state. A workspace you share in a template stays attached to that template.

Sharing can not be undone: the box stays ticked, and a shared workspace can never belong to one
template again. **Detach** takes it from this template only, the other templates keep it. A
template can not delete a shared workspace: delete it on the Inventory page. Semaphore does not
lock the state, so do not run tasks of two templates in one shared workspace at the same time.

Leave the box empty for a workspace of one template. **Detach** does not share such a workspace:
it goes to the Inventory page, from where you can attach it to another template.
