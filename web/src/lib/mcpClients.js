// How each MCP client connects to the Semaphore MCP server: Streamable HTTP
// with a static "Authorization: Bearer <token>" header. Field names differ
// between clients, and a wrong one is often ignored or switches the client to
// the legacy SSE transport, which the server does not speak. Checked against
// the clients' documentation in October 2026.
//
// The project and the admin sets (MCP_SETS) are two servers for a client and
// differ only in the URL and the server name; one MCP token signs in to both.

export const TOKEN_PLACEHOLDER = '<MCP_TOKEN>';

const json = (value) => JSON.stringify(value, null, 2);

// A ${name} reference for the client to expand, built so it is not read as a JS template.
const ref = (name) => ['$', '{', name, '}'].join('');

const bearer = `Bearer ${TOKEN_PLACEHOLDER}`;

// The commands take the token from a shell variable, never as text: a token written in a
// command stays in the shell history. read -rs asks for it without echo. One line: pasted into a
// shell without bracketed paste, a second line would go into read as the token.
const TOKEN_VAR = 'SEMAPHORE_MCP_TOKEN';
const readToken = `read -rs ${TOKEN_VAR} && `;
const shellBearer = `Bearer $${TOKEN_VAR}`;
const readNote = 'The command first waits for the token: paste it and press Enter. It is not shown and stays out of the shell history.';

// The two sets of MCP tools, each its own MCP server for a client: the path of its endpoint and
// the server name in the client configs.
export const MCP_SETS = {
  project: {
    id: 'project',
    path: 'api/mcp/project',
    serverName: 'semaphore',
  },
  admin: {
    id: 'admin',
    path: 'api/mcp/admin',
    serverName: 'semaphore-admin',
  },
};

// GET /api/mcp/tools?set=…: the tools a connection to a set gets.
export const MCP_TOOLS_URL = '/api/mcp/tools';

// The icons of the tools by what they do; a tool of no known kind gets the wrench.
const TOOL_ICONS = {
  run_task: 'mdi-play-outline',
  stop_task: 'mdi-stop-circle-outline',
  confirm_task: 'mdi-check-circle-outline',
  reject_task: 'mdi-close-circle-outline',
};
const TOOL_PREFIX_ICONS = [
  ['get_', 'mdi-eye-outline'],
  ['list_', 'mdi-format-list-bulleted'],
  ['save_', 'mdi-pencil-outline'],
  ['generate_', 'mdi-plus'],
  ['delete_', 'mdi-trash-can-outline'],
];

/** The mdi icon of an MCP tool by its name. */
export function mcpToolIcon(name) {
  if (TOOL_ICONS[name]) {
    return TOOL_ICONS[name];
  }
  const prefixed = TOOL_PREFIX_ICONS.find(([prefix]) => String(name).startsWith(prefix));
  return prefixed ? prefixed[1] : 'mdi-wrench-outline';
}

/** The lang keys of the global permissions, by the catalog ID GET /api/mcp/tools names. */
export const MCP_PERMISSION_LABELS = {
  'global.users.manage': 'canManageGlobalUsers',
  'global.roles.manage': 'canManageGlobalRoles',
  'global.system.manage': 'canManageGlobalSystem',
  'global.audit.read': 'canReadGlobalAudit',
};

/** The first sentence of a tool description: up to the first ".", "!" or "?" before a space. */
export function mcpToolSummary(description) {
  const text = String(description || '').trim();
  const end = text.search(/[.!?](\s|$)/);
  return end < 0 ? text : text.slice(0, end + 1);
}

// Each client: id, name, and snippets — { title, lang, code }; note is optional.
// options.serverName — the name the client knows the server by, one per set.
export function mcpClients(url, {
  serverName: name = MCP_SETS.project.serverName,
} = {}) {
  const headers = (authorization) => ({ Authorization: authorization });
  const urlAndHeaders = () => ({
    mcpServers: {
      [name]: {
        url,
        headers: headers(bearer),
      },
    },
  });

  return [
    {
      id: 'claude-code',
      name: 'Claude Code',
      snippets: [
        {
          title: 'Command',
          lang: 'bash',
          code: `${readToken}claude mcp add --transport http --scope user ${name} ${url} --header "Authorization: ${shellBearer}"`,
        },
        {
          title: '.mcp.json in the project root',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                type: 'http',
                url,
                headers: headers(`Bearer ${ref(TOKEN_VAR)}`),
              },
            },
          }),
        },
      ],
      note: `${readNote} "type": "http" is required in .mcp.json. ${ref(TOKEN_VAR)} is read from the environment.`,
    },
    {
      id: 'cursor',
      name: 'Cursor',
      snippets: [
        {
          title: '~/.cursor/mcp.json',
          lang: 'json',
          code: json(urlAndHeaders()),
        },
      ],
    },
    {
      id: 'vscode',
      name: 'VS Code (Copilot)',
      snippets: [
        {
          title: '.mcp.json in the project root or ~/.copilot/mcp-config.json',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                type: 'http',
                url,
                headers: headers(bearer),
              },
            },
          }),
        },
        {
          title: '.vscode/mcp.json (asks for the token on start)',
          lang: 'json',
          code: json({
            inputs: [
              {
                type: 'promptString',
                id: `${name}-token`,
                description: `${name} MCP token`,
                password: true,
              },
            ],
            servers: {
              [name]: {
                type: 'http',
                url,
                headers: headers(`Bearer ${ref(`input:${name}-token`)}`),
              },
            },
          }),
        },
      ],
      note: `Servers that use ${ref('input:...')} are not passed to Copilot agent sessions; use the first file there.`,
    },
    {
      id: 'codex',
      name: 'Codex (CLI, IDE, ChatGPT desktop)',
      snippets: [
        {
          title: 'Command',
          lang: 'bash',
          code: `${readToken}export ${TOKEN_VAR} && codex mcp add ${name} --url ${url} --bearer-token-env-var ${TOKEN_VAR}`,
        },
        {
          title: '~/.codex/config.toml',
          lang: 'toml',
          code: `[mcp_servers.${name}]\nurl = "${url}"\nbearer_token_env_var = "${TOKEN_VAR}"`,
        },
      ],
      note: `${readNote} The Codex CLI, the IDE extension and ChatGPT desktop share ~/.codex/config.toml. Codex takes the token from bearer_token_env_var, not from a header, each time it starts: ${TOKEN_VAR} must be set where Codex runs.`,
    },
    {
      id: 'gemini',
      name: 'Gemini CLI',
      snippets: [
        {
          title: 'Command',
          lang: 'bash',
          code: `${readToken}gemini mcp add --transport http --scope user --header "Authorization: ${shellBearer}" ${name} ${url}`,
        },
        {
          title: '~/.gemini/settings.json',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                httpUrl: url,
                headers: headers(bearer),
              },
            },
          }),
        },
      ],
      note: `${readNote} Use "httpUrl": Gemini CLI reads a plain "url" as the legacy SSE transport.`,
    },
    {
      id: 'devin',
      name: 'Windsurf / Devin Desktop',
      snippets: [
        {
          title: '~/.config/devin/mcp_config.json',
          lang: 'json',
          code: json(urlAndHeaders()),
        },
      ],
      note: 'On Windows the file is %APPDATA%\\devin\\mcp_config.json. If an older Cascade build shows a red status, rename "url" to "serverUrl".',
    },
    {
      id: 'jetbrains',
      name: 'JetBrains (AI Assistant, Junie)',
      snippets: [
        {
          title: 'AI Assistant: Settings → Tools → AI Assistant → Model Context Protocol → Add; Junie: ~/.junie/mcp/mcp.json',
          lang: 'json',
          code: json(urlAndHeaders()),
        },
      ],
      note: 'AI Assistant connects to a remote URL from version 2025.3.',
    },
    {
      id: 'zed',
      name: 'Zed',
      snippets: [
        {
          title: 'settings.json',
          lang: 'json',
          code: json({
            context_servers: {
              [name]: {
                url,
                headers: headers(bearer),
              },
            },
          }),
        },
      ],
      note: 'Do not add "type". Environment variables are not expanded in headers.',
    },
    {
      id: 'cline',
      name: 'Cline',
      snippets: [
        {
          title: 'Command',
          lang: 'bash',
          code: `${readToken}cline mcp add ${name} ${url} --transport http --header "Authorization: ${shellBearer}" --yes`,
        },
        {
          title: 'cline_mcp_settings.json (Cline → MCP Servers → Configure)',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                type: 'streamableHttp',
                url,
                headers: headers(bearer),
                disabled: false,
              },
            },
          }),
        },
      ],
      note: `${readNote} Keep "type": "streamableHttp": without it Cline uses the legacy SSE transport.`,
    },
    {
      id: 'continue',
      name: 'Continue',
      snippets: [
        {
          title: `.continue/mcpServers/${name}.yaml`,
          lang: 'yaml',
          code: [
            `name: ${name}`,
            'version: 0.0.1',
            'schema: v1',
            'mcpServers:',
            `  - name: ${name}`,
            '    type: streamable-http',
            `    url: ${url}`,
            '    requestOptions:',
            '      headers:',
            `        Authorization: ${bearer}`,
          ].join('\n'),
        },
      ],
      note: 'For a self-signed certificate add requestOptions.caBundlePath.',
    },
    {
      id: 'claude-desktop',
      name: 'Claude Desktop (chat)',
      snippets: [
        {
          title: 'claude_desktop_config.json',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                command: 'npx',
                args: ['-y', 'mcp-remote', url, '--transport', 'http-only',
                  '--header', `Authorization:${ref('SEMAPHORE_AUTH')}`],
                env: { SEMAPHORE_AUTH: bearer },
              },
            },
          }),
        },
      ],
      note: 'The chat config does not accept a URL, so the local mcp-remote bridge connects instead. Add "--allow-http" for a plain http address; set NODE_EXTRA_CA_CERTS for a self-signed certificate. Custom connectors in Settings → Connectors connect from Anthropic\'s cloud and reach only a Semaphore open to the internet.',
    },
    {
      id: 'inspector',
      name: 'MCP Inspector',
      snippets: [
        {
          title: 'Command',
          lang: 'bash',
          code: `${readToken}npx @modelcontextprotocol/inspector --cli ${url} --transport http --header "Authorization: ${shellBearer}" --method tools/list`,
        },
      ],
      note: `${readNote} In the Inspector UI choose the Streamable HTTP transport and add the Authorization header.`,
    },
    {
      id: 'other',
      name: 'Other clients',
      snippets: [
        {
          title: 'Zoo Code (formerly Roo Code): .roo/mcp.json',
          lang: 'json',
          code: json({
            mcpServers: {
              [name]: {
                type: 'streamable-http',
                url,
                headers: headers(bearer),
              },
            },
          }),
        },
      ],
      note: `Any client that supports the Streamable HTTP transport and custom headers works: URL ${url}, header "Authorization: ${bearer}". The server does not support the legacy SSE transport or OAuth.`,
    },
  ];
}

// isPlainRemoteHttp reports whether the token would travel unencrypted over
// the network: an http address that is not the local machine.
export function isPlainRemoteHttp(url) {
  let parsed;
  try {
    parsed = new URL(url);
  } catch (e) {
    return false;
  }
  if (parsed.protocol !== 'http:') {
    return false;
  }
  return !['localhost', '127.0.0.1', '[::1]'].includes(parsed.hostname);
}
