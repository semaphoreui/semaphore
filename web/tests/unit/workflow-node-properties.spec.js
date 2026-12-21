import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import WorkflowNodeProperties from '@/components/workflow/WorkflowNodeProperties.vue';
import TaskParamsForm from '@/components/TaskParamsForm.vue';

const templates = [
  {
    id: 7,
    name: 'Deploy',
    app: 'bash',
    survey_vars: [
      { name: 'image_tag', title: 'Image tag', type: '' },
      { name: 'replicas', title: 'Replicas', type: 'int' },
      { name: 'token', title: 'Token', type: 'secret' },
    ],
  },
];

const workflowVars = [
  { name: 'tag', title: 'Release tag', type: '' },
  { name: 'count', title: 'count', type: 'int' },
  { name: 'pwd', title: 'Password', type: 'secret' },
];

const inventories = [
  { id: 1, name: 'Static hosts', type: 'static' },
  { id: 2, name: 'Cloud', type: 'managed' },
  { id: 3, name: 'Hosts file', type: 'file' },
  { id: 4, name: 'Datacenter', type: 'managed' },
];

function mountPanel(node, surveyVars = workflowVars) {
  return mount(WorkflowNodeProperties, {
    // v-model of a Vue 3 component: modelValue / update:modelValue (Vue 2: value / input)
    props: {
      modelValue: node, templates, inventories, surveyVars, canManage: true,
    },
    global: {
      mocks: {
        $t: (k, params) => (params ? `${k}:${JSON.stringify(params)}` : k),
      },
      stubs: { TaskParamsForm: true },
    },
  });
}

function lastEmitted(w) {
  const events = w.emitted('update:modelValue');
  return events[events.length - 1][0];
}

function taskNode(extra = {}) {
  return {
    id: 1, kind: 'task', template_id: 7, task_params: {}, ...extra,
  };
}

describe('WorkflowNodeProperties.vue — workflow variable bindings', () => {
  it('hands the form the non-secret workflow variables and the node bindings', () => {
    const w = mountPanel(taskNode({ survey_inputs: [{ var: 'image_tag', workflow_var: 'tag' }] }));
    const form = w.findComponent(TaskParamsForm);
    expect(form.exists()).to.equal(true);
    expect(form.props('workflowVars')).to.deep.equal([
      { name: 'tag', title: 'Release tag', type: '' },
      { name: 'count', title: 'count', type: 'int' },
    ]);
    expect(form.props('surveyInputs')).to.deep.equal([{ var: 'image_tag', workflow_var: 'tag' }]);
  });

  it('hands the form an empty list when the workflow has no variables, still enabling the UI', () => {
    const w = mountPanel(taskNode(), []);
    expect(w.findComponent(TaskParamsForm).props('workflowVars')).to.deep.equal([]);
  });

  it('writes a binding into node.survey_inputs on bind and emits the node', () => {
    const w = mountPanel(taskNode());
    const form = w.findComponent(TaskParamsForm);
    form.vm.$emit('bind', 'image_tag', 'tag');
    expect(lastEmitted(w).survey_inputs).to.deep.equal([{ var: 'image_tag', workflow_var: 'tag' }]);

    form.vm.$emit('bind', 'replicas', 'count');
    expect(lastEmitted(w).survey_inputs).to.have.deep.members([
      { var: 'image_tag', workflow_var: 'tag' },
      { var: 'replicas', workflow_var: 'count' },
    ]);
  });

  it('replaces the binding of a variable instead of adding a second one', () => {
    const w = mountPanel(taskNode({ survey_inputs: [{ var: 'image_tag', workflow_var: 'tag' }] }));
    w.findComponent(TaskParamsForm).vm.$emit('bind', 'image_tag', 'count');
    expect(lastEmitted(w).survey_inputs).to.deep.equal([{ var: 'image_tag', workflow_var: 'count' }]);
  });

  it('removes the field when the last binding is unbound', () => {
    const w = mountPanel(taskNode({ survey_inputs: [{ var: 'image_tag', workflow_var: 'tag' }] }));
    w.findComponent(TaskParamsForm).vm.$emit('unbind', 'image_tag');
    expect(lastEmitted(w)).to.not.have.property('survey_inputs');
    expect(w.vm.boundVar('image_tag')).to.equal(null);
  });

  it('drops the bindings when the template changes', () => {
    const w = mountPanel(taskNode({ survey_inputs: [{ var: 'image_tag', workflow_var: 'tag' }] }));
    w.vm.onTemplateChanged();
    expect(lastEmitted(w)).to.not.have.property('survey_inputs');
  });

  it('renders no task form for approval, delay and note nodes', () => {
    ['approval', 'delay', 'note'].forEach((kind) => {
      const w = mountPanel({ id: 3, kind, delay_seconds: 60 });
      expect(w.findComponent(TaskParamsForm).exists()).to.equal(false);
    });
  });
});

describe('WorkflowNodeProperties.vue — node name', () => {
  it('shows the name field for every kind but a note', () => {
    ['task', 'approval', 'delay', 'inventory_sync'].forEach((kind) => {
      const w = mountPanel({ id: 3, kind, delay_seconds: 60 });
      expect(w.find('[data-testid="workflowNodeProps-name"]').exists(), kind).to.equal(true);
    });
    const note = mountPanel({ id: 4, kind: 'note', note: 'Ask ops first' });
    expect(note.find('[data-testid="workflowNodeProps-name"]').exists()).to.equal(false);
  });

  it('shows the name of the node in the field', () => {
    const w = mountPanel(taskNode({ name: 'Deploy to production' }));
    const field = w.findComponent('[data-testid="workflowNodeProps-name"]');
    expect(field.props('modelValue')).to.equal('Deploy to production');
  });

  it('emits the node with the typed name and with the name cleared', async () => {
    const w = mountPanel(taskNode());
    const field = w.findComponent('[data-testid="workflowNodeProps-name"]');
    await field.setValue('Deploy to production');
    expect(lastEmitted(w).name).to.equal('Deploy to production');

    await field.setValue('');
    expect(lastEmitted(w).name).to.equal('');
  });
});

describe('WorkflowNodeProperties.vue — node kind', () => {
  it('offers no field to change the kind', () => {
    ['task', 'approval', 'delay', 'inventory_sync', 'note'].forEach((kind) => {
      const w = mountPanel({ id: 3, kind, delay_seconds: 60 });
      expect(w.find('[data-testid="workflowNodeProps-kind"]').exists(), kind).to.equal(false);
    });
  });
});

describe('WorkflowNodeProperties.vue — convergence', () => {
  const toggle = '[data-testid="workflowNodeProps-convergenceMode"]';
  const hint = '[data-testid="workflowNodeProps-convergenceHint"]';

  it('shows the switch for every kind but a note', () => {
    ['task', 'approval', 'delay', 'inventory_sync'].forEach((kind) => {
      const w = mountPanel({ id: 3, kind, delay_seconds: 60 });
      expect(w.find(toggle).exists(), kind).to.equal(true);
    });
    const note = mountPanel({ id: 4, kind: 'note', note: 'Ask ops first' });
    expect(note.find(toggle).exists()).to.equal(false);
  });

  it('offers both modes, each with an icon and its name', () => {
    const w = mountPanel(taskNode());
    const all = w.find('[data-testid="workflowNodeProps-convergenceMode-all"]');
    const any = w.find('[data-testid="workflowNodeProps-convergenceMode-any"]');
    expect(all.text()).to.equal('workflowConvergenceAll');
    expect(all.find('.mdi-check-all').exists()).to.equal(true);
    expect(any.text()).to.equal('workflowConvergenceAny');
    expect(any.find('.mdi-check').exists()).to.equal(true);
  });

  it('selects the mode of the node and explains it', () => {
    const w = mountPanel(taskNode({ convergence_mode: 'any' }));
    expect(w.findComponent(toggle).props('modelValue')).to.equal('any');
    expect(w.find(hint).text()).to.equal('workflowConvergenceAnyHint');
  });

  it('selects "all parents" for a node saved without a mode', () => {
    const w = mountPanel(taskNode());
    expect(w.findComponent(toggle).props('modelValue')).to.equal('all');
    expect(w.find(hint).text()).to.equal('workflowConvergenceAllHint');
  });

  it('emits the node with the chosen mode', async () => {
    const w = mountPanel(taskNode({ convergence_mode: 'all' }));
    await w.find('[data-testid="workflowNodeProps-convergenceMode-any"]').trigger('click');
    expect(lastEmitted(w).convergence_mode).to.equal('any');
    expect(w.find(hint).text()).to.equal('workflowConvergenceAnyHint');
  });

  it('keeps the mode when the selected option is clicked again', async () => {
    const w = mountPanel(taskNode({ convergence_mode: 'any' }));
    await w.find('[data-testid="workflowNodeProps-convergenceMode-any"]').trigger('click');
    expect(w.vm.node.convergence_mode).to.equal('any');
    expect(w.findComponent(toggle).props('modelValue')).to.equal('any');
  });

  it('is disabled for a member who cannot manage the workflow', () => {
    const w = mount(WorkflowNodeProperties, {
      props: {
        modelValue: taskNode(), templates, inventories, surveyVars: workflowVars, canManage: false,
      },
      global: {
        mocks: { $t: (k) => k },
        stubs: { TaskParamsForm: true },
      },
    });
    const any = w.find('[data-testid="workflowNodeProps-convergenceMode-any"]');
    expect(any.attributes('disabled')).to.not.equal(undefined);
  });
});

describe('WorkflowNodeProperties.vue — inventory sync node', () => {
  it('names the node by its kind until an inventory is chosen', () => {
    const w = mountPanel({ id: 5, kind: 'inventory_sync' });
    expect(w.find('[data-testid="workflowNodeProps-heading"]').text())
      .to.equal('workflowNodeKindInventorySync');
  });

  it('shows the inventory field with the managed inventories only', () => {
    const w = mountPanel({ id: 5, kind: 'inventory_sync', inventory_id: 2 });
    const field = w.findComponent('[data-testid="workflowNodeProps-inventoryId"]');
    expect(field.exists()).to.equal(true);
    expect(field.props('items').map((i) => i.id)).to.deep.equal([2, 4]);
    expect(field.props('modelValue')).to.equal(2);
    expect(w.find('[data-testid="workflowNodeProps-heading"]').text()).to.equal('Cloud');
    expect(w.find('[data-testid="workflowNodeProps-templateId"]').exists()).to.equal(false);
    expect(w.findComponent(TaskParamsForm).exists()).to.equal(false);
  });

  it('shows no inventory field for the other kinds', () => {
    ['task', 'approval', 'delay'].forEach((kind) => {
      const w = mountPanel({ id: 3, kind, delay_seconds: 60 });
      expect(w.find('[data-testid="workflowNodeProps-inventoryId"]').exists()).to.equal(false);
    });
  });

  it('emits the node with the chosen inventory', async () => {
    const w = mountPanel({ id: 5, kind: 'inventory_sync' });
    const field = w.findComponent('[data-testid="workflowNodeProps-inventoryId"]');
    await field.setValue(4);
    expect(lastEmitted(w).inventory_id).to.equal(4);
  });
});
