import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import EventBus from '@/event-bus';
import PageHeader from '@/design-system/components/PageHeader.vue';

describe('PageHeader', () => {
  const header = (props, slots) => mount(PageHeader, {
    props: { testId: 'keys', ...props },
    slots,
    global: { mocks: { $t: (k) => k } },
  });
  const part = (wrapper, name) => wrapper.find(`[data-testid="keys-${name}"]`);

  async function emitted(event, action) {
    let count = 0;
    const listener = () => { count += 1; };
    EventBus.$on(event, listener);
    try {
      await action();
    } finally {
      EventBus.$off(event, listener);
    }
    return count;
  }

  it('has the button of the side menu, the title and the actions', async () => {
    const wrapper = header({ title: 'Key Store' }, { default: '<b class="action">New</b>' });
    expect(part(wrapper, 'title').text()).to.equal('Key Store');
    expect(wrapper.find('.v-spacer + .action').exists()).to.equal(true);
    expect(part(wrapper, 'back').exists()).to.equal(false);

    const menu = part(wrapper, 'drawerToggle');
    expect(menu.attributes('aria-label')).to.equal('openMenu');
    expect(await emitted('i-show-drawer', () => menu.trigger('click'))).to.equal(1);
  });

  it('goes back to the last project from a page outside a project', async () => {
    const wrapper = header({ title: 'Users', back: true });
    expect(part(wrapper, 'drawerToggle').exists()).to.equal(false);
    expect(await emitted('i-open-last-project', () => part(wrapper, 'back').trigger('click')))
      .to.equal(1);
  });

  it('has no button in a panel', () => {
    const wrapper = header({ title: 'Run', noMenu: true });
    expect(wrapper.findAll('button')).to.have.length(0);
  });

  it('takes the title and what follows it from slots', () => {
    const wrapper = header({ titleClass: 'breadcrumbs' }, {
      title: '<a>Hosts</a>', 'after-title': '<i class="status" />',
    });
    expect(part(wrapper, 'title').classes()).to.contain('breadcrumbs');
    expect(part(wrapper, 'title').find('a').exists()).to.equal(true);
    expect(wrapper.find('.v-toolbar-title + .status').exists()).to.equal(true);
  });
});
