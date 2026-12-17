---
form: src/components/TerraformInventoryForm.vue
---

# 新建 Terraform Workspace

工作区是 Terraform、OpenTofu 或 Terragrunt 模板的库存：它指定任务在 `init` 之后选择的工作区，以及
`init` 下载私有模块时使用的密钥。在模板中创建的工作区属于该模板，并列在其 **Workspaces** 标签页中。
在库存页面创建的工作区在附加到某个模板之前不属于任何模板。共享工作区同样不属于任何模板，但可以同时将多个模板附加到它。
在模板的表单中选择其中任意一种工作区，也会将其附加：库存页面的工作区成为该模板的工作区，共享工作区则附加上该模板。
模板的任务在其默认工作区中运行，
即 **Default** 开关已开启的那个；开启另一个工作区的开关，即可将其设为默认工作区。
点击工作区的名称可打开它的页面，其中包含别名和状态历史。用铅笔按钮打开同一个对话框时，可以编辑工作区。

## Workspace name {#tfWorkspace-inventory}

Terraform 工作区的名称，例如 `production`。此字段为必填项。

在执行 plan 之前，Semaphore 会使用此名称运行 `workspace select -or-create=true`，因此当工作区尚不存在时会创建它。
如果 `workspace list` 失败，例如因为后端不支持工作区，Semaphore 会跳过选择这一步。

重命名工作区不会在 Terraform 中重命名它：下一个任务会选择或创建一个使用新名称的工作区。

## Display name {#tfWorkspace-name}

Semaphore 为工作区显示的名称：在库存页面、模板的工作区列表中、将工作区附加到模板时，以及任务的库存列表中。
Terraform 永远看不到它。当多个工作区的工作区名称相同时，可以用它来区分，例如两个都名为 `default` 的共享工作区。

在您输入名称之前，此字段跟随 **Workspace name**。对于属于某个模板的工作区，默认名称为 `TEMPLATE - NAME`，
即模板的名称加上工作区名称；对于共享工作区和在库存页面创建的工作区，默认名称只是工作区名称。
您输入的名称在工作区被重命名或设为共享时保持不变。将此字段留空即可恢复默认名称。
如果名称以某个模板的名称开头，该模板中的列表显示时会去掉模板名称。

## SSH key for private modules {#tfWorkspace-sshKeyId}

`init` 通过 SSH 从私有 Git 仓库下载模块时使用的密钥。在此对话框中此字段为必填项。列表中提供密钥存储中类型为
**SSH 密钥**、**使用密码登录**和**无**的密钥。

只有 **SSH 密钥**才会起作用：Semaphore 会在 `init` 期间将其加载到 SSH 代理中，Git 会将其用于
`git::ssh://git@example.com/modules/vpc.git` 这样的模块源。类型为**使用密码登录**的密钥不会向 Git
传递任何凭据。当模块不需要密钥时，请选择**无**。

## Shared {#tfWorkspace-shared}

将工作区设为共享。共享工作区不属于任何模板，项目中为同一应用（Terraform 或 OpenTofu）创建的多个模板可以同时附加到它：
在模板中使用 **Attach existing workspace**，使用库存页面上的附加按钮，或者在模板的表单中选择该工作区。
这些模板的任务随后在同一个工作区中运行，并通过 Semaphore 的 HTTP 后端读写同一份状态。
在模板中设为共享的工作区仍然附加在该模板上。

共享无法撤销：复选框保持勾选，共享工作区再也不能只属于某一个模板。**Detach** 只将它从当前模板分离，其他模板仍保留它。
模板不能删除共享工作区：请在库存页面删除它。
Semaphore 不会锁定状态，因此不要让两个模板的任务同时在同一个共享工作区中运行。

对于只属于一个模板的工作区，请不要勾选此复选框。
**Detach** 不会将这样的工作区设为共享：它会转到库存页面，您可以从那里将它附加到另一个模板。
