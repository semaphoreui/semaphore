import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import Callout from '@/design-system/components/Callout.vue';

describe('Callout', () => {
  const callout = (props) => mount(Callout, { props, slots: { default: 'Content' } });

  it('points up from its middle and ends with a field by default', () => {
    const wrapper = callout();
    expect(wrapper.text()).to.equal('Content');
    expect(wrapper.get('.Callout > div[style*="rotate"]').element.style.left)
      .to.equal('calc(50% - 14px)');
    expect(wrapper.get('.v-card-text').classes()).to.contain('pb-0');
  });

  it('takes the place of the corner and the classes of the text', () => {
    const wrapper = callout({ tickLeft: '60px', textClass: '' });
    expect(wrapper.get('.Callout > div[style*="rotate"]').element.style.left).to.equal('60px');
    expect(wrapper.get('.v-card-text').classes()).to.not.contain('pb-0');
  });
});
