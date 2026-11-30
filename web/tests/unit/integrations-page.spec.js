import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import Integrations from '@/views/project/Integrations.vue';
import IntegrationForm from '@/components/IntegrationForm.vue';
import IntegrationGroupForm from '@/components/IntegrationGroupForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

/** What the project API returns; a test changes it to stand for another user's edit. */
function projectData() {
  return {
    endpoints: [{ id: 1, name: 'GitHub', auth_method: '' }],
    groups: [{ id: 2, name: 'Deploy hooks', endpoint_id: 1 }],
    integrations: [{
      id: 3, name: 'deploy', group_id: 2, template_id: 11,
    }],
    templates: [{
      id: 11, name: 'Deploy', app: 'bash', survey_vars: [],
    }],
  };
}

function respondWith(data) {
  return (c) => {
    if (c.url.endsWith('/endpoints')) return data.endpoints;
    if (c.url.endsWith('/aliases')) return [{ id: 9, url: 'https://example.com/api/integrations/x' }];
    if (c.url.endsWith('/integration_groups')) return data.groups;
    if (c.url.endsWith('/integrations')) return data.integrations;
    if (c.url.endsWith('/templates')) return data.templates;
    return [];
  };
}

function mountPage(props) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:all(.*)', component: { template: '<div />' } }],
  });

  return mount(Integrations, {
    props: {
      projectId: 7, projectType: '', userId: 1, user: { id: 1 }, features: {}, ...props,
    },
    global: {
      plugins: [router],
      mocks: { $t: (k) => k },
      // The embedded Endpoints page is the real one: its cards are what the finding is about.
      stubs: {
        EndpointForm: true,
        CopyClipboardButton: true,
        IntegrationForm: true,
        IntegrationGroupForm: true,
        EditDialog: true,
        YesNoDialog: true,
        ObjectRefsDialog: true,
      },
    },
  });
}

describe('Integrations.vue', () => {
  let http;
  let data;

  beforeEach(() => {
    http = mockAxios();
    data = projectData();
    http.respond(respondWith(data));
  });

  afterEach(() => {
    http.restore();
  });

  const cardControls = ['endpoints-addAlias', 'endpoints-edit', 'endpoints-delete', 'endpoints-aliasDelete'];

  // An administrator who is not a member of the project has no project permissions: `can()`
  // answers from `isAdmin` alone, so the embedded page must get it or its cards lose Add Alias,
  // Edit and Delete while the parent still offers New Endpoint.
  it('gives an administrator outside the project the endpoint controls', async () => {
    const wrapper = mountPage({ tab: 'endpoints', isAdmin: true, userPermissions: 0 });
    await flush();

    expect(wrapper.find('[data-testid="endpoints-new"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="endpoint-1"]').exists()).to.equal(true);
    cardControls.forEach((id) => {
      expect(wrapper.find(`[data-testid="${id}"]`).exists(), id).to.equal(true);
    });
  });

  it('keeps a member without permissions out of the endpoint controls', async () => {
    const wrapper = mountPage({ tab: 'endpoints', isAdmin: false, userPermissions: 0 });
    await flush();

    expect(wrapper.find('[data-testid="endpoints-new"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="endpoint-1"]').exists()).to.equal(true);
    cardControls.forEach((id) => {
      expect(wrapper.find(`[data-testid="${id}"]`).exists(), id).to.equal(false);
    });
  });

  // Both tabs are one component instance: the router swaps the `tab` prop, `created()` does not
  // run again. An endpoint renamed on the Endpoints tab must show its new name on return.
  it('reloads the endpoint names when the Integrations tab is opened again', async () => {
    const wrapper = mountPage({ tab: 'integrations', isAdmin: true });
    await flush();
    expect(wrapper.find('[data-testid="integrations-groupEndpoint"]').text()).to.contain('GitHub');

    await wrapper.setProps({ tab: 'endpoints' });
    data.endpoints = [{ id: 1, name: 'GitHub Enterprise', auth_method: '' }];
    await wrapper.setProps({ tab: 'integrations' });
    await flush();

    expect(wrapper.find('[data-testid="integrations-groupEndpoint"]').text())
      .to.contain('GitHub Enterprise');
  });
});

// EditDialog keeps its form mounted after it closes and raises `needReset` when it opens again,
// so a list loaded once in `created()` is the list of the first opening for ever.
describe('integration dialogs reopened', () => {
  let http;
  let data;

  beforeEach(() => {
    http = mockAxios();
    data = projectData();
    http.respond(respondWith(data));
  });

  afterEach(() => {
    http.restore();
  });

  function mountForm(component, props) {
    return mount(component, {
      props: { projectId: 7, itemId: 'new', ...props },
      global: {
        mocks: { $t: (k) => k },
        stubs: { TaskParamsForm: true, IntegrationAuthForm: true },
      },
    });
  }

  async function reopen(wrapper) {
    await wrapper.setProps({ needReset: false });
    await wrapper.setProps({ needReset: true });
    await flush();
  }

  it('IntegrationGroupForm offers an endpoint created after it was first opened', async () => {
    data.endpoints = [];
    const wrapper = mountForm(IntegrationGroupForm);
    await flush();
    expect(wrapper.vm.endpoints).to.deep.equal([]);

    data.endpoints = [{ id: 1, name: 'GitHub', auth_method: '' }];
    await reopen(wrapper);

    expect(wrapper.vm.endpoints).to.deep.equal([{ id: 1, name: 'GitHub', auth_method: '' }]);
    expect(wrapper.find('[data-testid="integrationGroupForm-form"]').exists()).to.equal(true);
  });

  it('IntegrationForm offers a group created after it was first opened', async () => {
    const wrapper = mountForm(IntegrationForm, { features: {} });
    await flush();
    expect(wrapper.vm.groups.map((g) => g.name)).to.deep.equal(['Deploy hooks']);

    data.groups = [...data.groups, { id: 4, name: 'Nightly', endpoint_id: 1 }];
    await reopen(wrapper);

    expect(wrapper.vm.groups.map((g) => g.name)).to.deep.equal(['Deploy hooks', 'Nightly']);
  });
});
