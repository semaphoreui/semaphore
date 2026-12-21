import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import McpInventoryForm from '@/components/McpInventoryForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

const inventory = {
  id: 3,
  project_id: 7,
  name: 'Agent MCP',
  type: 'mcp',
  inventory: '',
  mcp_servers: [
    {
      id: 5, inventory_id: 3, name: 'github', url: 'https://a.example.com/mcp', enabled: true, token_key_id: 11,
    },
    {
      id: 6, inventory_id: 3, name: 'docs', url: 'https://b.example.com/mcp', enabled: true, token_key_id: 11,
    },
    {
      id: 7, inventory_id: 3, name: 'search', url: 'https://c.example.com/mcp', enabled: false, token_key_id: null,
    },
  ],
};

const keys = [
  { id: 10, name: 'Deploy key', type: 'ssh' },
  { id: 11, name: 'GitHub token', type: 'string' },
  { id: 12, name: 'Search token', type: 'string' },
  { id: 13, name: 'Sudo', type: 'login_password' },
  { id: 14, name: 'None', type: 'none' },
];

// A fresh copy per response, as axios parses one: the form edits the item it loaded.
const copy = (value) => JSON.parse(JSON.stringify(value));

// The API of a project with the keys above and one inventory; `saved` answers a POST or PUT.
const api = (saved = '') => (c) => {
  if (c.method !== 'get') {
    return saved;
  }
  return copy(c.url.endsWith('/keys') ? keys : inventory);
};

function mountForm(itemId) {
  return mount(McpInventoryForm, {
    props: { projectId: 7, itemId },
    global: { mocks: { $t: (k) => k } },
  });
}

const rows = (wrapper) => wrapper.findAll('[data-testid="mcpInventoryForm-server"]');
const field = (row, name) => row.find(`[data-testid="mcpInventoryForm-server${name}"] input`);
// The token select of a row: its menu opens outside the row, so it is driven as a component.
const tokenSelect = (wrapper, i) => wrapper.findAllComponents({ name: 'VAutocomplete' })
  .filter((c) => c.attributes('data-testid') === 'mcpInventoryForm-serverToken')[i];

describe('McpInventoryForm.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  it('offers the secrets of type string and shows the chosen one by its name', async () => {
    http.respond(api());
    const wrapper = mountForm(3);
    await flush();

    expect(http.requests.map((r) => r.url)).to.include('/api/project/7/keys');
    expect(rows(wrapper)).to.have.length(3);
    [0, 1, 2].forEach((i) => {
      expect(tokenSelect(wrapper, i).props('items').map((k) => k.name))
        .to.deep.equal(['GitHub token', 'Search token']);
    });
    expect(rows(wrapper)[0].text()).to.include('GitHub token');
    expect(rows(wrapper)[2].text()).to.not.include('token');
    expect(field(rows(wrapper)[2], 'Token').attributes('placeholder')).to.equal('mcpToken');
  });

  it('waits for the secrets before it shows the servers', async () => {
    let answerKeys;
    const pending = new Promise((resolve) => { answerKeys = resolve; });
    http.respond((c) => (c.url.endsWith('/keys') ? pending : api()(c)));
    const wrapper = mountForm(3);
    await flush();
    expect(wrapper.find('[data-testid="mcpInventoryForm-loading"]').exists()).to.equal(true);

    answerKeys(copy(keys));
    await flush();
    expect(rows(wrapper)).to.have.length(3);
  });

  it('sends the whole list with the chosen, changed and cleared secrets', async () => {
    http.respond(api());
    const wrapper = mountForm(3);
    await flush();

    // docs: clear its secret; search: choose one; github: drop the server.
    await tokenSelect(wrapper, 1).find('.v-field__clearable .v-icon').trigger('click');
    await tokenSelect(wrapper, 2).setValue(12);
    await rows(wrapper)[0].find('[data-testid="mcpInventoryForm-serverRemove"]').trigger('click');

    await wrapper.find('[data-testid="mcpInventoryForm-addServer"]').trigger('click');
    const added = rows(wrapper)[2];
    await field(added, 'Name').setValue('jira');
    await field(added, 'Url').setValue('https://d.example.com/mcp');

    await wrapper.vm.save();

    const put = http.requests.find((r) => r.method === 'put');
    expect(put.url).to.equal('/api/project/7/inventory/3');
    expect(put.data.type).to.equal('mcp');
    expect(put.data.mcp_servers).to.deep.equal([
      {
        id: 6, name: 'docs', url: 'https://b.example.com/mcp', enabled: true, token_key_id: null,
      },
      {
        id: 7, name: 'search', url: 'https://c.example.com/mcp', enabled: false, token_key_id: 12,
      },
      {
        name: 'jira', url: 'https://d.example.com/mcp', enabled: true, token_key_id: null,
      },
    ]);
  });

  it('keeps the secrets of the servers it did not change', async () => {
    http.respond(api());
    const wrapper = mountForm(3);
    await flush();
    await wrapper.vm.save();

    const put = http.requests.find((r) => r.method === 'put');
    expect(put.data.mcp_servers.map((s) => s.token_key_id)).to.deep.equal([11, 11, null]);
  });

  it('creates an mcp inventory from a filled-in first server', async () => {
    http.respond(api({ id: 9 }));
    const wrapper = mountForm('new');
    await flush();

    expect(rows(wrapper)).to.have.length(1);
    await wrapper.find('[data-testid="mcpInventoryForm-name"] input').setValue('Agent MCP');
    await field(rows(wrapper)[0], 'Name').setValue('github');
    await field(rows(wrapper)[0], 'Url').setValue('https://a.example.com/mcp');
    await tokenSelect(wrapper, 0).setValue(11);

    await wrapper.vm.save();

    const post = http.requests.find((r) => r.method === 'post');
    expect(post.url).to.equal('/api/project/7/inventory');
    expect(post.data).to.include({ name: 'Agent MCP', type: 'mcp', project_id: 7 });
    expect(post.data.mcp_servers).to.deep.equal([{
      name: 'github', url: 'https://a.example.com/mcp', enabled: true, token_key_id: 11,
    }]);
  });

  [
    ['an invalid name', 'git hub', 'https://a.example.com/mcp'],
    ['a URL with credentials', 'github', 'https://user:pw@a.example.com/mcp'],
    ['a URL of another scheme', 'github', 'file:///etc/passwd'],
  ].forEach(([what, name, url]) => {
    it(`does not save ${what}`, async () => {
      http.respond(api({ id: 9 }));
      const wrapper = mountForm('new');
      await flush();

      await wrapper.find('[data-testid="mcpInventoryForm-name"] input').setValue('Agent MCP');
      await field(rows(wrapper)[0], 'Name').setValue(name);
      await field(rows(wrapper)[0], 'Url').setValue(url);
      await wrapper.vm.save();

      expect(http.requests.filter((r) => r.method === 'post')).to.have.length(0);
    });
  });

  it('does not save two servers of one name', async () => {
    http.respond(api());
    const wrapper = mountForm(3);
    await flush();

    await field(rows(wrapper)[1], 'Name').setValue('github');
    await wrapper.vm.save();

    expect(http.requests.filter((r) => r.method === 'put')).to.have.length(0);
  });
});
