---
form: src/views/Tokens.vue
---

# New Token

令牌让脚本、服务或 AI 代理能够以您的身份在 Semaphore 中工作，并拥有与您的账户相同的权限。令牌分两种，
在 **类型** 字段中选择：API 令牌供调用 Semaphore REST API 的脚本和服务使用；MCP 令牌供 MCP 客户端（即
AI 代理）使用，它通过 `/api/mcp/project` 或 `/api/mcp/admin` 连接内置的 MCP 服务器。请在请求的
`Authorization` 标头中发送令牌：`Bearer` 加上令牌。

完整的令牌只在创建后立即显示一次：请在那时复制它。之后令牌列表中只显示它的前几个字符。

## 类型 {#token-type}

**API** — 供调用 Semaphore REST API 的脚本和服务使用的令牌。**MCP** — 供 MCP 客户端（即连接内置 MCP
服务器的 AI 代理）使用的令牌，REST API 也接受它。两者都以您账户的权限执行操作。

MCP 客户端需要 MCP 令牌：MCP 端点会拒绝 API 令牌。

当管理员已启用 MCP 服务器，并且您拥有 PRO 席位或 Enterprise 许可证时，才能选择 **MCP** 类型。在此之前无法
选择：字段下方的提示会说明原因。

## Token Name {#token-name}

可选。用于在令牌列表中区分此令牌的名称，例如使用它的脚本的名称。名称不是令牌的一部分，也不会改变令牌的权限。

## Expires {#token-expires}

令牌何时停止工作。可以选择从现在开始计算的一段时间，选择 **Never** 表示令牌一直有效直到被删除，或者选择
**Custom** 自行选择时间点。

永不过期的令牌会一直有效，直到您从列表中删除它。对于交给脚本或其他服务使用的令牌，建议选择一段有效期。

## Expiration date {#token-expiresAt}

当 **Expires** 为 **Custom** 时显示。

令牌停止工作的日期和时间，采用您浏览器的时区。该时间点必须在将来：服务器会拒绝创建一个已经过期的令牌。
