import { expect } from 'chai';
import TemplateForm from '@/components/TemplateForm.vue';

// The list of the Workspace field: `/inventory?app=…&template_id=…` gives the workspaces of the
// template, its own and the shared ones attached to it, and `/inventory?app=…` the ones without
// an owner, free and shared, attached to a template or not.
describe('TemplateForm inventories', () => {
  // loadRelativeData over a form that only answers the two inventory requests.
  async function load(ofTemplate, withoutOwner) {
    const ctx = {
      canRead: true,
      isNew: false,
      itemId: 7,
      item: { id: 7 },
      app: 'tofu',
      loadProjectResources: async () => [],
      loadProjectEndpoint: async (url) => {
        if (url === '/inventory?app=tofu&template_id=7') return ofTemplate;
        if (url === '/inventory?app=tofu') return withoutOwner;
        return [];
      },
    };
    await TemplateForm.methods.loadRelativeData.call(ctx);
    return ctx.inventory.map((inventory) => inventory.id);
  }

  it('offers a shared workspace attached to the template once', async () => {
    const own = { id: 1, name: 'own', template_id: 7 };
    const attached = { id: 2, name: 'attached', shared: true };
    const shared = { id: 3, name: 'shared', shared: true };
    const free = { id: 4, name: 'free' };

    expect(await load([own, attached], [attached, shared, free])).to.deep.equal([1, 2, 3, 4]);
  });

  it('keeps both lists as they are when they have nothing in common', async () => {
    expect(await load([{ id: 1 }], [{ id: 2 }, { id: 3 }])).to.deep.equal([1, 2, 3]);
  });

  it('offers the inventories without an owner to a template that has none', async () => {
    expect(await load([], [{ id: 2 }])).to.deep.equal([2]);
    expect(await load([], [])).to.deep.equal([]);
  });
});
