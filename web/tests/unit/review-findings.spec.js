// Reproductions of open Copilot findings on PR #4465. Not for commit.
import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import EndpointForm from '@/components/EndpointForm.vue';
import IntegrationAuthForm from '@/components/IntegrationAuthForm.vue';
import Integrations from '@/views/project/Integrations.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

describe('review: EndpointForm switched to None (Copilot 4775253636)', () => {
  let http;
  beforeEach(() => { http = mockAxios(); });
  afterEach(() => { http.restore(); });

  it('does not send the old key once the auth method is None', async () => {
    http.respond((c) => {
      if (c.method === 'put') return {};
      if (c.url.endsWith('/keys')) return [{ id: 2, name: 'token', type: 'string' }];
      return {
        id: 4, name: 'hooks', auth_method: 'token', auth_header: 'X-Token', auth_secret_id: 2,
      };
    });
    const wrapper = mount(EndpointForm, {
      props: { projectId: 7, itemId: 4 },
      global: { mocks: { $t: (k) => k } },
    });
    await flush();

    // What the Auth method select does when the user picks None.
    const authForm = wrapper.findComponent(IntegrationAuthForm);
    expect(authForm.exists(), 'IntegrationAuthForm rendered').to.equal(true);
    authForm.vm.authMethod = '';
    await flush();
    await wrapper.vm.save();

    const put = http.requests.find((r) => r.method === 'put');
    expect(put, 'PUT request').to.not.equal(undefined);
    expect(put.data.auth_method).to.equal('');
    expect(put.data.auth_secret_id, 'auth_secret_id sent with auth method None').to.equal(null);
  });
});

describe('review: Endpoints page alias requests (Copilot 4775253700)', () => {
  let http;
  beforeEach(() => { http = mockAxios(); });
  afterEach(() => { http.restore(); });

  it('loads the aliases of all endpoints in a bounded number of requests', async () => {
    const count = 50;
    const endpoints = Array.from({ length: count }, (_, i) => ({ id: i + 1, name: `e${i + 1}`, auth_method: '' }));
    http.respond((c) => {
      if (c.url.endsWith('/endpoints')) return endpoints;
      if (c.url.endsWith('/aliases')) return [];
      return [];
    });

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:all(.*)', component: { template: '<div />' } }],
    });
    mount(Integrations, {
      props: {
        projectId: 7, projectType: '', userId: 1, user: { id: 1 }, features: {}, tab: 'endpoints', isAdmin: true, userPermissions: 0,
      },
      global: {
        plugins: [router],
        mocks: { $t: (k) => k },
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
    await flush();

    const aliasRequests = http.requests.filter((r) => r.url.endsWith('/aliases'));
    console.log(`endpoints: ${count}, alias requests on one page load: ${aliasRequests.length}`);
    expect(aliasRequests.length).to.be.at.most(1);
  });
});
