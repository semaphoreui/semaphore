---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

将项目中已存在的工作区附加到此模板，使其连同状态和别名一起出现在模板的工作区中。
一个工作区可以同时附加到多个模板：它仍保留在已附加的其他模板和库存页面中。
附加不会使该工作区成为默认工作区：在您开启它的 **Default** 开关之前，
任务会继续在默认工作区中运行。

## Workspace {#workspaceSelect-inventoryId}

要附加的工作区。此字段为必填项。列表显示项目中为此模板的应用（Terraform、OpenTofu 或 Terragrunt）创建、
且尚未附加到此模板的工作区，无论是否有其他模板附加了它们。

工作区会保留其名称、密钥和状态。**Detach** 会再次将它从此模板分离：
它仍保留在其他模板和库存页面中。
