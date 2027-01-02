---
form: src/components/ExecutionEnvironmentForm.vue
---

# 執行環境設定

以名稱儲存的容器映像檔，包含任務所需的工具。範本可以選擇一個環境，也可以使用專案的預設環境。Claude 和 Codex 範本不使用預設環境。只有使用 Docker 或 Kubernetes 的執行器才會在容器中執行任務。

## 名稱 {#executionEnvironment-name}

環境在清單中的名稱，在專案內唯一。此欄位必填。

## 描述 {#executionEnvironment-description}

環境的用途，顯示在清單中名稱的下方。

## Image {#executionEnvironment-image}

啟動任務容器所用的映像檔，例如 `quay.io/ansible/awx-ee:24.6.1`。此欄位必填。

既沒有標籤也沒有摘要時使用 `latest`，它可能在兩次任務之間改變，因此請指定版本。變更只對新任務生效：任務會保留建立時的映像檔。

## Pull policy {#executionEnvironment-pullPolicy}

執行器何時拉取映像檔：**Always** 表示每次任務之前，**If not present** 表示僅當執行器上沒有時，**Never** 表示從不拉取。**As set on the runner** 表示由執行器的設定決定。在 Docker 上，該設定中的 `always` 或 `never` 優先於此欄位。

無論此處如何選擇，其他專案都可以使用共用執行器上已有的私人映像檔副本。要在 Docker 上防止這種情況，請在執行器的設定中將原則設為 `always`。

## Registry credential {#executionEnvironment-registryKeyId}

本專案中的登入名稱與密碼金鑰，執行器用它登入映像檔登錄庫。公開映像檔請留空。

當映像檔換到另一個登錄庫時，金鑰會被清除，以免密碼傳送到其他主機。
