---
form: src/views/Tokens.vue
---

# New Token

權杖讓指令碼、服務或 AI 代理能以您的身分在 Semaphore 中工作，擁有與您帳戶相同的權限。權杖分為兩種，在
**類型** 欄位中選擇：API 權杖供呼叫 Semaphore REST API 的指令碼和服務使用；MCP 權杖供 MCP 用戶端（即
AI 代理）使用，它透過 `/api/mcp/project` 或 `/api/mcp/admin` 連線到內建的 MCP 伺服器。請在請求的
`Authorization` 標頭中傳送權杖：`Bearer` 加上權杖。

完整的權杖只會在建立後立即顯示一次：請在那時複製它。之後權杖清單中只會顯示它的前幾個字元。

## 類型 {#token-type}

**API** — 供呼叫 Semaphore REST API 的指令碼和服務使用的權杖。**MCP** — 供 MCP 用戶端（即連線到內建
MCP 伺服器的 AI 代理）使用的權杖，REST API 也接受它。兩者都以您帳戶的權限執行操作。

MCP 用戶端需要 MCP 權杖：MCP 端點會拒絕 API 權杖。

當管理員已啟用 MCP 伺服器，且您擁有 PRO 席位或 Enterprise 授權時，才能選擇 **MCP** 類型。在此之前無法
選擇：欄位下方的提示會說明原因。

## Token Name {#token-name}

選填。用來在權杖清單中區分此權杖的名稱，例如使用它的腳本名稱。它不是權杖的一部分，也不會改變權杖可以執行的操作。

## Expires {#token-expires}

權杖停止運作的時間。請選擇從現在起算的一段期間；選擇 **Never** 表示權杖在被刪除之前都有效；選擇 **Custom** 則可自行選擇時間點。

永不過期的權杖在您從清單中將其刪除之前都有效。對於提供給腳本或其他服務的權杖，建議設定期間。

## Expiration date {#token-expiresAt}

當 **Expires** 為 **Custom** 時顯示。

權杖停止運作的日期和時間，採用您瀏覽器的時區。此時間點必須在未來：伺服器會拒絕已經過期的權杖。
