import { expect } from 'chai';
import TemplateForm from '@/components/TemplateForm.vue';

// The list of the Inventory (Workspace) field: `/inventory?app=…` gives every inventory of the app
// in the project. An inventory belongs to no template, so the form asks for one list and does not
// ask for the ones of its template.
describe('TemplateForm inventories', () => {
  // loadRelativeData over a form that only answers the inventory request.
  async function load(inventories, props = {}) {
    const endpoints = [];
    const ctx = {
      canRead: true,
      isNew: false,
      itemId: 7,
      item: { id: 7 },
      app: 'tofu',
      loadProjectResources: async () => [],
      loadProjectEndpoint: async (url) => {
        endpoints.push(url);
        return url === '/inventory?app=tofu' ? inventories : [];
      },
      ...props,
    };
    await TemplateForm.methods.loadRelativeData.call(ctx);
    return { ctx, endpoints: endpoints.filter((url) => url.startsWith('/inventory')) };
  }

  it('offers every inventory of the app as the server lists them, each once', async () => {
    const attachedHere = { id: 1, name: 'attached to this template' };
    const attachedElsewhere = { id: 2, name: 'attached to another template' };
    const attachedNowhere = { id: 3, name: 'attached to no template' };

    const { ctx, endpoints } = await load([attachedHere, attachedElsewhere, attachedNowhere]);

    expect(ctx.inventory).to.deep.equal([attachedHere, attachedElsewhere, attachedNowhere]);
    expect(endpoints).to.deep.equal(['/inventory?app=tofu']);
  });

  it('asks for the same list for a template that is not saved yet', async () => {
    const { ctx, endpoints } = await load([{ id: 2 }], { isNew: true, itemId: 'new', item: {} });

    expect(ctx.inventory).to.deep.equal([{ id: 2 }]);
    expect(endpoints).to.deep.equal(['/inventory?app=tofu']);
  });

  it('offers nothing when the project has no inventory of the app', async () => {
    const { ctx } = await load([]);

    expect(ctx.inventory).to.deep.equal([]);
  });

  it('asks for no inventory when the user can not read the template', async () => {
    const { ctx, endpoints } = await load([{ id: 2 }], { canRead: false });

    expect(ctx.inventory).to.deep.equal([]);
    expect(endpoints).to.deep.equal([]);
  });
});
