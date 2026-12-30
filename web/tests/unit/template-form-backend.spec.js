import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import mockAxios from './helpers/axiosMock';

describe('Terraform template backend settings', () => {
  let http;
  let wrapper;
  let buildType;

  beforeEach(() => {
    http = mockAxios();
    buildType = process.env.VUE_APP_BUILD_TYPE;
    process.env.VUE_APP_BUILD_TYPE = 'pro_selfhosted';
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
    process.env.VUE_APP_BUILD_TYPE = buildType;
  });

  async function editTemplate(enabled, taskParams = {}) {
    http.respond(({ url }) => (url === '/api/project/1/templates/2'
      ? {
        id: 2, app: 'terraform', name: 'Deploy', task_params: taskParams,
      }
      : []));
    wrapper = mount(EditTemplateDialog, {
      props: {
        projectId: 1, itemId: 2, itemApp: 'terraform', features: { terraform_backend: enabled },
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
  }

  const override = '[data-testid="templateForm-overrideBackend"]';
  const filename = '[data-testid="templateForm-backendFilename"]';

  it('enables the filename when the user checks Override backend settings', async () => {
    await editTemplate(true);
    expect(wrapper.get(override).text()).not.to.include('PRO');
    expect(wrapper.get(`${override} input`).element.disabled).to.equal(false);
    expect(wrapper.get(`${filename} input`).element.disabled).to.equal(true);
    await wrapper.get(`${override} input`).setValue(true);
    expect(wrapper.get(`${filename} input`).element.disabled).to.equal(false);
  });

  it('shows the saved setting as read-only without the backend feature', async () => {
    await editTemplate(false, { override_backend: true });
    expect(wrapper.get(override).text()).to.include('PRO');
    expect(wrapper.get(`${override} input`).element.checked).to.equal(true);
    expect(wrapper.get(`${override} input`).element.disabled).to.equal(true);
    expect(wrapper.find(filename).exists()).to.equal(false);
  });

  it('hides the setting in the community build', async () => {
    process.env.VUE_APP_BUILD_TYPE = '';
    await editTemplate(false, { override_backend: true });
    expect(wrapper.find(override).exists()).to.equal(false);
    expect(wrapper.find(filename).exists()).to.equal(false);
  });
});
