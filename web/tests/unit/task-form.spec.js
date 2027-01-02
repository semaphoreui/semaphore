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

describe('TaskForm.vue multi-select survey variables', () => {
  const regions = (defaultValue) => ({
    id: 3,
    app: 'bash',
    survey_vars: [{
      name: 'regions',
      title: 'Regions',
      type: 'select',
      required: true,
      default_value: defaultValue,
      values: [
        { name: 'US East', value: 'us-east' },
        { name: 'EU West', value: 'eu-west' },
        { name: 'AP South', value: 'ap-south' },
      ],
    }],
  });

  async function mountForm(template, environment) {
    const wrapper = mount(TaskForm, {
      props: {
        projectId: 7,
        itemId: 'new',
        template,
        sourceTask: environment === undefined
          ? undefined : { environment: JSON.stringify(environment) },
      },
      global: { mocks: { $t: (k) => k } },
    });
    await flushPromises();
    return wrapper;
  }

  const field = (wrapper) => wrapper.findComponent('[data-testid="newTask-survey-regions"]');

  [
    ['a list', ['us-east', 'eu-west'], ['us-east', 'eu-west']],
    ['a single value of an older template', 'us-east', ['us-east']],
    ['nothing', undefined, []],
  ].forEach(([title, defaultValue, expected]) => {
    it(`opens with the default: ${title}`, async () => {
      const wrapper = await mountForm(regions(defaultValue));

      expect(field(wrapper).props('modelValue')).to.deep.equal(expected);
      expect(await field(wrapper).vm.validate())
        .to.deep.equal(expected.length ? [] : ['Regions isRequired']);
    });
  });

  [
    ['the answer', { regions: ['ap-south'] }, ['ap-south']],
    ['an empty answer', { regions: [] }, []],
    ['a cleared answer', { regions: null }, []],
  ].forEach(([title, environment, expected]) => {
    it(`keeps ${title} of the task that is run again`, async () => {
      const wrapper = await mountForm(regions(['us-east', 'eu-west']), environment);

      expect(field(wrapper).props('modelValue')).to.deep.equal(expected);
    });
  });

  [
    ['with a multi-select variable', regions(['us-east']), { regions: ['us-east'] }],
    ['without survey variables', { id: 3, app: 'bash' }, {}],
  ].forEach(([title, template, expected]) => {
    it(`runs again a task stored with a null environment, template ${title}`, async () => {
      const wrapper = await mountForm(template, null);

      expect(wrapper.vm.formError).to.equal(null);
      expect(wrapper.vm.editedEnvironment).to.deep.equal(expected);
    });
  });

  it('keeps the default of the template when a chip is removed', async () => {
    const template = regions(['us-east', 'eu-west']);
    const wrapper = await mountForm(template);

    wrapper.vm.deleteItem('regions', 0);
    await wrapper.vm.$nextTick();

    expect(field(wrapper).props('modelValue')).to.deep.equal(['eu-west']);
    expect(template.survey_vars[0].default_value).to.deep.equal(['us-east', 'eu-west']);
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
