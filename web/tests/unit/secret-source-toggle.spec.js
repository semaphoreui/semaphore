import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { createI18n } from 'vue-i18n';
import SecretSourceToggle from '@/components/SecretSourceToggle.vue';
import { messages } from '@/lang';

describe('SecretSourceToggle', () => {
  it('updates the visible choices on a language change and keeps the selected source', async () => {
    const i18n = createI18n({ legacy: false, locale: 'en', messages });
    const wrapper = mount(SecretSourceToggle, {
      props: { modelValue: 'env' },
      global: { plugins: [i18n] },
    });
    try {
      const buttons = wrapper.findAll('button');
      expect(buttons.map((b) => b.text())).to.deep.equal(['Store in DB', 'From ENV', 'From File']);
      i18n.global.locale.value = 'fa';
      await nextTick();
      expect(buttons.map((b) => b.text())).to.deep.equal([
        'ذخیره در پایگاه داده', 'از متغیر محیطی', 'از فایل',
      ]);
      expect(buttons[1].classes()).to.include('v-btn--active');
      expect(wrapper.emitted('update:modelValue')).to.equal(undefined);
      await buttons[2].trigger('click');
      expect(wrapper.emitted('update:modelValue')).to.deep.equal([['file']]);
    } finally {
      wrapper.unmount();
    }
  });
});
