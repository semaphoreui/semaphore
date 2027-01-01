import './setup';
import { expect } from 'chai';
import { mount, flushPromises } from '@vue/test-utils';
import TemplateForm from '@/components/TemplateForm.vue';
import WorkflowEdgeProperties from '@/components/workflow/WorkflowEdgeProperties.vue';
import TaskDetails from '@/components/TaskDetails.vue';
import mockAxios from './helpers/axiosMock';

describe('Template outputs', () => {
  let wrapper;
  let http;
  const global = {
    mocks: { $t: (key) => key },
    stubs: { RichEditor: true, SurveyVars: true, ArgsPicker: true },
  };

  beforeEach(() => {
    http = mockAxios();
    http.respond(({ url }) => (url.endsWith('/templates/2')
      ? {
        id: 2, name: 'Build', app: 'bash', outputs: ['tag'],
      } : []));
  });

  afterEach(() => {
    wrapper.unmount();
    http.restore();
  });

  it('edits output names only when workflows are available', async () => {
    wrapper = mount(TemplateForm, {
      props: {
        projectId: 1, itemId: 2, app: 'bash', features: { workflows: true },
      },
      global,
    });
    await flushPromises();
    const field = '[data-testid="templateForm-outputs"]';
    expect(wrapper.get(field).text()).to.include('tag');
    const input = wrapper.get(`${field} input:not([type=hidden])`);
    await input.trigger('focus');
    await input.setValue('region-id');
    await input.trigger('keydown', { key: 'Enter' });
    expect(wrapper.vm.item.outputs).to.deep.equal(['tag', 'region-id']);
    expect(wrapper.vm.validateOutputs(['1invalid'])).to.equal('workflowEdgeInputsKeyInvalid');
    expect(wrapper.vm.validateOutputs(['tag', 'tag'])).to.equal('templateOutputsLimit');
    await wrapper.setProps({ features: {} });
    expect(wrapper.find(field).exists()).to.equal(false);
  });

  function mountEdge(outputs) {
    return mount(WorkflowEdgeProperties, {
      props: {
        modelValue: { source_node_id: 1, destination_node_id: 2, condition: 'on_success' },
        nodes: [{ id: 1, template_id: 7 }, { id: 2, template_id: 8 }],
        templates: [
          { id: 7, outputs },
          { id: 8, survey_vars: [{ name: 'tag' }, { name: 'token', type: 'secret' }] },
        ],
        canManage: true,
      },
      global,
    });
  }

  it('matches and suggests declared keys before the first run and ignores stale keys', async () => {
    wrapper = mountEdge(['tag', 'region']);
    expect(wrapper.get('[data-testid="workflowEdgeProps-varChip-tag"]').attributes('title'))
      .to.equal('workflowEdgeInputsDeclared');
    expect(wrapper.find('[data-testid="workflowEdgeProps-varChip-token"]').exists()).to.equal(false);
    await wrapper.setProps({
      outputHints: { runId: 5, byNode: { 1: { keys: ['old'], skipped: {} } } },
      modelValue: {
        source_node_id: 1,
        destination_node_id: 2,
        input_mode: 'explicit',
        input_mappings: [{ var: 'tag', key: 'old' }],
      },
    });
    expect(wrapper.vm.hintKeys).to.deep.equal(['tag', 'region']);
    expect(wrapper.vm.keyHint('tag')).to.equal('workflowEdgeInputsUndeclared');
  });

  it('keeps run-based suggestions for templates without declarations', async () => {
    wrapper = mountEdge([]);
    await wrapper.setProps({ outputHints: { runId: 5, byNode: { 1: { keys: ['tag'], skipped: {} } } } });
    expect(wrapper.vm.hintKeys).to.deep.equal(['tag']);
    expect(wrapper.vm.hintsCaption).to.equal('workflowEdgeInputsHintsFrom');
  });

  it('prints standalone results in task details', async () => {
    wrapper = mount(TaskDetails, {
      props: {
        projectId: 1,
        item: { id: 4, template_id: 2, artifacts: '{"values":{"tag":"v1.2"}}' },
      },
      global,
    });
    await flushPromises();
    expect(wrapper.get('[data-testid="taskDetails-outputName"]').text()).to.equal('tag');
    expect(wrapper.get('[data-testid="taskDetails-outputValue"]').text()).to.equal('v1.2');
  });
});
