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

  async function mountList(items, features) {
    http.respond(() => items);
    wrapper = mount(Inventory, {
      props: { projectId: 1, features },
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

  it('keeps a terraform workspace as text', async () => {
    await mountList([{ id: 7, name: 'ws', type: 'terraform-workspace' }], { hosts: true });

    expect(wrapper.find('[data-testid="inventory-rowHostsLink"]').exists()).to.equal(false);
  });
});
