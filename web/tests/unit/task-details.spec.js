import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TaskDetails from '@/components/TaskDetails.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

describe('TaskDetails.vue task parameters', () => {
  let http;
  let wrapper;

  beforeEach(() => {
    http = mockAxios();
    http.respond((config) => (config.url === '/api/apps' ? [] : { id: 3, name: 'Deploy', app: 'ansible' }));
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  async function mountDetails(item) {
    wrapper = mount(TaskDetails, {
      props: {
        item: {
          id: 42, template_id: 3, params: {}, ...item,
        },
        projectId: 7,
      },
      global: { mocks: { $t: (k) => k, $te: () => false }, stubs: ['RouterLink'] },
    });
    await flush();
  }

  it('shows the git branch of the task', async () => {
    await mountDetails({ git_branch: 'main' });

    expect(wrapper.get('[data-testid="taskDetails-branch"]').text()).to.equal('main');
  });

  it('shows a dash for a task without a git branch', async () => {
    await mountDetails({});

    expect(wrapper.get('[data-testid="taskDetails-branch"]').text()).to.equal('—');
  });
});
