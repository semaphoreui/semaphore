import './setup';
import { expect } from 'chai';
import { h } from 'vue';
import { RouterView } from 'vue-router';
import { flushPromises, mount } from '@vue/test-utils';
import ExecutionEnvironments from '@/views/ExecutionEnvironments.vue';
import ExecutionEnvironmentDefault from '@/components/ExecutionEnvironmentDefault.vue';
import ExecutionEnvironmentForm from '@/components/ExecutionEnvironmentForm.vue';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import TemplateForm from '@/components/TemplateForm.vue';
import mockAxios from './helpers/axiosMock';

const GLOBAL = {
  id: 1, project_id: null, name: 'AWX EE', image: 'quay.io/ansible/awx-ee:24.6.1', pull_policy: null, registry_key_id: null, system_default: true,
};
const OWN = {
  id: 2, project_id: 7, name: 'Network', image: 'quay.io/acme/net:1', pull_policy: 'always', registry_key_id: 5, system_default: false,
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
    environments = [GLOBAL, OWN];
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

  async function mountWith(component, props, plugins = []) {
    wrapper = mount(component, {
      props,
      global: {
        plugins,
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

    it('lets a project change its own environments and only use the global ones', async () => {
      await page();
      const rows = wrapper.findAll(`${id('executionEnvironments-table')} tbody tr`);
      expect(rows).to.have.length(2);
      expect(rows[0].find(id('executionEnvironments-rowGlobal')).exists()).to.equal(true);
      expect(rows[0].find(id('executionEnvironments-rowActions')).exists()).to.equal(false);
      expect(rows[1].find(id('executionEnvironments-rowActions')).exists()).to.equal(true);
      expect(rows[1].text()).to.contain('Quay robot');
    });

    it('offers no changes to a member who may only read', async () => {
      await page({ isAdmin: false, user: {}, userPermissions: 128 });
      expect(wrapper.find(id('executionEnvironments-new')).exists()).to.equal(false);
      expect(wrapper.find(id('executionEnvironments-rowActions')).exists()).to.equal(false);
      expect(wrapper.getComponent(ExecutionEnvironmentDefault).props('canEdit')).to.equal(false);
    });

    it('asks for the global environments without a project, and for no keys', async () => {
      environments = [GLOBAL];
      await page({ projectId: null });
      expect(http.requests.map((r) => r.url)).to.deep.equal(['/api/execution_environments']);
      expect(wrapper.find(id('executionEnvironments-rowActions')).exists()).to.equal(true);
    });

    it('sends nobody but a system manager to edit the global environments', async () => {
      await page({
        projectId: null, isAdmin: false, user: { global_permissions: 0 }, userPermissions: 255,
      });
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

    it('does not go back to a default read before the last change', async () => {
      const list = (current) => [1, 2, 3]
        .map((n) => ({ ...GLOBAL, id: n, system_default: n === current }));
      environments = list(1);
      await page({ projectId: null });

      const answers = [];
      http.respond(({ url, method }) => {
        if (method === 'get' && url.endsWith('/execution_environments')) {
          return new Promise((resolve) => { answers.push(resolve); });
        }
        return method === 'get' ? { ...GLOBAL } : null;
      });
      const setting = wrapper.getComponent(ExecutionEnvironmentDefault).vm;
      await setting.save(3);
      await setting.save(2);
      answers[0](list(3));
      await flushPromises();
      expect(setting.currentId).to.equal(2);
      answers[1](list(2));
      await flushPromises();
      expect(wrapper.vm.items).to.deep.equal(list(2));
      await setting.save(null);
      expect(writes().pop().url).to.equal('/api/execution_environments/2');
    });

    it('starts anew when the address moves between a project and the system', async () => {
      const { default: router } = await import('@/router');
      await router.push('/project/7/execution_environments');
      const App = {
        render() {
          return h(RouterView, {
            projectId: parseInt(this.$route.params.projectId, 10) || null,
            user: { admin: true },
            systemInfo: { features: LICENSED },
          });
        },
      };
      await mountWith(App, {}, [router]);
      const shown = () => wrapper.getComponent(ExecutionEnvironments).vm;
      shown().editItem(2);

      environments = [GLOBAL];
      await router.push('/execution_environments');
      await flushPromises();
      expect(shown().items).to.deep.equal([GLOBAL]);
      expect(shown().editDialog).to.not.equal(true);
      expect(shown().headers.map((x) => x.key)).to.not.include('registry_key_id');

      environments = [GLOBAL, OWN];
      await router.push('/project/7/execution_environments');
      await flushPromises();
      expect(shown().items).to.have.length(2);
      expect(shown().keys).to.have.length(2);
    });
  });

  describe('the default', () => {
    it('is saved with the other settings of the project left as they are', async () => {
      await mountWith(ExecutionEnvironmentDefault, { projectId: 7, environments, canEdit: true });
      expect(wrapper.vm.items[0].title).to.contain('AWX EE');
      await wrapper.vm.save(2);
      expect(writes()).to.have.length(1);
      expect(writes()[0]).to.include({ method: 'put', url: '/api/project/7' });
      expect(writes()[0].data).to.deep.equal({
        id: 7, name: 'Demo', alert: true, default_execution_environment_id: 2,
      });
    });

    it('of the system is a mark on the environment, moved before the list is read again', async () => {
      environments = [GLOBAL, { ...GLOBAL, id: 3, system_default: false }];
      await mountWith(ExecutionEnvironmentDefault, { environments, canEdit: true });
      await wrapper.vm.save(3);
      await wrapper.vm.save(null);
      expect(writes().map((r) => [r.url, r.data.system_default])).to.deep.equal([
        ['/api/execution_environments/3', true], ['/api/execution_environments/3', false],
      ]);
    });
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

      await image.setValue('quay.io/acme/net:2');
      expect(wrapper.find(id('executionEnvironment-registryKeyReset')).exists()).to.equal(false);
      expect(wrapper.vm.item.registry_key_id).to.equal(5);
    });

    it('keeps the credential chosen again for the new registry', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 2 });
      await wrapper.get(`${id('executionEnvironment-image')} input`).setValue('ghcr.io/acme/net:1');
      wrapper.vm.item.registry_key_id = 5;
      wrapper.vm.onKeyChosen(5);
      await wrapper.vm.save();
      expect(writes()[0].data.registry_key_id).to.equal(5);
    });

    it('does not send an invalid image', async () => {
      await mountWith(ExecutionEnvironmentForm, { projectId: 7, itemId: 2 });
      await wrapper.get(`${id('executionEnvironment-image')} input`).setValue('Not an image');
      await wrapper.vm.save();
      expect(writes()).to.deep.equal([]);
    });

    it('has no credential for a global environment', async () => {
      await mountWith(ExecutionEnvironmentForm, { itemId: 'new' });
      expect(wrapper.find(id('executionEnvironment-registryKeyId')).exists()).to.equal(false);
      expect(wrapper.find(id('executionEnvironment-globalInfo')).exists()).to.equal(true);
      expect(http.requests).to.deep.equal([]);
    });
  });

  describe('the template form', () => {
    const select = id('templateForm-executionEnvironment');
    const oldField = id('templateForm-executorImage');
    let buildType;

    beforeEach(() => {
      buildType = process.env.VUE_APP_BUILD_TYPE;
      process.env.VUE_APP_BUILD_TYPE = 'pro_selfhosted';
    });

    afterEach(() => {
      process.env.VUE_APP_BUILD_TYPE = buildType;
    });

    async function template(features, app = 'ansible') {
      const respond = ({ url }) => {
        if (url === '/api/project/7/templates/2') {
          return {
            id: 2, app, name: 'Deploy', execution_environment_id: 2,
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

    it('chooses an environment in place of the image', async () => {
      const form = await template(LICENSED);
      expect(wrapper.find(select).isVisible()).to.equal(true);
      expect(wrapper.find(oldField).exists()).to.equal(false);
      expect(form.executionEnvironmentChoice).to.equal(2);
      expect(form.item).to.not.have.property('executor_image');

      form.executionEnvironmentChoice = 'none';
      expect(form.item).to.include({
        execution_environment_id: null, execution_environment_disabled: true,
      });
    });

    it('keeps the image for a server without environments and asks it for none', async () => {
      await template({ docker_executor: true });
      expect(wrapper.find(select).exists()).to.equal(false);
      expect(wrapper.find(oldField).exists()).to.equal(true);
      expect(http.requests.some((r) => r.url.includes('execution_environments'))).to.equal(false);
    });

    it('is not offered to an AI agent, which containers do not run', async () => {
      await template(LICENSED, 'claude');
      expect(wrapper.find(select).isVisible()).to.equal(false);
      expect(wrapper.find(oldField).exists()).to.equal(false);
    });
  });
});
