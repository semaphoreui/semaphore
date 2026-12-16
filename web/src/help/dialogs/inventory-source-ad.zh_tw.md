---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# 編輯 Active Directory 來源

來源會從 Active Directory 網域的電腦帳戶匯入受管理清單的主機和群組。每次按下 Sync 時都會讀取該網域，主機和群組會與網域保持一致。

## 名稱 {#inventorySourceForm-name}

來源的名稱，顯示在它的卡片上以及它帶來的主機旁。此欄位必填。

## 網域控制站 {#inventorySourceAd-servers}

網域控制站的完整 DNS 名稱，例如 `dc01.corp.example.com`。每輸入一個名稱後按 Enter。名稱必須是控制站憑證中的名稱之一，因此網域名稱或 IP 位址通常無法使用。可以加上連接埠：`dc01.corp.example.com:636`。多個控制站會依給定的順序嘗試，前一個沒有回應時使用下一個。此欄位為必填。

## 帳戶 {#inventorySourceAd-key}

金鑰儲存中類型為使用密碼登入的金鑰。其中是一個可以讀取電腦帳戶的一般網域帳戶。使用者名稱必須包含網域：`svc@corp.example.com` 或 `CORP\svc`。此欄位為必填。

## 資料夾 {#inventorySourceAd-searchBases}

要讀取的組織單位的辨別名稱，例如 `OU=Servers,DC=corp,DC=example,DC=com`。內層資料夾中的電腦也會被讀取。每個資料夾成為一個群組，內層資料夾成為以路徑命名的子群組，例如 `servers_web`。留空表示整個網域。

## 連線至 Windows 伺服器的方式 {#inventorySourceAd-windowsConnection}

Windows 主機取得哪些連線變數。WinRM (5985) 會設定 `ansible_connection: winrm`、連接埠 5985 和 NTLM。SSH 會設定 `ansible_connection: ssh` 和 `cmd` shell。不設定不會寫入任何內容，請自行在群組或主機中設定變數。非 Windows 的主機不會取得任何變數。伺服器的使用者名稱和密碼取自清單的「使用者憑證」。

## 加密 {#inventorySourceAd-encryption}

LDAPS 連線到連接埠 636。StartTLS 連線到連接埠 389，然後開啟加密。連接埠 636 被關閉時請使用 StartTLS。不支援不加密的連線。

## CA 憑證 {#inventorySourceAd-caCert}

網域的憑證授權單位的根憑證，PEM 格式。當 Semaphore 伺服器尚未信任它時需要填寫。留空表示使用系統憑證。在網域內的電腦上，`certutil -ca.cert root.cer` 可以儲存它。然後用 `certutil -encode root.cer root.pem` 將它轉換為 PEM。

## 包含已停用的電腦 {#inventorySourceAd-includeDisabled}

同時匯入在目錄中已停用的電腦帳戶。預設為關閉。

## 篩選條件 {#inventorySourceAd-filter}

選擇記錄的 LDAP 篩選條件。預設值是 `(objectCategory=computer)`。只取伺服器時使用 `(&(objectCategory=computer)(operatingSystem=*Server*))`。

## 主機名稱屬性 {#inventorySourceAd-hostNameAttribute}

主機名稱取自的目錄欄位。預設值是 `dNSHostName`。值為空的記錄會被略過。

## 額外屬性 {#inventorySourceAd-extraAttributes}

要複製到主機變數中的更多目錄欄位，變數名稱為 `ad_<名稱>`。例如 `description` 會變成 `ad_description`。

## 檢查連線 {#inventorySourceForm-check}

使用畫面上的設定讀取目錄，不儲存任何內容。顯示一次同步會帶來多少主機和群組、前幾個名稱，以及清單中已有的主機會怎樣。如果目錄拒絕，則顯示原因。

## 依排程同步 {#inventorySourceForm-syncEnabled}

不需按下 Sync 即可同步該來源。關閉後排程暫停，間隔會保留。

## 間隔 {#inventorySourceForm-syncInterval}

一次同步結束到下一次同步之間的分鐘數，範圍為 1 到 525600。手動同步會重新開始計時。失敗的同步會在間隔之後重試。使用者名稱或密碼被拒絕後，排程會停止。請更正帳戶，然後手動開始同步。
