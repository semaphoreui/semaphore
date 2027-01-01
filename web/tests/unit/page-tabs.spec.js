import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import { createRouter, createMemoryHistory } from 'vue-router';
import PageTabs from '@/design-system/components/PageTabs.vue';
import trackPreviousPath from '@/router/previousPath';

const TABS = [
  { to: '/p/history', title: 'History', testId: 'tab-history' },
  { to: '/p/activity', title: 'Activity', testId: 'tab-activity' },
  { to: '/p/settings', title: 'Settings', testId: 'tab-settings' },
];

const TAB_WIDTH = 100;

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

/** A page of its own component per route, as in the application: each one draws the tabs anew. */
function page(name, tabs = TABS) {
  return {
    name,
    components: { PageTabs },
    data: () => ({ tabs }),
    template: `<div data-page="${name}"><PageTabs :tabs="tabs" data-testid="tabs" /></div>`,
  };
}

describe('PageTabs.vue', () => {
  const wrappers = [];
  let moves;
  let originalAnimate;
  let originalRect;

  /** Opens the application at `path`; the router remembers the previous path as in main.js. */
  async function open(path) {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/p/history', component: page('history') },
        { path: '/p/activity', component: page('activity') },
        { path: '/p/settings', component: page('settings') },
        { path: '/other', component: { template: '<div data-page="other" />' } },
      ],
    });
    trackPreviousPath(router);
    router.push(path);
    await router.isReady();

    const wrapper = mount({ template: '<router-view />' }, {
      attachTo: document.body,
      global: { plugins: [router] },
    });
    wrappers.push(wrapper);
    await flush();
    return { router, wrapper };
  }

  async function go(router, path) {
    await router.push(path);
    await flush();
  }

  function selected(wrapper) {
    return wrapper.findAll('.v-tab--selected').map((tab) => tab.attributes('data-testid'));
  }

  beforeEach(() => {
    moves = [];

    // jsdom lays nothing out and has no Web Animations: tabs get a width of 100px each, and
    // every animation of a slider is recorded as "the slider of <tab> starts <n> tabs away".
    originalRect = Element.prototype.getBoundingClientRect;
    Element.prototype.getBoundingClientRect = function getRect() {
      const tab = this.closest('.v-tab');
      if (!tab) {
        return originalRect.call(this);
      }
      const x = [...tab.parentElement.children].indexOf(tab) * TAB_WIDTH;
      return {
        x, y: 0, left: x, top: 0, right: x + TAB_WIDTH, bottom: 2, width: TAB_WIDTH, height: 2,
      };
    };

    originalAnimate = Element.prototype.animate;
    Element.prototype.animate = function animate(keyframes) {
      const shift = /translateX\((-?[\d.]+)px\)/.exec(keyframes.transform[0]);
      moves.push({
        tab: this.closest('.v-tab').getAttribute('data-testid'),
        from: Number(shift[1]) / TAB_WIDTH,
      });
      return { finished: Promise.resolve() };
    };
  });

  afterEach(() => {
    wrappers.splice(0).forEach((wrapper) => wrapper.unmount());
    Element.prototype.getBoundingClientRect = originalRect;
    if (originalAnimate) {
      Element.prototype.animate = originalAnimate;
    } else {
      delete Element.prototype.animate;
    }
  });

  it('selects the tab of the opened page without moving the slider', async () => {
    const { wrapper } = await open('/p/settings');

    expect(selected(wrapper)).to.deep.equal(['tab-settings']);
    expect(moves).to.deep.equal([]);
  });

  it('moves the slider from the tab of the previous page, not from the first tab', async () => {
    const { router, wrapper } = await open('/p/activity');

    await go(router, '/p/settings');

    expect(wrapper.find('[data-page="settings"]').exists()).to.equal(true);
    expect(selected(wrapper)).to.deep.equal(['tab-settings']);
    // One tab to the left: Activity. The first tab (History) is two tabs away.
    expect(moves).to.deep.equal([{ tab: 'tab-settings', from: -1 }]);
  });

  it('moves the slider back to the first tab', async () => {
    const { router, wrapper } = await open('/p/settings');

    await go(router, '/p/history');

    expect(selected(wrapper)).to.deep.equal(['tab-history']);
    expect(moves).to.deep.equal([{ tab: 'tab-history', from: 2 }]);
  });

  it('follows the browser history: Back moves the slider from the page that was left', async () => {
    const { router, wrapper } = await open('/p/history');
    await go(router, '/p/activity');
    await go(router, '/p/settings');
    moves.length = 0;

    router.back();
    await flush();

    expect(selected(wrapper)).to.deep.equal(['tab-activity']);
    expect(moves).to.deep.equal([{ tab: 'tab-activity', from: 1 }]);
  });

  it('does not move the slider on a page opened from outside the tabs', async () => {
    const { router, wrapper } = await open('/other');

    await go(router, '/p/activity');

    expect(selected(wrapper)).to.deep.equal(['tab-activity']);
    expect(moves).to.deep.equal([]);
  });

  it('does not repeat the move when the tabs of the page are drawn again', async () => {
    const { router, wrapper } = await open('/p/history');
    await go(router, '/p/settings');
    moves.length = 0;

    // The same page drawn anew, as a page does when it reloads its data.
    wrapper.unmount();
    wrappers.length = 0;
    const again = mount({ template: '<router-view />' }, {
      attachTo: document.body,
      global: { plugins: [router] },
    });
    wrappers.push(again);
    await flush();

    expect(selected(again)).to.deep.equal(['tab-settings']);
    expect(moves).to.deep.equal([]);
  });

  it('works without a router', async () => {
    const wrapper = mount(PageTabs, {
      props: { tabs: TABS },
      global: { stubs: { RouterLink: true } },
    });
    wrappers.push(wrapper);
    await flush();

    expect(wrapper.findAll('.v-tab').map((tab) => tab.text())).to.deep.equal([
      'History', 'Activity', 'Settings',
    ]);
  });
});
