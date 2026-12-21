---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

將此工作區附加到某個範本，使其連同狀態和別名出現在該範本的工作區之中。
一個工作區可以同時附加到多個範本，而且無論附加到哪些範本，都仍留在「清單」頁面。
附加並不會讓它成為範本的預設工作區：若要如此，請開啟範本，並打開該工作區的 **Default** 開關。

## Template {#inventoryAttach-templateId}

要附加工作區的範本。此欄位為必填。清單中顯示專案中為與該工作區相同之應用程式（Terraform 或 OpenTofu）建立的範本。
伺服器會拒絕此工作區已附加到的範本。

工作區會保留其名稱、金鑰和狀態。若之後要將它從某個範本中移除，請在該範本中按下 **Detach**：
工作區仍會留在其他範本和「清單」頁面中。範本的預設工作區無法分離。
