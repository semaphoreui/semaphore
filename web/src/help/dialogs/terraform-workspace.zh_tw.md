---
form: src/components/TerraformInventoryForm.vue
---

# 新增 Terraform Workspace

工作區是 Terraform、OpenTofu 或 Terragrunt 範本的清單：它指定任務在 `init` 之後選取的工作區，以及 `init` 下載私人模組時所用的金鑰。
您在範本中建立的工作區屬於該範本，並列在其**工作區**分頁中。您在「清單」頁面建立的工作區在附加到某個範本之前不屬於任何範本。
共用工作區同樣不屬於任何範本，但可以同時將多個範本附加到它。
範本的任務會在其預設工作區（**Default** 開關已打開的那一個）中執行；打開另一個工作區的開關，即可將它設為預設工作區。
點選工作區的名稱可開啟它的頁面，其中有別名和狀態歷史記錄。以鉛筆按鈕開啟時，同一個對話方塊也用來編輯工作區。

## Workspace name {#tfWorkspace-inventory}

Terraform 工作區的名稱，例如 `production`。此欄位為必填。

在執行 plan 之前，Semaphore 會以此名稱執行 `workspace select -or-create=true`，因此若工作區尚不存在就會被建立。當
`workspace list` 失敗時（例如因為後端不支援工作區），Semaphore 會略過選取步驟。

重新命名工作區並不會在 Terraform 中將其重新命名：下一個任務會選取（或建立）新名稱的工作區。

## Display name {#tfWorkspace-name}

Semaphore 為工作區顯示的名稱：在「清單」頁面、範本的工作區列表中、將工作區附加到範本時，以及任務的清單列表中。
Terraform 永遠看不到它。當多個工作區的工作區名稱相同時，可用它來區分，例如兩個都名為 `default` 的共用工作區。

在您輸入名稱之前，此欄位會跟隨 **Workspace name**。對於屬於某個範本的工作區，預設名稱為 `TEMPLATE - NAME`，
即範本名稱加上工作區名稱；對於共用工作區和在「清單」頁面建立的工作區，預設名稱就只是工作區名稱。
您輸入的名稱在工作區重新命名或設為共用時維持不變。將此欄位留空即可恢復預設名稱。
若名稱以某個範本的名稱開頭，該範本中的列表顯示時會省略範本名稱。

## SSH key for private modules {#tfWorkspace-sshKeyId}

`init` 透過 SSH 從私人 Git 儲存庫下載模組時所用的金鑰。在此對話方塊中此欄位為必填。清單中提供金鑰儲存中類型為 **SSH 金鑰**、
**使用密碼登入**和**無**的金鑰。

只有 **SSH 金鑰**會生效：在 `init` 期間，Semaphore 會將它載入 SSH 代理程式，Git 會將它用於
`git::ssh://git@example.com/modules/vpc.git` 之類的模組來源。類型為**使用密碼登入**的金鑰不會將任何憑證傳給 Git。
若模組不需要金鑰，請選擇**無**。

## Shared {#tfWorkspace-shared}

將工作區設為共用。共用工作區不屬於任何範本，專案中為相同應用程式（Terraform 或 OpenTofu）建立的多個範本可以同時附加到它：
在範本中使用 **Attach existing workspace**，或使用「清單」頁面上的附加按鈕。
這些範本的任務隨後會在同一個工作區中執行，並透過 Semaphore 的 HTTP 後端讀寫同一份狀態。
在範本中設為共用的工作區仍會附加在該範本上。

共用無法復原：核取方塊會維持勾選，共用工作區再也無法只屬於單一範本。**Detach** 只會將它從目前的範本卸離，其他範本仍會保留它。
範本無法刪除共用工作區：請在「清單」頁面刪除它。
Semaphore 不會鎖定狀態，因此請勿讓兩個範本的任務同時在同一個共用工作區中執行。

對於只屬於單一範本的工作區，請勿勾選此核取方塊。
**Detach** 不會將這樣的工作區設為共用：它會移至「清單」頁面，您可以從那裡將它附加到另一個範本。
