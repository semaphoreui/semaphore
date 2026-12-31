import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import TaskParamsAnsibleForm from '@/components/TaskParamsAnsibleForm.vue';

describe('TaskParamsAnsibleForm.vue dry run', () => {
  const shown = (params, templateParams) => mount(TaskParamsAnsibleForm, {
    props: { modelValue: params, app: 'ansible', templateParams },
    global: { mocks: { $t: (k) => k }, stubs: { ArgsPicker: true } },
  }).find('[data-testid="taskParams-dryRun"]').exists();

  it('is hidden by the template', () => {
    expect(shown({}, { hide_dry_run: true })).to.equal(false);
    expect(shown({}, {})).to.equal(true);
  });

  // The server refuses such a run: the user has to see the option to clear it.
  it('stays visible when a copied or stored run asks for it', () => {
    expect(shown({ dry_run: true }, { hide_dry_run: true })).to.equal(true);
  });
});
