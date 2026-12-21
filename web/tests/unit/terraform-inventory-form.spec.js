import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import mockAxios, { httpError } from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

const KEYS = [{ id: 4, name: 'None', type: 'none' }];

// A workspace of the project, as the server returns it: it names no template.
const stored = () => ({
  id: 9,
  name: 'prod',
  inventory: 'prod',
  type: 'tofu-workspace',
  ssh_key_id: 4,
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

  // `workspace` is the workspace the server has, null when the form creates one.
  async function mountForm(props, workspace) {
    http.respond((c) => {
      if (c.url.endsWith('/keys')) return KEYS;
      if (c.method === 'get') return { ...workspace };
      return c.method === 'post' && c.url.endsWith('/inventory') ? { ...c.data, id: 9 } : '';
    });
    wrapper = mount(TerraformInventoryForm, {
      props: {
        projectId: 1, itemId: workspace ? workspace.id : 'new', type: 'tofu-workspace', ...props,
      },
      global: { mocks: { $t: (k) => k } },
    });
    await flush();
  }

  const displayName = () => wrapper.get('[data-testid="tfWorkspace-name"] input');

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

  // A workspace belongs to the project: the form neither sends an owner nor a sharing flag.
  function expectNoOwner(data) {
    expect(data).to.not.have.property('template_id');
    expect(data).to.not.have.property('shared');
  }

  it('has no box to share a workspace: every workspace can be attached to any template', async () => {
    await mountForm({ templateId: 5 });

    expect(wrapper.find('[data-testid="tfWorkspace-shared"]').exists()).to.equal(false);
  });

  it('creates a workspace on the Inventory page, attached to no template', async () => {
    await mountForm({});
    await fill('prod');

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].method).to.equal('post');
    expect(requests[0].url).to.equal('/api/project/1/inventory');
    expect(requests[0].data).to.include({
      name: 'prod', inventory: 'prod', type: 'tofu-workspace', ssh_key_id: 4,
    });
    expectNoOwner(requests[0].data);
  });

  it('attaches a workspace to the template it is created in', async () => {
    await mountForm({ templateId: 5 });
    await fill('prod');

    const requests = await save();

    expect(requests).to.have.length(2);
    expect(requests[0].method).to.equal('post');
    expect(requests[0].url).to.equal('/api/project/1/inventory');
    expect(requests[0].data).to.include({ name: 'prod', inventory: 'prod', type: 'tofu-workspace' });
    expectNoOwner(requests[0].data);
    expect(requests[1].method).to.equal('post');
    expect(requests[1].url).to.equal('/api/project/1/templates/5/inventory/9/attach');

    const saved = wrapper.emitted('save');
    expect(saved).to.have.length(1);
    expect(saved[0][0].action).to.equal('new');
  });

  describe('a save repeated after the attach failed', () => {
    const ATTACH = '/api/project/1/templates/5/inventory/9/attach';

    // The workspaces of the template as the server lists them, and how many attaches it refuses
    // before it takes one.
    let attachedIds;
    let failures;

    // The first save creates the workspace 9 and fails to attach it.
    async function failToAttach() {
      attachedIds = [];
      failures = 1;
      await mountForm({ templateId: 5 });
      http.respond((c) => {
        if (c.url.endsWith('/keys')) return KEYS;
        if (c.url.endsWith('/inventory?template_id=5')) return attachedIds.map((id) => ({ id }));
        if (c.url === ATTACH) {
          if (failures > 0) {
            failures -= 1;
            throw httpError(500, { error: 'attach failed' });
          }
          attachedIds.push(9);
          return '';
        }
        return c.method === 'post' ? { ...c.data, id: 9 } : '';
      });
      await fill('prod');

      const requests = await save();

      expect(requests.map((r) => `${r.method} ${r.url}`)).to.deep.equal([
        'post /api/project/1/inventory',
        `post ${ATTACH}`,
      ]);
      expect(wrapper.get('[data-testid="tfWorkspace-error"]').text()).to.equal('attach failed');
      expect(wrapper.emitted('save')).to.equal(undefined);
      http.requests.length = 0;
    }

    it('saves and attaches the workspace it has created, and creates no other', async () => {
      await failToAttach();
      await displayName().setValue('Production');

      const requests = await save();

      expect(requests.map((r) => `${r.method} ${r.url}`)).to.deep.equal([
        'put /api/project/1/inventory/9',
        `post ${ATTACH}`,
      ]);
      // What was typed after the first save is not lost.
      expect(requests[0].data).to.include({ id: 9, name: 'Production' });
      expectNoOwner(requests[0].data);

      // The page gets one new workspace, the one of the first save.
      const saved = wrapper.emitted('save');
      expect(saved).to.have.length(1);
      expect(saved[0][0].action).to.equal('new');
      expect(saved[0][0].item).to.include({ id: 9, name: 'Production' });
    });

    it('does not attach a second time a workspace the server has attached', async () => {
      await failToAttach();
      // The answer of the first attach was lost, the attach was made.
      attachedIds = [9];

      const requests = await save();

      expect(requests.map((r) => `${r.method} ${r.url}`)).to.deep.equal([
        'put /api/project/1/inventory/9',
      ]);
      expect(wrapper.emitted('save')).to.have.length(1);
      expect(wrapper.find('[data-testid="tfWorkspace-error"]').text()).to.equal('');
    });

    it('keeps the workspace through any number of failures', async () => {
      await failToAttach();
      failures = 1;

      expect((await save()).map((r) => r.method)).to.deep.equal(['put', 'post']);
      expect(wrapper.emitted('save')).to.equal(undefined);
      http.requests.length = 0;

      expect((await save()).map((r) => r.method)).to.deep.equal(['put', 'post']);
      expect(wrapper.emitted('save')).to.have.length(1);
    });

    it('creates a workspace again once the form is opened anew', async () => {
      await failToAttach();

      await wrapper.vm.reset();
      await flush();
      await fill('staging');

      const requests = await save();

      expect(requests.map((r) => `${r.method} ${r.url}`)).to.deep.equal([
        'post /api/project/1/inventory',
        `post ${ATTACH}`,
      ]);
      expect(requests[0].data).to.include({ inventory: 'staging', name: 'staging' });
      expect(requests[0].data.id).to.equal(undefined);
      expectNoOwner(requests[0].data);
    });
  });

  it('saves a workspace edited in a template, and does not attach it a second time', async () => {
    await mountForm({ templateId: 5 }, stored());
    await fill('staging');

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].method).to.equal('put');
    expect(requests[0].url).to.equal('/api/project/1/inventory/9');
    expect(requests[0].data).to.include({ id: 9, name: 'staging', inventory: 'staging' });
    expectNoOwner(requests[0].data);
    // No list of the template is asked for either: the form has nothing to attach.
    expect(http.requests.some((r) => r.url.includes('template_id'))).to.equal(false);

    const saved = wrapper.emitted('save');
    expect(saved).to.have.length(1);
    expect(saved[0][0].action).to.equal('edit');
  });

  it('saves a workspace edited on the Inventory page', async () => {
    await mountForm({}, stored());
    await fill('staging');

    const requests = await save();

    expect(requests).to.have.length(1);
    expect(requests[0].method).to.equal('put');
    expect(requests[0].data).to.include({ id: 9, name: 'staging', inventory: 'staging' });
    expectNoOwner(requests[0].data);
  });

  describe('display name', () => {
    it('follows the workspace name until it is typed over', async () => {
      await mountForm({ templateId: 5 });
      await fill('prod');

      // The name of the template is not in it: the workspace is not the template's own.
      expect(displayName().element.value).to.equal('prod');

      await fill('prod-eu');
      expect(displayName().element.value).to.equal('prod-eu');
    });

    it('is saved as typed, whatever the workspace is renamed to', async () => {
      await mountForm({ templateId: 5 });
      await fill('prod');
      await displayName().setValue('Production EU');
      await fill('prod-eu');

      const requests = await save();

      expect(requests[0].data).to.include({ name: 'Production EU', inventory: 'prod-eu' });
    });

    it('of a stored workspace stays as it was given', async () => {
      await mountForm({ templateId: 5 }, { ...stored(), name: 'Production EU' });

      expect(displayName().element.value).to.equal('Production EU');
      await fill('staging');

      const requests = await save();

      expect(requests[0].data).to.include({ name: 'Production EU', inventory: 'staging' });
    });

    it('made by an earlier version under the name of its template stays as it was', async () => {
      await mountForm({ templateId: 5 }, { ...stored(), name: 'Infra - prod' });
      await fill('staging');

      expect((await save())[0].data).to.include({ name: 'Infra - prod', inventory: 'staging' });
    });

    it('left empty is the default one again', async () => {
      await mountForm({ templateId: 5 }, { ...stored(), name: 'Production EU' });
      await displayName().setValue('  ');

      expect(displayName().element.placeholder).to.equal('prod');
      await fill('staging');

      const requests = await save();

      expect(requests[0].data).to.include({ name: 'staging' });
    });

    it('is not changed by a save that renames nothing', async () => {
      await mountForm({ templateId: 5 }, stored());

      expect((await save())[0].data).to.include({ name: 'prod' });
    });

    it('that is the workspace name is a default one: it follows a rename', async () => {
      await mountForm({ templateId: 5 }, stored());
      await fill('staging');

      expect((await save())[0].data).to.include({ name: 'staging' });
    });
  });
});
