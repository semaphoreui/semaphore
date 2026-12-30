// The servers of an mcp inventory as the form edits them, and the checks the server makes on
// them (db.McpServer.Validate), so that a mistake is shown at the field before saving.

// A name goes into the agent's config and environment: letters, digits, '-' and '_' only.
export const MCP_SERVER_NAME_PATTERN = /^[A-Za-z0-9_-]{1,64}$/;

export function isValidMcpServerName(name) {
  return MCP_SERVER_NAME_PATTERN.test(name || '');
}

// An http or https URL with a host and without credentials: a user name or password in the URL
// would be stored and shown in plain text, a token belongs in a secret of the Key Store.
export function isValidMcpServerUrl(value) {
  let url;
  try {
    url = new URL(value);
  } catch (e) {
    return false;
  }
  return ['http:', 'https:'].includes(url.protocol)
    && url.hostname !== ''
    && url.username === ''
    && url.password === '';
}

// A row of the form; `key` tells the rows apart for Vue, the caller numbers them. `tokenKeyId` is
// the secret of the Key Store with the token of the server, null for a server without one.
export function newMcpServerRow(key, server = {}) {
  return {
    key,
    id: server.id ?? null,
    name: server.name ?? '',
    url: server.url ?? '',
    enabled: server.enabled ?? true,
    tokenKeyId: server.token_key_id ?? null,
  };
}

// The rows of the servers of a loaded inventory, keyed 1…n.
export function mcpServerRows(servers) {
  return (servers || []).map((server, index) => newMcpServerRow(index + 1, server));
}

// The `mcp_servers` of a POST or PUT: the whole list, a server left out is deleted (its secret
// stays in the Key Store); a server with an id is updated, one without is created.
export function mcpServersRequest(rows) {
  return rows.map((row) => {
    const server = {
      name: row.name,
      url: row.url,
      enabled: row.enabled,
      // A cleared select gives null or undefined, the latter would be left out of the JSON.
      token_key_id: row.tokenKeyId ?? null,
    };
    if (row.id != null) {
      server.id = row.id;
    }
    return server;
  });
}
