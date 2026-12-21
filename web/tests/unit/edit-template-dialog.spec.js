import { expect } from 'chai';
import { nextTick } from 'vue';
import { flushPromises, mount } from '@vue/test-utils';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import en from '@/lang/en';

vi.mock('axios', () => ({ default: async () => ({ data: [] }) }));
vi.mock('@/components/TemplateForm.vue', () => ({
  default: { template: '<input data-testid="draft">' },
}));

const byId = (id) => document.querySelector(`[data-testid="${id}"]`);
const confirmation = () => document.querySelector('.v-overlay--active [data-testid="yesNoDialog"]');

// Vuetify updates the topmost overlay in a timer after each render.
async function settleOverlays() {
  await nextTick();
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

async function pressEscape() {
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
  await settleOverlays();
}

describe('EditTemplateDialog.vue', () => {
  let wrapper;

  beforeEach(async () => {
    wrapper = mount(EditTemplateDialog, {
      props: { itemId: 7, itemApp: 'ansible', projectId: 1 },
      global: { mocks: { $t: (key) => en[key] } },
    });
    await flushPromises();
    await wrapper.setProps({ modelValue: true });
    await settleOverlays();
    byId('draft').value = 'Draft name';
    await pressEscape();
    expect(byId('yesNoDialog-text').textContent).to.equal('Close without saving changes?');
    expect(wrapper.vm.dialog).to.equal(true);
  });

  afterEach(() => {
    wrapper.unmount();
  });

  it('closes without saving after confirmation', async () => {
    byId('yesNoDialog-yes').click();
    await nextTick();

    expect(wrapper.emitted('update:modelValue').at(-1)).to.deep.equal([false]);
    expect(wrapper.emitted('save')).to.equal(undefined);
  });

  it('keeps the draft on Cancel or a second Escape', async () => {
    byId('yesNoDialog-no').click();
    await settleOverlays();
    expect(confirmation()).to.equal(null);
    expect(byId('draft').value).to.equal('Draft name');

    await pressEscape();
    expect(confirmation()).to.not.equal(null);
    await pressEscape();
    expect(confirmation()).to.equal(null);
    expect(wrapper.vm.dialog).to.equal(true);
    expect(byId('draft').value).to.equal('Draft name');
  });
});
