import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import Runners from '@/views/Runners.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

const projectRunner = {
  id: 5, name: 'build-box', project_id: 7, active: true, registered: true, tags: [],
};

describe('Runners.vue on a project page', () => {
  let http;
  let wrapper;
  let runners;

  beforeEach(() => {
    runners = [];
    http = mockAxios();
    http.respond((c) => (c.url.endsWith('/runners') ? runners : []));
  });

  afterEach(() => {
    if (wrapper) wrapper.unmount();
    http.restore();
  });

  async function mountRunners({ features = {}, user = { admin: true }, planTier = '' } = {}) {
    wrapper = mount(Runners, {
      props: {
        projectId: 7,
        user,
        systemInfo: { features, use_remote_runner: true, plan_tier: planTier },
      },
      global: {
        mocks: {
          $t: (k) => k,
          $filters: { formatDate: (d) => d },
          $route: { query: {} },
          $router: { replace: () => {} },
        },
        stubs: {
          EditDialog: true,
          YesNoDialog: true,
          ObjectRefsDialog: true,
          RunnerForm: true,
        },
      },
    });
    await flush();
  }

  describe('without the project_runners feature', () => {
    it('shows what project runners give in place of an empty table', async () => {
      await mountRunners();

      expect(wrapper.get('[data-testid="proFeatureEmpty-title"]').text())
        .to.contain('project_runners_pro_title');
      expect(wrapper.get('[data-testid="proFeatureEmpty-text"]').text())
        .to.equal('project_runners_pro_text');
      expect(wrapper.find('[data-testid="runners-table"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="runners-new"]').exists()).to.equal(false);
    });

    // Runners left from an expired plan, or added by a PRO user of the team, are still the
    // project's: they stay listed under the notice.
    it('keeps the runners the project already has listed', async () => {
      runners = [projectRunner];
      await mountRunners();

      expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="runners-table"]').exists()).to.equal(true);
      expect(wrapper.text()).to.contain('build-box');
    });

    it('offers the upgrade to whoever manages the system', async () => {
      await mountRunners();

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(false);
    });

    it('sends anyone else to an admin', async () => {
      await mountRunners({ user: { admin: false } });

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(true);
    });

    it('sends a user without the Pro flag to an admin for it on a licensed instance', async () => {
      await mountRunners({ planTier: 'pro', user: { admin: true, pro: false } });

      expect(wrapper.find('[data-testid="proFeatureEmpty-askProUser"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
    });
  });

  it('shows the table and the New Runner button with the feature', async () => {
    await mountRunners({ features: { project_runners: true } });

    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="runners-table"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="runners-new"]').exists()).to.equal(true);
  });
});
