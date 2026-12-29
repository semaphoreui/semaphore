import { expect } from 'chai';
import { mount, shallowMount } from '@vue/test-utils';
import TaskParamsForm from '@/components/TaskParamsForm.vue';
import mockAxios from './helpers/axiosMock';

describe('TaskParamsForm.vue', () => {
  it('emits update:modelValue when app params (debug/diff/etc) change', async () => {
    const wrapper = shallowMount(TaskParamsForm, {
      // v-model of a Vue 3 component: modelValue / update:modelValue (Vue 2: value / input)
      props: {
        modelValue: { params: { limit: ['web'] } },
        template: { app: 'ansible', survey_vars: [] },
      },
      global: { mocks: { $t: (k) => k } },
    });
    // Let the async created()/afterLoadData() chain fully settle first —
    // it emits `update:modelValue` itself, which must not count as the change event.
    await new Promise((resolve) => { setTimeout(resolve, 10); });
    const before = (wrapper.emitted()['update:modelValue'] || []).length;

    // What TaskParamsAnsibleForm's v-model does on a checkbox toggle.
    wrapper.vm.item.params = { ...wrapper.vm.item.params, debug: true, diff: true };
    await wrapper.vm.$nextTick();

    const emitted = wrapper.emitted()['update:modelValue'] || [];
    // emitted() holds live references, so check a NEW event fired after the
    // change — the payload object is always up to date by aliasing.
    expect(emitted.length, 'update:modelValue must be emitted on params change').to.be.greaterThan(before);
    const last = emitted[emitted.length - 1][0];
    expect(last.params.debug).to.equal(true);
    expect(last.params.diff).to.equal(true);
  });
});

// A schedule or an integration keeps one TaskParamsForm while its template is changed
// (ScheduleForm, IntegrationForm); `item.task_params` is what they save.
describe('TaskParamsForm.vue agent prompt', () => {
  const agent = (id, taskParams) => ({
    id, app: 'claude', survey_vars: [], task_params: taskParams,
  });
  const open = agent(1, { prompt: 'fix the build', allow_override_prompt: true });
  const alsoOpen = agent(2, { prompt: 'write the docs', allow_override_prompt: true });
  const closed = agent(3, { prompt: 'review the code' });

  // Mounted in full: the prompt field is a real textarea.
  async function mountForm(template, params) {
    const wrapper = mount(TaskParamsForm, {
      props: { modelValue: { params }, template },
      global: { mocks: { $t: (k) => k } },
    });
    await new Promise((resolve) => { setTimeout(resolve, 10); });
    return wrapper;
  }

  const prompt = (wrapper) => wrapper.find('[data-testid="taskParams-agentPrompt"] textarea');

  // The params as they are sent: the form keeps `tags`, `limit` and `skip_tags` as undefined keys.
  const sent = (params) => JSON.parse(JSON.stringify(params));

  function lastEmitted(wrapper) {
    const events = wrapper.emitted()['update:modelValue'] || [];
    return events.length ? events[events.length - 1][0] : undefined;
  }

  it('drops the prompt when the new template does not let a task replace it', async () => {
    const wrapper = await mountForm(open, { prompt: 'fix the tests', debug: true });
    expect(prompt(wrapper).element.value).to.equal('fix the tests');

    await wrapper.setProps({ template: closed });

    expect(prompt(wrapper).exists()).to.equal(false);
    expect(sent(wrapper.vm.item.params)).to.deep.equal({ debug: true });
    // The owner saves what it was told, not what it gave.
    expect(sent(lastEmitted(wrapper).params)).to.deep.equal({ debug: true });
  });

  it('starts over with the prompt of the new template', async () => {
    const wrapper = await mountForm(open, { prompt: 'fix the tests' });

    await wrapper.setProps({ template: alsoOpen });

    expect(prompt(wrapper).element.value).to.equal('write the docs');
    expect(wrapper.vm.item.params).to.not.have.property('prompt');
    expect(lastEmitted(wrapper).params).to.not.have.property('prompt');
  });

  it('shows the prompt of the new template when the task had none of its own', async () => {
    const wrapper = await mountForm(open, {});
    expect(prompt(wrapper).element.value).to.equal('fix the build');

    await wrapper.setProps({ template: alsoOpen });

    expect(prompt(wrapper).element.value).to.equal('write the docs');
  });

  it('keeps a prompt typed after the change', async () => {
    const wrapper = await mountForm(open, { prompt: 'fix the tests' });
    await wrapper.setProps({ template: alsoOpen });

    await prompt(wrapper).setValue('write the changelog');

    expect(sent(lastEmitted(wrapper).params)).to.deep.equal({ prompt: 'write the changelog' });
  });

  it('drops a saved prompt the template no longer lets a task replace', async () => {
    const params = { prompt: 'fix the tests', debug: true };
    const wrapper = await mountForm(closed, params);

    expect(prompt(wrapper).exists()).to.equal(false);
    expect(sent(wrapper.vm.item.params)).to.deep.equal({ debug: true });
    // The owner's params are the same object: what it saves has no prompt either.
    expect(sent(params)).to.deep.equal({ debug: true });
  });

  it('keeps a saved prompt the template allows, and the template when it is loaded again', async () => {
    const wrapper = await mountForm(open, { prompt: 'fix the tests' });

    // The same template, a new object: the list of templates was loaded again.
    await wrapper.setProps({ template: { ...open } });

    expect(prompt(wrapper).element.value).to.equal('fix the tests');
    expect(sent(wrapper.vm.item.params)).to.deep.equal({ prompt: 'fix the tests' });
  });

  it('leaves the params of other apps alone', async () => {
    const ansible = { id: 4, app: 'ansible', survey_vars: [] };
    const wrapper = await mountForm(ansible, { prompt: 'x' });

    expect(wrapper.vm.item.params.prompt).to.equal('x');
  });
});

// A schedule and an integration keep one form while the user picks another template in it.
describe('TaskParamsForm.vue template change', () => {
  const alpha = {
    id: 1,
    project_id: 7,
    app: 'ansible',
    inventory_id: 1,
    survey_vars: [{ name: 'alpha_only', title: 'Alpha only', type: '' }],
    task_params: { limit: ['alpha-hosts'] },
  };
  const beta = {
    id: 2,
    project_id: 7,
    app: 'ansible',
    inventory_id: 2,
    survey_vars: [
      {
        name: 'target_env', title: 'Target Env', type: '', default_value: 'staging',
      },
      {
        name: 'regions', title: 'Regions', type: 'select', values: [],
      },
    ],
    task_params: { allow_override_inventory: true, limit: ['beta-hosts'] },
  };
  const gamma = {
    id: 3,
    project_id: 7,
    app: 'tofu',
    inventory_id: 9,
    survey_vars: [],
    task_params: { allow_override_inventory: true },
  };
  const inventories = [{ id: 1, name: 'Production' }, { id: 2, name: 'Staging' }];
  const workspaces = [{ id: 9, name: 'default' }];

  let http;

  beforeEach(() => {
    http = mockAxios();
  });

  afterEach(() => {
    http.restore();
  });

  const settle = () => new Promise((resolve) => { setTimeout(resolve, 10); });

  async function mountForm(template, modelValue) {
    const wrapper = shallowMount(TaskParamsForm, {
      props: { modelValue, template },
      global: { mocks: { $t: (k) => k } },
    });
    await settle();
    return wrapper;
  }

  function lastEmitted(wrapper) {
    const events = wrapper.emitted()['update:modelValue'];
    return events[events.length - 1][0];
  }

  it('loads the inventories and the survey defaults of the new template', async () => {
    http.respond(() => inventories);
    const wrapper = await mountForm(alpha, {});
    expect(http.requests).to.have.length(0);

    await wrapper.setProps({ template: beta });
    await settle();

    expect(http.requests.map((r) => r.url)).to.deep.equal(['/api/project/7/inventory?app=ansible']);
    expect(wrapper.vm.inventory).to.deep.equal(inventories);
    expect(wrapper.vm.inventory_id).to.equal(2);
    expect(wrapper.vm.editedEnvironment).to.deep.equal({ target_env: 'staging', regions: [] });
    // The owner saves what it was told.
    expect(JSON.parse(lastEmitted(wrapper).environment)).to.deep.equal({ target_env: 'staging', regions: [] });
  });

  it('forgets the values given for the previous template and keeps the message', async () => {
    http.respond(() => inventories);
    const wrapper = await mountForm(beta, {
      message: 'nightly',
      inventory_id: 1,
      environment: '{"target_env":"production"}',
      secret: '{"token":"s3cret"}',
      params: { debug: true },
    });

    await wrapper.setProps({ template: alpha });
    await settle();

    const saved = lastEmitted(wrapper);
    expect(saved.message).to.equal('nightly');
    expect(saved.inventory_id).to.equal(null);
    expect(JSON.parse(saved.environment)).to.deep.equal({});
    expect(JSON.parse(saved.secret)).to.deep.equal({});
    expect(saved.params.debug).to.equal(true);
    expect(saved.params.limit).to.deep.equal(['alpha-hosts']);
  });

  it('has the values of the new template before its inventories are loaded', async () => {
    http.respond(() => new Promise(() => {}));
    const wrapper = await mountForm(alpha, {});

    await wrapper.setProps({ template: beta });
    await settle();

    const saved = lastEmitted(wrapper);
    expect(wrapper.vm.inventory).to.equal(null);
    expect(JSON.parse(saved.environment)).to.deep.equal({ target_env: 'staging', regions: [] });
    expect(saved.params.limit).to.deep.equal(['beta-hosts']);
  });

  it('loads the inventories of the template it was started for', async () => {
    const deploy = {
      ...beta, id: 4, type: 'deploy', build_template_id: 5,
    };
    let finishBuildTasks;
    http.respond((c) => (c.url.includes('/tasks?')
      ? new Promise((resolve) => { finishBuildTasks = resolve; })
      : inventories));
    const wrapper = await mountForm(alpha, {});

    await wrapper.setProps({ template: deploy });
    await settle();
    await wrapper.setProps({ template: gamma });
    await settle();
    finishBuildTasks([]);
    await settle();

    const loaded = http.requests.map((r) => r.url).filter((url) => url.includes('/inventory?'));
    expect(loaded.filter((url) => url.includes('app=tofu'))).to.have.length(1);
  });

  it('ignores the inventories of a template that was changed while they were loading', async () => {
    const pending = {};
    http.respond((c) => new Promise((resolve) => {
      pending[c.url] = resolve;
    }));
    const wrapper = await mountForm(alpha, {});

    await wrapper.setProps({ template: beta });
    await settle();
    await wrapper.setProps({ template: gamma });
    await settle();

    pending['/api/project/7/inventory?app=tofu&template_id=3'](workspaces);
    await settle();
    pending['/api/project/7/inventory?app=ansible'](inventories);
    await settle();

    expect(wrapper.vm.inventory).to.deep.equal(workspaces);
  });

  it('keeps the values when the same template is loaded again', async () => {
    http.respond(() => inventories);
    const wrapper = await mountForm(beta, { inventory_id: 1, environment: '{"target_env":"production"}' });

    await wrapper.setProps({ template: { ...beta } });
    await settle();

    expect(wrapper.vm.inventory_id).to.equal(1);
    expect(wrapper.vm.editedEnvironment.target_env).to.equal('production');
  });
});
