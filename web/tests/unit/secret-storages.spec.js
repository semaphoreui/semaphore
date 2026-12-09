import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import SecretStorages from '@/views/project/SecretStorages.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

const storage = {
  id: 4, name: 'Team Vault', type: 'vault', readonly: false,
};

describe('SecretStorages.vue', () => {
  let http;
  let wrapper;
  let storages;

  beforeEach(() => {
    storages = [];
    http = mockAxios();
    http.respond((c) => (c.url.endsWith('/secret_storages') ? storages : []));
  });

  afterEach(() => {
    if (wrapper) wrapper.unmount();
    http.restore();
  });

  async function mountPage({ features = {}, isAdmin = true, planTier = '' } = {}) {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:all(.*)', component: { template: '<div />' } }],
    });
    wrapper = mount(SecretStorages, {
      props: {
        projectId: 7, user: { id: 1 }, isAdmin, systemInfo: { features, plan_tier: planTier },
      },
      global: {
        plugins: [router],
        mocks: { $t: (k) => k },
        stubs: {
          EditDialog: true,
          YesNoDialog: true,
          ObjectRefsDialog: true,
          SecretStorageForm: true,
        },
      },
    });
    await flush();
  }

  describe('without the secret_storage_management feature', () => {
    it('shows what secret storages give in place of an empty table', async () => {
      await mountPage();

      expect(wrapper.get('[data-testid="proFeatureEmpty-title"]').text())
        .to.contain('secret_storage_pro_title');
      expect(wrapper.get('[data-testid="proFeatureEmpty-text"]').text())
        .to.equal('secret_storage_pro_text');
      expect(wrapper.find('[data-testid="secretStorages-table"]').exists()).to.equal(false);
      // Every kind in the New Storage menu needs the feature: no dead menu is offered.
      expect(wrapper.find('[data-testid="secretStorages-new"]').exists()).to.equal(false);
    });

    it('shows the logos of the storages, the Enterprise ones marked', async () => {
      await mountPage();

      // The test Vuetify has no custom icons, so the SVG itself is not checked here.
      const kinds = {
        hashicorp_vault: 'HashiCorp Vault',
        openbao: 'OpenBao',
        aws_sm: 'AWS Secrets Manager',
        azure_kv: 'Azure Key Vault',
        dvls: 'Devolutions Server',
      };
      Object.entries(kinds).forEach(([kind, name]) => {
        const logo = wrapper.find(`[data-testid="secretStorages-logo-${kind}"]`);
        expect(logo.exists(), kind).to.equal(true);
        expect(logo.find('.v-icon').exists(), kind).to.equal(true);
        expect(logo.text(), kind).to.contain(name);
        expect(logo.text().includes('Enterprise'), kind)
          .to.equal(!['hashicorp_vault', 'openbao'].includes(kind));
      });
    });

    it('shows CyberArk as coming soon', async () => {
      await mountPage();

      const logo = wrapper.get('[data-testid="secretStorages-logo-cyberark"]');
      expect(logo.find('.v-icon').exists()).to.equal(true);
      expect(logo.text()).to.contain('CyberArk');
      expect(logo.text()).to.contain('secret_storage_coming_soon');
      expect(logo.text()).to.not.contain('Enterprise');
    });

    it('keeps the storages the project already has listed', async () => {
      storages = [storage];
      await mountPage();

      expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="secretStorages-table"]').exists()).to.equal(true);
      expect(wrapper.text()).to.contain('Team Vault');
    });

    it('offers the upgrade to an admin', async () => {
      await mountPage();

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(false);
    });

    it('sends anyone else to an admin', async () => {
      await mountPage({ isAdmin: false });

      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid="proFeatureEmpty-contactAdmin"]').exists()).to.equal(true);
    });

    it('sends a user without the Pro flag to an admin for it on a licensed instance', async () => {
      await mountPage({ planTier: 'pro' });

      expect(wrapper.find('[data-testid="proFeatureEmpty-askProUser"]').exists()).to.equal(true);
      expect(wrapper.find('[data-testid="proFeatureEmpty-upgrade"]').exists()).to.equal(false);
    });
  });

  it('shows the table and the New Storage menu with the feature', async () => {
    await mountPage({ features: { secret_storage_management: true } });

    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="secretStorages-table"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="secretStorages-new"]').exists()).to.equal(true);
  });
});
