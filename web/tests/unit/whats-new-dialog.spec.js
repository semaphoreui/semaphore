import './setup';
import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import i18n from '@/plugins/i18';
import EventBus from '@/event-bus';
import WhatsNewDialog from '@/components/WhatsNewDialog.vue';

const RELEASES = [
  { version: '9.2', items: [] },
  { version: '9.1', items: [] },
];

const ITEMS = {
  9.2: [
    {
      id: 'free', title: 'Free feature', text: 'For everyone.', icon: 'mdi-star',
    },
    {
      id: 'paid',
      edition: 'pro',
      feature: 'hosts',
      title: 'Pro feature',
      text: 'For Pro.',
      docs: 'https://semaphoreui.com/docs/user-guide/hosts',
    },
    {
      id: 'top',
      edition: 'enterprise',
      feature: 'high_availability',
      title: 'Enterprise feature',
      text: 'For Enterprise.',
    },
  ],
  9.1: [
    { id: 'older', title: 'Older feature', text: 'From the release before.' },
  ],
};

function loader(calls = []) {
  return async (version, locale) => {
    calls.push({ version, locale });
    return { version, locale, items: ITEMS[version] };
  };
}

async function mountDialog(props = {}) {
  const wrapper = mount(WhatsNewDialog, {
    props: {
      modelValue: true,
      releases: RELEASES,
      load: loader(),
      ...props,
    },
    global: {
      plugins: [i18n],
      stubs: {
        // The real dialog teleports its content to the body; the stub keeps it in the wrapper.
        'v-dialog': { template: '<div class="v-dialog-stub"><slot /></div>' },
      },
    },
  });
  await flushPromises();
  return wrapper;
}

const find = (wrapper, id) => wrapper.find(`[data-testid="${id}"]`);

describe('WhatsNewDialog.vue', () => {
  beforeEach(() => {
    i18n.global.locale.value = 'en';
  });

  afterEach(() => {
    EventBus.$off('i-subscription');
  });

  it('shows the newest release with the title and the text of every feature', async () => {
    const wrapper = await mountDialog();

    expect(find(wrapper, 'whatsNewDialog').attributes('data-state')).to.equal('ready');
    expect(find(wrapper, 'whatsNewDialog').attributes('data-release')).to.equal('9.2');
    expect(find(wrapper, 'whatsNew-title').text()).to.equal("What's new in Semaphore 9.2");
    expect(find(wrapper, 'whatsNew-itemTitle-free').text()).to.equal('Free feature');
    expect(find(wrapper, 'whatsNew-itemText-free').text()).to.equal('For everyone.');
    expect(wrapper.findAll('.WhatsNewItem').map((item) => item.attributes('data-testid')))
      .to.deep.equal(['whatsNew-item-free', 'whatsNew-item-paid', 'whatsNew-item-top']);
  });

  it('opens on the release it is given', async () => {
    const wrapper = await mountDialog({ version: '9.1' });

    expect(find(wrapper, 'whatsNew-title').text()).to.equal("What's new in Semaphore 9.1");
    expect(find(wrapper, 'whatsNew-item-older').exists()).to.equal(true);
    expect(find(wrapper, 'whatsNew-item-free').exists()).to.equal(false);
  });

  it('opens on the newest release when the one it is given is not in the list', async () => {
    const wrapper = await mountDialog({ version: '1.0' });

    expect(find(wrapper, 'whatsNewDialog').attributes('data-release')).to.equal('9.2');
  });

  it('loads the texts in the language of the interface, and again when it changes', async () => {
    const calls = [];
    const wrapper = await mountDialog({ load: loader(calls) });
    expect(calls).to.deep.equal([{ version: '9.2', locale: 'en' }]);

    i18n.global.locale.value = 'de';
    await flushPromises();

    expect(calls[1]).to.deep.equal({ version: '9.2', locale: 'de' });
    expect(find(wrapper, 'whatsNewDialog').attributes('data-state')).to.equal('ready');
  });

  it('puts a title and a text on the page as text, never as markup', async () => {
    const load = async (version, locale) => ({
      version,
      locale,
      items: [{ id: 'x', title: '<b>bold</b>', text: '<img src=x onerror=alert(1)> & <i>text</i>' }],
    });
    const wrapper = await mountDialog({ load });

    expect(find(wrapper, 'whatsNew-itemTitle-x').text()).to.equal('<b>bold</b>');
    expect(find(wrapper, 'whatsNew-itemText-x').text())
      .to.equal('<img src=x onerror=alert(1)> & <i>text</i>');
    expect(find(wrapper, 'whatsNew-item-x').find('b').exists()).to.equal(false);
    expect(find(wrapper, 'whatsNew-item-x').find('img').exists()).to.equal(false);
    expect(find(wrapper, 'whatsNew-item-x').find('i:not(.v-icon)').exists()).to.equal(false);
  });

  it('shows an error when the texts cannot be loaded, and still closes', async () => {
    const wrapper = await mountDialog({ load: async () => { throw new Error('chunk'); } });

    expect(find(wrapper, 'whatsNewDialog').attributes('data-state')).to.equal('error');
    expect(find(wrapper, 'whatsNew-error').exists()).to.equal(true);
    expect(find(wrapper, 'whatsNew-content').exists()).to.equal(false);

    await find(wrapper, 'whatsNew-close').trigger('click');
    expect(wrapper.emitted('update:modelValue').at(-1)).to.deep.equal([false]);
  });

  describe('closing', () => {
    it('the cross closes the dialog', async () => {
      const wrapper = await mountDialog();

      await find(wrapper, 'whatsNew-close').trigger('click');

      expect(wrapper.emitted('update:modelValue').at(-1)).to.deep.equal([false]);
    });

    it('has no button to confirm, and no footer for a single release', async () => {
      const wrapper = await mountDialog({ releases: [RELEASES[0]] });

      expect(find(wrapper, 'whatsNew-gotIt').exists()).to.equal(false);
      expect(wrapper.find('.v-card-actions').exists()).to.equal(false);
      expect(wrapper.findAll('button').map((button) => button.attributes('data-testid')))
        .to.deep.equal(['whatsNew-close']);
    });

    // Esc and a click outside set the model of v-dialog to false, as this does.
    it('closing the dialog underneath is reported the same way', async () => {
      const wrapper = await mountDialog();

      wrapper.vm.dialog = false;
      await wrapper.vm.$nextTick();

      expect(wrapper.emitted('update:modelValue').at(-1)).to.deep.equal([false]);
    });

    it('opens again after it was closed', async () => {
      const wrapper = await mountDialog();
      await find(wrapper, 'whatsNew-close').trigger('click');
      await wrapper.setProps({ modelValue: false });

      await wrapper.setProps({ modelValue: true, version: '9.1' });
      await flushPromises();

      expect(wrapper.vm.dialog).to.equal(true);
      expect(find(wrapper, 'whatsNewDialog').attributes('data-release')).to.equal('9.1');
    });
  });

  describe('the edition badge and the Upgrade button', () => {
    // What the user sees next to a Pro and an Enterprise feature:
    //   -        the badge alone: the license includes the feature
    //   dialog   the "Upgrade to ..." button that opens the subscription dialog
    //   contact  the text that tells whom to ask
    [
      // license, manages the license, Pro feature, Enterprise feature
      ['', true, 'dialog', 'dialog'],
      ['', false, 'contact', 'contact'],
      ['pro', true, '-', 'dialog'],
      ['pro', false, '-', 'contact'],
      ['enterprise', true, '-', '-'],
      ['enterprise', false, '-', '-'],
    ].forEach(([tier, canUpgrade, forPro, forEnterprise]) => {
      const name = `${tier || 'no'} license, ${canUpgrade ? 'administrator' : 'user'}`;

      [['paid', 'Pro', forPro], ['top', 'Enterprise', forEnterprise]].forEach(([id, title, want]) => {
        it(`${name}: ${title} feature -> ${want}`, async () => {
          const wrapper = await mountDialog({ tier, canUpgrade });

          expect(find(wrapper, `whatsNew-badge-${id}`).text(), 'badge').to.equal(title);

          const upgrade = find(wrapper, `whatsNew-upgrade-${id}`);
          const contact = find(wrapper, `whatsNew-contactAdmin-${id}`);
          expect(upgrade.exists(), 'Upgrade').to.equal(want === 'dialog');
          expect(contact.exists(), 'contact').to.equal(want === 'contact');
          if (want === 'dialog') {
            // A button of the application, not a link that leaves it.
            expect(upgrade.element.tagName).to.equal('BUTTON');
            expect(upgrade.attributes('href')).to.equal(undefined);
            expect(upgrade.attributes('target')).to.equal(undefined);
            expect(upgrade.text()).to.equal(`Upgrade to ${title}`);
          }
        });
      });

      it(`${name}: a feature of every build has no badge and no offer`, async () => {
        const wrapper = await mountDialog({ tier, canUpgrade });

        expect(find(wrapper, 'whatsNew-item-free').exists()).to.equal(true);
        expect(find(wrapper, 'whatsNew-badge-free').exists()).to.equal(false);
        expect(find(wrapper, 'whatsNew-upgrade-free').exists()).to.equal(false);
        expect(find(wrapper, 'whatsNew-contactAdmin-free').exists()).to.equal(false);
      });
    });

    it('opens the subscription dialog with the feature, and stays open', async () => {
      const events = [];
      EventBus.$on('i-subscription', (e) => events.push(e));
      const wrapper = await mountDialog({ canUpgrade: true });

      await find(wrapper, 'whatsNew-upgrade-paid').trigger('click');
      await find(wrapper, 'whatsNew-upgrade-top').trigger('click');

      expect(events).to.deep.equal([{ feature: 'hosts' }, { feature: 'high_availability' }]);
      expect(wrapper.vm.dialog).to.equal(true);
      expect(wrapper.emitted('update:modelValue').some(([open]) => open === false))
        .to.equal(false);
    });

    it('names the edition on the button in the language of the interface', async () => {
      i18n.global.locale.value = 'ru';
      const wrapper = await mountDialog({ canUpgrade: true });

      expect(find(wrapper, 'whatsNew-upgrade-paid').text()).to.equal('Перейти на Pro');
      expect(find(wrapper, 'whatsNew-upgrade-top').text()).to.equal('Перейти на Enterprise');
    });

    it('has one link that leaves the application: the documentation', async () => {
      const wrapper = await mountDialog({ canUpgrade: true });

      expect(wrapper.findAll('a[href]').map((link) => link.attributes('data-testid')))
        .to.deep.equal(['whatsNew-learnMore-paid']);
    });

    it('tells a user whom to ask, by the edition of the feature', async () => {
      const wrapper = await mountDialog({ canUpgrade: false });

      expect(find(wrapper, 'whatsNew-contactAdmin-paid').text())
        .to.equal('Contact your admin to activate PRO features.');
      expect(find(wrapper, 'whatsNew-contactAdmin-top').text())
        .to.equal('Contact your admin to activate Enterprise features.');
    });
  });

  describe('the current_plan mode', () => {
    it('hides what the license does not include, and every offer with it', async () => {
      const wrapper = await mountDialog({
        mode: 'current_plan', tier: 'pro', canUpgrade: true,
      });

      expect(wrapper.findAll('.WhatsNewItem').map((item) => item.attributes('data-testid')))
        .to.deep.equal(['whatsNew-item-free', 'whatsNew-item-paid']);
      expect(find(wrapper, 'whatsNew-badge-paid').text()).to.equal('Pro');
      expect(wrapper.find('[data-testid^="whatsNew-upgrade-"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid^="whatsNew-contactAdmin-"]').exists()).to.equal(false);
    });

    it('lists only the features of every build without a license', async () => {
      const wrapper = await mountDialog({ mode: 'current_plan', tier: '', canUpgrade: true });

      expect(wrapper.findAll('.WhatsNewItem').map((item) => item.attributes('data-testid')))
        .to.deep.equal(['whatsNew-item-free']);
    });
  });

  describe('Learn more', () => {
    it('opens the documentation in a new tab, only where a feature has a page', async () => {
      const wrapper = await mountDialog();

      const link = find(wrapper, 'whatsNew-learnMore-paid');
      expect(link.attributes('href')).to.equal('https://semaphoreui.com/docs/user-guide/hosts');
      expect(link.attributes('target')).to.equal('_blank');
      expect(link.attributes('rel')).to.equal('noopener noreferrer');
      expect(link.attributes('aria-label'))
        .to.equal('Learn more: Pro feature (opens in a new tab)');
      expect(find(wrapper, 'whatsNew-learnMore-free').exists()).to.equal(false);
    });
  });

  describe('the release selector', () => {
    it('shows another release of the build', async () => {
      const calls = [];
      const wrapper = await mountDialog({ load: loader(calls) });
      expect(find(wrapper, 'whatsNew-releaseSelect').exists()).to.equal(true);

      wrapper.findComponent({ name: 'VSelect' }).vm.$emit('update:modelValue', '9.1');
      await flushPromises();

      expect(calls.at(-1)).to.deep.equal({ version: '9.1', locale: 'en' });
      expect(find(wrapper, 'whatsNew-title').text()).to.equal("What's new in Semaphore 9.1");
      expect(find(wrapper, 'whatsNew-item-older').exists()).to.equal(true);
    });

    it('is not shown for a single release', async () => {
      const wrapper = await mountDialog({ releases: [RELEASES[0]] });

      expect(find(wrapper, 'whatsNew-releaseSelect').exists()).to.equal(false);
    });

    it('keeps the release picked last when an earlier load ends later', async () => {
      const pending = {};
      const load = (version, locale) => new Promise((resolve) => {
        pending[version] = () => resolve({ version, locale, items: ITEMS[version] });
      });
      const wrapper = await mountDialog({ load });

      wrapper.findComponent({ name: 'VSelect' }).vm.$emit('update:modelValue', '9.1');
      await wrapper.vm.$nextTick();
      pending['9.1']();
      await flushPromises();
      pending['9.2']();
      await flushPromises();

      expect(find(wrapper, 'whatsNew-item-older').exists()).to.equal(true);
      expect(find(wrapper, 'whatsNew-item-free').exists()).to.equal(false);
      expect(find(wrapper, 'whatsNewDialog').attributes('data-state')).to.equal('ready');
    });
  });
});
