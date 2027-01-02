import './setup';
import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import ExecutionEnvironments from '@/views/ExecutionEnvironments.vue';
import ExecutionEnvironmentForm from '@/components/ExecutionEnvironmentForm.vue';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import ProjectForm from '@/components/ProjectForm.vue';
import TemplateForm from '@/components/TemplateForm.vue';
import mockAxios from './helpers/axiosMock';

const AWX = {
  id: 1, project_id: 7, name: 'AWX EE', image: 'quay.io/ansible/awx-ee:24.6.1', pull_policy: null, registry_key_id: null, project_default: true,
};
const NETWORK = {
  id: 2, project_id: 7, name: 'Network', image: 'quay.io/acme/net:1', pull_policy: 'always', registry_key_id: 5, project_default: false,
};
const KEYS = [
  { id: 4, name: 'SSH', type: 'ssh' },
  { id: 5, name: 'Quay robot', type: 'login_password' },
];
const LICENSED = { execution_environments: true };
const id = (testId) => `[data-testid="${testId}"]`;

describe('Execution environments', () => {
  let http;
  let wrapper;
  let environments;

  beforeEach(() => {
    environments = [AWX, NETWORK];
    http = mockAxios();
    http.respond(({ url, method }) => {
      if (method !== 'get') return null;
      if (url.endsWith('/refs')) return { templates: [{ id: 9, name: 'Deploy' }], projects: [] };
      if (/execution_environments\/\d+$/.test(url)) {
        return { ...environments.find((env) => url.endsWith(`/${env.id}`)) };
      }
      if (url.endsWith('/execution_environments')) return environments;
      if (url.endsWith('/keys')) return KEYS;
      if (url === '/api/project/7') return { id: 7, name: 'Demo', alert: true };
      return [];
    });
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  async function mountWith(component, props) {
    wrapper = mount(component, {
      props,
      global: {
        mocks: { $t: (key, args) => (args ? `${key} ${Object.values(args)}` : key) },
        stubs: {
          EditDialog: true, YesNoDialog: true, ObjectRefsDialog: true,
        },
      },
    });
    await flushPromises();
  }

  const writes = () => http.requests.filter((r) => r.method !== 'get');

  describe('the page', () => {
    const page = (props) => mountWith(ExecutionEnvironments, {
      projectId: 7,
      isAdmin: true,
      user: { admin: true },
      systemInfo: { features: LICENSED },
      ...props,
    });

    it('lists the environments with the default and the names of the keys', async () => {
      await page();
      const rows = wrapper.findAll(`${id('executionEnvironments-table')} tbody tr`);
      expect(rows).to.have.length(2);
      expect(rows.map((row) => row.find(id('executionEnvironments-rowDefault')).exists()))
        .to.deep.equal([true, false]);
      expect(rows[1].find(id('executionEnvironments-rowActions')).exists()).to.equal(true);
      expect(rows[1].text()).to.contain('Quay robot');
    });

    it('offers no changes to a member who may only read', async () => {
      await page({ isAdmin: false, user: {}, userPermissions: 128 });
      expect(wrapper.find(id('executionEnvironments-new')).exists()).to.equal(false);
      expect(wrapper.find(id('executionEnvironments-rowActions')).exists()).to.equal(false);
    });

    it('keeps the environments listed in a plan without the feature', async () => {
      await page({ systemInfo: { features: { execution_environments: false } } });
      expect(wrapper.find(id('proFeatureEmpty')).exists()).to.equal(true);
      expect(wrapper.find(id('executionEnvironments-new')).exists()).to.equal(false);
      expect(wrapper.find(id('executionEnvironments-table')).exists()).to.equal(true);
    });

    it('shows what uses an environment instead of deleting it', async () => {
      await page();
      await wrapper.get(id('executionEnvironments-rowDelete')).trigger('click');
      await flushPromises();
      expect(wrapper.vm.itemRefsDialog).to.equal(true);
      expect(wrapper.vm.deleteItemDialog).to.not.equal(true);
    });
  });

  describe('the default in the settings of the project', () => {
    const select = id('newProject-defaultExecutionEnvironment');
    let buildType;

    beforeEach(() => {
      buildType = process.env.VUE_APP_BUILD_TYPE;
      process.env.VUE_APP_BUILD_TYPE = 'pro_selfhosted';
    });

    afterEach(() => {
      process.env.VUE_APP_BUILD_TYPE = buildType;
    });

    it('is saved with the other settings', async () => {
      await mountWith(ProjectForm, { itemId: 7, features: LICENSED });
      expect(wrapper.vm.executionEnvironmentItems.map((item) => item.value))
        .to.deep.equal([null, 1, 2]);
      wrapper.getComponent(select).vm.$emit('update:modelValue', 2);
      await wrapper.vm.save();
      expect(writes()).to.have.length(1);
      expect(writes()[0]).to.include({ method: 'put', url: '/api/project/7' });
      expect(writes()[0].data).to.deep.include({
        id: 7, name: 'Demo', alert: true, default_execution_environment_id: 2,
      });
    });

    it('can be cleared in the open-source build', async () => {
      process.env.VUE_APP_BUILD_TYPE = '';
      http.respond(({ url }) => {
        if (url === '/api/project/7') return { id: 7, name: 'Demo', default_execution_environment_id: 2 };
        return url.endsWith('/execution_environments') ? environments : [];
      });
      await mountWith(ProjectForm, { itemId: 7, features: { execution_environments: false } });
      expect(wrapper.vm.executionEnvironmentItems.map((item) => item.value))
        .to.deep.equal([null, 2]);
      wrapper.getComponent(select).vm.$emit('update:modelValue', null);
      await wrapper.vm.save();
      expect(writes()[0].data.default_execution_environment_id).to.equal(null);
    });

    [
      ['to a new project', { itemId: 'new', features: LICENSED }],
      ['on a server without environments', { itemId: 7, features: {} }],
      ['in a plan without them', { itemId: 7, features: { execution_environments: false } }],
    ].forEach(([name, props]) => it(`is not offered ${name}`, async () => {
      await mountWith(ProjectForm, props);
      expect(wrapper.find(id('newProject-name')).exists()).to.equal(true);
      expect(wrapper.find(select).exists()).to.equal(false);
      expect(http.requests.some((r) => r.url.includes('execution_environments'))).to.equal(false);
    }));
  });

  describe('the form', () => {
    it('offers only the keys a registry accepts', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 'new' });
      expect(wrapper.vm.registryKeys.map((key) => key.id)).to.deep.equal([5]);
    });

    it('does not take a saved credential to another registry', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 2 });
      const image = wrapper.get(`${id('executionEnvironment-image')} input`);

      await image.setValue('evil.example.com/acme/net:1');
      expect(wrapper.find(id('executionEnvironment-registryKeyReset')).exists()).to.equal(true);
      await wrapper.vm.save();
      expect(writes()[0].data.registry_key_id).to.equal(null);
      expect(writes()[0].data).not.to.have.property('registry_key_confirmed');

      await image.setValue('quay.io/acme/net:2');
      expect(wrapper.find(id('executionEnvironment-registryKeyReset')).exists()).to.equal(false);
      expect(wrapper.vm.item.registry_key_id).to.equal(5);
    });

    it('keeps the credential chosen again for the new registry', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 2 });
      await wrapper.get(`${id('executionEnvironment-image')} input`).setValue('ghcr.io/acme/net:1');
      wrapper.getComponent(id('executionEnvironment-registryKeyId')).vm.$emit('update:modelValue', 5);
      await wrapper.vm.save();
      expect(writes()[0].data).to.include({ registry_key_id: 5, registry_key_confirmed: true });
    });

    it('does not send an invalid image', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 2 });
      await wrapper.get(`${id('executionEnvironment-image')} input`).setValue('Not an image');
      await wrapper.vm.save();
      expect(writes()).to.deep.equal([]);
    });
  });

  describe('the template form', () => {
    const select = id('templateForm-executionEnvironment');
    let buildType;

    beforeEach(() => {
      buildType = process.env.VUE_APP_BUILD_TYPE;
      process.env.VUE_APP_BUILD_TYPE = 'pro_selfhosted';
    });

    afterEach(() => {
      process.env.VUE_APP_BUILD_TYPE = buildType;
    });

    async function template(features, app = 'ansible', environmentId = 2) {
      const respond = ({ url }) => {
        if (url === '/api/project/7/templates/2') {
          return {
            id: 2, app, name: 'Deploy', execution_environment_id: environmentId,
          };
        }
        return url.endsWith('/execution_environments') ? environments : [];
      };
      http.respond(respond);
      wrapper = mount(EditTemplateDialog, {
        props: {
          projectId: 7, itemId: 2, itemApp: app, features,
        },
        global: {
          mocks: { $t: (key) => key },
          stubs: {
            EditDialog: { template: '<div><slot name="form" /></div>' },
            RichEditor: true,
            SurveyVars: true,
            ArgsPicker: true,
          },
        },
      });
      await flushPromises();
      return wrapper.getComponent(TemplateForm).vm;
    }

    it('chooses an environment', async () => {
      const form = await template(LICENSED);
      expect(wrapper.find(select).isVisible()).to.equal(true);
      expect(form.executionEnvironmentChoice).to.equal(2);

      form.executionEnvironmentChoice = 'none';
      expect(form.item).to.include({
        execution_environment_id: null, execution_environment_disabled: true,
      });
    });

    it('lets a template go without one in the open-source build', async () => {
      process.env.VUE_APP_BUILD_TYPE = '';
      const form = await template({ execution_environments: false });
      expect(wrapper.find(select).isVisible()).to.equal(true);
      expect(wrapper.find(id('templateForm-executionEnvironmentUpgrade')).exists()).to.equal(false);
      expect(wrapper.getComponent(select).props('disabled')).to.equal(false);
      expect(form.executionEnvironmentItems.map((item) => item.id))
        .to.deep.equal(['default', 'none', 2]);
    });

    it('is hidden in the open-source build of a project without environments', async () => {
      process.env.VUE_APP_BUILD_TYPE = '';
      environments = [];
      await template({ execution_environments: false });
      expect(wrapper.find(select).exists()).to.equal(false);
    });

    it('asks a server without environments for none', async () => {
      await template({ docker_executor: true });
      expect(wrapper.find(select).exists()).to.equal(false);
      expect(http.requests.some((r) => r.url.includes('execution_environments'))).to.equal(false);
    });

    it('is not offered to an AI agent, which containers do not run', async () => {
      await template(LICENSED, 'claude', null);
      expect(wrapper.find(select).isVisible()).to.equal(false);
    });

    it('lets an AI agent drop the environment made by the upgrade', async () => {
      const form = await template(LICENSED, 'claude');
      expect(wrapper.find(select).isVisible()).to.equal(true);
      expect(form.executionEnvironmentItems.map((item) => item.id)).to.deep.equal(['none', 2]);
    });
  });
});
