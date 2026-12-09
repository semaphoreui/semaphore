import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import WorkflowView from '@/views/project/WorkflowView.vue';
import { USER_PERMISSIONS } from '@/lib/constants';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

const wrappers = [];

function mountView(props = {}) {
  const wrapper = mount(WorkflowView, {
    props: { projectId: 7, userPermissions: 0, ...props },
    global: {
      mocks: { $t: (k) => k, $route: { params: { workflowId: '3' } } },
      stubs: {
        RouterLink: true,
        RouterView: true,
        YesNoDialog: true,
        WorkflowRunDialog: true,
      },
    },
  });
  wrappers.push(wrapper);
  return wrapper;
}

describe('WorkflowView.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond(() => ({ id: 3, name: 'Deploy', survey_vars: [] }));
  });

  afterEach(() => {
    wrappers.splice(0).forEach((wrapper) => wrapper.unmount());
    http.restore();
  });

  it('loads the workflow named by the route', async () => {
    const wrapper = mountView();
    await flush();

    expect(http.requests.map((r) => r.url)).to.deep.equal(['/api/project/7/workflows/3']);
    expect(wrapper.find('[data-testid="workflow-page"]').attributes('data-state')).to.equal('ready');
    expect(wrapper.find('[data-testid="workflow-name"]').text()).to.equal('Deploy');
  });

  [
    {
      name: 'no permission', userPermissions: 0, run: false, update: false,
    },
    {
      name: 'run workflows', userPermissions: USER_PERMISSIONS.runWorkflows, run: true, update: false,
    },
    {
      name: 'edit workflows', userPermissions: USER_PERMISSIONS.editWorkflows, run: false, update: true,
    },
  ].forEach((tt) => {
    it(`offers to run, edit and delete by permission: ${tt.name}`, async () => {
      const wrapper = mountView({ userPermissions: tt.userPermissions });
      await flush();

      expect(wrapper.find('[data-testid="workflow-run"]').exists()).to.equal(tt.run);
      expect(wrapper.find('[data-testid="workflow-edit"]').exists()).to.equal(tt.update);
      expect(wrapper.find('[data-testid="workflow-delete"]').exists()).to.equal(tt.update);
    });
  });
});
