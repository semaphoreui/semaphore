import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import IntegrationMatcher from '@/views/project/IntegrationMatcher.vue';
import IntegrationMatcherForm from '@/components/IntegrationMatcherForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

/** A router on the page of integration 3 of project 7: both components read the id from it. */
async function routerOnIntegration() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/project/:projectId/integrations/:integrationId', component: { template: '<div />' } }],
  });
  await router.push('/project/7/integrations/3');
  return router;
}

const header = {
  id: 1, name: 'push', match_type: 'header', method: 'equals', key: 'X-Event', value: 'push',
};
const always = {
  id: 2, name: 'any', match_type: 'always', method: '', key: '', value: '',
};

describe('IntegrationMatcher.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  async function mountWith(matchers) {
    http.respond((c) => (c.url.endsWith('/matchers') ? matchers : []));
    const wrapper = mount(IntegrationMatcher, {
      props: { projectId: 7, isAdmin: true, userPermissions: 0 },
      global: {
        plugins: [await routerOnIntegration()],
        mocks: { $t: (k) => k },
        stubs: {
          EditDialog: true, YesNoDialog: true, ObjectRefsDialog: true, IntegrationMatcherForm: true,
        },
      },
    });
    await flush();
    return wrapper;
  }

  const warnings = (wrapper) => ({
    none: wrapper.find('[data-testid="integrationMatcher-noneWarning"]').exists(),
    always: wrapper.find('[data-testid="integrationMatcher-alwaysWarning"]').exists(),
  });

  // A run without matchers never starts.
  it('warns that a run without matchers never starts', async () => {
    const wrapper = await mountWith([]);
    expect(warnings(wrapper)).to.deep.equal({ none: true, always: false });
    expect(wrapper.find('[data-testid="integrationMatcher-noneWarning"]').text()).to.equal('matchersNoneWarning');
  });

  it('warns that a run with only Always matchers starts on every request', async () => {
    const wrapper = await mountWith([always]);
    expect(warnings(wrapper)).to.deep.equal({ none: false, always: true });
    expect(wrapper.find('[data-testid="integrationMatcher-alwaysWarning"]').text()).to.equal('matchersAlwaysWarning');
  });

  it('shows no warning when a matcher filters the requests', async () => {
    expect(warnings(await mountWith([header]))).to.deep.equal({ none: false, always: false });
    // Always next to a real matcher does not lift it.
    const mixed = await mountWith([header, always]);
    expect(warnings(mixed)).to.deep.equal({ none: false, always: false });
  });
});

describe('IntegrationMatcherForm.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  async function mountForm(props) {
    return mount(IntegrationMatcherForm, {
      props: { projectId: 7, ...props },
      global: { plugins: [await routerOnIntegration()], mocks: { $t: (k) => k } },
    });
  }

  const fields = (wrapper) => ['key', 'method', 'value', 'bodyDataType']
    .filter((f) => wrapper.find(`[data-testid="integrationMatcherForm-${f}"]`).exists());

  it('offers Always and hides the fields it does not read', async () => {
    http.respond(() => ({}));
    const wrapper = await mountForm({ itemId: 'new' });
    await flush();

    expect(wrapper.vm.matchTypes.map((t) => t.id)).to.include('always');

    wrapper.vm.item.match_type = 'header';
    await flush();
    expect(fields(wrapper)).to.deep.equal(['key', 'method', 'value']);

    wrapper.vm.item.match_type = 'always';
    await flush();
    expect(fields(wrapper)).to.deep.equal([]);
  });

  it('saves an Always matcher with a name and the match type only', async () => {
    http.respond((c) => (c.method === 'post' ? { id: 5 } : {}));
    const wrapper = await mountForm({ itemId: 'new' });
    await flush();

    wrapper.vm.item.name = 'every request';
    wrapper.vm.item.match_type = 'always';
    await flush();
    await wrapper.vm.save();

    expect(wrapper.vm.formError).to.equal(null);
    const post = http.requests.find((r) => r.method === 'post');
    expect(post, 'POST request').to.not.equal(undefined);
    expect(post.url).to.equal('/api/project/7/integrations/3/matchers');
    expect(post.data.match_type).to.equal('always');
    expect(post.data.name).to.equal('every request');
    expect(post.data.integration_id).to.equal(3);
  });
});
