import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import Inventory from '@/views/project/Inventory.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

describe('Inventory.vue', () => {
  let http;
  let wrapper;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  // The actions column is there only for a user who manages the resources of the project.
  async function mountList(items, features, isAdmin = false) {
    http.respond(() => items);
    wrapper = mount(Inventory, {
      props: { projectId: 1, features, isAdmin },
      global: {
        mocks: { $t: (k) => k, $route: { query: {}, params: {} } },
        stubs: {
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
          EditDialog: true,
          YesNoDialog: true,
        },
      },
    });
    await flush();
  }

  it('links a file inventory to its hosts', async () => {
    await mountList([{ id: 7, name: 'prod', type: 'file' }], { hosts: true });

    expect(wrapper.get('[data-testid="inventory-rowHostsLink"]').attributes('href'))
      .to.equal('/project/1/hosts?inventory=7');
  });

  it('keeps the name as text without the hosts feature', async () => {
    await mountList([{ id: 7, name: 'prod', type: 'file' }], { hosts: false });

    expect(wrapper.find('[data-testid="inventory-rowHostsLink"]').exists()).to.equal(false);
  });

  it('links a workspace to its state, not to hosts', async () => {
    await mountList([
      { id: 7, name: 'ws', type: 'terraform-workspace' },
      { id: 8, name: 'tofu ws', type: 'tofu-workspace' },
    ], { hosts: true });

    expect(wrapper.find('[data-testid="inventory-rowHostsLink"]').exists()).to.equal(false);
    expect(wrapper.findAll('[data-testid="inventory-rowStateLink"]').map((a) => a.attributes('href')))
      .to.deep.equal(['/project/1/inventory/7/state', '/project/1/inventory/8/state']);
  });

  it('keeps an inventory without a page of its own as text', async () => {
    await mountList([{ id: 7, name: 'servers', type: 'mcp' }], { hosts: true });

    expect(wrapper.find('a').exists()).to.equal(false);
  });

  it('offers a workspace of every active app that has them', async () => {
    const apps = [
      { id: 'ansible', active: true },
      { id: 'terraform', active: false },
      { id: 'tofu', active: true },
      { id: 'terragrunt', active: true },
    ];
    http.respond((c) => (c.url.endsWith('/api/apps') ? apps : []));
    wrapper = mount(Inventory, {
      props: { projectId: 1, features: {} },
      global: {
        mocks: { $t: (k) => k, $route: { query: {}, params: {} } },
        stubs: { EditDialog: true, YesNoDialog: true },
      },
    });
    await flush();

    // Terraform is switched off, and the inventory API takes no Terragrunt workspace.
    expect(wrapper.vm.kinds).to.deep.equal(['ansible', 'tofu']);
    expect(wrapper.vm.kindTitle('tofu')).to.equal('OpenTofu Workspace');
  });

  // The page lists every workspace of the project, whatever templates it is attached to.
  it('edits a workspace and offers to attach it to a template', async () => {
    await mountList([{
      id: 7, name: 'ws', type: 'tofu-workspace', inventory: 'prod',
    }], {}, true);

    expect(http.requests.map((r) => r.url)).to.include('/api/project/1/inventory');
    expect(wrapper.find('[data-testid="inventory-rowEdit"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="inventory-rowAttach"]').exists()).to.equal(true);
    // No workspace is marked as shared: every one of them can be attached to several templates.
    expect(wrapper.find('[data-testid="inventory-rowShared"]').exists()).to.equal(false);
    expect(wrapper.get('[data-testid="inventory-table"]').text()).to.contain('prod');

    await wrapper.get('[data-testid="inventory-rowEdit"]').trigger('click');

    expect(wrapper.vm.itemApp).to.equal('tofu');
    expect(wrapper.vm.isWorkspace).to.equal(true);
    expect(wrapper.vm.itemId).to.equal(7);
  });

  it('attaches a workspace to the template picked in the dialog', async () => {
    await mountList([{
      id: 7, name: 'ws', type: 'terraform-workspace', inventory: 'prod',
    }], {}, true);

    await wrapper.get('[data-testid="inventory-rowAttach"]').trigger('click');
    expect(wrapper.vm.itemApp).to.equal('terraform');
    expect(wrapper.vm.attachInventoryDialog).to.equal(true);

    await wrapper.vm.attachInventory(5);

    const request = http.requests.find((r) => r.method === 'post');
    expect(request.url).to.equal('/api/project/1/templates/5/inventory/7/attach');
  });

  it('attaches no Ansible inventory', async () => {
    await mountList([{ id: 7, name: 'prod', type: 'static' }], {}, true);

    expect(wrapper.find('[data-testid="inventory-rowEdit"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="inventory-rowAttach"]').exists()).to.equal(false);
  });
});
