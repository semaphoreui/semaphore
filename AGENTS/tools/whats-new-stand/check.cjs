// Browser checks of the "What's new" dialog on the stand, one phase per state of the stand.
// usage: NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/check.cjs <phase>
//   upgrade        after the old release was replaced by 2.21.0: the dialog opens, every way of
//                  closing it stores the release, it does not open again
//   patch          after 2.21.0 was replaced by 2.21.1: nothing opens, nothing is written
//   new-user       a user created now does not get the dialog
//   reopen         System Information and the version in the user menu open it; nothing is written
//   task-link      a task opened by a link keeps the dialog away until the next page
//   upsell         the badges and the Upgrade button of a community build
//   gestures       the slides are dragged by the mouse, swiped by a finger and on a trackpad,
//                  one slide per swipe
//   api            what POST /api/user/options refuses
//   delete-user    deleting a user removes their value
//   fresh          a new installation: the first administrator does not get the dialog
//   mode-off, mode-current-plan   the stand was started in that mode
//   pro            a Pro build without a license, then with plan_tier of GET /api/info replaced
//   shots          screenshots: desktop, 320 px, dark theme, a Pro slide
const fs = require('node:fs');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { chromium } = require('playwright');

const ROOT = path.resolve(__dirname, '../../..');
const DIR = process.env.WHATS_NEW_STAND_DIR || path.join(ROOT, 'AGENTS/tmp/whats-new-stand');
const BASE = `http://127.0.0.1:${process.env.WHATS_NEW_STAND_PORT || 3105}`;
const SHOTS = path.join(DIR, 'shots');
const IDS = JSON.parse(fs.readFileSync(path.join(DIR, 'ids.json'), 'utf8'));
const KEY = 'whatsNew.seenVersion';
const DIALOG = '[data-testid="whatsNewDialog"]';
const results = [];

function check(name, ok, detail = '') {
  results.push(ok);
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${detail ? ` — ${detail}` : ''}`);
}

// The value of a user in the option table, read from the database and not through the API.
function stored(userId) {
  return execFileSync('sqlite3', [
    path.join(DIR, 'database.sqlite'),
    `select value from option where key = 'user${userId}.${KEY}'`,
  ]).toString().trim();
}

async function session(browser, login, password, options = {}) {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, ...options });
  const res = await ctx.request.post(`${BASE}/api/auth/login`, { data: { auth: login, password } });
  if (res.status() !== 204) throw new Error(`login ${login}: ${res.status()}`);
  return ctx;
}

const setSeen = (ctx, value) => ctx.request.post(`${BASE}/api/user/options`, {
  data: { key: KEY, value },
});

// Opens a page and waits until the application has loaded and decided about the dialog.
async function open(ctx, url = `/project/${IDS.project}/history`) {
  const page = await ctx.newPage();
  await page.goto(`${BASE}${url}`);
  await page.waitForSelector('[data-testid="app-page"][data-state="ready"]', { timeout: 10000 });
  return page;
}

// Whether the dialog is on the screen within 10 s; the dialog opens right after the load, so a
// dialog that must not open is given 2 s.
async function shown(page, timeout = 10000) {
  try {
    await page.locator(DIALOG).last().waitFor({ state: 'visible', timeout });
    // The texts of the release are a chunk of their own, loaded when the dialog opens.
    await page.locator(`${DIALOG}[data-state="ready"]`).last().waitFor({ state: 'visible', timeout: 5000 });
    return true;
  } catch {
    return false;
  }
}

const absent = async (page) => !(await shown(page, 2000));

async function closed(page) {
  await page.locator(DIALOG).last().waitFor({ state: 'hidden', timeout: 5000 });
}

// The features of the dialog in the order of their slides: every feature has a dot.
const featureIds = (page) => page.locator(`${DIALOG} [data-testid^="whatsNew-dot-"]`)
  .evaluateAll((els) => els.map((el) => el.dataset.testid.replace('whatsNew-dot-', '')));

// The slide the dialog shows. The others are on the page too, beside it and out of sight, so a
// control of a slide is looked for in this one.
const ACTIVE = `${DIALOG} .WhatsNewSlide:not([inert])`;
// The box the slides are seen through: one slide wide.
const FRAME = `${DIALOG} [data-testid="whatsNew-content"]`;

// Waits until a turn has ended: the slide shown is in its place and has stood there since the
// last look, and the dialog is not sliding the row to a slide.
const settled = (page) => page.waitForFunction(() => {
  const dialog = [...document.querySelectorAll('[data-testid="whatsNewDialog"]')].pop();
  const frame = dialog && dialog.querySelector('[data-testid="whatsNew-content"]');
  const active = frame && frame.querySelector('.WhatsNewSlide:not([inert])');
  if (!active) return false;
  const left = active.getBoundingClientRect().left - frame.getBoundingClientRect().left;
  const before = frame.whatsNewLeft;
  frame.whatsNewLeft = left;
  return Math.abs(left) < 1 && before === left && !frame.querySelector('.WhatsNewTrack--free');
}, null, { timeout: 5000, polling: 100 });

// Turns to the slide of a feature and waits until it is there.
async function slide(page, id) {
  await page.locator(`[data-testid="whatsNew-dot-${id}"]`).last().click();
  await page.locator(`${DIALOG} [data-testid="whatsNew-item-${id}"]:not([inert])`).waitFor({ state: 'visible', timeout: 5000 });
  await settled(page);
}

// Turns through every slide, so that all of them are on the page, and back to the first one.
async function walk(page) {
  const ids = await featureIds(page);
  for (const id of ids) await slide(page, id);
  if (ids.length) await slide(page, ids[0]);
  return ids;
}

// The account item at the bottom of the navigation drawer; its menu holds the version.
async function openUserMenu(page) {
  const menu = page.locator('[data-testid="sidebar-userMenu-editAccount"]');
  for (let attempt = 0; attempt < 3 && !(await menu.isVisible()); attempt += 1) {
    await page.locator('.v-navigation-drawer .v-list-item:has(.mdi-account)').last().click({ timeout: 10000 });
    await menu.waitFor({ state: 'visible', timeout: 3000 }).catch(() => {});
  }
}

const phases = {
  async upgrade(browser) {
    const admin = await session(browser, 'admin', 'admin123');
    const info = await (await admin.request.get(`${BASE}/api/info`)).json();
    check('GET /api/info gives release 2.21', info.release === '2.21', JSON.stringify({
      version: info.version, release: info.release, plan_tier: info.plan_tier, mode: info.whats_new_mode,
    }));
    check('admin has no stored value before the first sign-in', stored(IDS.admin) === '');

    let page = await open(admin);
    check('the dialog opens for a user who existed before the upgrade', await shown(page));
    check('its title names the release',
      (await page.locator('[data-testid="whatsNew-title"]').last().innerText()) === "What's new in Semaphore 2.21");
    check('nothing is stored while the dialog is open', stored(IDS.admin) === '');
    // The title takes the focus when the opening transition ends.
    await page.waitForFunction(() => document.activeElement.id === 'whatsNewDialogTitle', null, { timeout: 3000 })
      .catch(() => {});
    const focused = await page.evaluate(() => document.activeElement && document.activeElement.id);
    check('the focus is on the title', focused === 'whatsNewDialogTitle', focused);
    const aria = await page.evaluate(() => {
      const overlay = [...document.querySelectorAll('[data-testid="whatsNewDialog"]')].pop().closest('.v-overlay');
      return `${overlay.getAttribute('role')} ${overlay.getAttribute('aria-modal')} ${overlay.getAttribute('aria-labelledby')}`;
    });
    check('the dialog is a modal dialog named by its title', aria === 'dialog true whatsNewDialogTitle', aria);
    const ids = await featureIds(page);
    check('it has five features, one slide each', ids.length === 5
      && (await page.locator(DIALOG).last().getAttribute('data-count')) === '5', ids.join(' '));
    await settled(page);
    // The slides stand in a row; the one within the frame of the slider is the one seen.
    const seen = await page.locator(FRAME).last().evaluate((frame) => {
      const box = frame.getBoundingClientRect();
      return [...frame.querySelectorAll('.WhatsNewSlide')]
        .filter((el) => el.getBoundingClientRect().left < box.right - 1 && el.getBoundingClientRect().right > box.left + 1)
        .map((el) => el.getAttribute('data-testid'));
    });
    check('it shows one feature at a time, the first one',
      JSON.stringify(seen) === JSON.stringify([`whatsNew-item-${ids[0]}`]), seen.join(' '));
    const grab = await page.locator(`${ACTIVE} .WhatsNewSlide__text`).evaluate((el) => getComputedStyle(el).cursor);
    check('the slides show the hand that grabs', grab === 'grab', grab);
    const reachable = await page.locator(`${DIALOG} .WhatsNewSlide:not([inert])`).count();
    check('the slides out of sight cannot be reached by the keyboard', reachable === 1, String(reachable));
    const pictures = [];
    for (const id of ids) {
      await slide(page, id);
      const img = page.locator(`[data-testid="whatsNew-image-${id}"]`).last();
      await img.evaluate((el) => (el.complete ? null : new Promise((done) => { el.onload = done; el.onerror = done; })));
      pictures.push(`${id}:${await img.evaluate((el) => `${el.naturalWidth}x${el.naturalHeight}`)}`);
    }
    check('every feature has its screenshot, served by this server',
      pictures.every((picture) => picture.endsWith(':1440x810')), pictures.join(' '));
    const origins = await page.locator(`${DIALOG} .WhatsNewSlide img`).evaluateAll((els) => [...new Set(els.map((el) => new URL(el.src).origin))]);
    check('no screenshot comes from another host', origins.length === 1 && origins[0] === BASE, origins.join(' '));
    const index = () => page.locator(DIALOG).last().getAttribute('data-index');
    const controls = await page.locator(`${DIALOG} [data-testid="whatsNew-nav"] button`)
      .evaluateAll((els) => els.map((el) => el.getAttribute('data-testid')));
    check('under the slides there are dots only, no arrows',
      JSON.stringify(controls) === JSON.stringify(ids.map((id) => `whatsNew-dot-${id}`)), controls.join(' '));
    await settled(page);
    await page.keyboard.press('ArrowRight');
    check('the last slide is the end for the → key', (await index()) === '4');
    for (let i = 0; i < 3; i += 1) {
      await page.keyboard.press('ArrowLeft');
      await settled(page);
    }
    check('the arrow keys turn the slides', (await index()) === '1');
    // A click on the picture turns nothing: the picture is dragged like the rest of the slide.
    // It takes the keyboard focus out of the card: the keys turn after it too.
    const inCard = () => page.evaluate(() => !!document.activeElement.closest('[data-testid="whatsNewDialog"]'));
    const shot = page.locator(`${ACTIVE} .WhatsNewSlide__shot`);
    await settled(page);
    const hand = await shot.last().evaluate((el) => getComputedStyle(el).cursor);
    await shot.last().click();
    await page.waitForTimeout(300);
    await settled(page);
    check('a click on the picture turns nothing', (await index()) === '1' && hand === 'grab', `slide ${await index()}, cursor: ${hand}`);
    const outside = !(await inCard());
    await page.keyboard.press('ArrowRight');
    await settled(page);
    check('the arrow keys turn after a click on the picture too', outside && (await index()) === '2', `focus outside the card: ${outside}`);
    await page.locator(`${ACTIVE} .WhatsNewSlide__text > span`).last().click({ position: { x: 5, y: 5 } });
    await page.keyboard.press('ArrowLeft');
    check('and after a click on the text', (await index()) === '1');
    await settled(page);
    await page.keyboard.press('Alt+ArrowRight');
    check('an arrow with a modifier is left to the browser', (await index()) === '1');
    await page.waitForTimeout(10000);
    check('the slides do not turn on their own', (await index()) === '1');
    await slide(page, ids[0]);
    await settled(page);
    await page.keyboard.press('ArrowLeft');
    check('the first slide is the end for the ← key', (await index()) === '0');

    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
    await page.waitForTimeout(500);
    check('the cross stores "2.21" for admin', stored(IDS.admin) === '"2.21"', stored(IDS.admin));

    await page.reload();
    await page.waitForSelector('[data-testid="app-page"][data-state="ready"]');
    check('it does not open after a reload', await absent(page));
    const other = await session(browser, 'admin', 'admin123');
    check('it does not open in another browser', await absent(await open(other)));

    // The other ways of closing, each for a user who has not seen the release.
    const user = await session(browser, 'user1', 'user1pass1');
    check('user1 has no stored value', stored(IDS.user1) === '');
    for (const [name, close] of [
      ['Esc', (p) => p.keyboard.press('Escape')],
      ['the cross', (p) => p.locator('[data-testid="whatsNew-close"]').last().click()],
      ['a click outside', (p) => p.mouse.click(5, 5)],
    ]) {
      await setSeen(user, '"2.20"');
      page = await open(user);
      const opened = await shown(page);
      await close(page);
      await closed(page);
      await page.waitForTimeout(500);
      check(`${name} closes the dialog and stores "2.21"`, opened && stored(IDS.user1) === '"2.21"',
        `opened=${opened} stored=${stored(IDS.user1)}`);
      await page.close();
    }
  },

  async patch(browser) {
    const admin = await session(browser, 'admin', 'admin123');
    const info = await (await admin.request.get(`${BASE}/api/info`)).json();
    check('the server is a patch of the same release', info.release === '2.21' && info.version.startsWith('2.21.1'),
      info.version);
    const before = stored(IDS.admin);
    check('it does not open after a patch', await absent(await open(admin)));
    check('the stored value is unchanged', stored(IDS.admin) === before && before === '"2.21"', before);
  },

  async 'new-user'(browser) {
    const admin = await session(browser, 'admin', 'admin123');
    const login = `fresh${Date.now() % 100000}`;
    const res = await admin.request.post(`${BASE}/api/users`, {
      data: {
        name: login, username: login, email: `${login}@example.com`, password: 'freshpass12', admin: false, alert: false,
      },
    });
    const created = await res.json();
    check('the user is created', res.status() === 201, `id ${created.id}`);
    check('the release is stored for them at once', stored(created.id) === '"2.21"', stored(created.id));
    await admin.request.post(`${BASE}/api/project/${IDS.project}/users`, {
      data: { user_id: created.id, role: 'manager' },
    });
    const user = await session(browser, login, 'freshpass12');
    check('the dialog does not open on their first sign-in', await absent(await open(user)));
    fs.writeFileSync(path.join(DIR, 'fresh-user.json'), JSON.stringify({ id: created.id, login }));
  },

  async reopen(browser) {
    const admin = await session(browser, 'admin', 'admin123');
    let page = await open(admin);
    check('admin: the dialog is closed at first', await absent(page));
    await openUserMenu(page);
    await page.locator('[data-testid="sidebar-userMenu-systemInfo"]').click();
    await page.locator('[data-testid="systemInfo-whatsNew"]').click();
    check('admin: System Information -> What\'s new opens the dialog', await shown(page));
    const systemInfoClosed = await page.locator('[data-testid="systemInfoDialog"]').last()
      .waitFor({ state: 'hidden', timeout: 3000 }).then(() => true, () => false);
    check('System Information is closed underneath', systemInfoClosed);
    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
    check('admin: the stored value is unchanged', stored(IDS.admin) === '"2.21"', stored(IDS.admin));

    const user = await session(browser, 'user1', 'user1pass1');
    await setSeen(user, '"2.21"');
    page = await open(user);
    await openUserMenu(page);
    check('user1 has no System Information item',
      (await page.locator('[data-testid="sidebar-userMenu-systemInfo"]').count()) === 0);
    const version = page.locator('[data-testid="sidebar-userMenu-version"]');
    check('user1: the version item says What\'s new',
      (await version.innerText()).includes("What's new"), (await version.innerText()).replace(/\n/g, ' | '));
    await version.click();
    check('user1: the version item opens the dialog', await shown(page));
    await page.keyboard.press('Escape');
    await closed(page);
    check('user1: the stored value is unchanged', stored(IDS.user1) === '"2.21"', stored(IDS.user1));
  },

  async 'task-link'(browser) {
    const user = await session(browser, 'user1', 'user1pass1');
    await setSeen(user, '"2.20"');
    const page = await open(user, `/project/${IDS.project}/history?t=${IDS.task}`);
    await page.locator('[data-testid="taskLogDialog"]').last().waitFor({ state: 'visible', timeout: 10000 });
    check('the dialog does not open over a task opened by a link', await absent(page));
    check('nothing is stored meanwhile', stored(IDS.user1) === '"2.20"', stored(IDS.user1));
    await page.goto(`${BASE}/project/${IDS.project}/templates`);
    await page.waitForSelector('[data-testid="app-page"][data-state="ready"]');
    check('it opens on the next page', await shown(page));
    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
    await page.waitForTimeout(500);
    check('and is stored when closed', stored(IDS.user1) === '"2.21"', stored(IDS.user1));

    // The same within one page load: the task is closed and the route changes.
    await setSeen(user, '"2.20"');
    const second = await open(user, `/project/${IDS.project}/history?t=${IDS.task}`);
    check('again: closed over the task', await absent(second));
    await second.locator('[data-testid="taskLogDialog"] [data-testid="editDialog-close"]').last().click();
    await second.waitForFunction(() => !window.location.search.includes('t='), null, { timeout: 5000 });
    check('it opens once the task is closed: the address no longer names a task', await shown(second));
    check('nothing was stored before that', stored(IDS.user1) === '"2.20"', stored(IDS.user1));
    await second.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(second);
  },

  async upsell(browser) {
    const admin = await session(browser, 'admin', 'admin123');
    let page = await open(admin);
    await openUserMenu(page);
    await page.locator('[data-testid="sidebar-userMenu-systemInfo"]').click();
    await page.locator('[data-testid="systemInfo-whatsNew"]').click();
    await shown(page);
    const text = (id) => page.locator(`[data-testid="${id}"]`).last();
    check('community features have no badge',
      (await page.locator('[data-testid="whatsNew-badge-ai-agents"]').count()) === 0);
    await slide(page, 'hosts');
    check('Hosts has the Pro badge', (await text('whatsNew-badge-hosts').innerText()) === 'Pro');
    const upgrade = text('whatsNew-upgrade-hosts');
    check('admin: Upgrade is a button of the application, not a link',
      (await upgrade.evaluate((el) => el.tagName)) === 'BUTTON' && (await upgrade.getAttribute('href')) === null);
    const label = (await upgrade.innerText()).trim();
    check('the button names the edition', label.toLowerCase() === 'upgrade to pro', label);
    check('the dialog has no link that leaves for the site to buy',
      (await page.locator(`${DIALOG} a[href*="utm_"]`).count()) === 0);
    check('the dialog has no Got it button',
      (await page.locator('[data-testid="whatsNew-gotIt"]').count()) === 0);
    const answers = [];
    page.on('response', (res) => {
      if (res.url().endsWith('/api/subscription')) answers.push(res.status());
    });
    await upgrade.click();
    const subscription = page.locator('[data-testid="appSubscriptionDialog"]').last();
    await subscription.waitFor({ state: 'visible', timeout: 5000 });
    check('it opens the subscription dialog over the dialog of new features',
      (await subscription.isVisible()) && (await page.locator(DIALOG).last().isVisible()));
    await page.waitForTimeout(1000);
    console.log(`INFO community build: GET /api/subscription answered ${JSON.stringify(answers)}`);
    fs.mkdirSync(SHOTS, { recursive: true });
    await page.screenshot({ path: path.join(SHOTS, 'oss-subscription-over-whats-new.png') });
    const under = await page.locator(DIALOG).last().getAttribute('data-index');
    await page.keyboard.press('ArrowLeft');
    check('the arrow keys do not turn the slides under the subscription dialog',
      (await page.locator(DIALOG).last().getAttribute('data-index')) === under, under);
    await page.keyboard.press('Escape');
    await subscription.waitFor({ state: 'hidden', timeout: 5000 });
    check('Esc closes the subscription dialog only', await page.locator(DIALOG).last().isVisible());
    await page.keyboard.press('ArrowLeft');
    check('and the arrow keys turn the slides again',
      Number(await page.locator(DIALOG).last().getAttribute('data-index')) === Number(under) - 1);
    await slide(page, 'hosts');
    const docs = await text('whatsNew-learnMore-hosts').getAttribute('href');
    check('Learn more leads to the documentation', docs === 'https://semaphoreui.com/docs/user-guide/hosts', docs);
    // The link ends the text: it stands in the block of the text, after its last word, on the
    // last line of it, and not beside the button.
    const placed = await text('whatsNew-learnMore-hosts').evaluate((link) => {
      const block = link.closest('.WhatsNewSlide__text');
      const words = block && block.querySelector('[data-testid="whatsNew-itemText-hosts"]');
      const lines = words ? [...words.getClientRects()] : [];
      const last = lines[lines.length - 1];
      const box = link.getBoundingClientRect();
      return {
        inText: !!block && block.lastElementChild === link,
        inActions: !!link.closest('.WhatsNewSlide__actions'),
        // On the last line of the text after its last word, or on a line of its own under it.
        after: !!last && ((Math.abs(box.top - last.top) < 6 && box.left >= last.right) || box.top >= last.bottom - 2),
        gap: last ? Math.round(box.left - last.right) : null,
      };
    });
    check('Learn more ends the text of the slide, not the row of the button',
      placed.inText && !placed.inActions && placed.after, JSON.stringify(placed));
    check('the release selector is hidden for a single release',
      (await page.locator('[data-testid="whatsNew-releaseSelect"]').count()) === 0);

    const user = await session(browser, 'user1', 'user1pass1');
    await setSeen(user, '"2.21"');
    page = await open(user);
    await openUserMenu(page);
    await page.locator('[data-testid="sidebar-userMenu-version"]').click();
    await shown(page);
    await walk(page);
    await slide(page, 'hosts');
    check('user1: no Upgrade control',
      (await page.locator('[data-testid^="whatsNew-upgrade-"]').count()) === 0);
    const contact = await page.locator('[data-testid="whatsNew-contactAdmin-hosts"]').last().innerText();
    check('user1: told to contact the administrator', contact === 'Contact your admin to activate PRO features.', contact);
  },

  async gestures(browser) {
    const admin = await session(browser, 'admin', 'admin123', { hasTouch: true });
    await setSeen(admin, '"2.20"');
    const page = await open(admin);
    check('the dialog opens', await shown(page));
    // The dialog has grown to its size: the focus is put on the title when it has. A press sent
    // while it grows lands beside the slide.
    await page.waitForFunction(() => document.activeElement
      && document.activeElement.getAttribute('data-testid') === 'whatsNew-title', null, { timeout: 5000 });
    const index = () => page.locator(DIALOG).last().getAttribute('data-index');
    // The middle of an element; of its first line, when it is text that runs over several.
    const centre = (selector) => page.locator(`${ACTIVE} ${selector}`).evaluate((el) => {
      const box = el.getClientRects()[0];
      return { x: box.left + box.width / 2, y: box.top + box.height / 2 };
    });
    // The words of a slide, without the link that ends them: a link is not a place to drag by.
    const WORDS = '.WhatsNewSlide__text > span';
    // How far the slide shown is moved from its place, in px.
    const shift = () => page.locator(FRAME).last().evaluate((frame) => Math.round(
      frame.querySelector('.WhatsNewSlide:not([inert])').getBoundingClientRect().left - frame.getBoundingClientRect().left,
    ));
    // How far the row of slides is moved from the first slide, in px: past half of a slide the
    // next one counts as shown, and `shift` is then measured from it.
    const moved = () => page.locator(FRAME).last().evaluate((frame) => Math.round(
      frame.querySelector('.WhatsNewSlide').getBoundingClientRect().left - frame.getBoundingClientRect().left,
    ));
    // The mouse pressed at `from` px right of the centre of an element and let go at `to` px,
    // after `hold` ms: let go while it moves, the slide goes on the way it went; let go after
    // a rest, the nearest slide comes into place. `ms` is how long the move takes; 0 is as
    // fast as the browser takes it.
    const mouse = async (selector, from, to, { during, hold = 0, ms = 0 } = {}) => {
      const { x, y } = await centre(selector);
      await page.mouse.move(x + from, y);
      await page.mouse.down();
      if (ms) {
        for (let i = 1; i <= 10; i += 1) {
          await page.mouse.move(x + from + ((to - from) * i) / 10, y);
          await page.waitForTimeout(ms / 10);
        }
      } else {
        await page.mouse.move(x + to, y, { steps: 8 });
      }
      const seen = during ? await during() : null;
      if (hold) await page.waitForTimeout(hold);
      await page.mouse.up();
      await settled(page);
      return seen;
    };

    // A drag held for half a second before it is let go has no speed: the slide it was dragged
    // nearest to, past a third of a slide, comes into place.
    const followed = await mouse('.WhatsNewSlide__shot', 250, -250, { during: moved, hold: 500 });
    check('the mouse drags the screenshot: the slide follows it', followed < -400, `${followed} px`);
    check('let go 500 px to the left, it is the next slide, and one only', (await index()) === '1', `slide ${await index()}`);
    await mouse('.WhatsNewSlide__shot', -250, 250, { hold: 500 });
    check('dragged to the right, it is the slide before', (await index()) === '0');
    const held = await mouse('.WhatsNewSlide__shot', -100, 100, { during: shift, hold: 500 });
    check('the first slide stays, and gives way a little at most', (await index()) === '0' && held >= 0 && held < 200, `${held} px`);
    await mouse('.WhatsNewSlide__shot', 30, -30, { hold: 500 });
    check('dragged 60 px, held and let go, the slide returns', (await index()) === '0' && (await shift()) === 0);
    await mouse(WORDS, 250, -250, { hold: 500 });
    check('the mouse drags the slide by its text too, and selects nothing',
      (await index()) === '1' && (await page.evaluate(() => String(getSelection()))) === '', `slide ${await index()}`);
    // One swipe, one slide at most, however hard.
    await mouse('.WhatsNewSlide__shot', 75, -75, { ms: 100 });
    check('a flick of 150 px in 100 ms turns one slide', (await index()) === '2', `slide ${await index()}`);
    await mouse('.WhatsNewSlide__shot', 150, -150);
    check('the hardest flick, 300 px at once, turns one slide too', (await index()) === '3', `slide ${await index()}`);
    await mouse('.WhatsNewSlide__shot', -150, 150);
    check('and one slide back', (await index()) === '2', `slide ${await index()}`);
    await slide(page, (await featureIds(page))[0]);
    await mouse('.WhatsNewSlide__shot', 340, -630, { hold: 500 });
    check('the mouse dragged 970 px, past the next slide, turns one slide', (await index()) === '1', `slide ${await index()}`);
    await slide(page, (await featureIds(page))[0]);

    // How smoothly the mouse moves the row. The mouse takes the row 5 px after it was pressed,
    // and the row moves from there: it does not jump by those 5 px.
    const at = await centre('.WhatsNewSlide__shot');
    await page.mouse.move(at.x + 200, at.y);
    await page.mouse.down();
    const start = [];
    for (let dx = 1; dx <= 12; dx += 1) {
      await page.mouse.move(at.x + 200 - dx, at.y);
      start.push(await moved());
    }
    await page.waitForTimeout(500);
    await page.mouse.up();
    await settled(page);
    const jump = Math.max(...start.map((left, i) => Math.abs(left - (i ? start[i - 1] : 0))));
    check('the row sets off with the mouse, without a jump', start.at(-1) === -7 && jump <= 1, start.join(' '));

    // Where the row stood in every frame of the page, and when; `watched` ends it and gives
    // them with the time the mouse let go. The row is looked at in a task after the frame:
    // inside the frame this would come before the dialog has moved the row for it.
    const watch = () => page.evaluate(() => {
      const dialog = [...document.querySelectorAll('[data-testid="whatsNewDialog"]')].pop();
      const first = dialog.querySelector('.WhatsNewSlide');
      const seen = { frames: [], up: null };
      window.whatsNewSeen = seen;
      window.addEventListener('pointerup', () => { seen.up = performance.now(); }, { capture: true, once: true });
      const channel = new MessageChannel();
      let time = 0;
      channel.port1.onmessage = () => seen.frames.push({ t: time, left: first.getBoundingClientRect().left });
      const look = (t) => {
        if (window.whatsNewSeen !== seen) return;
        time = t;
        channel.port2.postMessage(null);
        requestAnimationFrame(look);
      };
      requestAnimationFrame(look);
    });
    const watched = () => page.evaluate(() => {
      const seen = window.whatsNewSeen;
      window.whatsNewSeen = null;
      return seen;
    });
    // Let go while it moves, 12 px a frame, the row goes on at that speed: it does not stand
    // and set off again. The two frames after the mouse let go are compared with the drag.
    await watch();
    await page.mouse.move(at.x + 200, at.y);
    await page.mouse.down();
    for (let dx = 12; dx <= 300; dx += 12) {
      if (dx > 12) await page.waitForTimeout(8);
      await page.mouse.move(at.x + 200 - dx, at.y);
    }
    await page.mouse.up();
    await settled(page);
    const thrown = await watched();
    const gone = thrown.frames.slice(1).map((frame, i) => ({ t: frame.t, by: frame.left - thrown.frames[i].left }));
    const after = gone.filter((step) => step.t > thrown.up);
    const before = gone.filter((step) => step.t <= thrown.up && step.by !== 0).slice(-8);
    const pace = before.reduce((sum, step) => sum + step.by, 0) / before.length;
    const on = after[0].by + after[1].by;
    check('let go while it moves, the row goes on at its speed and does not stand',
      (await index()) === '1' && on <= pace * 1.5 && after.every((step) => step.by <= 0),
      `${pace.toFixed(0)} px a frame in the drag, then ${after.slice(0, 5).map((step) => step.by.toFixed(0)).join(' ')}`);
    await slide(page, (await featureIds(page))[0]);

    // The mouse catches the row on its way to a slide and drags it from where it is.
    await page.mouse.move(at.x + 200, at.y);
    await page.keyboard.press('ArrowRight');
    await page.waitForTimeout(60);
    await page.mouse.down();
    await page.mouse.move(at.x + 190, at.y);
    const caught = await moved();
    await page.waitForTimeout(200);
    const kept = await moved();
    await page.mouse.move(at.x + 130, at.y);
    const pulled = await moved();
    await page.waitForTimeout(500);
    await page.mouse.up();
    await settled(page);
    check('the mouse catches the row on its way to a slide: the row stops under it',
      caught < 0 && caught > -719 && Math.abs(kept - caught) <= 1, `caught at ${caught} px, ${kept} px after 200 ms`);
    check('and drags it from there', Math.abs(pulled - (caught - 60)) <= 1, `${pulled} px`);
    check('let go, a slide comes into place', (await shift()) === 0, `slide ${await index()}`);
    await slide(page, (await featureIds(page))[0]);

    // A scroll gesture as the browser itself takes it from a device: `mouse` is two fingers on
    // a trackpad (wheel events with exact distances and a beginning and an end, not the
    // notches of a mouse wheel, which the browser smooths and stops after each), `touch` a
    // finger on a touch screen. `speed` is in px per second; with `fling` the fingers are
    // lifted while they move and the scrolling goes on by itself. Returns the furthest slide
    // seen on the way and how far the row was moved at a third of the way, in px.
    const cdp = await admin.newCDPSession(page);
    const gesture = async (selector, source, distance, { speed = 600, fling = false, down = 0 } = {}) => {
      const { x, y } = await centre(selector);
      const seen = [];
      let early = null;
      const started = Date.now();
      const third = (Math.abs(distance) / speed / 3) * 1000;
      const timer = setInterval(async () => {
        try {
          seen.push(Number(await index()));
          if (early === null && Date.now() - started >= third) early = await shift();
        } catch { /* the page is busy with the gesture */ }
      }, 40);
      await cdp.send('Input.synthesizeScrollGesture', {
        x: Math.round(x), y: Math.round(y), xDistance: -distance, yDistance: -down, speed, gestureSourceType: source, preventFling: !fling,
      });
      await page.waitForTimeout(800);
      clearInterval(timer);
      await settled(page);
      seen.push(Number(await index()));
      return { early, far: Math.max(...seen), near: Math.min(...seen) };
    };
    const address = page.url();
    let swipe = await gesture('.WhatsNewSlide__shot', 'mouse', 459);
    check('a swipe of the trackpad moves the slide with the fingers, not at once', swipe.early < -80 && swipe.early > -400, `${swipe.early} px at a third of it`);
    check('at its end the next slide is in place, and one only', (await index()) === '1' && (await shift()) === 0);
    await gesture(WORDS, 'mouse', 459);
    check('over the text too', (await index()) === '2');
    await gesture('.WhatsNewSlide__shot', 'mouse', -459);
    check('swiped the other way, it is the slide before', (await index()) === '1');
    await gesture('.WhatsNewSlide__shot', 'mouse', 115);
    check('a swipe of 115 px returns the slide', (await index()) === '1' && (await shift()) === 0);
    await gesture('.WhatsNewSlide__shot', 'mouse', 0, { down: 200 });
    check('scrolled down, it turns nothing', (await index()) === '1');
    swipe = await gesture('.WhatsNewSlide__shot', 'mouse', 1377, { speed: 1500 });
    check('a swipe as long as two slides turns one, and no further slide is seen on the way',
      (await index()) === '2' && swipe.far === 2, `slide ${await index()}, furthest ${swipe.far}`);
    swipe = await gesture('.WhatsNewSlide__shot', 'mouse', -1377, { speed: 1500 });
    check('and one back', (await index()) === '1' && swipe.near === 1, `slide ${await index()}, furthest ${swipe.near}`);
    swipe = await gesture('.WhatsNewSlide__shot', 'mouse', 600, { speed: 8000, fling: true });
    check('thrown as hard as it goes, 600 px at 8000 px/s, it turns one slide',
      (await index()) === '2' && swipe.far === 2, `slide ${await index()}, furthest ${swipe.far}`);
    await gesture('.WhatsNewSlide__shot', 'mouse', 459);
    await gesture('.WhatsNewSlide__shot', 'mouse', 459);
    check('two swipes, one after the other, turn two slides', (await index()) === '4', `slide ${await index()}`);
    check('the browser has not left the page by a swipe', page.url() === address && (await page.locator(DIALOG).last().isVisible()));
    await slide(page, (await featureIds(page))[0]);

    // The same on a touch screen.
    swipe = await gesture('.WhatsNewSlide__shot', 'touch', 300, { speed: 3000, fling: true });
    check('a flick of a finger, 300 px at 3000 px/s, turns one slide',
      (await index()) === '1' && swipe.far === 1, `slide ${await index()}, furthest ${swipe.far}`);
    swipe = await gesture('.WhatsNewSlide__shot', 'touch', 600, { speed: 8000, fling: true });
    check('thrown as hard as it goes, 600 px at 8000 px/s, it turns one slide',
      (await index()) === '2' && swipe.far === 2, `slide ${await index()}, furthest ${swipe.far}`);
    await slide(page, (await featureIds(page))[0]);

    // A finger, as the browser reports a touch screen.
    const finger = async (selector, fromX, fromY, toX, toY, during) => {
      const { x, y } = await centre(selector);
      const touch = (type, dx, dy) => cdp.send('Input.dispatchTouchEvent', {
        type, touchPoints: type === 'touchEnd' ? [] : [{ x: Math.round(x + dx), y: Math.round(y + dy) }],
      });
      await touch('touchStart', fromX, fromY);
      for (let i = 1; i <= 8; i += 1) {
        await touch('touchMove', fromX + ((toX - fromX) * i) / 8, fromY + ((toY - fromY) * i) / 8);
      }
      const seen = during ? await during() : null;
      // Held before it is lifted, as the mouse above: the nearest slide comes into place.
      await page.waitForTimeout(500);
      await touch('touchEnd');
      await settled(page);
      return seen;
    };
    const under = await finger(WORDS, 250, 0, -250, 0, moved);
    check('a finger drags the slide by its text: the slide follows it', under < -400, `${under} px`);
    check('let go 500 px to the left, it is the next slide', (await index()) === '1', `slide ${await index()}`);
    await finger('.WhatsNewSlide__shot', -250, 0, 250, 0);
    check('dragged to the right, it is the slide before', (await index()) === '0');
    await finger('.WhatsNewSlide__shot', 0, -60, 20, 60);
    check('a finger moved down turns nothing', (await index()) === '0' && (await shift()) === 0);
    await page.locator(`${ACTIVE} .WhatsNewSlide__shot`).tap();
    await page.waitForTimeout(300);
    await settled(page);
    check('a tap on the screenshot turns nothing', (await index()) === '0', `slide ${await index()}`);

    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
  },

  async api(browser) {
    const user = await session(browser, 'user1', 'user1pass1');
    const before = stored(IDS.user1);
    const adminBefore = stored(IDS.admin);
    for (const [value, error] of [
      ['"abc"', 'whatsNew.seenVersion must be a release as a JSON string, for example "2.21"'],
      ['2.22', 'whatsNew.seenVersion must be a release as a JSON string, for example "2.21"'],
      ['"2.22.1"', 'whatsNew.seenVersion must be a release as a JSON string, for example "2.21"'],
      ['""', 'whatsNew.seenVersion must be a release as a JSON string, for example "2.21"'],
      ['2.22.1', 'user option value must be valid JSON'],
    ]) {
      const res = await setSeen(user, value);
      const body = await res.json();
      check(`value ${value} -> 400`, res.status() === 400 && body.error === error, `${res.status()} ${body.error}`);
    }
    const unknown = await user.request.post(`${BASE}/api/user/options`, {
      data: { key: `user${IDS.admin}.${KEY}`, value: '"2.19"' },
    });
    check('a key that names another user -> 400 unknown user option key',
      unknown.status() === 400 && (await unknown.json()).error === 'unknown user option key');
    check('the value of user1 is unchanged', stored(IDS.user1) === before, stored(IDS.user1));
    check('the value of admin is unchanged', stored(IDS.admin) === adminBefore, stored(IDS.admin));
    const anonymous = await browser.newContext();
    const res = await anonymous.request.post(`${BASE}/api/user/options`, { data: { key: KEY, value: '"2.21"' } });
    check('without a session -> 401', res.status() === 401, String(res.status()));
  },

  async 'delete-user'(browser) {
    const fresh = JSON.parse(fs.readFileSync(path.join(DIR, 'fresh-user.json'), 'utf8'));
    const admin = await session(browser, 'admin', 'admin123');
    check('the user has a stored value', stored(fresh.id) === '"2.21"', stored(fresh.id));
    const res = await admin.request.delete(`${BASE}/api/users/${fresh.id}`);
    check('the user is deleted', res.status() === 204, String(res.status()));
    check('their value is gone', stored(fresh.id) === '');
  },

  async fresh(browser) {
    check('the administrator made by "user add" has the release stored', stored(IDS.admin) === '"2.21"', stored(IDS.admin));
    const admin = await session(browser, 'admin', 'admin123');
    check('the dialog does not open on the first sign-in', await absent(await open(admin)));
    check('the stored value is unchanged', stored(IDS.admin) === '"2.21"', stored(IDS.admin));
  },

  async 'mode-off'(browser) {
    const user = await session(browser, 'user1', 'user1pass1');
    const info = await (await user.request.get(`${BASE}/api/info`)).json();
    check('GET /api/info gives the mode', info.whats_new_mode === 'off', info.whats_new_mode);
    await setSeen(user, '"2.20"');
    const page = await open(user);
    check('the dialog does not open on its own', await absent(page));
    check('nothing is stored', stored(IDS.user1) === '"2.20"', stored(IDS.user1));
    await openUserMenu(page);
    await page.locator('[data-testid="sidebar-userMenu-version"]').click();
    check('it opens by hand', await shown(page));
    check('with every feature', (await featureIds(page)).length === 5);
    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
    await page.waitForTimeout(500);
    check('closing it stores the release', stored(IDS.user1) === '"2.21"', stored(IDS.user1));
  },

  async 'mode-current-plan'(browser) {
    const user = await session(browser, 'user1', 'user1pass1');
    const info = await (await user.request.get(`${BASE}/api/info`)).json();
    check('GET /api/info gives the mode', info.whats_new_mode === 'current_plan', info.whats_new_mode);
    await setSeen(user, '"2.20"');
    const page = await open(user);
    check('the dialog opens on its own', await shown(page));
    const ids = await walk(page);
    check('only the features of every build are listed',
      JSON.stringify(ids) === JSON.stringify(['ai-agents', 'managed-inventory', 'built-in-help']),
      ids.join(' '));
    check('no badge, no Upgrade, no contact text',
      (await page.locator('[data-testid^="whatsNew-badge-"], [data-testid^="whatsNew-upgrade-"], [data-testid^="whatsNew-contactAdmin-"]').count()) === 0);
    await page.locator('[data-testid="whatsNew-close"]').last().click();
    await closed(page);
    await page.waitForTimeout(500);
    check('closing it stores the release', stored(IDS.user1) === '"2.21"', stored(IDS.user1));
  },

  async pro(browser) {
    // No license on the stand: plan_tier is ''. The Pro and Enterprise plans are simulated by
    // replacing plan_tier in the answer of GET /api/info in the browser.
    const withTier = async (login, password, tier) => {
      const ctx = await session(browser, login, password);
      // Seen already: the dialog is opened by hand below and must not be in the way of the menu.
      await setSeen(ctx, '"2.21"');
      if (tier != null) {
        await ctx.route('**/api/info', async (route) => {
          const res = await route.fetch();
          await route.fulfill({ response: res, json: { ...(await res.json()), plan_tier: tier } });
        });
      }
      const page = await open(ctx);
      await openUserMenu(page);
      if (login === 'admin') {
        await page.locator('[data-testid="sidebar-userMenu-systemInfo"]').click();
        await page.locator('[data-testid="systemInfo-whatsNew"]').click();
      } else {
        await page.locator('[data-testid="sidebar-userMenu-version"]').click();
      }
      await shown(page);
      // Every slide is on the page, so a control is counted wherever it is; Hosts is shown.
      await walk(page);
      await slide(page, 'hosts');
      return page;
    };
    const count = (page, id) => page.locator(`[data-testid="${id}"]`).count();

    let page = await withTier('admin', 'admin123', null);
    const info = await page.evaluate(() => fetch('api/info').then((r) => r.json()));
    check('Pro build without a license: plan_tier is empty', info.plan_tier === '', JSON.stringify(info.plan_tier));
    const upgrade = page.locator('[data-testid="whatsNew-upgrade-hosts"]').last();
    check('admin, no license: Upgrade is a button', (await upgrade.evaluate((el) => el.tagName)) === 'BUTTON');
    const label = (await upgrade.innerText()).trim();
    check('the button names the edition', label.toLowerCase() === 'upgrade to pro', label);
    await upgrade.click();
    const subscription = page.locator('[data-testid="appSubscriptionDialog"]').last();
    await subscription.waitFor({ state: 'visible', timeout: 5000 });
    check('it opens the subscription dialog', await subscription.isVisible());
    check('the dialog of new features stays open underneath', await page.locator(DIALOG).last().isVisible());
    const onTop = await page.evaluate(() => {
      const z = (sel) => {
        const el = [...document.querySelectorAll(sel)].pop();
        const overlay = el && el.closest('.v-overlay');
        return overlay ? Number(getComputedStyle(overlay).zIndex) : null;
      };
      return { subscription: z('[data-testid="appSubscriptionDialog"]'), whatsNew: z('[data-testid="whatsNewDialog"]') };
    });
    check('the subscription dialog is above it', onTop.subscription > onTop.whatsNew, JSON.stringify(onTop));
    fs.mkdirSync(SHOTS, { recursive: true });
    await page.screenshot({ path: path.join(SHOTS, 'pro-subscription-over-whats-new.png') });
    await page.keyboard.press('Escape');
    await subscription.waitFor({ state: 'hidden', timeout: 5000 });
    check('Esc closes the subscription dialog only', await page.locator(DIALOG).last().isVisible());
    await page.keyboard.press('Escape');
    await closed(page);
    check('a second Esc closes the dialog of new features', true);

    page = await withTier('user1', 'user1pass1', null);
    check('user, no license: contact text, no Upgrade',
      (await count(page, 'whatsNew-contactAdmin-hosts')) === 1 && (await count(page, 'whatsNew-upgrade-hosts')) === 0);

    page = await withTier('admin', 'admin123', 'pro');
    check('admin, Pro plan (simulated): badges stay, no Upgrade next to Pro features',
      (await count(page, 'whatsNew-badge-hosts')) === 1 && (await count(page, 'whatsNew-upgrade-hosts')) === 0
      && (await count(page, 'whatsNew-upgrade-workflow-schedules')) === 0);
    await page.screenshot({ path: path.join(SHOTS, 'pro-plan-pro.png') });

    page = await withTier('admin', 'admin123', 'enterprise');
    check('admin, Enterprise plan (simulated): no Upgrade anywhere',
      (await page.locator('[data-testid^="whatsNew-upgrade-"], [data-testid^="whatsNew-contactAdmin-"]').count()) === 0
      && (await count(page, 'whatsNew-badge-hosts')) === 1);
  },

  async shots(browser) {
    fs.mkdirSync(SHOTS, { recursive: true });
    const shoot = async (name, login, password, options, prepare, feature) => {
      const ctx = await session(browser, login, password, options);
      if (prepare) await prepare(ctx);
      await setSeen(ctx, '"2.20"');
      const page = await open(ctx);
      const ok = await shown(page);
      if (feature) await slide(page, feature);
      await page.waitForTimeout(600);
      await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
      const overflow = await page.evaluate(() => {
        const card = [...document.querySelectorAll('[data-testid="whatsNewDialog"]')].pop();
        const box = card.getBoundingClientRect();
        return {
          left: box.left, right: box.right, top: box.top, bottom: box.bottom,
          viewport: window.innerWidth, height: window.innerHeight, scrollX: card.scrollWidth > card.clientWidth + 1,
        };
      });
      check(`${name}: the dialog fits the window`, ok && overflow.left >= 0 && overflow.right <= overflow.viewport
        && overflow.top >= 0 && overflow.bottom <= overflow.height && !overflow.scrollX,
        JSON.stringify(overflow));
      await page.locator('[data-testid="whatsNew-close"]').last().click();
      await ctx.close();
    };
    await shoot('admin-desktop', 'admin', 'admin123', {});
    await shoot('admin-desktop-pro-slide', 'admin', 'admin123', {}, null, 'hosts');
    await shoot('user-desktop', 'user1', 'user1pass1', {}, null, 'hosts');
    await shoot('admin-laptop', 'admin', 'admin123', { viewport: { width: 1366, height: 660 } });
    await shoot('admin-320', 'admin', 'admin123', { viewport: { width: 320, height: 640 } });
    await shoot('admin-dark', 'admin', 'admin123', {}, (ctx) => ctx.addInitScript(() => localStorage.setItem('darkMode', '1')));
    await shoot('user-ru', 'user1', 'user1pass1', {}, (ctx) => ctx.addInitScript(() => localStorage.setItem('lang', 'ru')));
    await shoot('admin-de-320', 'admin', 'admin123', { viewport: { width: 320, height: 640 } },
      (ctx) => ctx.addInitScript(() => localStorage.setItem('lang', 'de')));
  },
};

(async () => {
  const phase = phases[process.argv[2]];
  if (!phase) {
    console.error(`usage: check.cjs {${Object.keys(phases).join('|')}}`);
    process.exit(2);
  }
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    await phase(browser);
  } catch (err) {
    check(`phase ${process.argv[2]} ran to the end`, false, err.message.split("\n").slice(0, 6).join(" // "));
  } finally {
    await browser.close();
  }
  const failed = results.filter((ok) => !ok).length;
  console.log(`${results.length - failed} passed, ${failed} failed`);
  process.exit(failed ? 1 : 0);
})();
