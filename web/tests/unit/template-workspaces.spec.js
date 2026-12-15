import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TemplateTerraformState from '@/views/project/template/TemplateTerraformState.vue';
import InventorySelectForm from '@/components/InventorySelectForm.vue';
import EventBus from '@/event-bus';
import mockAxios, { httpError } from './helpers/axiosMock';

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

  describe('in the table of the Workspaces tab', () => {
    let wrapper;
    let snackbars;
    const onSnackbar = (e) => snackbars.push(e);

    beforeEach(() => {
      snackbars = [];
      EventBus.$on('i-snackbar', onSnackbar);
    });

    afterEach(() => {
      EventBus.$off('i-snackbar', onSnackbar);
      wrapper.unmount();
    });

    // The tab of the template 5, whose default workspace is the workspace 2.
    async function mountTab(list, respond) {
      let stored = list;
      http.respond((c) => {
        if (c.method !== 'get') {
          const next = respond ? respond(c, stored) : stored;
          if (next instanceof Error) throw next;
          stored = next;
          return '';
        }
        return stored;
      });
      wrapper = mount(TemplateTerraformState, {
        props: {
          canRead: true,
          template: {
            id: 5, project_id: 1, app: 'tofu', name: 'Infra', inventory_id: 2,
          },
        },
        global: {
          mocks: { $t: (k) => k },
          stubs: {
            RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
            EditDialog: true,
            YesNoDialog: true,
          },
        },
      });
      await flush();
    }

    const rows = () => wrapper.findAll('[data-testid="templateState-table"] tbody tr');
    const cell = (row, id) => row.get(`[data-testid="templateState-${id}"]`);
    const changes = () => http.requests.filter((r) => r.method !== 'get');

    it('are the ones it owns and the shared ones attached to it, each with a link to its page', async () => {
      await mountTab([workspace(2, 'Infra - prod', 5), workspace(3, 'Shared state', null, true)]);

      expect(http.requests.map((r) => r.url).filter((url) => url.includes('/project/')))
        .to.deep.equal(['/api/project/1/inventory?template_id=5']);
      expect(rows()).to.have.length(2);
      // The name of the template in front of a default display name is left out.
      expect(rows().map((row) => cell(row, 'rowLink').text())).to.deep.equal(['prod', 'Shared state']);
      expect(rows().map((row) => cell(row, 'rowLink').attributes('href'))).to.deep.equal([
        '/project/1/inventory/2/state', '/project/1/inventory/3/state',
      ]);
      expect(rows().map((row) => cell(row, 'rowWorkspace').text()))
        .to.deep.equal(['Infra - prod', 'Shared state']);
      expect(rows().map((row) => row.find('[data-testid="templateState-rowShared"]').exists()))
        .to.deep.equal([false, true]);
    });

    it('have a switch that is on for the default one and makes another one the default', async () => {
      await mountTab([workspace(2, 'own', 5), workspace(3, 'shared', null, true)]);
      const switches = () => rows().map((row) => cell(row, 'rowDefault').get('input'));
      // A switch is drawn on by its model, not by the input under it.
      const on = () => rows().map((row) => cell(row, 'rowDefault')
        .find('.v-selection-control--dirty').exists());

      expect(on()).to.deep.equal([true, false]);

      // The default one does not turn off: a template always has a default workspace.
      await switches()[0].setValue(false);
      await flush();
      expect(changes()).to.deep.equal([]);
      expect(on()).to.deep.equal([true, false]);

      await switches()[1].setValue(true);
      await flush();

      expect(changes().map((r) => `${r.method} ${r.url}`))
        .to.deep.equal(['post /api/project/1/templates/5/inventory/3/set_default']);
      // The view reads the template again; the switches follow the template it passes.
      expect(wrapper.emitted('update-template')).to.have.length(1);
      expect(on()).to.deep.equal([true, false]);

      await wrapper.setProps({
        template: {
          id: 5, project_id: 1, app: 'tofu', name: 'Infra', inventory_id: 3,
        },
      });
      expect(on()).to.deep.equal([false, true]);
    });

    it('keep the default one in the template: no detach and no delete for it', async () => {
      await mountTab([workspace(2, 'own', 5), workspace(3, 'free', 5), workspace(4, 'shared', null, true)]);
      const disabled = (id) => rows().map((row) => cell(row, id).attributes('disabled') !== undefined);

      expect(disabled('rowDetach')).to.deep.equal([true, false, false]);
      // Other templates may run in a shared workspace: the Inventory page deletes it.
      expect(disabled('rowDelete')).to.deep.equal([true, false, true]);
      expect(disabled('rowEdit')).to.deep.equal([false, false, false]);
    });

    it('detach a shared workspace from this template only and read the list again', async () => {
      await mountTab(
        [workspace(2, 'own', 5), workspace(3, 'shared', null, true)],
        (c, stored) => stored.filter((w) => w.id !== 3),
      );

      await cell(rows()[1], 'rowDetach').trigger('click');
      await flush();

      expect(changes().map((r) => `${r.method} ${r.url}`))
        .to.deep.equal(['post /api/project/1/templates/5/inventory/3/detach']);
      expect(rows().map((row) => cell(row, 'rowLink').text())).to.deep.equal(['own']);
    });

    it('delete the workspace the dialog asked about', async () => {
      await mountTab(
        [workspace(2, 'own', 5), workspace(3, 'old', 5)],
        (c, stored) => stored.filter((w) => w.id !== 3),
      );

      await cell(rows()[1], 'rowDelete').trigger('click');
      expect(wrapper.vm.deleteInventoryDialog).to.equal(true);
      expect(changes()).to.deep.equal([]);

      await wrapper.vm.deleteInventory();
      await flush();

      expect(changes().map((r) => `${r.method} ${r.url}`))
        .to.deep.equal(['delete /api/project/1/inventory/3']);
      expect(rows()).to.have.length(1);
    });

    it('say what the server refused and stay as they are', async () => {
      await mountTab(
        [workspace(2, 'own', 5), workspace(3, 'shared', null, true)],
        () => httpError(400, { error: 'Inventory is not attached to this template' }),
      );

      await cell(rows()[1], 'rowDefault').get('input').setValue(true);
      await flush();

      expect(snackbars).to.deep.equal([
        { color: 'error', text: 'Inventory is not attached to this template' },
      ]);
      expect(wrapper.emitted('update-template')).to.equal(undefined);
      // The switch is free again for the next try.
      expect(wrapper.vm.settingDefaultId).to.equal(null);
    });

    it('open the dialog of a new workspace and of the one of a row', async () => {
      await mountTab([workspace(2, 'own', 5)]);

      wrapper.vm.editInventory('new');
      expect([wrapper.vm.itemId, wrapper.vm.inventoryDialog]).to.deep.equal(['new', true]);

      wrapper.vm.inventoryDialog = false;
      await cell(rows()[0], 'rowEdit').trigger('click');
      expect([wrapper.vm.itemId, wrapper.vm.inventoryDialog]).to.deep.equal([2, true]);
    });
  });

  it('names a workspace by the display name, without the name of the template in a default one', () => {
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
