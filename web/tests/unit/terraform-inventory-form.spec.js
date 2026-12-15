import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

const KEYS = [{ id: 4, name: 'None', type: 'none' }];

// A workspace the template 5 owns, as the server returns it.
const owned = () => ({
  id: 9,
  name: 'Infra - prod',
  inventory: 'prod',
  type: 'tofu-workspace',
  ssh_key_id: 4,
  template_id: 5,
  shared: false,
});

describe('TerraformInventoryForm.vue', () => {
  let http;
  let wrapper;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  // `stored` is the workspace the server has, null when the form creates one.
  async function mountForm(props, stored) {
    http.respond((c) => {
      if (c.url.endsWith('/keys')) return KEYS;
      if (c.method === 'get') return { ...stored };
      return c.method === 'post' && c.url.endsWith('/inventory') ? { ...c.data, id: 9 } : '';
    });
    wrapper = mount(TerraformInventoryForm, {
      props: {
        projectId: 1, itemId: stored ? stored.id : 'new', type: 'tofu-workspace', ...props,
      },
      global: { mocks: { $t: (k) => k } },
    });
    await flush();
  }

  const shared = () => wrapper.get('[data-testid="tfWorkspace-shared"] input');

  // The form takes the values as a user types them; the select has no list in jsdom.
  async function fill(name) {
    await wrapper.get('[data-testid="tfWorkspace-inventory"] input').setValue(name);
    wrapper.vm.item.ssh_key_id = 4;
    await flush();
  }

  // The requests of a save, the workspace itself first.
  async function save() {
    await wrapper.vm.save();
    await flush();
    return http.requests.filter((r) => r.method !== 'get');
  }

  it('creates a workspace of a template under the name of the template', async () => {
    await mountForm({ templateId: 5, namePrefix: 'Infra - ' });
    await fill('prod');

    expect(shared().element.checked).to.equal(false);
    expect(shared().element.disabled).to.equal(false);

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].method).to.equal('post');
    expect(requests[0].url).to.equal('/api/project/1/inventory');
    expect(requests[0].data).to.include({
      name: 'Infra - prod', inventory: 'prod', type: 'tofu-workspace', template_id: 5, shared: false,
    });
  });

  it('creates a free workspace on the Inventory page: not shared, of no template', async () => {
    await mountForm({});
    await fill('prod');

    expect(shared().element.checked).to.equal(false);
    expect(shared().element.disabled).to.equal(false);

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].data).to.include({ name: 'prod', inventory: 'prod', shared: false });
    expect(requests[0].data.template_id).to.equal(null);
  });

  it('creates a shared workspace on the Inventory page, attached to no template', async () => {
    await mountForm({});
    await fill('prod');
    await shared().setValue(true);

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].data).to.include({ name: 'prod', shared: true });
    expect(requests[0].data.template_id).to.equal(null);
  });

  it('attaches a shared workspace to the template it is created in', async () => {
    await mountForm({ templateId: 5, namePrefix: 'Infra - ' });
    await fill('prod');
    await shared().setValue(true);

    const requests = await save();

    expect(requests).to.have.length(2);
    expect(requests[0].data).to.include({ name: 'prod', shared: true });
    expect(requests[0].data.template_id).to.equal(null);
    expect(requests[1].method).to.equal('post');
    expect(requests[1].url).to.equal('/api/project/1/templates/5/inventory/9/attach');
  });

  it('shares a workspace of a template: it loses its owner and the name of it', async () => {
    await mountForm({ templateId: 5, namePrefix: 'Infra - ' }, owned());

    expect(shared().element.checked).to.equal(false);
    expect(shared().element.disabled).to.equal(false);
    await shared().setValue(true);

    const requests = await save();

    // The server keeps the template attached to the workspace it has just shared.
    expect(requests).to.have.length(1);
    expect(requests[0].method).to.equal('put');
    expect(requests[0].url).to.equal('/api/project/1/inventory/9');
    expect(requests[0].data).to.include({ id: 9, name: 'prod', shared: true });
    expect(requests[0].data.template_id).to.equal(null);
  });

  it('keeps a workspace of a template in its template', async () => {
    await mountForm({ templateId: 5, namePrefix: 'Infra - ' }, owned());
    await fill('staging');

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].data).to.include({ name: 'Infra - staging', template_id: 5, shared: false });
  });

  it('keeps a free workspace free when it is edited on the Inventory page', async () => {
    await mountForm({}, { ...owned(), name: 'prod', template_id: null });
    await fill('staging');

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].data).to.include({ name: 'staging', shared: false });
    expect(requests[0].data.template_id).to.equal(null);
  });

  it('locks the box of a workspace that is already shared', async () => {
    await mountForm({ templateId: 5, namePrefix: 'Infra - ' }, {
      ...owned(), name: 'prod', template_id: null, shared: true,
    });

    expect(shared().element.checked).to.equal(true);
    expect(shared().element.disabled).to.equal(true);

    await fill('staging');
    const requests = await save();

    // Edited from a template, it still has no owner, and is not attached a second time.
    expect(requests).to.have.length(1);
    expect(requests[0].data).to.include({ name: 'staging', shared: true });
    expect(requests[0].data.template_id).to.equal(null);
  });
});
