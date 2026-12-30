import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TerraformWorkspaceState from '@/components/TerraformWorkspaceState.vue';
import InventoryState from '@/views/project/InventoryState.vue';
import mockAxios, { httpError } from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

const BASE = '/api/project/1/inventory';

describe('TerraformWorkspaceState.vue', () => {
  let http;
  let wrapper;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  const global = {
    mocks: { $t: (k) => k, $filters: { formatDate: (v) => v } },
    stubs: {
      EditDialog: true, TaskLink: true, TerraformStateView: true, CopyClipboardButton: true,
    },
  };

  async function mountState(props) {
    wrapper = mount(TerraformWorkspaceState, {
      props: {
        projectId: 1, inventoryId: 4, features: { terraform_backend: true }, ...props,
      },
      global,
    });
    await flush();
  }

  const aliasUrls = () => wrapper.findAll('[data-testid="workspaceState-aliasUrl"]').map((a) => a.text());
  const table = () => wrapper.find('[data-testid="workspaceState-table"]');
  const addAlias = () => wrapper.get('[data-testid="workspaceState-addAlias"]');

  // The aliases and the states the server has for the workspace of a request.
  function respondBy(inventories) {
    http.respond((c) => {
      const [, id, kind] = /\/inventory\/(\d+)\/terraform\/(aliases|states)$/.exec(c.url);
      return inventories[id][kind];
    });
  }

  it('shows the aliases and the state history of its workspace', async () => {
    respondBy({ 4: { aliases: [{ id: 'a1', url: 'http://sem/api/terraform/a1' }], states: [{ id: 2 }, { id: 1 }] } });
    await mountState();

    expect(http.requests.map((r) => r.url)).to.deep.equal([
      `${BASE}/4/terraform/aliases`, `${BASE}/4/terraform/states`,
    ]);
    expect(aliasUrls()).to.deep.equal(['http://sem/api/terraform/a1']);
    expect(addAlias().attributes('data-state')).to.equal('ready');
    expect(table().attributes('data-state')).to.equal('ready');
    expect(wrapper.vm.states.map((s) => s.id)).to.deep.equal([2, 1]);
    expect(wrapper.find('[data-testid="workspaceState-proAlert"]').exists()).to.equal(false);
  });

  it('loads the other workspace when the page selects one', async () => {
    respondBy({
      4: { aliases: [{ id: 'a1', url: 'four' }], states: [{ id: 1 }] },
      9: { aliases: [], states: [] },
    });
    await mountState();
    wrapper.vm.expanded = [1];

    await wrapper.setProps({ inventoryId: 9 });
    await flush();

    expect(http.requests.slice(2).map((r) => r.url)).to.deep.equal([
      `${BASE}/9/terraform/aliases`, `${BASE}/9/terraform/states`,
    ]);
    expect(aliasUrls()).to.deep.equal([]);
    expect(addAlias().attributes('data-state')).to.equal('empty');
    expect(table().attributes('data-state')).to.equal('empty');
    // The expanded state was one of the workspace shown before.
    expect(wrapper.vm.expanded).to.deep.equal([]);
  });

  it('keeps the answers of the selected workspace when an earlier one answers last', async () => {
    const pending = [];
    http.respond((c) => new Promise((resolve) => { pending.push({ url: c.url, resolve }); }));
    await mountState();
    await wrapper.setProps({ inventoryId: 9 });
    await flush();

    // Both workspaces wait for their aliases; the later one is answered first.
    expect(pending.map((p) => p.url)).to.deep.equal([
      `${BASE}/4/terraform/aliases`, `${BASE}/9/terraform/aliases`,
    ]);
    pending[1].resolve([{ id: 'n', url: 'nine' }]);
    pending[0].resolve([{ id: 'f', url: 'four' }]);
    await flush();

    expect(aliasUrls()).to.deep.equal(['nine']);

    pending.slice(2).forEach((p) => p.resolve(p.url.includes('/9/') ? [{ id: 9 }] : [{ id: 4 }]));
    await flush();

    expect(wrapper.vm.states).to.deep.equal([{ id: 9 }]);
  });

  it('offers to load the aliases again when they could not be loaded', async () => {
    http.respond((c) => {
      if (c.url.endsWith('/aliases')) throw httpError(500, { error: 'boom' });
      return [];
    });
    await mountState();

    expect(addAlias().attributes('data-state')).to.equal('error');
    expect(addAlias().text()).to.equal('LoadAlias');
    expect(table().attributes('data-state')).to.equal('empty');
  });

  it('deletes an alias and reads the list again', async () => {
    let aliases = [{ id: 'a1', url: 'one' }, { id: 'a2', url: 'two' }];
    http.respond((c) => {
      if (c.method === 'delete') {
        aliases = aliases.filter((a) => !c.url.endsWith(`/${a.id}`));
        return '';
      }
      return c.url.endsWith('/aliases') ? aliases : [];
    });
    await mountState();

    await wrapper.findAll('[data-testid="workspaceState-aliasDelete"]')[0].trigger('click');
    await flush();

    expect(http.requests.find((r) => r.method === 'delete').url)
      .to.equal(`${BASE}/4/terraform/aliases/a1`);
    expect(aliasUrls()).to.deep.equal(['two']);
  });

  it('without the HTTP backend offers the upgrade instead of the history', async () => {
    http.respond(() => []);
    await mountState({ features: {}, isAdmin: true });

    expect(wrapper.find('[data-testid="workspaceState-proAlert"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="workspaceState-upgrade"]').exists()).to.equal(true);
    expect(addAlias().attributes('disabled')).to.not.equal(undefined);
    expect(table().exists()).to.equal(false);
    expect(wrapper.find('[data-testid="workspaceState-noBackend"]').exists()).to.equal(true);

    await wrapper.setProps({ isAdmin: false });
    expect(wrapper.find('[data-testid="workspaceState-upgrade"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="workspaceState-contactAdmin"]').exists()).to.equal(true);
  });

  it('is the page of a workspace on the Inventory page, with the features of the server', async () => {
    respondBy({ 4: { aliases: [{ id: 'a1', url: 'one' }], states: [] } });
    wrapper = mount(InventoryState, {
      props: {
        projectId: 1,
        inventoryId: 4,
        isAdmin: true,
        systemInfo: { features: { terraform_backend: true } },
      },
      global,
    });
    await flush();

    const state = wrapper.getComponent(TerraformWorkspaceState);
    expect(state.props()).to.deep.include({
      projectId: 1, inventoryId: 4, isAdmin: true, features: { terraform_backend: true },
    });
    expect(aliasUrls()).to.deep.equal(['one']);
    expect(wrapper.find('[data-testid="workspaceState-proAlert"]').exists()).to.equal(false);
  });
});
