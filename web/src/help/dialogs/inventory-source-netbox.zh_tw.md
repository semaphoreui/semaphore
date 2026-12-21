---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# 編輯 NetBox 來源

來源會從 NetBox 的裝置和虛擬機器匯入受管清單的主機和群組。每次按下 Sync 都會讀取 NetBox，主機和群組隨之保持一致。

## 名稱 {#inventorySourceForm-name}

來源的名稱，顯示在它的卡片上以及它帶來的主機旁。此欄位必填。

## NetBox 位址 {#inventorySourceNetbox-url}

NetBox 的位址，例如 `https://netbox.example.com`。此欄位為必填。

## 權杖 {#inventorySourceNetbox-key}

金鑰儲存區中類型為字串的金鑰。其中是 NetBox 的 API 權杖，唯讀權杖即可。此欄位為必填。

## 取得內容 {#inventorySourceNetbox-include}

讀取哪些記錄：裝置和虛擬機器、僅裝置或僅虛擬機器。

## 篩選 {#inventorySourceNetbox-filterAdd}

選擇記錄的條件。條件是一個參數和一個值，會依所寫原樣傳給 NetBox，例如 `status` = `active`。可以使用 NetBox 認得的任何參數，如 `has_primary_ip`、`tenant__n` 或 `cf_env`。重複的參數會取符合其任一值的記錄，不同的參數共同縮小範圍。`tag` 參數是例外：重複時，記錄必須帶有所有標籤。NetBox 不認得的參數會出錯。留空表示所有記錄。

## 分組依據 {#inventorySourceNetbox-groupBy}

用來產生群組的特徵：`site`、`role`、`platform`、`tenant`、`tag` 等清單中的項目，或欄位的路徑，例如 `custom_fields.environment`。群組名稱由特徵和值組成，例如 `site_dc1`、`role_router` 或 `environment_prod`。留空表示主機不分群組。

## 驗證憑證 {#inventorySourceNetbox-verifyCertificate}

驗證 NetBox 的憑證。如果 Semaphore 不信任該憑證，請把其憑證授權單位的憑證貼到下面的欄位，並保持驗證開啟。關閉驗證後，網路上的其他人可以冒充 NetBox 並取得權杖。

## CA 憑證 {#inventorySourceNetbox-caCert}

簽發 NetBox 憑證的憑證授權單位的根憑證，PEM 格式。當 Semaphore 伺服器尚未信任它時需要填寫。留空表示使用系統憑證。

## 連線位址 {#inventorySourceNetbox-address}

主機的哪個位址成為 `ansible_host`：主要位址或頻外位址。沒有頻外位址的主機使用主要位址。

## 主機名稱 {#inventorySourceNetbox-hostName}

主機的名稱。預設是記錄的名稱。名稱相同的記錄全部略過，該名稱會顯示在來源的卡片上。名稱中的空格、逗號、方括號和冒號會變成 `_`。

## 欄位路徑 {#inventorySourceNetbox-hostNameField}

記錄中存放名稱的欄位的路徑，例如 `custom_fields.fqdn`。該欄位為空的記錄使用記錄的名稱。此欄位為必填。

## 將平台寫入 ansible_network_os {#inventorySourceNetbox-networkOs}

把主機平台的短名稱寫入 `ansible_network_os`。預設關閉。

## 新增設定內容 {#inventorySourceNetbox-configContext}

把主機的設定內容新增為變數 `config_context`。預設關閉。

## 複數名稱 {#inventorySourceNetbox-pluralNames}

群組和變數使用複數名稱：群組為 `sites_dc1` 和 `device_roles_router`，變數為清單，`sites: [dc1]`。預設關閉，此時群組為 `site_dc1` 和 `role_router`，變數為 `site: dc1`。

## 不含前綴的群組名稱 {#inventorySourceNetbox-rawGroupNames}

群組名稱只用值：用 `router` 而不是 `role_router`。不同特徵的群組如果同名，會合併為一個群組。預設關閉。

## 自訂變數 {#inventorySourceNetbox-variableAdd}

新增一個變數，其值為記錄某個欄位的值。填寫名稱，例如 `bgp_asn`，和路徑，例如 `custom_fields.asn`。值可以是字串、數字、清單或物件。

## 檢查連線 {#inventorySourceForm-check}

用畫面上的設定讀取 NetBox，不儲存任何內容。顯示同步將帶來多少主機和群組、前幾個名稱，以及清單中已有的主機會如何。如果 NetBox 拒絕，則顯示原因。

## 依排程同步 {#inventorySourceForm-syncEnabled}

不需按下 Sync 即可同步該來源。關閉後排程暫停，間隔會保留。

## 間隔 {#inventorySourceForm-syncInterval}

一次同步結束到下一次同步之間的分鐘數，範圍為 1 到 525600。手動同步會重新開始計時。失敗的同步會在間隔之後重試。
