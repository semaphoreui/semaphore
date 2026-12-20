import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import mockAxios from './helpers/axiosMock';

describe('Terraform template backend settings', () => {
  let http;
  let wrapper;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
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
});
