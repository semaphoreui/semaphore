// Reproductions of open Copilot findings on PR #4465. Not for commit.
import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import EndpointForm from '@/components/EndpointForm.vue';
import IntegrationAuthForm from '@/components/IntegrationAuthForm.vue';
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
