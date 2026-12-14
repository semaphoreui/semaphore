import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import IntegrationCalls from '@/views/project/IntegrationCalls.vue';
import EventBus from '@/event-bus';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

function mountPage(props) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:all(.*)', component: { template: '<div />' } }],
  });

  return mount(IntegrationCalls, {
    props: {
      projectId: 7, userId: 1, user: { id: 1 }, features: {}, ...props,
    },
    global: {
      plugins: [router],
      mocks: { $t: (k) => k, $filters: { formatDate: (d) => d } },
      stubs: {
        IntegrationsMenu: true,
        IntegrationCallCard: true,
        TaskLink: true,
        EditDialog: true,
        YesNoDialog: true,
        ObjectRefsDialog: true,
        // Needs a Vuetify layout to mount; the drawer is not what these tests are about.
        VNavigationDrawer: true,
      },
    },
  });
}

const callsRequested = (http) => http.requests.some((r) => r.url.includes('/integrations/calls'));

describe('IntegrationCalls.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond((c) => {
      if (c.url.includes('/integrations/calls')) {
        return [{
          id: 1, alias: 'hook', integration_name: 'deploy', outcome: 'ok', method: 'POST',
        }];
      }
      if (c.url.endsWith('/integrations')) return [{ id: 3, name: 'deploy' }];
      return [];
    });
  });

  afterEach(() => {
    http.restore();
  });

  // Without the plan the API answers 403: the page must not ask, or every visit is an error.
  it('shows the upgrade notice and requests nothing without the feature', async () => {
    const wrapper = mountPage({ features: {}, isAdmin: true });
    await flush();

    expect(wrapper.find('[data-testid="proFeatureEmpty-title"]').text())
      .to.contain('integration_history_pro_title');
    expect(wrapper.find('[data-testid="proFeatureEmpty-text"]').text())
      .to.equal('integration_history_pro_text');

    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').text())
      .to.equal('upgrade_to_pro_plan');
    expect(wrapper.find('.IntegrationCallsTable').exists()).to.equal(false);
    expect(http.requests).to.have.length(0);
  });

  it('opens the subscription dialog for the feature from the upgrade button', async () => {
    const events = [];
    const listener = (e) => events.push(e);
    EventBus.$on('i-subscription', listener);
    try {
      const wrapper = mountPage({ features: {}, isAdmin: true });
      await flush();

      await wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').trigger('click');

      expect(events).to.deep.equal([{ feature: 'integration_history' }]);
    } finally {
      EventBus.$off('i-subscription', listener);
    }
  });

  it('tells a non-admin to contact the admin instead of offering the upgrade', async () => {
    const wrapper = mountPage({ features: {}, isAdmin: false });
    await flush();

    expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(true);
  });

  // On a Pro plan the history is for Pro users: the license is there, the Pro flag is not.
  it('sends a user without the Pro flag to an admin for it and offers no upgrade', async () => {
    const wrapper = mountPage({
      features: {},
      isAdmin: true,
      systemInfo: { plan_tier: 'pro' },
      user: { id: 1, pro: false },
    });
    await flush();

    expect(wrapper.find('[data-testid="proFeatureEmpty-askProUser"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(false);
    expect(http.requests).to.have.length(0);
  });

  it('loads the history with the feature', async () => {
    const wrapper = mountPage({ features: { integration_history: true } });
    await flush();

    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(false);
    expect(wrapper.find('.IntegrationCallsTable').exists()).to.equal(true);
    expect(callsRequested(http)).to.equal(true);
    expect(wrapper.text()).to.contain('deploy');
  });

  it('loads the history once the plan is upgraded while the page is open', async () => {
    const wrapper = mountPage({ features: {}, isAdmin: true });
    await flush();
    expect(callsRequested(http)).to.equal(false);

    await wrapper.setProps({ features: { integration_history: true } });
    await flush();

    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(false);
    expect(callsRequested(http)).to.equal(true);
  });
});
