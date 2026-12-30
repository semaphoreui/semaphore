import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import ProFeatureEmpty from '@/components/ProFeatureEmpty.vue';

describe('ProFeatureEmpty.vue', () => {
  function mountEmpty(props) {
    return mount(ProFeatureEmpty, {
      props: {
        icon: 'mdi-server', title: 'Title', text: 'Text', feature: 'hosts', ...props,
      },
      global: { mocks: { $t: (k) => k } },
    });
  }

  function shown(wrapper) {
    return ['upgrade', 'contactAdmin', 'askProUser']
      .filter((part) => wrapper.find(`[data-testid="proFeatureEmpty-${part}"]`).exists());
  }

  const cases = [
    {
      name: 'no license, can upgrade', props: { canUpgrade: true }, expected: ['upgrade'],
    },
    {
      name: 'no license, cannot upgrade', props: { canUpgrade: false }, expected: ['contactAdmin'],
    },
    // A Pro flag set before the license was activated gives nothing without a license.
    {
      name: 'no license, pro user',
      props: { canUpgrade: true, proUser: true },
      expected: ['upgrade'],
    },
    {
      name: 'license, not a pro user',
      props: { canUpgrade: false, planTier: 'pro' },
      expected: ['askProUser'],
    },
    // The license is already there: an administrator has nothing to upgrade either.
    {
      name: 'license, not a pro user, can upgrade',
      props: { canUpgrade: true, planTier: 'pro' },
      expected: ['askProUser'],
    },
    {
      name: 'license, pro user',
      props: { canUpgrade: true, planTier: 'pro', proUser: true },
      expected: ['upgrade'],
    },
  ];

  cases.forEach(({ name, props, expected }) => {
    it(`shows ${expected.join()} with ${name}`, () => {
      expect(shown(mountEmpty(props))).to.deep.equal(expected);
    });
  });

  it('tells a user without the Pro flag to ask an admin for it', () => {
    const wrapper = mountEmpty({ planTier: 'pro' });

    expect(wrapper.get('[data-testid="proFeatureEmpty-askProUser"]').text())
      .to.equal('contact_admin_to_make_pro_user');
  });
});
