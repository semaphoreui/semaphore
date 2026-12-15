import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TemplateTerraformState from '@/views/project/template/TemplateTerraformState.vue';
import InventorySelectForm from '@/components/InventorySelectForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

// A workspace a template owns, or one without an owner: shared or free.
const workspace = (id, name, templateId, shared = false) => ({
  id, name, inventory: name, type: 'tofu-workspace', template_id: templateId, shared,
});

describe('the workspaces of a template', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  // The state of the page that its methods read and write.
  function page(inventoryId) {
    const ctx = {
      template: {
        id: 5, project_id: 1, app: 'tofu', inventory_id: 2,
      },
      inventoryId,
      inventory: null,
      inventories: null,
    };
    ctx.loadInventories = TemplateTerraformState.methods.loadInventories.bind(ctx);
    return ctx;
  }

  it('are the ones it owns and the shared ones attached to it, in one list of the server', async () => {
    const list = [workspace(2, 'own', 5), workspace(3, 'shared', null, true)];
    http.respond(() => list);
    const ctx = page(3);

    await ctx.loadInventories();

    expect(http.requests.map((r) => r.url)).to.deep.equal(['/api/project/1/inventory?template_id=5']);
    expect(ctx.inventories).to.deep.equal(list);
    // The selected workspace stays selected, a shared one too.
    expect(ctx.inventoryId).to.equal(3);
    expect(ctx.inventory.shared).to.equal(true);
  });

  it('detaches a shared workspace from this template and selects another one', async () => {
    // After the detach the server lists the workspace of the template only.
    http.respond((c) => (c.method === 'post' ? '' : [workspace(2, 'own', 5)]));
    const ctx = page(3);

    await TemplateTerraformState.methods.detachInventory.call(ctx);

    expect(http.requests[0].method).to.equal('post');
    expect(http.requests[0].url).to.equal('/api/project/1/templates/5/inventory/3/detach');
    expect(ctx.inventoryId).to.equal(2);
    expect(ctx.inventory.name).to.equal('own');
  });

  it('names a tab by the display name, without the name of the template in a default one', () => {
    const ctx = { namePrefix: 'Infra - ' };
    const label = (name) => TemplateTerraformState.methods.workspaceLabel.call(ctx, {
      name, inventory: 'prod',
    });

    expect(label('Infra - prod')).to.equal('prod');
    expect(label('Production EU')).to.equal('Production EU');
    // A workspace another template had owned keeps the name of that template.
    expect(label('Network - prod')).to.equal('Network - prod');
    expect(label('')).to.equal('prod');
  });

  it('offers to attach the free workspaces and the shared ones the template does not have yet', async () => {
    http.respond(() => [
      workspace(3, 'attached', null, true),
      workspace(4, 'shared', null, true),
      workspace(6, 'free', null),
    ]);
    const wrapper = mount(InventorySelectForm, {
      props: { projectId: 1, app: 'tofu', excludeIds: [2, 3] },
      global: { mocks: { $t: (k) => k } },
    });
    await flush();

    // The list of the project without an owner filter: the workspaces of the app no template owns.
    expect(http.requests[0].url).to.equal('/api/project/1/inventory?app=tofu');
    expect(wrapper.vm.items.map((item) => item.name)).to.deep.equal(['shared', 'free']);

    wrapper.unmount();
  });
});
