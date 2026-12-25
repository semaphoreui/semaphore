import './setup';
import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import TaskForm from '@/components/TaskForm.vue';
import mockAxios, { httpError } from './helpers/axiosMock';

describe('TaskForm.vue build tasks', () => {
  let http;
  const ctx = { projectId: 7, template: { type: 'deploy', build_template_id: 3 } };

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  it('lists the successful builds', async () => {
    http.respond(() => [{ id: 1, status: 'success' }, { id: 2, status: 'error' }]);

    const builds = await TaskForm.methods.loadBuildTasks.call(ctx);

    expect(builds.map((b) => b.id)).to.deep.equal([1]);
    expect(http.requests[0].url).to.equal('/api/project/7/templates/3/tasks?status=success&limit=20');
  });

  it('has nothing to pick from when the build template is hidden', async () => {
    http.respond(() => { throw httpError(404, {}); });

    const builds = await TaskForm.methods.loadBuildTasks.call(ctx);

    expect(builds).to.deep.equal([]);
  });
});

describe('TaskForm.vue integer survey variables', () => {
  [
    ['42', true],
    ['-5', true],
    ['-', false],
    ['1.5', false],
    ['abc', false],
  ].forEach(([value, accepted]) => {
    it(`${accepted ? 'accepts' : 'rejects'} "${value}"`, async () => {
      const w = mount(TaskForm, {
        props: {
          projectId: 7,
          itemId: 'new',
          template: {
            id: 3,
            app: 'bash',
            survey_vars: [{
              name: 'offset', title: 'Offset', type: 'int', default_value: value,
            }],
          },
        },
        global: { mocks: { $t: (k) => k } },
      });
      await flushPromises();
      const field = w.findComponent('[data-testid="newTask-survey-offset"]');
      expect(field.props('modelValue')).to.equal(value);
      const errors = await field.vm.validate();
      expect(errors).to.deep.equal(accepted ? [] : ['Offset mustBeInteger']);
    });
  });
});

describe('TaskForm.vue retry on the failed hosts', () => {
  let http;
  const form = (over) => ({
    projectId: 7,
    template: { app: 'ansible', task_params: {} },
    sourceTask: { id: 12 },
    isAgent: false,
    editedEnvironment: {},
    editedSecretEnvironment: {},
    retryFailed: false,
    item: { params: { limit: ['web'], retry_failed_task_id: 5 } },
    ...over,
  });

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  it('counts the hosts the source task failed on', async () => {
    http.respond(() => [{ host: 'web-02' }, { host: 'web-03' }]);

    const count = await TaskForm.methods.loadFailedHostCount.call(form());

    expect(count).to.equal(2);
    expect(http.requests[0].url).to.equal('/api/project/7/tasks/12/ansible/hosts?failed=1');
  });

  it('offers no retry for a new task or a template that is not Ansible', async () => {
    const fresh = await TaskForm.methods.loadFailedHostCount.call(form({ sourceTask: null }));
    const shell = await TaskForm.methods.loadFailedHostCount.call(form({ template: { app: 'bash' } }));

    expect([fresh, shell]).to.deep.equal([0, 0]);
    expect(http.requests).to.have.length(0);
  });

  it('offers no retry when the hosts cannot be read', async () => {
    http.respond(() => { throw httpError(500, {}); });

    const count = await TaskForm.methods.loadFailedHostCount.call(form());

    expect(count).to.equal(0);
  });

  it('names the source task when the retry is ticked', () => {
    const ctx = form({ retryFailed: true });

    TaskForm.methods.beforeSave.call(ctx);

    expect(ctx.item.params.retry_failed_task_id).to.equal(12);
  });

  it('leaves the params of the source task as they were', () => {
    const params = { retry_failed_task_id: 5 };
    const ctx = form({ retryFailed: true, item: { params } });

    TaskForm.methods.beforeSave.call(ctx);

    expect(params.retry_failed_task_id).to.equal(5);
  });

  it('drops the retry copied from the source task when it is not ticked', () => {
    const ctx = form();

    TaskForm.methods.beforeSave.call(ctx);

    expect(ctx.item.params).to.deep.equal({ limit: ['web'] });
  });
});
