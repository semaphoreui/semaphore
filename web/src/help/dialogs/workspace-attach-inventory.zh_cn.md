---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

将项目中已存在的工作区附加到此模板，使其连同状态和别名一起出现在模板的工作区中。
非共享工作区同一时间只属于一个模板：附加后，它会离开库存页面。一个共享工作区可以同时附加到多个模板：
它仍保留在其他模板和库存页面中。附加不会使该工作区成为默认工作区：在您点击 **Make default** 之前，
任务会继续在默认工作区中运行。

## Workspace {#workspaceSelect-inventoryId}

要附加的工作区。此字段为必填项。列表显示项目中为此模板的应用（Terraform、OpenTofu 或 Terragrunt）创建、
且不属于任何模板的工作区：在库存页面上创建的或通过 **Detach** 从其模板分离的工作区，
以及尚未附加到此模板的共享工作区。属于其他模板的工作区不会列出：请先在它所属的模板中点击 **Detach**，
或在它的对话框中勾选 **Shared**。

工作区会保留其名称、密钥和状态。**Detach** 会再次将它从此模板分离：共享工作区仍保留在其他模板中，
其他工作区则回到库存页面。
