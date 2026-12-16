import './setup';
import { expect } from 'chai';
import { reactive } from 'vue';
import { mount } from '@vue/test-utils';
import Hosts from '@/views/Hosts.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

const rows = [
  {
    id: 1,
    name: 'web1',
    last_status: 'ok',
    templates: [],
    projects: [],
    inventories: [{ id: 3, name: 'prod' }, { id: 4, name: 'stage' }],
  },
];

describe('Hosts.vue', () => {
  let http;
  let wrapper;
  let route;
  let replaced;

  beforeEach(() => {
    http = mockAxios();
    http.respond((c) => (c.url.endsWith('/hosts') ? rows : []));
    route = reactive({ query: {} });
    replaced = [];
  });

  afterEach(() => {
    if (wrapper) wrapper.unmount();
    http.restore();
  });

  function mountHosts(props) {
    wrapper = mount(Hosts, {
      // The table does not take rows that are still null
      data: () => ({ rows: [] }),
      props: { systemInfo: { features: { hosts: true } }, user: { admin: true }, ...props },
      global: {
        mocks: { $t: (k, p) => [k, ...Object.values(p || {})].join(' '), $route: route, $router: { replace: (to) => replaced.push(to) } },
        stubs: {
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
          YesNoDialog: true,
        },
      },
    });
  }

  it('links the inventories of a host in a project', async () => {
    mountHosts({ projectId: 7 });
    await flush();

    const links = wrapper.get('[data-testid="hosts-rowInventories"]').findAll('a');
    expect(links.map((a) => a.attributes('href'))).to.deep.equal([
      '/project/7/inventory/3/hosts',
      '/project/7/inventory/4/hosts',
    ]);
  });

  it('has no inventories column on the page of all projects', async () => {
    mountHosts({});
    await flush();

    expect(wrapper.find('[data-testid="hosts-rowInventories"]').exists()).to.equal(false);
  });

  describe('the inventory filter', () => {
    const inventories = [
      { id: 7, name: 'prod', type: 'file' },
      { id: 8, name: 'stage', type: 'static' },
    ];
    const hostsRequests = () => http.requests.filter((r) => r.url.endsWith('/hosts'));

    beforeEach(() => {
      http.respond((c) => {
        if (c.url.endsWith('/inventory?app=ansible')) return inventories;
        return c.url.endsWith('/hosts') ? rows : [];
      });
    });

    it('sends the inventory of the address to the list request', async () => {
      route.query.inventory = '7';
      mountHosts({ projectId: 1 });
      await flush();

      expect(hostsRequests()[0].params.inventory_id).to.equal(7);
    });

    it('puts the chosen inventory into the address', async () => {
      mountHosts({ projectId: 1 });
      await flush();
      wrapper.getComponent('[data-testid="hosts-inventory"]').vm.$emit('update:modelValue', 7);

      expect(replaced).to.deep.equal([{ query: { inventory: 7 } }]);
    });

    it('reloads when the inventory of the address changes', async () => {
      route.query.inventory = '7';
      mountHosts({ projectId: 1 });
      await flush();
      route.query.inventory = '8';
      await flush();

      const last = hostsRequests().at(-1);
      expect(hostsRequests()).to.have.length(2);
      expect(last.params.inventory_id).to.equal(8);
      expect(last.params.offset).to.equal(0);
    });

    it('drops an inventory that the project does not have', async () => {
      route.query.inventory = '99';
      mountHosts({ projectId: 1 });
      await flush();

      expect(replaced).to.deep.equal([{ query: { inventory: undefined } }]);
    });

    it('explains an empty list of an inventory', async () => {
      route.query.inventory = '7';
      http.respond((c) => (c.url.endsWith('/inventory?app=ansible') ? inventories : []));
      mountHosts({ projectId: 1 });
      await flush();

      expect(wrapper.get('[data-testid="hosts-empty"]').text()).to.equal('hosts_empty_inventory');
    });

    it('has no inventory filter on the page of all hosts', async () => {
      mountHosts({});
      await flush();

      expect(wrapper.find('[data-testid="hosts-inventory"]').exists()).to.equal(false);
    });

    it('ignores the inventory of the address on the page of all hosts', async () => {
      route.query.inventory = '7';
      mountHosts({});
      await flush();

      expect(hostsRequests()[0].params.inventory_id).to.equal(undefined);
    });
  });

  describe('the license count', () => {
    const countText = () => wrapper.get('[data-testid="hosts-licenseCount"]').text();

    function respondSubscription(subscription) {
      http.respond((c) => {
        if (c.url.endsWith('/api/subscription')) return subscription;
        return c.url.endsWith('/hosts') ? rows : [];
      });
    }

    it('shows the count without a limit', async () => {
      respondSubscription({ nodes: 0, nodes_used: 137 });
      mountHosts({});
      await flush();

      expect(countText()).to.equal('hosts_license_count 137');
    });

    it('shows the count with the limit', async () => {
      respondSubscription({ nodes: 500, nodes_used: 137 });
      mountHosts({});
      await flush();

      expect(countText()).to.equal('hosts_license_count_of 137 500');
    });

    it('shows a zero count', async () => {
      respondSubscription({ nodes: 0, nodes_used: 0 });
      mountHosts({});
      await flush();

      expect(countText()).to.equal('hosts_license_count 0');
    });

    it('hides the count when the request fails', async () => {
      http.respond((c) => {
        if (c.url.endsWith('/api/subscription')) throw new Error('rejected');
        return c.url.endsWith('/hosts') ? rows : [];
      });
      mountHosts({});
      await flush();

      expect(wrapper.find('[data-testid="hosts-licenseCount"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="hosts-search"]').exists()).to.equal(true);
    });

    it('has no count on the project page', async () => {
      respondSubscription({ nodes: 500, nodes_used: 137 });
      mountHosts({ projectId: 7 });
      await flush();

      expect(wrapper.find('[data-testid="hosts-licenseCount"]').exists()).to.equal(false);
      expect(http.requests.some((r) => r.url.includes('/api/subscription'))).to.equal(false);
    });
  });

  // GET /api/subscription is open only to who manages the subscription (global permission 16).
  describe('the node limit of the subscription', () => {
    const requested = (url) => http.requests.some((r) => r.url === url);

    it('is read by a system manager who also manages the subscription', async () => {
      mountHosts({ user: { admin: false, global_permissions: 4 | 16 } });
      await flush();

      expect(requested('/api/hosts')).to.equal(true);
      expect(requested('/api/subscription')).to.equal(true);
    });

    it('is not requested by a system manager without that permission', async () => {
      mountHosts({ user: { admin: false, global_permissions: 4 } });
      await flush();

      expect(requested('/api/hosts')).to.equal(true);
      expect(requested('/api/subscription')).to.equal(false);
    });
  });
  describe('without the hosts feature', () => {
    const noFeature = { systemInfo: { features: {} } };

    it('shows what the registry gives in place of the table and requests no hosts', async () => {
      mountHosts({ ...noFeature, projectId: 7 });
      await flush();

      expect(wrapper.get('[data-testid="proFeatureEmpty-title"]').text())
        .to.contain('hosts_pro_title');
      expect(wrapper.get('[data-testid="proFeatureEmpty-text"]').text())
        .to.equal('hosts_pro_text');
      expect(wrapper.find('[data-testid="hosts-search"]').exists()).to.equal(false);
      expect(http.requests.some((r) => r.url.includes('/hosts'))).to.equal(false);
    });

    it('offers the upgrade to whoever manages the subscription', async () => {
      mountHosts({ ...noFeature, projectId: 7 });
      await flush();

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(false);
    });

    it('sends a system manager without the subscription permission to an admin', async () => {
      mountHosts({ ...noFeature, user: { admin: false, global_permissions: 4 } });
      await flush();

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(true);
    });

    it('sends anyone else to an admin', async () => {
      mountHosts({ ...noFeature, projectId: 7, user: { admin: false } });
      await flush();

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(true);
    });

    // On a Pro plan the registry is for Pro users: the license is there, the Pro flag is not.
    it('sends a user without the Pro flag to an admin for it and offers no upgrade', async () => {
      mountHosts({
        systemInfo: { features: {}, plan_tier: 'pro' },
        projectId: 7,
        user: { admin: true, pro: false },
      });
      await flush();

      expect(wrapper.find('[data-testid="proFeatureEmpty-askProUser"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(false);
      expect(http.requests.some((r) => r.url.includes('/hosts'))).to.equal(false);
    });
  });
});
