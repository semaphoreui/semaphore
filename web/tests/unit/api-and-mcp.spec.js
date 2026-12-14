import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import i18n from '@/plugins/i18';
import EventBus from '@/event-bus';
import mockAxios from './helpers/axiosMock';

describe('ApiAndMcp.vue', () => {
  let ApiAndMcp;
  let MCP_SETS;

  beforeAll(async () => {
    ApiAndMcp = (await import('@/views/ApiAndMcp.vue')).default;
    ({ MCP_SETS } = await import('@/lib/mcpClients'));
  });

  const available = (features, mcp) => ApiAndMcp.computed.available.call({
    features,
    systemInfo: { mcp },
  });

  it('connects MCP only when the user may use MCP and it is switched on', () => {
    expect(available({ mcp: true }, { enabled: true })).to.equal(true);
    expect(available({ mcp: false }, { enabled: true }), 'no license or Pro seat').to.equal(false);
    expect(available({}, { enabled: true }), 'a build without MCP').to.equal(false);
    expect(available({ mcp: true }, { enabled: false }), 'switched off').to.equal(false);
    expect(available({ mcp: true }, undefined), 'a server that does not report MCP').to.equal(false);
  });

  it('marks the MCP token type with PRO only while MCP is missing for want of PRO', () => {
    const needsPro = (features) => ApiAndMcp.computed.mcpNeedsPro.call({ features });
    expect(needsPro({}), 'no license or no seat').to.equal(true);
    expect(needsPro({ mcp: true }), 'MCP in the license, even if switched off').to.equal(false);
  });

  it('takes the tab from the address and changes the address with the tab', () => {
    const { get, set } = ApiAndMcp.computed.tab;
    const at = (path, canUseAdminMcp = true) => get.call({ $route: { path }, canUseAdminMcp });
    expect(at('/tokens')).to.equal('tokens');
    expect(at('/tokens/mcp/project')).to.equal('project');
    expect(at('/tokens/mcp/admin')).to.equal('admin');
    expect(at('/tokens/mcp/admin', false), 'no global permission').to.equal('tokens');
    expect(at('/tokens/mcp/project', false)).to.equal('project');
    expect(at('/tokens/mcp/project/'), 'a trailing slash').to.equal('project');
    expect(at('/tokens/'), 'a trailing slash').to.equal('tokens');

    const pushed = [];
    const ctx = (path) => ({ $route: { path }, $router: { push: (p) => pushed.push(p) } });
    set.call(ctx('/tokens'), 'project');
    set.call(ctx('/tokens/mcp/project'), 'admin');
    set.call(ctx('/tokens/mcp/admin'), 'tokens');
    set.call(ctx('/tokens'), 'tokens');
    expect(pushed).to.deep.equal(['/tokens/mcp/project', '/tokens/mcp/admin', '/tokens']);
  });

  // The router imports every page: in a full parallel run that takes longer than the default 5 s.
  it('serves the page at /tokens and its MCP tabs, and nothing at /mcp', async () => {
    const { routes } = (await import('@/router')).default.options;
    ['/tokens', '/tokens/mcp/project', '/tokens/mcp/admin'].forEach((path) => {
      expect(routes.find((r) => r.path === path).component, path).to.equal(ApiAndMcp);
    });
    expect(routes.filter((r) => r.path.startsWith('/mcp')), 'no route of the former page').to.deep.equal([]);
  }, 30000);

  it('shows the admin tab to an admin or a user with any global permission', () => {
    const can = (user) => ApiAndMcp.computed.canUseAdminMcp.call({ user });
    expect(can({ admin: true })).to.equal(true);
    expect(can({ admin: false, global_permissions: 8 }), 'read audit only').to.equal(true);
    expect(can({ admin: false, global_permissions: 0 })).to.equal(false);
    expect(can({ admin: false }), 'a server that does not report them').to.equal(false);
    expect(can(undefined), 'not loaded yet').to.equal(false);
  });

  it('offers the upgrade to PRO only to who may manage the subscription', () => {
    const can = (user) => ApiAndMcp.computed.canManageSubscription.call({ user });
    expect(can({ admin: true })).to.equal(true);
    expect(can({ admin: false, global_permissions: 16 }), 'manage subscription').to.equal(true);
    expect(can({ admin: false, global_permissions: 4 }), 'manage system only').to.equal(false);
    expect(can(undefined), 'not loaded yet').to.equal(false);
  });

  it('connects each tab to its own set', () => {
    const set = (tab) => ApiAndMcp.computed.mcpSet.call({ tab });
    expect(set('project')).to.equal(MCP_SETS.project);
    expect(set('admin')).to.equal(MCP_SETS.admin);
    expect(set('tokens'), 'a tab without a set').to.equal(MCP_SETS.project);
  });

  it('asks the tools of the set of the tab, and only on a tab with a connection', () => {
    const query = (tab, isAvailable = true) => ApiAndMcp.computed.toolsQuery.call({
      available: isAvailable, tab, mcpSet: MCP_SETS[tab] || MCP_SETS.project,
    });
    expect(query('project')).to.deep.equal({ set: 'project' });
    expect(query('admin')).to.deep.equal({ set: 'admin' });
    expect(query('tokens'), 'the tokens tab lists no tools').to.equal(null);
    expect(query('project', false), 'MCP not available').to.equal(null);
  });

  it('gives the client configs the token header and the server name of the set', () => {
    const configs = (mcpSet) => ApiAndMcp.computed.clients.call({
      endpoint: `https://semaphore.example.com/${mcpSet.path}`, mcpSet, $t: (key) => key,
    });
    const project = configs(MCP_SETS.project);
    const cursor = JSON.parse(project.find((c) => c.id === 'cursor').snippets[0].code);
    expect(Object.keys(cursor.mcpServers)).to.deep.equal(['semaphore']);
    expect(cursor.mcpServers.semaphore.headers).to.deep.equal({ Authorization: 'Bearer <MCP_TOKEN>' });

    const admin = configs(MCP_SETS.admin);
    const adminCursor = JSON.parse(admin.find((c) => c.id === 'cursor').snippets[0].code);
    expect(Object.keys(adminCursor.mcpServers)).to.deep.equal(['semaphore-admin']);
    expect(adminCursor.mcpServers['semaphore-admin']).to.deep.equal({
      url: 'https://semaphore.example.com/api/mcp/admin',
      headers: { Authorization: 'Bearer <MCP_TOKEN>' },
    });
  });

  const endpointOf = (systemInfo, mcpSet = MCP_SETS.project) => ApiAndMcp.computed.endpoint
    .call({ systemInfo, mcpSet });

  it('points the client at the endpoint of the set on the configured web host', () => {
    expect(endpointOf({ web_host: 'https://semaphore.example.com' }))
      .to.equal('https://semaphore.example.com/api/mcp/project');
    expect(endpointOf({ web_host: 'https://semaphore.example.com' }, MCP_SETS.admin))
      .to.equal('https://semaphore.example.com/api/mcp/admin');
    expect(endpointOf({})).to.equal(new URL('api/mcp/project', document.baseURI).href);
    expect(endpointOf({}, MCP_SETS.admin)).to.equal(new URL('api/mcp/admin', document.baseURI).href);
  });

  it('keeps the path of web_host and does not double the slash', () => {
    const endpoint = (webHost, set) => endpointOf({ web_host: webHost }, set);
    expect(endpoint('https://example.com/semaphore')).to.equal('https://example.com/semaphore/api/mcp/project');
    expect(endpoint('https://example.com/semaphore/')).to.equal('https://example.com/semaphore/api/mcp/project');
    expect(endpoint('https://example.com/semaphore/', MCP_SETS.admin))
      .to.equal('https://example.com/semaphore/api/mcp/admin');
    expect(endpoint('https://example.com/')).to.equal('https://example.com/api/mcp/project');
    expect(endpoint('not a url'), 'an unparsable web_host')
      .to.equal(new URL('api/mcp/project', document.baseURI).href);
  });
});

describe('Tokens.vue both kinds', () => {
  let Tokens;

  beforeAll(async () => {
    Tokens = (await import('@/views/Tokens.vue')).default;
  });

  it('revokes a token of its kind only', () => {
    const single = (itemType) => Tokens.methods.getSingleItemUrl.call({ itemType, itemId: 'abcdefgh' });
    expect(single('api')).to.equal('/api/user/tokens/abcdefgh?type=api');
    expect(single('mcp')).to.equal('/api/user/tokens/abcdefgh?type=mcp');
    expect(Tokens.methods.getEventName.call({})).to.equal('i-token');
  });

  it('lets every user revoke their own tokens, whatever the project role', () => {
    expect(Tokens.methods.allowActions.call({ can: () => false, isAdmin: false })).to.equal(true);
  });

  it('offers MCP in the new token dialog only while MCP is available', () => {
    const types = (mcpUnavailable) => Tokens.computed.tokenTypes.call({ mcpUnavailable })
      .map((t) => [t.value, t.title, t.props.disabled]);
    expect(types('')).to.deep.equal([['api', 'API', false], ['mcp', 'MCP', false]]);
    expect(types('MCP tokens need a PRO seat')).to.deep.equal([['api', 'API', false], ['mcp', 'MCP', true]]);
  });
});

describe('lib/mcpClients', () => {
  let mcpClients;
  let isPlainRemoteHttp;
  let MCP_SETS;

  beforeAll(async () => {
    ({ mcpClients, isPlainRemoteHttp, MCP_SETS } = await import('@/lib/mcpClients'));
  });

  const url = 'https://semaphore.example.com/api/mcp/project';
  const byId = (id) => mcpClients(url).find((c) => c.id === id);
  const parsed = (id, i = 0) => JSON.parse(byId(id).snippets[i].code);

  it('gives every client a unique id and the endpoint in its snippets', () => {
    const clients = mcpClients(url);
    expect(new Set(clients.map((c) => c.id)).size).to.equal(clients.length);
    clients.forEach((c) => {
      expect(c.snippets.length, c.id).to.be.above(0);
      expect(c.snippets.some((s) => s.code.includes(url)), c.id).to.equal(true);
      c.snippets.filter((s) => s.lang === 'json').forEach((s) => {
        expect(() => JSON.parse(s.code), `${c.id}: ${s.title}`).to.not.throw();
      });
    });
  });

  it('uses the field names each client expects for Streamable HTTP', () => {
    expect(parsed('claude-code', 1).mcpServers.semaphore.type).to.equal('http');
    expect(parsed('gemini', 1).mcpServers.semaphore).to.have.property('httpUrl', url)
      .and.not.have.property('url');
    expect(parsed('cline', 1).mcpServers.semaphore.type).to.equal('streamableHttp');
    expect(parsed('zed').context_servers.semaphore).to.not.have.property('type');
    expect(parsed('vscode', 1).servers.semaphore.type).to.equal('http');
    expect(parsed('cursor').mcpServers.semaphore).to.have.property('url', url);
  });

  it('configures Codex in TOML without a headers key', () => {
    const toml = byId('codex').snippets[1].code;
    expect(toml).to.contain('[mcp_servers.semaphore]');
    expect(toml).to.contain('bearer_token_env_var');
    expect(toml).to.not.contain('headers');
  });

  it('connects Claude Desktop through the mcp-remote bridge', () => {
    const server = parsed('claude-desktop').mcpServers.semaphore;
    expect(server.command).to.equal('npx');
    expect(server.args).to.include('mcp-remote').and.include(url);
    expect(server).to.not.have.property('url');
  });

  it('sends the token header only, never the headers that once asked for groups of tools', () => {
    mcpClients(url).forEach((c) => {
      c.snippets.forEach((s) => {
        expect(s.code, `${c.id}: ${s.title}`).to.not.contain('X-Semaphore-MCP');
      });
      expect(c.note || '', c.id).to.not.contain('X-Semaphore-MCP');
    });
    const headersOf = (id, i, path) => path.reduce((o, k) => o[k], parsed(id, i)).headers;
    const server = ['mcpServers', 'semaphore'];
    [['cursor', 0, server], ['vscode', 0, server], ['gemini', 1, server], ['devin', 0, server],
      ['jetbrains', 0, server], ['zed', 0, ['context_servers', 'semaphore']], ['cline', 1, server],
      ['other', 0, server]].forEach(([id, i, path]) => {
      expect(headersOf(id, i, path), `${id} ${i}`).to.deep.equal({ Authorization: 'Bearer <MCP_TOKEN>' });
    });
  });

  it('translates the titles and notes, and keeps paths, commands and names of client menus', () => {
    const asKey = (key, values) => `[${key}${values ? ` ${Object.values(values).join(' ')}` : ''}]`;
    const translated = mcpClients(url, { t: asKey });
    const claude = translated.find((c) => c.id === 'claude-code');
    expect(claude.snippets.map((s) => s.title)).to.deep.equal(['[mcp_snippet_command]', '[mcp_snippet_in_project_root .mcp.json]']);
    const variable = ['$', '{SEMAPHORE_MCP_TOKEN}'].join('');
    expect(claude.note).to.equal(`[mcp_note_read_token] [mcp_note_claude_code ${variable}]`);
    expect(translated.find((c) => c.id === 'other').name).to.equal('[mcp_client_other]');
    expect(translated.find((c) => c.id === 'jetbrains').snippets[0].title).to.contain('Settings → Tools');
    translated.forEach((c) => c.snippets.forEach((s) => expect(s.code, c.id).to.not.match(/\[mcp_(note|snippet|client)_/)));

    // Without a translator the text is English, as it was written in the code before.
    expect(byId('claude-code').note).to.equal('The command first waits for the token: paste it and press Enter. It is '
      + 'not shown and stays out of the shell history. "type": "http" is required in .mcp.json. '
      + `${variable} is read from the environment.`);
    expect(byId('vscode').snippets[1].title).to.equal('.vscode/mcp.json (asks for the token on start)');
    expect(byId('other').snippets[0].title).to.equal('Zoo Code (formerly Roo Code): .roo/mcp.json');
  });

  it('keeps the token out of the commands: the shell reads it into a variable without echo', () => {
    const commands = mcpClients(url).flatMap((c) => c.snippets.filter((s) => s.lang === 'bash')
      .map((s) => [c.id, s.code]));
    expect(commands.map(([id]) => id)).to.deep.equal(['claude-code', 'codex', 'gemini', 'cline', 'inspector']);
    // One line: pasted without bracketed paste, a second line would go into read as the token,
    // and the token pasted next would run as a command and stay in the history.
    commands.forEach(([id, code]) => {
      expect(code, id).to.not.contain('\n');
      expect(code, id).to.not.contain('<MCP_TOKEN>');
      expect(code, id).to.match(/^read -rs SEMAPHORE_MCP_TOKEN && /);
      if (id !== 'codex') {
        expect(code, id).to.contain('"Authorization: Bearer $SEMAPHORE_MCP_TOKEN"');
      }
    });
    expect(byId('codex').snippets[0].code).to.contain('--bearer-token-env-var SEMAPHORE_MCP_TOKEN');
  });

  describe('tool list', () => {
    let mcpToolIcon;
    let mcpToolSummary;

    beforeAll(async () => {
      ({ mcpToolIcon, mcpToolSummary } = await import('@/lib/mcpClients'));
    });

    it('picks the icon of a tool by what it does', () => {
      expect(mcpToolIcon('get_task')).to.equal('mdi-eye-outline');
      expect(mcpToolIcon('list_tasks')).to.equal('mdi-format-list-bulleted');
      expect(mcpToolIcon('save_template')).to.equal('mdi-pencil-outline');
      expect(mcpToolIcon('generate_ssh_key')).to.equal('mdi-plus');
      expect(mcpToolIcon('delete_user')).to.equal('mdi-trash-can-outline');
      expect(mcpToolIcon('run_task')).to.equal('mdi-play-outline');
      expect(mcpToolIcon('stop_task')).to.equal('mdi-stop-circle-outline');
      expect(mcpToolIcon('confirm_task')).to.equal('mdi-check-circle-outline');
      expect(mcpToolIcon('reject_task')).to.equal('mdi-close-circle-outline');
      expect(mcpToolIcon('save_user_global_roles'), 'a prefix').to.equal('mdi-pencil-outline');
      expect(mcpToolIcon('run_workflow'), 'only run_task plays').to.equal('mdi-wrench-outline');
      expect(mcpToolIcon('something_new'), 'the fallback').to.equal('mdi-wrench-outline');
      expect(mcpToolIcon(undefined), 'the fallback').to.equal('mdi-wrench-outline');
    });

    it('shortens a description to its first sentence', () => {
      expect(mcpToolSummary('Returns a task. With its stages.')).to.equal('Returns a task.');
      expect(mcpToolSummary('Lists tasks: get_task.output shows more. Then this.'), 'a dot inside a word')
        .to.equal('Lists tasks: get_task.output shows more.');
      expect(mcpToolSummary('Stops it! Now.')).to.equal('Stops it!');
      expect(mcpToolSummary('No full stop')).to.equal('No full stop');
      expect(mcpToolSummary('Ends here.')).to.equal('Ends here.');
      expect(mcpToolSummary('')).to.equal('');
      expect(mcpToolSummary(undefined)).to.equal('');
    });
  });

  describe('server name', () => {
    const adminUrl = 'https://semaphore.example.com/api/mcp/admin';
    const admin = () => mcpClients(adminUrl, { serverName: MCP_SETS.admin.serverName });

    it('names the server semaphore by default and semaphore-admin for the admin set', () => {
      expect(MCP_SETS.project.serverName).to.equal('semaphore');
      expect(MCP_SETS.admin.serverName).to.equal('semaphore-admin');
      expect(mcpClients(url, { serverName: 'semaphore' }), 'the default name').to.deep.equal(mcpClients(url));
    });

    it('uses the server name of the set everywhere a client names the server', () => {
      // The Inspector command connects once and names no server.
      admin().filter((c) => c.id !== 'inspector').forEach((c) => {
        c.snippets.forEach((s) => {
          expect(s.code, `${c.id}: ${s.title}`).to.contain('semaphore-admin');
          const rest = s.code.split(adminUrl).join('').split('semaphore-admin').join('');
          expect(rest, `${c.id}: ${s.title}`).to.not.match(/semaphore/);
        });
      });
    });

    it('keys the JSON configs by the server name', () => {
      const keys = (id, i, path) => {
        const client = admin().find((c) => c.id === id);
        return Object.keys(path.reduce((o, k) => o[k], JSON.parse(client.snippets[i].code)));
      };
      [['claude-code', 1, 'mcpServers'], ['cursor', 0, 'mcpServers'], ['vscode', 0, 'mcpServers'],
        ['vscode', 1, 'servers'], ['gemini', 1, 'mcpServers'], ['devin', 0, 'mcpServers'],
        ['jetbrains', 0, 'mcpServers'], ['zed', 0, 'context_servers'], ['cline', 1, 'mcpServers'],
        ['claude-desktop', 0, 'mcpServers'], ['other', 0, 'mcpServers']].forEach(([id, i, key]) => {
        expect(keys(id, i, [key]), `${id} ${i}`).to.deep.equal(['semaphore-admin']);
      });
      const codex = admin().find((c) => c.id === 'codex');
      expect(codex.snippets[0].code).to.contain('codex mcp add semaphore-admin --url');
      expect(codex.snippets[1].code).to.contain('[mcp_servers.semaphore-admin]');
      expect(admin().find((c) => c.id === 'claude-code').snippets[0].code)
        .to.contain(`--scope user semaphore-admin ${adminUrl}`);
    });
  });

  it('warns about plain http only for a remote address', () => {
    expect(isPlainRemoteHttp('http://semaphore.internal:3000/api/mcp')).to.equal(true);
    expect(isPlainRemoteHttp('https://semaphore.internal/api/mcp')).to.equal(false);
    expect(isPlainRemoteHttp('http://localhost:3000/api/mcp')).to.equal(false);
    expect(isPlainRemoteHttp('http://127.0.0.1:3000/api/mcp')).to.equal(false);
    expect(isPlainRemoteHttp('not a url')).to.equal(false);
  });
});

describe('ApiAndMcp.vue connection tabs', () => {
  let ApiAndMcp;
  let http;
  const wrappers = [];

  beforeAll(async () => {
    ApiAndMcp = (await import('@/views/ApiAndMcp.vue')).default;
  });

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
    wrappers.splice(0).forEach((w) => w.unmount());
  });

  // tools answers GET /api/mcp/tools: a function of the request config, or what it returns.
  async function mountAt(path, tools = { tools: [] }) {
    http.respond((config) => {
      if (config.url !== '/api/mcp/tools') {
        return [];
      }
      return typeof tools === 'function' ? tools(config) : tools;
    });
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push(path);
    const wrapper = mount(ApiAndMcp, {
      props: {
        user: { admin: true },
        systemInfo: { features: { mcp: true }, mcp: { enabled: true }, web_host: 'https://semaphore.example.com' },
      },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(wrapper);
    await new Promise((resolve) => { setTimeout(resolve, 0); });
    return wrapper;
  }

  const codes = (wrapper) => wrapper.findAll('pre').map((w) => w.text());

  it('shows the admin set at /api/mcp/admin with the token header only', async () => {
    const wrapper = await mountAt('/tokens/mcp/admin');
    expect(wrapper.find('[data-testid="mcp-connect-admin"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="mcp-intro"]').text()).to.contain('administering the server');
    expect(codes(wrapper)[0]).to.contain('--scope user semaphore-admin https://semaphore.example.com/api/mcp/admin');
    expect(codes(wrapper).join('\n')).to.not.contain('X-Semaphore-MCP');
    expect(wrapper.find('[data-testid="mcp-connect-admin"] input[type="checkbox"]').exists(), 'no switches').to.equal(false);
    expect(wrapper.findAll('[data-testid="api-and-mcp-tabs"] .v-tab').map((w) => w.attributes('value')), 'no settings tab')
      .to.deep.equal(['tokens', 'project', 'admin']);
  });

  it('shows the project set at /api/mcp/project without the admin lines', async () => {
    const wrapper = await mountAt('/tokens/mcp/project');
    expect(wrapper.find('[data-testid="mcp-connect-project"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="mcp-intro"]').text()).to.contain('work inside a project');
    expect(codes(wrapper)[0]).to.contain('--scope user semaphore https://semaphore.example.com/api/mcp/project');
    expect(codes(wrapper).join('\n')).to.not.contain('X-Semaphore-MCP');
    expect(http.requests.map((r) => r.url), 'no MCP settings to read').to.not.include('/api/mcp/settings');
  });

  it('gives the configs one column, eight of twelve from md', async () => {
    const wrapper = await mountAt('/tokens/mcp/project');
    const columns = wrapper.find('[data-testid="mcp-connect-project"] .v-row').findAll(':scope > .v-col');
    expect(columns).to.have.length(1);
    expect(columns[0].find('[data-testid="mcp-connection-title"]').exists()).to.equal(true);
    expect(columns[0].classes()).to.include.members(['v-col--cols-12', 'v-col--cols-md-8']);
  });
});

describe('ApiAndMcp.vue tool list', () => {
  let ApiAndMcp;
  let http;
  let httpError;
  const wrappers = [];
  const tool = (name, description = `Does ${name}. More words that the page leaves out.`) => ({
    name, description, read_only: true, destructive: false, available: true,
  });
  // A tool GET /api/mcp/tools lists as not available for the reason, and the missing permission.
  const off = (name, reason, permission) => ({
    ...tool(name), available: false, reason, ...(permission ? { permission } : {}),
  });

  beforeAll(async () => {
    ApiAndMcp = (await import('@/views/ApiAndMcp.vue')).default;
    ({ httpError } = await import('./helpers/axiosMock'));
  });

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
    wrappers.splice(0).forEach((w) => w.unmount());
  });

  const settle = () => new Promise((resolve) => { setTimeout(resolve, 0); });

  async function mountAt(path, tools) {
    http.respond((config) => (config.url === '/api/mcp/tools' ? tools(config) : []));
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push(path);
    const wrapper = mount(ApiAndMcp, {
      props: {
        user: { admin: true },
        systemInfo: { features: { mcp: true }, mcp: { enabled: true }, web_host: 'https://semaphore.example.com' },
      },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(wrapper);
    await settle();
    return wrapper;
  }

  const toolRequests = () => http.requests.filter((r) => r.url === '/api/mcp/tools');
  const names = (wrapper) => wrapper.findAll('[data-testid="mcp-tool-name"]').map((w) => w.text());
  const count = (wrapper) => String(wrapper.findAll('[data-testid="mcp-tool"]').length);

  it('renders the tools of the answer with their icons and first sentences', async () => {
    const wrapper = await mountAt('/tokens/mcp/project', () => ({
      tools: [tool('get_project'), tool('list_projects'), tool('save_project'), tool('run_task'),
        tool('delete_task', 'Deletes a task!  And its output.')],
    }));
    expect(names(wrapper)).to.deep.equal(['get_project', 'list_projects', 'save_project', 'run_task', 'delete_task']);
    expect(count(wrapper)).to.equal('5');
    expect(wrapper.find('[data-testid="mcp-tools-title"]').text()).to.equal('Tools');
    const items = wrapper.findAll('[data-testid="mcp-tool"]');
    expect(items[0].attributes('title'), 'no hover text').to.equal(undefined);
    expect(items[0].text()).to.contain('Does get_project.');
    expect(items[0].text()).to.not.contain('More words');
    expect(items[4].text()).to.contain('Deletes a task!');
    const icons = wrapper.findAll('[data-testid="mcp-tool-icon"]').map((w) => w.classes());
    expect(icons[0]).to.include('mdi-eye-outline');
    expect(icons[1]).to.include('mdi-format-list-bulleted');
    expect(icons[3]).to.include('mdi-play-outline');
    expect(icons[4]).to.include('mdi-trash-can-outline');
    expect(wrapper.find('[data-testid="mcp-tools-loading"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="mcp-tools-error"]').exists()).to.equal(false);
  });

  it('asks for the set of the tab only, once', async () => {
    const wrapper = await mountAt('/tokens/mcp/project', () => ({ tools: [tool('list_projects'), tool('run_task')] }));
    expect(toolRequests().map((r) => r.params)).to.deep.equal([{ set: 'project' }]);
    expect(names(wrapper)).to.deep.equal(['list_projects', 'run_task']);
    expect(count(wrapper)).to.equal('2');
  });

  it('asks for the admin set on the admin tab', async () => {
    const wrapper = await mountAt('/tokens/mcp/admin', () => ({ tools: [tool('list_users')] }));
    expect(toolRequests().map((r) => r.params)).to.deep.equal([{ set: 'admin' }]);
    expect(names(wrapper)).to.deep.equal(['list_users']);
  });

  it('asks nothing on the tokens tab', async () => {
    await mountAt('/tokens', () => ({ tools: [] }));
    expect(toolRequests()).to.deep.equal([]);
  });

  it('shows the error of a failed request instead of the list', async () => {
    const wrapper = await mountAt('/tokens/mcp/project', () => {
      throw httpError(403, { error: 'The MCP server needs a Pro seat' });
    });
    const alert = wrapper.find('[data-testid="mcp-tools-error"]');
    expect(alert.exists()).to.equal(true);
    expect(alert.text()).to.contain('Could not load the tools of this connection');
    expect(alert.text()).to.contain('The MCP server needs a Pro seat');
    expect(names(wrapper)).to.deep.equal([]);
    expect(wrapper.findAll('[data-testid="mcp-tool"]').length).to.equal(0);
  });

  it('greys out a tool that is not available and names the missing permission in a badge', async () => {
    const wrapper = await mountAt('/tokens/mcp/admin', () => ({
      tools: [tool('list_project_members'), off('list_users', 'permission', 'global.users.manage'),
        off('list_new_things', 'permission', 'global.new.manage')],
    }));
    const items = wrapper.findAll('[data-testid="mcp-tool"]');
    expect(names(wrapper), 'every tool, in the order of the answer').to.deep.equal([
      'list_project_members', 'list_users', 'list_new_things',
    ]);
    expect(items.map((w) => w.attributes('data-available'))).to.deep.equal(['true', 'false', 'false']);
    const reason = (w) => w.find('[data-testid="mcp-tool-reason"]');
    expect(reason(items[0]).exists()).to.equal(false);
    expect(reason(items[1]).text(), 'the translated name of the permission').to.equal('Missing permission: Can manage users');
    expect(reason(items[2]).text(), 'an unknown permission by its ID').to.equal('Missing permission: global.new.manage');
    items.slice(1).forEach((item) => {
      expect(reason(item).classes()).to.include('v-chip--size-x-small');
      expect(item.find('[data-testid="mcp-tool-name"]').classes()).to.include('text-disabled');
      expect(item.find('[data-testid="mcp-tool-icon"]').classes()).to.include('text-disabled');
      expect(item.find('[data-testid="mcp-tool-icon"]').classes()).to.not.include('text-primary');
      expect(item.find('.ApiAndMcp__toolSummary').classes()).to.include('text-disabled');
      expect(item.find('.ApiAndMcp__toolSummary').classes()).to.not.include('text-medium-emphasis');
    });
  });

  it('draws an available tool as before: primary icon, medium-emphasis summary, no badge', async () => {
    const wrapper = await mountAt('/tokens/mcp/project', () => ({ tools: [tool('list_projects')] }));
    const item = wrapper.find('[data-testid="mcp-tool"]');
    expect(item.find('[data-testid="mcp-tool-reason"]').exists()).to.equal(false);
    expect(item.find('[data-testid="mcp-tool-name"]').classes()).to.not.include('text-disabled');
    expect(item.find('[data-testid="mcp-tool-icon"]').classes()).to.include('text-primary');
    expect(item.find('[data-testid="mcp-tool-icon"]').classes()).to.not.include('text-disabled');
    expect(item.find('.ApiAndMcp__toolSummary').classes()).to.include('text-medium-emphasis');
    expect(item.find('.ApiAndMcp__toolSummary').classes()).to.not.include('text-disabled');
  });

  it('asks again when the tab changes to the other set', async () => {
    const wrapper = await mountAt('/tokens/mcp/project', (config) => ({ tools: [tool(`list_${config.params.set}`)] }));
    expect(names(wrapper)).to.deep.equal(['list_project']);
    await wrapper.vm.$router.push('/tokens/mcp/admin');
    await settle();
    expect(toolRequests().map((r) => r.params)).to.deep.equal([{ set: 'project' }, { set: 'admin' }]);
    expect(names(wrapper)).to.deep.equal(['list_admin']);
  });

  // The admin set never shows the project tools under its connection while its own load.
  it('drops the tools of the former set at once when the tab changes', async () => {
    let answerAdmin;
    const wrapper = await mountAt('/tokens/mcp/project', (config) => (config.params.set === 'admin'
      ? new Promise((resolve) => { answerAdmin = resolve; })
      : { tools: [tool('list_projects')] }));
    expect(names(wrapper)).to.deep.equal(['list_projects']);
    await wrapper.vm.$router.push('/tokens/mcp/admin');
    await settle();
    expect(names(wrapper), 'nothing of the project set while the admin set loads').to.deep.equal([]);
    answerAdmin({ tools: [tool('list_users')] });
    await settle();
    expect(names(wrapper)).to.deep.equal(['list_users']);
  });

  it('shows the progress line while the list loads', async () => {
    let answer;
    const wrapper = await mountAt('/tokens/mcp/project', () => new Promise((resolve) => { answer = resolve; }));
    const state = () => wrapper.find('[data-testid="mcp-tools"]').attributes('data-state');
    expect(wrapper.find('[data-testid="mcp-tools-loading"]').exists()).to.equal(true);
    expect(state()).to.equal('loading');
    answer({ tools: [tool('list_projects')] });
    await settle();
    expect(wrapper.find('[data-testid="mcp-tools-loading"]').exists()).to.equal(false);
    expect(names(wrapper)).to.deep.equal(['list_projects']);
    expect(state()).to.equal('ready');
  });

  it('marks the tool list empty or failed', async () => {
    const empty = await mountAt('/tokens/mcp/project', () => ({ tools: [] }));
    expect(empty.find('[data-testid="mcp-tools"]').attributes('data-state')).to.equal('empty');
    const failed = await mountAt('/tokens/mcp/project', () => { throw httpError(500, { error: 'down' }); });
    expect(failed.find('[data-testid="mcp-tools"]').attributes('data-state')).to.equal('error');
  });
});

describe('ApiAndMcp.vue tokens and banners', () => {
  let ApiAndMcp;
  let http;
  const wrappers = [];

  beforeAll(async () => {
    ApiAndMcp = (await import('@/views/ApiAndMcp.vue')).default;
  });

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
    wrappers.splice(0).forEach((w) => w.unmount());
  });

  // tokens is the list GET /api/user/tokens answers, as the server orders it: newest first.
  async function mountWith(systemInfo, tokens = [], user = { admin: true }, path = '/tokens') {
    http.respond((config) => (config.url === '/api/user/tokens' ? tokens : []));
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push(path);
    const wrapper = mount(ApiAndMcp, {
      props: { user, systemInfo },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(wrapper);
    await new Promise((resolve) => { setTimeout(resolve, 0); });
    return wrapper;
  }

  const has = (wrapper, id) => wrapper.find(`[data-testid="${id}"]`).exists();
  const apiToken = {
    id: 'apitoken', name: 'ci', type: 'api', created: '2026-11-01T10:00:00Z',
  };
  const mcpToken = {
    id: 'mcptoken', name: 'agent', type: 'mcp', created: '2026-11-20T10:00:00Z',
  };
  const mcpOn = { features: { mcp: true }, mcp: { enabled: true } };
  const settle = () => new Promise((resolve) => { setTimeout(resolve, 0); });

  it('lists the API and MCP tokens from one route in one table, with their type', async () => {
    const wrapper = await mountWith(mcpOn, [mcpToken, apiToken]);
    const gets = http.requests.filter((r) => r.method === 'get').map((r) => r.url);
    expect(gets).to.deep.equal(['/api/user/tokens'], 'one list for every kind');
    expect(wrapper.find('[data-testid="tokens-title"]').text()).to.equal('API and MCP');
    expect(has(wrapper, 'api-and-mcp-tab-tokens')).to.equal(true);
    expect(has(wrapper, 'tokens-new')).to.equal(true);
    expect(has(wrapper, 'tokens-apiReference')).to.equal(true);
    expect(wrapper.findAll('[data-testid="tokens-rowType"]').map((w) => w.text())).to.deep.equal(['MCP', 'API']);
  });

  it('revokes each token of its kind only', async () => {
    const wrapper = await mountWith(mcpOn, [mcpToken, apiToken]);
    const deletes = () => http.requests.filter((r) => r.method === 'delete').map((r) => r.url);
    const row = (i) => wrapper.findAll('[data-testid="tokens-rowDelete"]')[i];
    await row(0).trigger('click');
    await settle();
    await row(1).trigger('click');
    expect(deletes()).to.deep.equal(['/api/user/tokens/mcptoken?type=mcp', '/api/user/tokens/apitoken?type=api']);
  });

  it('creates a token of the chosen kind on the one route and shows its value', async () => {
    const wrapper = await mountWith(mcpOn, []);
    const issued = {
      id: 'mcptoken-full-value', name: 'agent', type: 'mcp', created: '2026-11-21T10:00:00Z',
    };
    http.respond((config) => {
      if (config.method === 'post') return issued;
      return config.url === '/api/user/tokens' ? [{ ...issued, id: 'mcptoken' }] : [];
    });
    const tokens = wrapper.findComponent({ name: 'Tokens' });
    tokens.vm.newToken();
    tokens.vm.newTokenType = 'mcp';
    tokens.vm.newTokenName = 'agent';
    await tokens.vm.createToken();
    await settle();

    const post = http.requests.find((r) => r.method === 'post');
    expect(post.url).to.equal('/api/user/tokens');
    expect(post.data).to.deep.equal({ type: 'mcp', expires_at: null, name: 'agent' });
    // The new row holds the full value, hidden until the user asks to see it.
    expect(has(wrapper, 'tokens-rowToken')).to.equal(false);
    await wrapper.find('[data-testid="tokens-rowShow"]').trigger('click');
    expect(wrapper.find('[data-testid="tokens-rowToken"]').text()).to.equal('mcptoken-full-value');
  });

  it('keeps existing MCP tokens available for revocation without a license', async () => {
    const list = await mountWith({ features: {}, mcp: { enabled: true } }, [mcpToken]);
    expect(has(list, 'api-and-mcp-tabs')).to.equal(true);
    expect(has(list, 'tokens-rowDelete')).to.equal(true);
    expect(has(list, 'proFeatureEmpty')).to.equal(false);
  });

  it('explains the missing MCP token option for each plan and server setting', async () => {
    const wrapper = await mountWith(mcpOn);
    const reason = () => wrapper.findComponent({ name: 'Tokens' }).props('mcpUnavailable');
    expect(reason()).to.equal('');
    await wrapper.setProps({ systemInfo: { features: {}, plan_tier: '' } });
    expect(reason()).to.equal(i18n.global.t('mcp_token_needs_pro'));
    await wrapper.setProps({ systemInfo: { features: {}, plan_tier: 'pro', mcp: { enabled: true } } });
    expect(reason()).to.equal(i18n.global.t('mcp_token_needs_pro_seat'));
    await wrapper.setProps({ systemInfo: { features: {}, plan_tier: 'pro', mcp: { enabled: false } } });
    expect(reason()).to.equal(i18n.global.t('mcp_token_switched_off'));
  });

  ['project', 'admin'].forEach((tab) => {
    it(`describes ${tab} MCP without a license and requests no tools`, async () => {
      const wrapper = await mountWith({ features: {} }, [], { admin: true }, `/tokens/mcp/${tab}`);
      const title = wrapper.get('[data-testid="proFeatureEmpty-title"]').text();
      expect(title).to.contain(i18n.global.t(`mcp_tab_${tab}`));
      expect(title).to.contain('PRO');
      expect(wrapper.get('[data-testid="proFeatureEmpty-text"]').text())
        .to.equal(i18n.global.t(`mcp_intro_${tab}`));
      expect(has(wrapper, 'proFeatureEmpty-upgrade')).to.equal(true);
      expect(has(wrapper, `mcp-connect-${tab}`)).to.equal(false);
      expect(has(wrapper, 'tokens-new')).to.equal(false);
      expect(http.requests).to.have.length(0);
    });
  });

  it('opens the MCP subscription dialog for a subscription manager', async () => {
    const wrapper = await mountWith({ features: {} }, [], { global_permissions: 16 }, '/tokens/mcp/admin');
    const events = [];
    const listener = (event) => events.push(event);
    EventBus.$on('i-subscription', listener);
    try {
      await wrapper.get('[data-testid="proFeatureEmpty-upgrade"]').trigger('click');
      expect(events).to.deep.equal([{ feature: 'mcp' }]);
    } finally {
      EventBus.$off('i-subscription', listener);
    }
  });

  it('directs users without subscription permissions to an admin', async () => {
    const wrapper = await mountWith({ features: {} }, [], { global_permissions: 8 }, '/tokens/mcp/admin');
    expect(has(wrapper, 'proFeatureEmpty-contactAdmin')).to.equal(true);
    expect(has(wrapper, 'proFeatureEmpty-upgrade')).to.equal(false);
  });

  it('asks for a Pro seat on a licensed server and lets admins assign it', async () => {
    const wrapper = await mountWith({
      features: { mcp: false },
      plan_tier: 'pro',
      mcp: { enabled: true },
    }, [], { admin: false, pro: false }, '/tokens/mcp/project');
    expect(wrapper.get('[data-testid="proFeatureEmpty-askProUser"]').text())
      .to.equal(i18n.global.t('contact_admin_to_make_pro_user'));
    expect(has(wrapper, 'mcp-assign-pro-seat')).to.equal(false);
    expect(has(wrapper, 'proFeatureEmpty-upgrade')).to.equal(false);

    await wrapper.setProps({ user: { admin: true, pro: false } });
    expect(wrapper.get('[data-testid="mcp-assign-pro-seat"]').attributes('href')).to.equal('/users');
    expect(has(wrapper, 'proFeatureEmpty-upgrade')).to.equal(false);
    expect(http.requests).to.have.length(0);
  });

  it('lets the user add a token only once the list is loaded', async () => {
    let answer;
    http.respond(() => new Promise((resolve) => { answer = resolve; }));
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push('/tokens');
    const wrapper = mount(ApiAndMcp, {
      props: { user: { admin: true }, systemInfo: mcpOn },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(wrapper);
    await settle();
    const button = () => wrapper.find('[data-testid="tokens-new"]');
    const state = () => wrapper.find('[data-testid="api-and-mcp-page"]').attributes('data-state');
    expect(button().attributes('disabled'), 'the list is not there yet').to.not.equal(undefined);
    expect(state()).to.equal('loading');
    answer([apiToken]);
    await settle();
    expect(button().attributes('disabled')).to.equal(undefined);
    expect(state()).to.equal('ready');
  });

  it('takes the state of an MCP tab from its tool list or banner, not from the token list', async () => {
    let answer;
    http.respond((config) => (config.url === '/api/mcp/tools'
      ? new Promise((resolve) => { answer = resolve; }) : []));
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push('/tokens/mcp/project');
    const wrapper = mount(ApiAndMcp, {
      props: { user: { admin: true }, systemInfo: mcpOn },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(wrapper);
    await settle();
    const state = (w) => w.find('[data-testid="api-and-mcp-page"]').attributes('data-state');
    expect(state(wrapper), 'the tools are loading').to.equal('loading');
    answer({ tools: [] });
    await settle();
    expect(state(wrapper), 'opened straight on the tab, the token list never loads').to.equal('ready');

    const banner = await mountWith({ features: {}, mcp: { enabled: true } }, [], { admin: true }, '/tokens/mcp/project');
    expect(has(banner, 'proFeatureEmpty')).to.equal(true);
    expect(state(banner)).to.equal('ready');
  });

  it('links the API reference without a doubled slash and names the back button', async () => {
    const wrapper = await mountWith({ ...mcpOn, web_host: 'https://semaphore.example.com/' });
    expect(wrapper.find('[data-testid="tokens-apiReference"]').attributes('href'))
      .to.equal('https://semaphore.example.com/swagger/index.html');
    expect(wrapper.find('[data-testid="tokens-back"]').attributes('aria-label')).to.equal('Back to projects');
    const noHost = await mountWith(mcpOn);
    expect(noHost.find('[data-testid="tokens-apiReference"]').attributes('href')).to.equal('/swagger/index.html');
  });

  it('says why the list could not be read, and offers no new token without it', async () => {
    const { httpError } = await import('./helpers/axiosMock');
    const loaded = await mountWith(mcpOn, [apiToken]);
    expect(has(loaded, 'tokens-loadError')).to.equal(false);

    http.respond(() => { throw httpError(500, { error: 'database is down' }); });
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    });
    await router.push('/tokens');
    const broken = mount(ApiAndMcp, {
      props: { user: { admin: true }, systemInfo: mcpOn },
      global: { plugins: [router, i18n] },
    });
    wrappers.push(broken);
    await settle();
    expect(broken.find('[data-testid="tokens-loadError"]').text())
      .to.equal('Could not load the tokens: database is down');
    expect(broken.find('[data-testid="api-and-mcp-page"]').attributes('data-state')).to.equal('error');
    expect(broken.find('[data-testid="tokens-new"]').attributes('disabled')).to.not.equal(undefined);
  });

  it('keeps the dialog open with the reason when the server refuses the token', async () => {
    const { httpError } = await import('./helpers/axiosMock');
    const wrapper = await mountWith(mcpOn, []);
    http.respond((config) => {
      if (config.method === 'post') {
        throw httpError(403, { error: 'The MCP server needs a Pro seat' });
      }
      return [];
    });
    const tokens = wrapper.findComponent({ name: 'Tokens' });
    tokens.vm.newToken();
    tokens.vm.newTokenType = 'mcp';
    await tokens.vm.createToken();
    await settle();

    expect(tokens.vm.newTokenDialog, 'the dialog stays open').to.equal(true);
    expect(tokens.vm.createError).to.equal('The MCP server needs a Pro seat');
    expect(tokens.vm.creatingToken).to.equal(false);
    tokens.vm.newToken();
    expect(tokens.vm.createError, 'a new dialog starts clean').to.equal(null);
  });

  // Created, the token is shown once: also when the list cannot be read again after it.
  it('shows the created token when the list cannot be read again', async () => {
    const { httpError } = await import('./helpers/axiosMock');
    const wrapper = await mountWith(mcpOn, [apiToken]);
    const issued = {
      id: 'mcptoken-full-value', name: 'agent', type: 'mcp', created: '2026-11-21T10:00:00Z',
    };
    http.respond((config) => {
      if (config.method === 'post') return issued;
      throw httpError(500, { error: 'database is down' });
    });
    const tokens = wrapper.findComponent({ name: 'Tokens' });
    tokens.vm.newToken();
    tokens.vm.newTokenType = 'mcp';
    await tokens.vm.createToken();
    await settle();

    expect(tokens.vm.newTokenDialog).to.equal(false);
    expect(wrapper.findAll('[data-testid="tokens-rowType"]').map((w) => w.text()), 'the new one, then the old')
      .to.deep.equal(['MCP', 'API']);
    await wrapper.find('[data-testid="tokens-rowShow"]').trigger('click');
    expect(wrapper.find('[data-testid="tokens-rowToken"]').text()).to.equal('mcptoken-full-value');
    expect(wrapper.find('[data-testid="tokens-loadError"]').text()).to.contain('database is down');
  });

  it('shows the admin tab only to a user who may open it', async () => {
    const admin = await mountWith(mcpOn, [], { admin: true });
    expect(has(admin, 'mcp-tab-admin')).to.equal(true);
    const auditor = await mountWith(mcpOn, [], { admin: false, global_permissions: 8 });
    expect(has(auditor, 'mcp-tab-admin'), 'any global permission').to.equal(true);
    const plain = await mountWith(mcpOn, [], { admin: false, global_permissions: 0 });
    expect(has(plain, 'mcp-tab-admin')).to.equal(false);
    expect(has(plain, 'mcp-tab-project')).to.equal(true);
  });

  it('opens the new token dialog with the API type, whatever was chosen last', async () => {
    const wrapper = await mountWith(mcpOn, []);
    const tokens = wrapper.findComponent({ name: 'Tokens' });
    tokens.vm.newToken();
    tokens.vm.newTokenType = 'mcp';
    tokens.vm.newTokenDialog = false;
    tokens.vm.newToken();
    expect(tokens.vm.newTokenType).to.equal('api');
  });

  it('puts the created value into the row of its own type when two rows share the prefix', async () => {
    const wrapper = await mountWith(mcpOn, []);
    http.respond((config) => {
      if (config.method === 'post') {
        return {
          id: 'abcdef-mcp-full-value', name: 'agent', type: 'mcp', created: '2026-11-21T10:00:00Z',
        };
      }
      return config.url === '/api/user/tokens' ? [
        { ...apiToken, id: 'abcdef' },
        { ...mcpToken, id: 'abcdef' },
      ] : [];
    });
    const tokens = wrapper.findComponent({ name: 'Tokens' });
    tokens.vm.newToken();
    tokens.vm.newTokenType = 'mcp';
    tokens.vm.newTokenName = 'agent';
    await tokens.vm.createToken();
    await settle();

    expect(tokens.vm.items.map((item) => [item.type, item.token_id])).to.deep.equal([
      ['api', undefined],
      ['mcp', 'abcdef-mcp-full-value'],
    ]);
  });

  it('moves a user who may not open the admin tab to the tokens, at the address too', async () => {
    const wrapper = await mountWith(mcpOn, [], { admin: false, global_permissions: 0 }, '/tokens/mcp/admin');
    await settle();
    expect(wrapper.vm.$route.path).to.equal('/tokens');
    expect(has(wrapper, 'tokens-page')).to.equal(true);
  });

  it('drops a trailing slash of the address', async () => {
    const wrapper = await mountWith(mcpOn, [], { admin: true }, '/tokens/mcp/project/');
    await settle();
    expect(wrapper.vm.$route.path).to.equal('/tokens/mcp/project');
    expect(has(wrapper, 'mcp-connect-project')).to.equal(true);
  });

  it('shows the disabled message on a licensed server with or without a seat', async () => {
    const wrapper = await mountWith({
      features: { mcp: true }, plan_tier: 'pro', mcp: { enabled: false },
    }, [], { pro: true }, '/tokens/mcp/project');
    expect(has(wrapper, 'mcp-disabled')).to.equal(true);
    expect(has(wrapper, 'proFeatureEmpty')).to.equal(false);

    await wrapper.setProps({
      user: { pro: false },
      systemInfo: { features: { mcp: false }, plan_tier: 'pro', mcp: { enabled: false } },
    });
    expect(has(wrapper, 'mcp-disabled')).to.equal(true);
    expect(has(wrapper, 'proFeatureEmpty')).to.equal(false);
    expect(http.requests).to.have.length(0);
  });
});
