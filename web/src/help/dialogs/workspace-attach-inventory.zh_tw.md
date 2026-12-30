---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

將專案中已存在的工作區附加到此範本，使其連同狀態和別名出現在範本的工作區之中。
一個工作區可以同時附加到多個範本：它仍會保留在已附加的其他範本和「清單」頁面中。
附加並不會讓該工作區成為預設工作區：
在您打開它的 **Default** 開關之前，任務會繼續在預設工作區中執行。

## Workspace {#workspaceSelect-inventoryId}

要附加的工作區。此欄位為必填。清單中顯示專案中為此範本之應用程式（Terraform、OpenTofu 或 Terragrunt）建立、
且尚未附加到此範本的工作區，無論是否有其他範本附加了它們。

工作區會保留其名稱、金鑰和狀態。**Detach** 會再次將它從此範本分離：
它仍會保留在其他範本和「清單」頁面中。
