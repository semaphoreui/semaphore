---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

将此工作区附加到一个模板，使其连同状态和别名一起出现在该模板的工作区中。
一个工作区可以同时附加到多个模板，并且无论附加到哪些模板，都仍留在库存页面。
附加不会使它成为模板的默认工作区：为此请打开模板，并开启该工作区的 **Default** 开关。

## Template {#inventoryAttach-templateId}

要附加此工作区的模板。此字段为必填项。列表显示项目中与此工作区为同一应用（Terraform 或 OpenTofu）创建的模板。
服务器会拒绝此工作区已附加到的模板。

工作区会保留其名称、密钥和状态。以后要将它从某个模板中移除，请在该模板中点击 **Detach**：
工作区仍留在其他模板和库存页面中。模板的默认工作区无法分离。
