import './setup';
import { expect } from 'chai';
import { vi } from 'vitest';
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils';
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

async function mountDialog(props = {}) {
  const wrapper = mount(WhatsNewDialog, {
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

    it('offers nothing for a feature the server has switched on', async () => {
      const wrapper = await mountDialog({ canUpgrade: true, features: { hosts: true } });
      await show(wrapper, 'paid');

      expect(find(wrapper, 'whatsNew-badge-paid').text()).to.equal('Pro');
      expect(find(wrapper, 'whatsNew-upgrade-paid').exists()).to.equal(false);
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

    it('lists a feature the server has switched on without a license', async () => {
      const wrapper = await mountDialog({
        mode: 'current_plan', tier: '', canUpgrade: true, features: { hosts: true },
      });

      expect(features(wrapper)).to.deep.equal(['free', 'paid']);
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

    it('ends the text of the feature, a word apart from it, and is not among the offers', async () => {
      const wrapper = await mountDialog({ canUpgrade: true });
      await show(wrapper, 'paid');
      const slide = find(wrapper, 'whatsNew-item-paid');

      const text = slide.find('.WhatsNewSlide__text');
      expect(text.element.lastElementChild.getAttribute('data-testid'))
        .to.equal('whatsNew-learnMore-paid');
      expect(text.text().replace(/\s+/g, ' '))
        .to.equal(`${find(wrapper, 'whatsNew-itemText-paid').text()} Learn more`);
      expect(slide.find('.WhatsNewSlide__actions a').exists()).to.equal(false);
      expect(slide.find('.WhatsNewSlide__actions button').exists()).to.equal(true);

      // A feature of every build has no offer, and no room kept for one.
      expect(find(wrapper, 'whatsNew-item-free').find('.WhatsNewSlide__actions').exists())
        .to.equal(false);
      expect(find(wrapper, 'whatsNew-item-free').find('.WhatsNewSlide__text').text())
        .to.equal(find(wrapper, 'whatsNew-itemText-free').text());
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

    it('does not turn by a click on the screenshot or on the text of a slide', async () => {
      const wrapper = await mountDialog();

      await find(wrapper, 'whatsNew-image-free').trigger('click');
      // Beside the picture too: the frame around it.
      await find(wrapper, 'whatsNew-item-free').find('.WhatsNewSlide__shot').trigger('click');
      await find(wrapper, 'whatsNew-itemTitle-free').trigger('click');
      await find(wrapper, 'whatsNew-itemText-free').trigger('click');

      expect(shown(wrapper)).to.equal(0);
    });

    // How a finger and a trackpad move the row is the browser's own scrolling and is checked in
    // a browser (the `gestures` phase of the stand). Here: what the dialog does around it.
    describe('the row of slides', () => {
      const WIDTH = 720;
      const original = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientWidth');

      // jsdom lays nothing out: every box is given a width. The frames of the page come when
      // a test asks for one, 16 ms after the one before.
      beforeEach(() => {
        Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
          configurable: true, get: () => WIDTH,
        });
        vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame', 'performance'] });
        // The browser says when the scrolling has ended; one test takes this away.
        window.onscrollend = null;
      });

      afterEach(() => {
        if (original) {
          Object.defineProperty(HTMLElement.prototype, 'clientWidth', original);
        } else {
          delete HTMLElement.prototype.clientWidth;
        }
        vi.useRealTimers();
        delete window.matchMedia;
        delete window.onscrollend;
      });

      const row = (wrapper) => find(wrapper, 'whatsNew-track');
      const left = (wrapper) => row(wrapper).element.scrollLeft;
      const sliding = (wrapper) => row(wrapper).classes().includes('WhatsNewTrack--free');
      async function frame() {
        vi.advanceTimersToNextFrame();
        await flushPromises();
      }
      // The row on its way to a slide, until it is there: where it stood frame by frame.
      async function slid(wrapper) {
        const way = [left(wrapper)];
        for (let i = 0; i < 100 && sliding(wrapper); i += 1) {
          // eslint-disable-next-line no-await-in-loop
          await frame();
          way.push(left(wrapper));
        }
        return way;
      }
      // How far the row went from one frame to the next.
      const steps = (way) => way.slice(1).map((at, i) => at - way[i]);
      // The row scrolled to a place, by whatever scrolls it.
      async function scrolled(wrapper, to) {
        row(wrapper).element.scrollLeft = to;
        await row(wrapper).trigger('scroll');
        await frame();
      }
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
      async function swiped(wrapper, to) {
        await scrolled(wrapper, to);
        await rested(wrapper);
      }
      // The features whose slides stand in the row.
      const inRow = (wrapper) => row(wrapper).findAll('.WhatsNewSlide:not(.WhatsNewSlide--away)')
        .map((el) => el.attributes('data-testid').replace('whatsNew-item-', ''));

      it('is a box the browser scrolls, with a slide per feature in it', async () => {
        const wrapper = await mountDialog();

        expect(row(wrapper).findAll('.WhatsNewSlide').length).to.equal(3);
        expect(row(wrapper).classes()).to.deep.equal(['WhatsNewTrack']);
        expect(wrapper.find('.v-window').exists(), 'no slider of Vuetify').to.equal(false);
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

      it('slides to the slide of a dot and a key', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        expect(inRow(wrapper), 'the slides on the way stand in the row').to.deep.equal(['free', 'paid', 'top']);
        expect(left(wrapper), 'not at once').to.equal(0);
        const way = await slid(wrapper);
        expect(way.length, 'frame by frame').to.be.above(10);
        // The last step is not one: there, the first slide leaves the row.
        expect(steps(way).slice(0, -1).every((step) => step > 0), 'never back').to.equal(true);
        expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
        expect(left(wrapper), 'on the slide to the pixel').to.equal(WIDTH);

        await press('ArrowLeft');
        await slid(wrapper);
        expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
        expect(left(wrapper)).to.equal(WIDTH);
      });

      it('goes on at the speed it has when it is sent on to the next slide on its way', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'paid');
        const before = [left(wrapper)];
        for (let i = 0; i < 4; i += 1) {
          // eslint-disable-next-line no-await-in-loop
          await frame();
          before.push(left(wrapper));
        }
        await press('ArrowRight');
        const after = steps(await slid(wrapper));

        expect(after[0], 'no slower than a frame ago').to.be.at.least(steps(before).at(-1));
        expect(shown(wrapper)).to.equal(2);
        expect(left(wrapper)).to.equal(WIDTH);
      });

      it('sets off slowly from rest and slows down before the slide', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'paid');
        const moved = steps(await slid(wrapper));

        const fastest = moved.indexOf(Math.max(...moved));
        expect(moved[0]).to.be.below(moved[fastest]);
        expect(moved.at(-2)).to.be.below(2);
        expect(fastest, 'most of the way is made at the start').to.be.below(moved.length / 3);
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
        expect(sliding(wrapper)).to.equal(true);

        await frame();
        await frame();
        expect(left(wrapper), 'on the way, before the slide between').to.be.within(1, WIDTH / 2);
        // The row moves, and the browser says so.
        await row(wrapper).trigger('scroll');
        await frame();
        expect(shown(wrapper)).to.equal(2);
        expect(sliding(wrapper)).to.equal(true);

        await slid(wrapper);
        expect(shown(wrapper)).to.equal(2);
        expect(sliding(wrapper), 'there: the browser holds the row to a slide again').to.equal(false);
      });

      it('is not there when the browser says a step of the way has ended', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'paid');
        await frame();
        await rested(wrapper);

        expect(sliding(wrapper)).to.equal(true);
        expect(left(wrapper)).to.be.below(WIDTH / 2);
        await slid(wrapper);
        expect(left(wrapper), 'on the slide to the pixel').to.equal(WIDTH);
      });

      it('gives the row to a finger or a trackpad that takes it on its way', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        await frame();
        await frame();
        const taken = left(wrapper);
        await row(wrapper).trigger('wheel');
        await flushPromises();
        expect(sliding(wrapper)).to.equal(false);
        expect(shown(wrapper), 'the slide the row stands nearest to').to.equal(0);
        expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);
        await frame();
        expect(left(wrapper), 'the row is moved no further from here').to.equal(taken);

        await show(wrapper, 'top');
        await frame();
        await row(wrapper).trigger('touchstart');
        await flushPromises();
        expect(sliding(wrapper)).to.equal(false);
      });

      it('slides to the slide asked for last, and turns round on its way without standing', async () => {
        const wrapper = await mountDialog();

        await show(wrapper, 'top');
        await frame();
        await frame();
        await show(wrapper, 'free');
        const way = await slid(wrapper);

        expect(steps(way)[0], 'still on, at the speed it had').to.be.above(0);
        expect(steps(way)[4], 'and back').to.be.below(0);
        expect(shown(wrapper)).to.equal(0);
        expect(left(wrapper)).to.equal(0);
        expect(inRow(wrapper)).to.deep.equal(['free', 'paid']);
      });

      it('moves at once for who asked the system for less motion', async () => {
        window.matchMedia = () => ({ matches: true });
        const wrapper = await mountDialog();

        await show(wrapper, 'top');

        expect(inRow(wrapper), 'no frame has passed').to.deep.equal(['paid', 'top']);
        expect(row(wrapper).element.scrollLeft).to.equal(WIDTH);
        expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--free');
      });

      it('keeps the slide shown in place when the window changes its size', async () => {
        const wrapper = await mountDialog();
        await show(wrapper, 'top');
        await slid(wrapper);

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
        await slid(wrapper);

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
          expect(row(wrapper).classes(), 'not yet a drag').to.deep.equal(['WhatsNewTrack']);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590);
          expect(row(wrapper).classes()).to.include.members(['WhatsNewTrack--dragging', 'WhatsNewTrack--free']);
          expect(left(wrapper), 'the row does not jump by the way the mouse has made').to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointermove', 589);
          expect(left(wrapper), 'it moves by what the mouse moves from here on').to.equal(1);
          await mouse(shot(wrapper, 'free'), 'pointermove', 340);
          expect(left(wrapper)).to.equal(250);

          await mouse(shot(wrapper, 'free'), 'pointerup', 340, { at: 1000 });
          expect(shown(wrapper)).to.equal(1);
          expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--dragging');
          const way = await slid(wrapper);
          expect(steps(way).every((step) => step > 0), 'on from where it was let go').to.equal(true);
          expect(left(wrapper)).to.equal(WIDTH);
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
        });

        it('drags back to the slide before', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          await mouse(shot(wrapper, 'paid'), 'pointerdown', 300);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 310);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 610);
          expect(left(wrapper)).to.equal(WIDTH - 300);
          await mouse(shot(wrapper, 'paid'), 'pointerup', 610, { at: 1000 });

          expect(shown(wrapper)).to.equal(0);
          await slid(wrapper);
          expect(left(wrapper)).to.equal(0);
        });

        it('never drags past the neighbour: one drag, one slide', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, WIDTH);

          await mouse(shot(wrapper, 'paid'), 'pointerdown', 900);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 890);
          await mouse(shot(wrapper, 'paid'), 'pointermove', -900);
          expect(left(wrapper), 'the end of the row').to.equal(2 * WIDTH);
          await mouse(shot(wrapper, 'paid'), 'pointerup', -900, { at: 1000 });
          expect(shown(wrapper)).to.equal(2);
        });

        it('does not drag before the first slide', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 100);
          await mouse(shot(wrapper, 'free'), 'pointermove', 110);
          await mouse(shot(wrapper, 'free'), 'pointermove', 700);
          expect(left(wrapper)).to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointerup', 700, { at: 1000 });

          expect(shown(wrapper)).to.equal(0);
          expect(sliding(wrapper), 'it is there already').to.equal(false);
        });

        it('puts the slide back after a short drag let go at rest', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590, { at: 100 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 490, { at: 100 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 490, { at: 900 });

          expect(shown(wrapper)).to.equal(0);
          const way = await slid(wrapper);
          expect(way[0]).to.equal(100);
          expect(steps(way).every((step) => step < 0)).to.equal(true);
          expect(left(wrapper)).to.equal(0);
        });

        it('turns a slide by a flick: a short drag let go while it moves fast', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 580, { at: 20 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 540, { at: 40 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 520, { at: 60 });

          expect(shown(wrapper)).to.equal(1);
        });

        it('goes on at the speed the mouse let it go with: it does not stand and set off again', async () => {
          const wrapper = await mountDialog();

          // 1.5 px per ms: 24 px in a frame.
          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590, { at: 0 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 560, { at: 20 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 530, { at: 40 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 500, { at: 60 });
          const moved = steps(await slid(wrapper));

          expect(moved[0], 'the first frame after the mouse let go').to.be.at.least(24);
          expect(moved.every((step) => step > 0)).to.equal(true);
          expect(left(wrapper)).to.equal(WIDTH);
        });

        it('thrown back, returns to the slide it was dragged from, however far it was dragged', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590, { at: 0 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 190, { at: 500 });
          expect(left(wrapper), 'past half of the slide').to.equal(400);
          await mouse(shot(wrapper, 'free'), 'pointermove', 220, { at: 520 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 250, { at: 540 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 250, { at: 560 });

          expect(shown(wrapper)).to.equal(0);
          const way = await slid(wrapper);
          expect(steps(way).every((step) => step < 0)).to.equal(true);
          expect(left(wrapper)).to.equal(0);
        });

        it('catches the row on its way to a slide, and drags it from where it is', async () => {
          const wrapper = await mountDialog();

          await show(wrapper, 'top');
          await frame();
          const caught = left(wrapper);
          expect(caught).to.be.within(50, WIDTH / 2);

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await frame();
          expect(left(wrapper), 'a press alone does not stop it').to.be.above(caught);
          const taken = left(wrapper);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590);
          await frame();
          expect(left(wrapper), 'the mouse has it').to.equal(taken);
          expect(row(wrapper).classes()).to.include.members(['WhatsNewTrack--dragging', 'WhatsNewTrack--free']);
          expect(inRow(wrapper), 'one drag, one slide from the nearest one').to.deep.equal(['free', 'paid']);

          await mouse(shot(wrapper, 'free'), 'pointermove', 550);
          expect(left(wrapper)).to.equal(taken + 40);
          await mouse(shot(wrapper, 'free'), 'pointermove', -900);
          expect(left(wrapper)).to.equal(WIDTH);
          await mouse(shot(wrapper, 'free'), 'pointerup', -900, { at: 1000 });
          await slid(wrapper);
          expect(shown(wrapper)).to.equal(1);
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);
        });

        it('a press and a release without a move between them turn nothing', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 300);
          await mouse(shot(wrapper, 'free'), 'pointerup', 300, { at: 1000 });
          await find(wrapper, 'whatsNew-image-free').trigger('click');
          await flushPromises();

          expect(shown(wrapper)).to.equal(0);
          expect(sliding(wrapper)).to.equal(false);
        });

        it('drags by the text of a slide too, but not by a link or a button, nor with the right button', async () => {
          const wrapper = await mountDialog({ canUpgrade: true });

          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointermove', 590);
          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointermove', 290);
          await mouse(find(wrapper, 'whatsNew-itemText-free'), 'pointerup', 290, { at: 1000 });
          expect(shown(wrapper)).to.equal(1);
          await slid(wrapper);

          await mouse(find(wrapper, 'whatsNew-learnMore-paid'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-learnMore-paid'), 'pointermove', 590);
          await mouse(find(wrapper, 'whatsNew-learnMore-paid'), 'pointermove', 300);
          await mouse(find(wrapper, 'whatsNew-upgrade-paid'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-upgrade-paid'), 'pointermove', 590);
          await mouse(find(wrapper, 'whatsNew-upgrade-paid'), 'pointermove', 300);
          await mouse(shot(wrapper, 'paid'), 'pointerdown', 600, { button: 2 });
          await mouse(shot(wrapper, 'paid'), 'pointermove', 590);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 300);
          expect(left(wrapper)).to.equal(WIDTH);
          expect(shown(wrapper)).to.equal(1);
        });

        it('is the only pointer the dialog moves the row for: a finger scrolls it itself', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600, { pointerType: 'touch' });
          await mouse(shot(wrapper, 'free'), 'pointermove', 590, { pointerType: 'touch' });
          await mouse(shot(wrapper, 'free'), 'pointermove', 300, { pointerType: 'touch' });
          await mouse(shot(wrapper, 'free'), 'pointerup', 300, { pointerType: 'touch', at: 1000 });

          expect(row(wrapper).element.scrollLeft).to.equal(0);
          expect(shown(wrapper)).to.equal(0);
        });

        it('puts the slide back when the browser takes the mouse away', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 600);
          await mouse(shot(wrapper, 'free'), 'pointermove', 590);
          await mouse(shot(wrapper, 'free'), 'pointermove', 100);
          expect(shown(wrapper)).to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointercancel', 100);

          expect(shown(wrapper)).to.equal(0);
          expect(row(wrapper).classes()).to.not.include('WhatsNewTrack--dragging');
          await slid(wrapper);
          expect(left(wrapper)).to.equal(0);
        });

        it('has nothing to drag for a single feature', async () => {
          const wrapper = await mountDialog({ releases: [RELEASES[1]] });

          expect(row(wrapper).classes()).to.include('WhatsNewTrack--single');
          await mouse(find(wrapper, 'whatsNew-item-older'), 'pointerdown', 600);
          await mouse(find(wrapper, 'whatsNew-item-older'), 'pointermove', 590);
          await mouse(find(wrapper, 'whatsNew-item-older'), 'pointermove', 300);

          expect(row(wrapper).element.scrollLeft).to.equal(0);
        });
      });

      // Persian is read from right to left: the row starts at its right edge, the next slide
      // is the one to the left, and the browser counts the scrolling from the right edge
      // below zero.
      describe('in a right-to-left interface', () => {
        beforeEach(() => {
          document.documentElement.dir = 'rtl';
        });

        afterEach(() => {
          document.documentElement.removeAttribute('dir');
        });

        it('slides to the slide of a dot to the left', async () => {
          const wrapper = await mountDialog();

          await show(wrapper, 'top');
          expect(inRow(wrapper), 'the slides on the way stand in the row').to.deep.equal(['free', 'paid', 'top']);
          const way = await slid(wrapper);
          expect(way.length, 'frame by frame').to.be.above(10);
          // The last step is not one: there, the first slide leaves the row.
          expect(steps(way).slice(0, -1).every((step) => step < 0), 'never back').to.equal(true);
          expect(shown(wrapper)).to.equal(2);
          expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
          expect(left(wrapper), 'on the slide to the pixel').to.equal(-WIDTH);
        });

        it('turns to the next slide by the left arrow key, and back by the right one', async () => {
          const wrapper = await mountDialog();

          await press('ArrowRight');
          expect(shown(wrapper), 'nothing stands before the first slide').to.equal(0);

          await press('ArrowLeft');
          await slid(wrapper);
          expect(shown(wrapper)).to.equal(1);
          expect(left(wrapper)).to.equal(-WIDTH);

          await press('ArrowRight');
          await slid(wrapper);
          expect(shown(wrapper)).to.equal(0);
          expect(Math.abs(left(wrapper))).to.equal(0);
        });

        it('shows the slide a finger or a trackpad has scrolled the row to', async () => {
          const wrapper = await mountDialog();

          await swiped(wrapper, -WIDTH);
          expect(shown(wrapper)).to.equal(1);
          expect(find(wrapper, 'whatsNew-dot-paid').attributes('aria-current')).to.equal('true');
          expect(inRow(wrapper)).to.deep.equal(['free', 'paid', 'top']);

          await swiped(wrapper, -2 * WIDTH);
          expect(shown(wrapper)).to.equal(2);
          expect(inRow(wrapper)).to.deep.equal(['paid', 'top']);
          expect(left(wrapper), 'one slide is before it now').to.equal(-WIDTH);
        });

        it('lets the mouse drag the row to the right for the next slide', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 100);
          await mouse(shot(wrapper, 'free'), 'pointermove', 110);
          await mouse(shot(wrapper, 'free'), 'pointermove', 111);
          expect(left(wrapper), 'the row follows the mouse').to.equal(-1);
          await mouse(shot(wrapper, 'free'), 'pointermove', 360);
          expect(left(wrapper)).to.equal(-250);

          await mouse(shot(wrapper, 'free'), 'pointerup', 360, { at: 1000 });
          expect(shown(wrapper)).to.equal(1);
          const way = await slid(wrapper);
          expect(steps(way).every((step) => step < 0), 'on from where it was let go').to.equal(true);
          expect(left(wrapper)).to.equal(-WIDTH);
        });

        it('lets the mouse drag back to the slide before, and never before the first one', async () => {
          const wrapper = await mountDialog();
          await swiped(wrapper, -WIDTH);

          await mouse(shot(wrapper, 'paid'), 'pointerdown', 610);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 600);
          await mouse(shot(wrapper, 'paid'), 'pointermove', 300);
          expect(left(wrapper)).to.equal(-(WIDTH - 300));
          await mouse(shot(wrapper, 'paid'), 'pointerup', 300, { at: 1000 });
          expect(shown(wrapper)).to.equal(0);
          await slid(wrapper);
          expect(Math.abs(left(wrapper))).to.equal(0);

          await mouse(shot(wrapper, 'free'), 'pointerdown', 700);
          await mouse(shot(wrapper, 'free'), 'pointermove', 690);
          await mouse(shot(wrapper, 'free'), 'pointermove', 100);
          expect(Math.abs(left(wrapper)), 'the first slide is the rightmost one').to.equal(0);
          await mouse(shot(wrapper, 'free'), 'pointerup', 100, { at: 1000 });
          expect(shown(wrapper)).to.equal(0);
        });

        it('turns a slide by a flick to the right', async () => {
          const wrapper = await mountDialog();

          await mouse(shot(wrapper, 'free'), 'pointerdown', 100);
          await mouse(shot(wrapper, 'free'), 'pointermove', 110, { at: 100 });
          await mouse(shot(wrapper, 'free'), 'pointermove', 170, { at: 120 });
          await mouse(shot(wrapper, 'free'), 'pointerup', 170, { at: 130 });

          expect(shown(wrapper), 'a flick is not as long as a third of a slide').to.equal(1);
          await slid(wrapper);
          expect(left(wrapper)).to.equal(-WIDTH);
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
