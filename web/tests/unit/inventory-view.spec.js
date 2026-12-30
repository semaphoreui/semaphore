import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import axios from 'axios';
import InventoryView from '@/views/project/InventoryView.vue';
import EventBus from '@/event-bus';
import mockAxios, { httpError } from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

const wrappers = [];

function mountView() {
  const wrapper = mount(InventoryView, {
    props: { projectId: 7 },
    global: {
      mocks: { $t: (k) => k, $route: { params: { inventoryId: '3' } } },
      stubs: { RouterLink: true, RouterView: true },
    },
  });
  wrappers.push(wrapper);
  return wrapper;
}

describe('InventoryView.vue', () => {
  let http;

  afterEach(() => {
    wrappers.splice(0).forEach((wrapper) => wrapper.unmount());
    http.restore();
  });

  it('shows the number of inventory variables on the tab', async () => {
    http = mockAxios();
    http.respond(() => ({ id: 3, type: 'managed', variable_count: 2 }));
    const wrapper = mountView();
    await flush();

    expect(wrapper.find('[data-testid="inventoryView-variableCount"]').text()).to.equal('2');
  });

  it('reads the number again when the variables of this inventory are saved', async () => {
    http = mockAxios();
    http.respond(() => ({ id: 3, type: 'managed', variable_count: 1 }));
    const wrapper = mountView();
    await flush();
    const chip = () => wrapper.find('[data-testid="inventoryView-variableCount"]');

    http.respond(() => ({ id: 3, type: 'managed', variable_count: 2 }));
    const loaded = http.requests.length;
    EventBus.$emit('i-inventory-variables', { projectId: 7, inventoryId: 4 });
    await flush();
    expect(chip().text()).to.equal('1');
    expect(http.requests).to.have.length(loaded);

    EventBus.$emit('i-inventory-variables', { projectId: 7, inventoryId: 3 });
    await flush();
    expect(chip().text()).to.equal('2');

    http.respond(() => ({ id: 3, type: 'managed', variable_count: 0 }));
    EventBus.$emit('i-inventory-variables', { projectId: 7, inventoryId: 3 });
    await flush();
    expect(chip().exists()).to.equal(false);
    expect(wrapper.find('[data-testid="inventoryView-page"]').attributes('data-state')).to.equal('ready');
  });

  it('keeps the number of the last save when an older answer comes late', async () => {
    http = mockAxios();
    http.respond(() => ({ id: 3, type: 'managed', variable_count: 0 }));
    const wrapper = mountView();
    await flush();

    let answerFirst;
    http.respond(() => new Promise((resolve) => { answerFirst = resolve; }));
    EventBus.$emit('i-inventory-variables', { projectId: 7, inventoryId: 3 });
    await flush();
    http.respond(() => ({ id: 3, type: 'managed', variable_count: 2 }));
    EventBus.$emit('i-inventory-variables', { projectId: 7, inventoryId: 3 });
    await flush();
    answerFirst({ id: 3, type: 'managed', variable_count: 1 });
    await flush();

    expect(wrapper.find('[data-testid="inventoryView-variableCount"]').text()).to.equal('2');
  });

  it('shows no number for an inventory without variables', async () => {
    http = mockAxios();
    http.respond(() => ({ id: 3, type: 'managed', variable_count: 0 }));
    const wrapper = mountView();
    await flush();

    expect(wrapper.find('[data-testid="inventoryView-variableCount"]').exists()).to.equal(false);
  });

  describe('the numbers of hosts and groups', () => {
    let hostTotal;
    let groupList;
    let sourceList;

    beforeEach(() => {
      hostTotal = '137';
      sourceList = [{ id: 1 }, { id: 2 }, { id: 3 }];
      groupList = [{ id: 1 }, { id: 2 }, { id: 3 }, { id: 4 }];
      http = mockAxios();
      const adapter = axios.defaults.adapter;
      axios.defaults.adapter = async (config) => {
        const response = await adapter(config);
        return config.url.endsWith('/hosts')
          ? { ...response, headers: { 'x-total-count': hostTotal } }
          : response;
      };
      http.respond((c) => {
        if (c.url.endsWith('/hosts')) return [];
        if (c.url.endsWith('/groups')) return groupList;
        if (c.url.endsWith('/sources')) return sourceList;
        return { id: 3, type: 'managed', variable_count: 3 };
      });
    });

    const text = (wrapper, id) => wrapper.find(`[data-testid="inventoryView-${id}"]`).text();

    it('shows the numbers of hosts, groups and variables on the tabs', async () => {
      const wrapper = mountView();
      await flush();

      const hostsRequest = http.requests.find((r) => r.url.endsWith('/hosts'));
      expect(hostsRequest.params).to.deep.equal({ count: 1 });
      expect(text(wrapper, 'hostCount')).to.equal('137');
      expect(text(wrapper, 'groupCount')).to.equal('4');
      expect(text(wrapper, 'variableCount')).to.equal('3');
      expect(text(wrapper, 'sourceCount')).to.equal('3');
      expect(wrapper.find('[data-testid="inventoryView-tab-groups"]').exists()).to.equal(true);
    });

    it('has a Sources tab that leads to the sources', async () => {
      const wrapper = mountView();
      await flush();

      const tab = wrapper.findComponent('[data-testid="inventoryView-tab-sources"]');
      expect(tab.text()).to.contain('inventory_tab_sources');
      expect(tab.props('to')).to.equal('/project/7/inventory/3/sources');
    });

    it('counts again when a tab asks for it', async () => {
      const wrapper = mountView();
      await flush();

      hostTotal = '0';
      groupList = [{ id: 1 }];
      EventBus.$emit('i-inventory-counts');
      await flush();

      expect(wrapper.find('[data-testid="inventoryView-hostCount"]').exists()).to.equal(false);
      expect(text(wrapper, 'groupCount')).to.equal('1');

      hostTotal = undefined;
      EventBus.$emit('i-inventory-counts');
      await flush();

      expect(text(wrapper, 'hostCount')).to.equal('?');
    });

    it('shows a question mark for a number that could not be loaded', async () => {
      http.respond((c) => {
        if (c.url.endsWith('/hosts')) throw httpError(500, { error: 'boom' });
        if (c.url.endsWith('/groups')) return groupList;
        if (c.url.endsWith('/sources')) return sourceList;
        return { id: 3, type: 'managed', variables: '' };
      });
      const wrapper = mountView();
      await flush();

      expect(text(wrapper, 'hostCount')).to.equal('?');
      expect(text(wrapper, 'groupCount')).to.equal('4');
    });

    it('keeps the later numbers when an earlier answer comes last', async () => {
      const wrapper = mountView();
      await flush();
      const releases = [];
      http.respond((c) => new Promise((resolve) => {
        const data = c.url.endsWith('/groups') ? groupList : [];
        releases.push(() => resolve(data));
      }));

      groupList = [{ id: 1 }, { id: 2 }];
      EventBus.$emit('i-inventory-counts');
      await flush();
      groupList = [{ id: 1 }];
      EventBus.$emit('i-inventory-counts');
      await flush();
      releases.slice(3).forEach((release) => release());
      await flush();
      releases.slice(0, 3).forEach((release) => release());
      await flush();

      expect(text(wrapper, 'groupCount')).to.equal('1');
    });
  });

  describe('a Terraform or OpenTofu workspace', () => {
    let replaced;

    // The view on the address `path`, over a router that only records where it is sent.
    function mountOn(path, query = {}, hash = '') {
      replaced = [];
      const wrapper = mount(InventoryView, {
        props: { projectId: 7 },
        global: {
          mocks: {
            $t: (k) => k,
            $route: {
              params: { inventoryId: '3' }, path, query, hash,
            },
            $router: { replace: async (to) => { replaced.push(to); } },
          },
          stubs: { RouterLink: true, RouterView: true },
        },
      });
      wrappers.push(wrapper);
      return wrapper;
    }

    const state = (wrapper) => wrapper.get('[data-testid="inventoryView-page"]').attributes('data-state');

    it('has the header of an inventory, no tabs and nothing to count', async () => {
      http = mockAxios();
      http.respond(() => ({ id: 3, type: 'tofu-workspace', name: 'Production EU' }));
      const wrapper = mountOn('/project/7/inventory/3/state');
      await flush();

      expect(state(wrapper)).to.equal('ready');
      expect(wrapper.get('[data-testid="inventoryView-name"]').text()).to.equal('Production EU');
      expect(wrapper.find('[data-testid="inventoryView-tabs"]').exists()).to.equal(false);
      expect(replaced).to.deep.equal([]);
      // The workspace itself: no hosts, groups or sources are asked for.
      expect(http.requests.map((r) => r.url)).to.deep.equal(['/api/project/7/inventory/3']);
    });

    it('is sent to its state from the address that leads to hosts', async () => {
      http = mockAxios();
      http.respond(() => ({ id: 3, type: 'terraform-workspace', name: 'ws' }));
      const wrapper = mountOn('/project/7/inventory/3/hosts');
      await flush();

      expect(replaced).to.deep.equal([{ path: '/project/7/inventory/3/state', query: {}, hash: '' }]);
      expect(state(wrapper)).to.equal('ready');
    });

    // `/project/7/inventory/3?t=42` reaches the view as the hosts address with the query:
    // without `t` on the state address the task dialog of the link would close.
    it('takes the query and the hash of a link to its state', async () => {
      http = mockAxios();
      http.respond(() => ({ id: 3, type: 'tofu-workspace', name: 'ws' }));
      mountOn('/project/7/inventory/3/hosts', { t: '42' }, '#log');
      await flush();

      expect(replaced).to.deep.equal([
        { path: '/project/7/inventory/3/state', query: { t: '42' }, hash: '#log' },
      ]);
    });

    it('gives its state page to no managed inventory', async () => {
      http = mockAxios();
      http.respond((c) => (c.url.endsWith('/inventory/3') ? { id: 3, type: 'managed' } : []));
      const wrapper = mountOn('/project/7/inventory/3/state');
      await flush();

      expect(replaced).to.deep.equal([{ path: '/project/7/inventory/3/hosts', query: {}, hash: '' }]);
      expect(wrapper.find('[data-testid="inventoryView-tabs"]').exists()).to.equal(true);
    });

    it('leaves an inventory of another kind without a page', async () => {
      http = mockAxios();
      http.respond(() => ({ id: 3, type: 'static' }));
      const wrapper = mountOn('/project/7/inventory/3/state');
      await flush();

      expect(state(wrapper)).to.equal('error');
      expect(replaced).to.deep.equal([]);
    });
  });
});
