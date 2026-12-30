// The screenshot of the documentation page about the dialog: the whole page with the dialog open,
// 1440x960 at device pixel ratio 2, as the docs conventions ask.
// usage: NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/shoot-docs.cjs [out.png]
const path = require('node:path');
const { chromium } = require('playwright');

const ROOT = path.resolve(__dirname, '../../..');
const DIR = process.env.WHATS_NEW_STAND_DIR || path.join(ROOT, 'AGENTS/tmp/whats-new-stand');
const BASE = `http://127.0.0.1:${process.env.WHATS_NEW_STAND_PORT || 3105}`;
const OUT = process.argv[2] || path.join(DIR, 'shots', 'docs-whats-new-dialog.png');

(async () => {
  const browser = await chromium.launch({ channel: 'chrome' });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 960 }, deviceScaleFactor: 2 });
  await ctx.request.post(`${BASE}/api/auth/login`, { data: { auth: 'admin', password: 'admin123' } });
  // Not seen yet, so the dialog opens on its own, as it does after an upgrade.
  await ctx.request.post(`${BASE}/api/user/options`, {
    data: { key: 'whatsNew.seenVersion', value: '"2.20"' },
  });
  const page = await ctx.newPage();
  await page.goto(`${BASE}/project/1/history`);
  await page.locator('[data-testid="whatsNewDialog"][data-state="ready"]').last().waitFor({ state: 'visible' });
  await page.waitForTimeout(800);
  await page.screenshot({ path: OUT });
  await page.locator('[data-testid="whatsNew-close"]').last().click();
  await browser.close();
  console.log(OUT);
})();
