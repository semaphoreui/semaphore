import './setup';
import { expect } from 'chai';
import { vi } from 'vitest';
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils';
import i18n from '@/plugins/i18';
import EventBus from '@/event-bus';
import { Swiper } from 'swiper/vue';
import WhatsNewDialog from '@/components/WhatsNewDialog.vue';
import WhatsNewDialogNative from '@/components/WhatsNewDialogNative.vue';

const RELEASES = [
  { version: '9.2', items: [] },
  { version: '9.1', items: [] },
];

const ITEMS = {
  9.2: [
    {
      id: 'free', title: 'Free feature', text: 'For everyone.', image: '/img/free.webp',
    },
    {
      id: 'paid',
      edition: 'pro',
      feature: 'hosts',
      title: 'Pro feature',
      text: 'For Pro.',
      image: '/img/paid.webp',
      docs: 'https://semaphoreui.com/docs/user-guide/hosts',
    },
    {
      id: 'top',
      edition: 'enterprise',
      feature: 'high_availability',
      title: 'Enterprise feature',
      text: 'For Enterprise.',
      image: '/img/top.webp',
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

// The make of the dialog under test: the suite below runs once for each.
const made = { Dialog: WhatsNewDialog };

async function mountDialog(props = {}) {
  const wrapper = mount(made.Dialog, {
    props: {
      modelValue: true,
      releases: RELEASES,
      load: loader(),
      ...props,
    },
    // On the page, as the real dialog is: a key pressed inside it reaches the page.
    attachTo: document.body,
    global: {
      plugins: [i18n],
      stubs: {
        // The real dialog teleports its content to the body; the stub keeps it in the wrapper.
        // `globalTop` is what the real one says about itself: nothing is open over it.
        'v-dialog': {
          template: '<div class="v-dialog-stub"><slot /></div>',
          data: () => ({ globalTop: true }),
        },
      },
    },
  });
  await flushPromises();
  return wrapper;
}

const find = (wrapper, id) => wrapper.find(`[data-testid="${id}"]`);

// The features of the dialog in the order of their slides: every feature has a dot.
const features = (wrapper) => wrapper.findAll('[data-testid^="whatsNew-dot-"]')
  .map((dot) => dot.attributes('data-testid').replace('whatsNew-dot-', ''));

// The slide the dialog shows now.
const shown = (wrapper) => Number(find(wrapper, 'whatsNewDialog').attributes('data-index'));

// A key pressed with the keyboard focus on `target`: the page itself when not given, which is
// where the focus is after a click on the picture or on the text of a slide.
async function press(key, target = document.body, modifiers = {}) {
  target.dispatchEvent(new KeyboardEvent('keydown', {
    key, bubbles: true, cancelable: true, ...modifiers,
  }));
  await flushPromises();
}

// Turns to the slide of a feature.
async function show(wrapper, id) {
  await find(wrapper, `whatsNew-dot-${id}`).trigger('click');
  await flushPromises();
}

// An open dialog listens to the keys of the page: none is left behind for the next test.
enableAutoUnmount(afterEach);

// The dialog has two makes while the owner chooses between them. What a user sees and does is
// the same in both and is tested for both; how each moves its slides is tested at the end.
describe.each([
  ['WhatsNewDialog.vue, on Swiper', WhatsNewDialog, true],
  ['WhatsNewDialogNative.vue, on the scrolling of the browser', WhatsNewDialogNative, false],
])('%s', (make, Dialog, onSwiper) => {
  beforeEach(() => {
    made.Dialog = Dialog;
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
    expect(features(wrapper)).to.deep.equal(['free', 'paid', 'top']);
    expect(find(wrapper, 'whatsNewDialog').attributes('data-count')).to.equal('3');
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
      expect(wrapper.findAll('button').map((button) => button.attributes('data-testid')))
        .to.deep.equal([
          'whatsNew-close', 'whatsNew-dot-free', 'whatsNew-dot-paid', 'whatsNew-dot-top',
        ]);
    });

    it('has no footer for a single release with a single feature', async () => {
      const load = async (version, locale) => ({ version, locale, items: [ITEMS[9.2][0]] });
      const wrapper = await mountDialog({ releases: [RELEASES[0]], load });

      expect(wrapper.find('.v-card-actions').exists()).to.equal(false);
      expect(find(wrapper, 'whatsNew-item-free').exists()).to.equal(true);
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
          await show(wrapper, id);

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

      await show(wrapper, 'paid');
      await find(wrapper, 'whatsNew-upgrade-paid').trigger('click');
      await show(wrapper, 'top');
      await find(wrapper, 'whatsNew-upgrade-top').trigger('click');

      expect(events).to.deep.equal([{ feature: 'hosts' }, { feature: 'high_availability' }]);
      expect(wrapper.vm.dialog).to.equal(true);
      expect(wrapper.emitted('update:modelValue').some(([open]) => open === false))
        .to.equal(false);
    });

    it('names the edition on the button in the language of the interface', async () => {
      i18n.global.locale.value = 'ru';
      const wrapper = await mountDialog({ canUpgrade: true });

      await show(wrapper, 'paid');
      expect(find(wrapper, 'whatsNew-upgrade-paid').text()).to.equal('Перейти на Pro');
      await show(wrapper, 'top');
      expect(find(wrapper, 'whatsNew-upgrade-top').text()).to.equal('Перейти на Enterprise');
    });

    it('has one link that leaves the application: the documentation', async () => {
      const wrapper = await mountDialog({ canUpgrade: true });
      await show(wrapper, 'paid');
      await show(wrapper, 'top');

      expect(wrapper.findAll('a[href]').map((link) => link.attributes('data-testid')))
        .to.deep.equal(['whatsNew-learnMore-paid']);
    });

    it('tells a user whom to ask, by the edition of the feature', async () => {
      const wrapper = await mountDialog({ canUpgrade: false });

      await show(wrapper, 'paid');
      expect(find(wrapper, 'whatsNew-contactAdmin-paid').text())
        .to.equal('Contact your admin to activate PRO features.');
      await show(wrapper, 'top');
      expect(find(wrapper, 'whatsNew-contactAdmin-top').text())
        .to.equal('Contact your admin to activate Enterprise features.');
    });
  });

  describe('the current_plan mode', () => {
    it('hides what the license does not include, and every offer with it', async () => {
      const wrapper = await mountDialog({
        mode: 'current_plan', tier: 'pro', canUpgrade: true,
      });

      expect(features(wrapper)).to.deep.equal(['free', 'paid']);
      await show(wrapper, 'paid');
      expect(find(wrapper, 'whatsNew-badge-paid').text()).to.equal('Pro');
      expect(wrapper.find('[data-testid^="whatsNew-upgrade-"]').exists()).to.equal(false);
      expect(wrapper.find('[data-testid^="whatsNew-contactAdmin-"]').exists()).to.equal(false);
    });

    it('lists only the features of every build without a license', async () => {
      const wrapper = await mountDialog({ mode: 'current_plan', tier: '', canUpgrade: true });

      expect(features(wrapper)).to.deep.equal([]);
      expect(find(wrapper, 'whatsNewDialog').attributes('data-count')).to.equal('1');
      expect(find(wrapper, 'whatsNew-item-free').exists()).to.equal(true);
      expect(find(wrapper, 'whatsNew-nav').exists()).to.equal(false);
    });
  });

  describe('Learn more', () => {
    it('opens the documentation in a new tab, only where a feature has a page', async () => {
      const wrapper = await mountDialog();
      await show(wrapper, 'paid');

      const link = find(wrapper, 'whatsNew-learnMore-paid');
      expect(link.attributes('href')).to.equal('https://semaphoreui.com/docs/user-guide/hosts');
      expect(link.attributes('target')).to.equal('_blank');
      expect(link.attributes('rel')).to.equal('noopener noreferrer');
      expect(link.attributes('aria-label'))
        .to.equal('Learn more: Pro feature (opens in a new tab)');
      expect(find(wrapper, 'whatsNew-learnMore-free').exists()).to.equal(false);
    });
  });

  describe('the slides', () => {
    it('shows one feature at a time, the first one when the dialog opens', async () => {
      const wrapper = await mountDialog();

      expect(shown(wrapper)).to.equal(0);
      expect(wrapper.findAll('.WhatsNewSlide').length, 'a slide per feature').to.equal(3);
      // The slides beside it are on the page, out of sight: nothing in them can be reached.
      const inert = (id) => find(wrapper, `whatsNew-item-${id}`).attributes('inert') !== undefined;
      expect([inert('free'), inert('paid'), inert('top')]).to.deep.equal([false, true, true]);

      await show(wrapper, 'top');
      expect([inert('free'), inert('paid'), inert('top')]).to.deep.equal([true, true, false]);
    });

    it('shows the screenshot of a feature, with no text of its own', async () => {
      const wrapper = await mountDialog();

      const image = find(wrapper, 'whatsNew-image-free');
      expect(image.element.tagName).to.equal('IMG');
      expect(image.attributes('src')).to.equal('/img/free.webp');
      expect(image.attributes('alt')).to.equal('');

      await show(wrapper, 'paid');
      expect(find(wrapper, 'whatsNew-image-paid').attributes('src')).to.equal('/img/paid.webp');
    });

    it('has no arrows: the dots are the only controls under the slides', async () => {
      const wrapper = await mountDialog();

      expect(find(wrapper, 'whatsNew-prev').exists()).to.equal(false);
      expect(find(wrapper, 'whatsNew-next').exists()).to.equal(false);
      expect(find(wrapper, 'whatsNew-nav').findAll('button').map((b) => b.attributes('data-testid')))
        .to.deep.equal(['whatsNew-dot-free', 'whatsNew-dot-paid', 'whatsNew-dot-top']);
    });

    it('turns to a feature by its dot, and marks the dot of the shown one', async () => {
      const wrapper = await mountDialog();

      await show(wrapper, 'top');

      expect(shown(wrapper)).to.equal(2);
      expect(find(wrapper, 'whatsNew-dot-top').attributes('aria-current')).to.equal('true');
      expect(find(wrapper, 'whatsNew-dot-free').attributes('aria-current')).to.equal(undefined);
      expect(find(wrapper, 'whatsNew-dot-top').attributes('aria-label'))
        .to.equal('3 of 3: Enterprise feature');
      expect(find(wrapper, 'whatsNew-item-top').attributes('aria-label')).to.equal('3 of 3');
    });

    it('turns by the arrow keys, wherever the keyboard focus is', async () => {
      const wrapper = await mountDialog();

      await press('ArrowRight');
      expect(shown(wrapper)).to.equal(1);
      await press('ArrowRight', find(wrapper, 'whatsNew-dot-free').element);
      expect(shown(wrapper)).to.equal(2);
      await press('ArrowRight');
      expect(shown(wrapper), 'the last slide is the end').to.equal(2);

      await press('ArrowLeft', find(wrapper, 'whatsNew-title').element);
      expect(shown(wrapper)).to.equal(1);
      await press('ArrowLeft');
      expect(shown(wrapper)).to.equal(0);
      await press('ArrowLeft');
      expect(shown(wrapper), 'the first slide is the end').to.equal(0);
    });

    it('turns to the next slide by a click on the screenshot, up to the last one', async () => {
      const wrapper = await mountDialog();
      const shot = (id) => find(wrapper, `whatsNew-item-${id}`).find('.WhatsNewSlide__shot');

      expect(shot('free').classes()).to.include('WhatsNewSlide__shot--next');
      await find(wrapper, 'whatsNew-image-free').trigger('click');
      expect(shown(wrapper)).to.equal(1);

      // Beside the picture too: the frame around it is the same target.
      await shot('paid').trigger('click');
      expect(shown(wrapper)).to.equal(2);

      expect(shot('top').classes(), 'the last one leads nowhere')
        .to.not.include('WhatsNewSlide__shot--next');
      await find(wrapper, 'whatsNew-image-top').trigger('click');
      expect(shown(wrapper)).to.equal(2);
    });

    it('does not turn by a click on the text of a slide', async () => {
      const wrapper = await mountDialog();

      await find(wrapper, 'whatsNew-itemTitle-free').trigger('click');
      await find(wrapper, 'whatsNew-itemText-free').trigger('click');

      expect(shown(wrapper)).to.equal(0);
    });

    // Dragging with a finger or the mouse and the swipe of a trackpad are Swiper's own; how
    // they feel is checked in a browser (the `gestures` phase of the stand). Here: that the
    // dialog and Swiper tell each other which slide is shown.
    describe.runIf(onSwiper)('Swiper', () => {
      it('is told the slide a dot, a key or a click on the screenshot turns to', async () => {
        const wrapper = await mountDialog();
        const slideTo = vi.spyOn(wrapper.vm.swiper, 'slideTo');

        await show(wrapper, 'top');
        expect(slideTo.mock.calls.at(-1)[0]).to.equal(2);

        await press('ArrowLeft');
        expect(slideTo.mock.calls.at(-1)[0]).to.equal(1);

        await find(wrapper, 'whatsNew-image-paid').trigger('click');
        expect(slideTo.mock.calls.at(-1)[0]).to.equal(2);
      });

      it('tells the slide the user dragged or swiped to', async () => {
        const wrapper = await mountDialog();

        wrapper.findComponent(Swiper).vm.$emit('slideChange', { activeIndex: 2 });
        await flushPromises();

        expect(shown(wrapper)).to.equal(2);
        expect(find(wrapper, 'whatsNew-dot-top').attributes('aria-current')).to.equal('true');
        expect(find(wrapper, 'whatsNew-item-top').attributes('inert')).to.equal(undefined);
      });

      it('turns only by a sideways swipe of a trackpad: up and down scrolls the dialog', async () => {
        const wrapper = await mountDialog();

        expect(wrapper.vm.swiper.params.mousewheel.enabled).to.equal(true);
        expect(wrapper.vm.swiper.params.mousewheel.forceToAxis).to.equal(true);
      });

      // Without the free mode Swiper turns a slide at the first wheel event of a swipe.
      it('moves the slides with the fingers on a trackpad, and stops on a slide', async () => {
        const wrapper = await mountDialog();
        const { freeMode } = wrapper.vm.swiper.params;

        expect(freeMode.enabled).to.equal(true);
        expect(freeMode.sticky).to.equal(true);
        // How far a flick carries is tuned by hand; it is never more than Swiper's own.
        expect(freeMode.momentumRatio).to.be.within(0.05, 1);
        expect(find(wrapper, 'whatsNew-content').find('.swiper').classes()).to.include('swiper-free-mode');
      });

      it('never turns on its own, and does not wrap at the ends', async () => {
        const wrapper = await mountDialog();

        expect(wrapper.vm.swiper.params.autoplay).to.equal(undefined);
        expect(wrapper.vm.swiper.params.loop).to.equal(false);
      });

      it('is taken off the page with the dialog', async () => {
        const wrapper = await mountDialog();
        const { swiper } = wrapper.vm;

        wrapper.unmount();

        expect(swiper.destroyed).to.equal(true);
      });
    });

    // How a finger and a trackpad move the row is the browser's own scrolling and is checked in
    // a browser (the `gestures` phase of the stand). Here: what the dialog does around it.
    describe.runIf(!onSwiper)('the row of slides', () => {
      const WIDTH = 720;
      const original = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientWidth');

      // jsdom lays nothing out and scrolls nothing: every box is given a width, and the row
      // notes where it is told to slide to.
      beforeEach(() => {
        Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
          configurable: true, get: () => WIDTH,
        });
        HTMLElement.prototype.scrollTo = vi.fn();
        // The browser says when the scrolling has ended; one test takes this away.
        window.onscrollend = null;
      });

      afterEach(() => {
        if (original) {
          Object.defineProperty(HTMLElement.prototype, 'clientWidth', original);
        } else {
          delete HTMLElement.prototype.clientWidth;
        }
        delete HTMLElement.prototype.scrollTo;
        delete window.matchMedia;
        delete window.onscrollend;
      });

      const row = (wrapper) => find(wrapper, 'whatsNew-track');
      const frame = () => new Promise((done) => { requestAnimationFrame(() => done()); });
      // The row scrolled to a place, by whatever scrolls it.
      async function scrolled(wrapper, left) {
        row(wrapper).element.scrollLeft = left;
        await row(wrapper).trigger('scroll');
        await frame();
        await flushPromises();
      }
      // Where the row was last told to slide to.
      const slidTo = (wrapper) => row(wrapper).element.scrollTo.mock.calls.at(-1)[0];
      // The mouse over a slide: pressed, moved, let go. `at` is when, in ms.
      async function mouse(target, type, clientX, { at = 0, button = 0, pointerType = 'mouse' } = {}) {
        const event = new MouseEvent(type, {
          clientX, button, bubbles: true, cancelable: true,
        });
        Object.defineProperty(event, 'pointerType', { value: pointerType });
        Object.defineProperty(event, 'pointerId', { value: 1 });
        Object.defineProperty(event, 'timeStamp', { value: at });
        target.element.dispatchEvent(event);
        await flushPromises();
        return event;
      }
      const shot = (wrapper, id) => find(wrapper, `whatsNew-item-${id}`).find('.WhatsNewSlide__shot');

      // The scrolling has ended, as the browser says it.
      async function rested(wrapper) {
        await row(wrapper).trigger('scrollend');
        await flushPromises();
      }
      // The row scrolled to a place by a finger or a trackpad, and left there.
      async function swiped(wrapper, left) {
        await scrolled(wrapper, left);
        await rested(wrapper);
      }
      // The features whose slides stand in the row.
      const inRow = (wrapper) => row(wrapper).findAll('.WhatsNewSlide:not(.WhatsNewSlide--away)')
        .map((el) => el.attributes('data-testid').replace('whatsNew-item-', ''));

      it('is a box the browser scrolls, with a slide per feature in it', async () => {
        const wrapper = await mountDialog();

        expect(row(wrapper).findAll('.WhatsNewSlide').length).to.equal(3);
        expect(row(wrapper).classes()).to.deep.equal(['WhatsNewTrack']);
        expect(wrapper.find('.swiper').exists()).to.equal(false);
        expect(wrapper.find('.v-window').exists()).to.equal(false);
      });

      describe('one swipe turns one slide at most', () => {
        it('has only the slide it rests on and its neighbours in the row to scroll to', async () => {
          const wrapper = await mountDialog();

          expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);
        });

        it('lets the neighbours of a neighbour in when the scrolling to it has ended, not before', async () => {
          const wrapper = await mountDialog();

          await scrolled(wrapper, WIDTH);
          expect(shown(wrapper)).to.equal(1);
          expect(inRow(wrapper), 'the swipe still goes on').to.deep.equal(['free', 'paid']);

          await rested(wrapper);
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
          expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
        });

        it('keeps the slide on the screen where it is when a slide before it leaves the row', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          await swiped(wrapper, 2 * WIDTH);

          expect(shown(wrapper)).to.equal(2);
          expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
          expect(row(wrapper).element.scrollLeft, 'one slide is before it now').to.equal(WIDTH);
        });

        it('leaves the row as it is while it stands between two slides, or under a finger', async () => {
          const wrapper = await mountDialog();

          await swiped(wrapper, WIDTH - 100);
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);

          await row(wrapper).trigger('touchstart');
          await swiped(wrapper, WIDTH);
          expect(inRow(wrapper), 'the finger is still on it').to.deep.equal(['free', 'paid']);

          await row(wrapper).trigger('touchend');
          await rested(wrapper);
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
        });

        it('takes the row to be at rest by a timer in a browser that does not say so', async () => {
          delete window.onscrollend;
          const wrapper = await mountDialog();
          vi.useFakeTimers();
          try {
            row(wrapper).element.scrollLeft = WIDTH;
            await row(wrapper).trigger('scroll');
            // The scrolling of a trackpad slows down: wheel events, and the row at its end.
            await vi.advanceTimersByTimeAsync(140);
            await row(wrapper).trigger('wheel');
            await vi.advanceTimersByTimeAsync(140);
            expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);

            await vi.advanceTimersByTimeAsync(20);
            expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
          } finally {
            vi.useRealTimers();
          }
        });
      });

      it('slides to the slide of a dot, a key and a click on the screenshot', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        expect(inRow(wrapper), 'the slides on the way stand in the row').to.deep.equal(['free', 'paid', 'top']);
        expect(slidTo(wrapper)).to.deep.equal({ left: 2 * WIDTH, behavior: 'smooth' });
        await swiped(wrapper, 2 * WIDTH);
        expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);

        await press('ArrowLeft');
        expect(slidTo(wrapper)).to.deep.equal({ left: WIDTH, behavior: 'smooth' });
        await swiped(wrapper, WIDTH);

        await find(wrapper, 'whatsNew-image-paid').trigger('click');
        await flushPromises();
        expect(slidTo(wrapper)).to.deep.equal({ left: 2 * WIDTH, behavior: 'smooth' });
      });

      it('shows the slide a finger or a trackpad has scrolled the row to', async () => {
        const wrapper = await mountDialog();

        await swiped(wrapper, WIDTH);
        expect(shown(wrapper)).to.equal(1);
        expect(find(wrapper, 'whatsNew-dot-paid').attributes('aria-current')).to.equal('true');
        expect(find(wrapper, 'whatsNew-item-paid').attributes('inert')).to.equal(undefined);

        await scrolled(wrapper, WIDTH + 350);
        expect(shown(wrapper), 'the nearest one').to.equal(1);
        await scrolled(wrapper, WIDTH + 370);
        expect(shown(wrapper)).to.equal(2);
      });

      it('keeps the dot of the slide asked for lit on the way to it, and lets the browser stop the row on no other', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        expect(row(wrapper).classes()).to.include('WhatsNewTrack--free');

        await scrolled(wrapper, 500);
        await scrolled(wrapper, 1000);
        expect(shown(wrapper)).to.equal(2);
        expect(row(wrapper).classes()).to.include('WhatsNewTrack--free');

        await scrolled(wrapper, 2 * WIDTH);
        expect(shown(wrapper)).to.equal(2);
        expect(row(wrapper).classes(), 'there: the browser holds the row to a slide again')
          .to.not.include('WhatsNewTrack--free');
      });

      it('takes the row to be there when the browser says the scrolling has ended, or after a second', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'paid');
        row(wrapper).element.scrollLeft = WIDTH - 3;
        await rested(wrapper);
        expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
        expect(row(wrapper).element.scrollLeft, 'on the slide to the pixel').to.equal(WIDTH);

        vi.useFakeTimers();
        try {
          await find(wrapper, 'whatsNew-dot-top').trigger('click');
          await vi.advanceTimersByTimeAsync(0);
          expect(row(wrapper).classes()).to.include('WhatsNewTrack--free');
          await vi.advanceTimersByTimeAsync(1000);
          expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
          expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
          expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
        } finally {
          vi.useRealTimers();
        }
      });

      it('gives the row to a finger or a trackpad that takes it on its way', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        await row(wrapper).trigger('wheel');
        await flushPromises();
        expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
        expect(shown(wrapper), 'the slide the row stands nearest to').to.equal(0);
        expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);

        await show(wrapper, 'top');
        await row(wrapper).trigger('touchstart');
        await flushPromises();
        expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
      });

      it('moves at once for who asked the system for less motion', async () => {
        window.matchMedia = () => ({ matches: true });
        const wrapper = await mountDialog();

        await show(wrapper, 'top');

        expect(row(wrapper).element.scrollTo.mock.calls.length).to.equal(0);
        expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
        expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
        expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
      });

      it('keeps the slide shown in place when the window changes its size', async () => {
        const wrapper = await mountDialog();
        await show(wrapper, 'top');
        await swiped(wrapper, 2 * WIDTH);

        Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
          configurable: true, get: () => 300,
        });
        window.dispatchEvent(new Event('resize'));
        await flushPromises();

        expect(row(wrapper).element.scrollLeft).to.equal(300);
      });

      it('puts the row on the slide shown when the texts of another language arrive', async () => {
        const wrapper = await mountDialog();
        await show(wrapper, 'top');
        await swiped(wrapper, 2 * WIDTH);

        i18n.global.locale.value = 'ru';
        await flushPromises();
        await flushPromises();

        expect(shown(wrapper)).to.equal(2);
        expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
      });

      describe('the mouse', () => {
        it('drags the row, and shows the next slide when it lets go past a third of a slide', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 598);
          expect(row(wrapper).element.scrollLeft, 'not yet a drag').to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointermove', 350);
          expect(row(wrapper).element.scrollLeft).to.equal(250);
          expect(row(wrapper).classes()).to.include.members(['WhatsNewTrack--dragging', 'WhatsNewTrack--free']);

          await mouse(shot(wrapper, 'free'), 'pointerup', 350, { at: 1000 });
          expect(shown(wrapper)).to.equal(1);
          expect(slidTo(wrapper)).to.deep.equal({ left: WIDTH, behavior: 'smooth' });
          expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--dragging');
        });

        it('drags back to the slide before', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          await mouse(shot(wrapper, 'paid'), 'pointerdown', 300);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 600);
          expect(row(wrapper).element.scrollLeft).to.equal(WIDTH - 300);
          await mouse(shot(wrapper, 'paid'), 'pointerup', 600, { at: 1000 });

          expect(shown(wrapper)).to.equal(0);
        });

        it('never drags past the neighbour: one drag, one slide', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          await mouse(shot(wrapper, 'paid'), 'pointerdown', 900);
          await mouse(shot(wrapper, 'paid'), 'pointermove', -900);
          expect(row(wrapper).element.scrollLeft, 'the end of the row').to.equal(2 * WIDTH);
          await mouse(shot(wrapper, 'paid'), 'pointerup', -900, { at: 1000 });
          expect(shown(wrapper)).to.equal(2);
        });

        it('does not drag before the first slide', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 100);
          await mouse(shot(wrapper, 'free'), 'pointermove', 700);
          expect(row(wrapper).element.scrollLeft).to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointerup', 700, { at: 1000 });

          expect(shown(wrapper)).to.equal(0);
        });

        it('puts the slide back after a short drag let go at rest', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 500, { at: 100 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 500, { at: 900 });

          expect(shown(wrapper)).to.equal(0);
          expect(slidTo(wrapper)).to.deep.equal({ left: 0, behavior: 'smooth' });
        });

        it('turns a slide by a flick: a short drag let go while it moves fast', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 580, { at: 20 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 540, { at: 40 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 520, { at: 60 });

          expect(shown(wrapper)).to.equal(1);
        });

        it('does not count the click that ends a drag as a click on the screenshot', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          // Back to the first slide; the mouse is let go over the screenshot it dragged.
          await mouse(shot(wrapper, 'paid'), 'pointerdown', 300);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 600);
          await mouse(shot(wrapper, 'paid'), 'pointerup', 600, { at: 1000 });
          await find(wrapper, 'whatsNew-image-paid').trigger('click');
          await flushPromises();
          expect(shown(wrapper)).to.equal(0);
          await swiped(wrapper, 0);

          // The next click is a click again.
          await mouse(shot(wrapper, 'free'), 'pointerdown', 300);
          await mouse(shot(wrapper, 'free'), 'pointerup', 300, { at: 2000 });
          await find(wrapper, 'whatsNew-image-free').trigger('click');
          await flushPromises();
          expect(shown(wrapper)).to.equal(1);
        });

        it('drags by the text of a slide too, but not by a link or a button, nor with the right button', async () => {
          const wrapper = await mountDialog({ canUpgrade: true });

          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointermove', 300);
          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointerup', 300, { at: 1000 });
          expect(shown(wrapper)).to.equal(1);
          await swiped(wrapper, WIDTH);

          await mouse(find(wrapper, 'whatsNew-learnMore-paid'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-learnMore-paid'), 'pointermove', 300);
          await mouse(find(wrapper, 'whatsNew-upgrade-paid'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-upgrade-paid'), 'pointermove', 300);
          await mouse(shot(wrapper, 'paid'), 'pointerdown', 600, { button: 2 });
          await mouse(shot(wrapper, 'paid'), 'pointermove', 300);
          expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
          expect(shown(wrapper)).to.equal(1);
        });

        it('is the only pointer the dialog moves the row for: a finger scrolls it itself', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600, { pointerType: 'touch' });
          await mouse(shot(wrapper, 'free'), 'pointermove', 300, { pointerType: 'touch' });
          await mouse(shot(wrapper, 'free'), 'pointerup', 300, { pointerType: 'touch', at: 1000 });

          expect(row(wrapper).element.scrollLeft).to.equal(0);
          expect(shown(wrapper)).to.equal(0);
        });

        it('puts the slide back when the browser takes the mouse away', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 100);
          await mouse(shot(wrapper, 'free'), 'pointercancel', 100);

          expect(shown(wrapper)).to.equal(0);
          expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--dragging');
        });

        it('has nothing to drag for a single feature', async () => {
          const wrapper = await mountDialog({ releases: [RELEASES[1]] });

          expect(row(wrapper).classes()).to.include('WhatsNewTrack--single');
          await mouse(find(wrapper, 'whatsNew-item-older'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-item-older'), 'pointermove', 300);

          expect(row(wrapper).element.scrollLeft).to.equal(0);
        });
      });
    });

    it('leaves the other keys and the arrows with a modifier alone', async () => {
      const wrapper = await mountDialog();

      await press('ArrowDown');
      await press('ArrowUp');
      await press('Enter');
      await press(' ');
      // Alt+Left and Cmd+Left are "back" of the browser.
      await press('ArrowRight', document.body, { altKey: true });
      await press('ArrowRight', document.body, { metaKey: true });
      await press('ArrowRight', document.body, { ctrlKey: true });
      await press('ArrowRight', document.body, { shiftKey: true });

      expect(shown(wrapper)).to.equal(0);
    });

    it('leaves the arrow keys to a field: there they move the caret or pick a value', async () => {
      const wrapper = await mountDialog();

      await press('ArrowRight', wrapper.find('[data-testid="whatsNew-releaseSelect"] input').element);
      expect(shown(wrapper)).to.equal(0);

      const field = document.createElement('input');
      document.body.appendChild(field);
      try {
        await press('ArrowRight', field);
        expect(shown(wrapper)).to.equal(0);
      } finally {
        field.remove();
      }
    });

    it('does not turn while something is open over the dialog', async () => {
      const wrapper = await mountDialog();

      // The subscription dialog, the menu of the release selector.
      wrapper.vm.$refs.overlay.globalTop = false;
      await press('ArrowRight');
      expect(shown(wrapper)).to.equal(0);

      wrapper.vm.$refs.overlay.globalTop = true;
      await press('ArrowRight');
      expect(shown(wrapper)).to.equal(1);
    });

    it('does not answer the keys of the page once it is closed', async () => {
      const wrapper = await mountDialog();

      await find(wrapper, 'whatsNew-close').trigger('click');
      await wrapper.setProps({ modelValue: false });
      await press('ArrowRight');
      expect(wrapper.vm.index).to.equal(0);

      await wrapper.setProps({ modelValue: true });
      await flushPromises();
      await press('ArrowRight');
      expect(shown(wrapper), 'and answers again when it is opened again').to.equal(1);

      wrapper.unmount();
      await press('ArrowRight');
      expect(wrapper.vm.index, 'nor once it is removed from the page').to.equal(1);
    });

    it('never turns on its own', async () => {
      vi.useFakeTimers();
      try {
        const wrapper = await mountDialog();
        await vi.advanceTimersByTimeAsync(60000);
        expect(shown(wrapper)).to.equal(0);
      } finally {
        vi.useRealTimers();
      }
    });

    it('starts from the first slide when it is opened again', async () => {
      const wrapper = await mountDialog();
      await show(wrapper, 'top');
      await find(wrapper, 'whatsNew-close').trigger('click');
      await wrapper.setProps({ modelValue: false });

      await wrapper.setProps({ modelValue: true });
      await flushPromises();

      expect(shown(wrapper)).to.equal(0);
    });

    it('names the dots in the language of the interface', async () => {
      i18n.global.locale.value = 'ru';
      const wrapper = await mountDialog();

      expect(find(wrapper, 'whatsNew-dot-paid').attributes('aria-label'))
        .to.equal('2 из 3: Pro feature');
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

    it('starts the other release from its first slide', async () => {
      const wrapper = await mountDialog();
      await show(wrapper, 'top');

      wrapper.findComponent({ name: 'VSelect' }).vm.$emit('update:modelValue', '9.1');
      await flushPromises();

      expect(shown(wrapper)).to.equal(0);
      expect(find(wrapper, 'whatsNew-nav').exists()).to.equal(false);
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
