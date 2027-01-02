import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import EventBus from '@/event-bus';
import ProNotice from '@/design-system/components/ProNotice.vue';

describe('ProNotice', () => {
  const notice = (props) => mount(ProNotice, {
    props: { feature: 'audit_log_filters', testId: 'audit', ...props },
    attrs: { class: 'mb-0', 'data-testid': 'audit-notice' },
    slots: { default: 'Only in <b>PRO</b>' },
    global: { mocks: { $t: (k) => k } },
  });

  it('opens the subscription dialog with its feature', async () => {
    const features = [];
    const listener = (e) => features.push(e.feature);
    EventBus.$on('i-subscription', listener);
    try {
      const wrapper = notice({ canUpgrade: true });
      expect(wrapper.text()).to.contain('Only in PRO');
      expect(wrapper.find('[data-testid="audit-contactAdmin"]').exists()).to.equal(false);

      await wrapper.get('[data-testid="audit-upgrade"]').trigger('click');
      expect(features).to.deep.equal(['audit_log_filters']);
    } finally {
      EventBus.$off('i-subscription', listener);
    }
  });

  it('sends anyone who cannot upgrade to an administrator', () => {
    const wrapper = notice({});
    expect(wrapper.find('[data-testid="audit-upgrade"]').exists()).to.equal(false);
    expect(wrapper.get('[data-testid="audit-contactAdmin"]').text())
      .to.equal('contact_admin_to_upgrade');
  });

  it('passes its class and test id to the alert', () => {
    const wrapper = notice({});
    expect(wrapper.get('.v-alert').classes()).to.contain('mb-0');
    expect(wrapper.find('[data-testid="audit-notice"]').exists()).to.equal(true);
  });
});
