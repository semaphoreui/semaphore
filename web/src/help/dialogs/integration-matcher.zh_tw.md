---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

比對器是針對傳入請求的條件。通過整合授權的請求，只有在執行的所有比對器都成立時才會啟動該執行，因此一個端點 URL 可以服務多個執行。

沒有比對器的執行永遠不會啟動。若要讓它在其整合放行的每個請求上啟動，請新增一個 **Match on** 為 **Always** 的比對器。

## Name {#integrationMatcherForm-name}

比對器在整合頁面上列出時所用的名稱。它不會改變比對器檢查的內容。此欄位為必填。

## Match on {#integrationMatcherForm-matchType}

比對器讀取的請求部分：

- **Header**：某個請求標頭的值。
- **Body**：請求的主體。
- **Always**：任何請求。比對器不讀取任何內容；用於在其整合放行的每個請求上啟動的執行。

## Body Data Format {#integrationMatcherForm-bodyDataType}

當 **Match on** 為 **Body** 時顯示。

主體的讀取方式：

- **JSON**：主體會被解析為 JSON，而 **Key** 是指向其中某個值的路徑。
- **String**：整個主體會被當作文字比較，不使用 **Key**。

## Key {#integrationMatcherForm-key}

當 **Match on** 為 **Always** 時不顯示。

要從請求中讀取的內容。此欄位為必填。

- 對於 **Header**：標頭的名稱，例如 `X-GitHub-Event`。大小寫無關緊要。
- 對於 **JSON** 格式的 **Body**：值的路徑，各部分以句點連接；陣列的項目寫成 `.[0]`，例如
  `repository.full_name` 或 `commits.[0].id`。
- 對於 **String** 格式的 **Body**：不使用，但表單需要一個值；請隨意輸入。

## Comparison Method {#integrationMatcherForm-method}

當 **Match on** 為 **Always** 時不顯示。

從請求讀取的值與 **Value** 的比較方式：

- **==**：兩者相等。
- **!=**：兩者不同。請求中缺少的標頭或鍵會被視為不同。
- **Contains**：從請求讀取的值包含 **Value**。

## Value {#integrationMatcherForm-value}

當 **Match on** 為 **Always** 時不顯示。

用來比較的文字，例如 `push` 或 `refs/heads/main`。比較是完全相符且區分大小寫的。JSON 主體中的數字或布林值會以其文字形式比較：
`42`、`true`。此欄位為必填。
