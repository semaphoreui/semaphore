// The screenshots the "What's new" dialog shows, one per feature of a release: 1024x576 at
// device pixel ratio 2, written as PNG files named by the id of the feature.
// usage: NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/shoot-features.cjs [feature...]
//
// Needs the stand up on a Pro build (stand.sh build --pro, stand.sh start <version>-pro) and
// seeded (seed.sh). It adds what the pictures show: a managed inventory and a workflow.
//
// The stand has no license. For the two Pro features the browser is given the feature flags of
// GET /api/info as a license would set them, and for the Hosts page the list a licensed server
// would return (HOSTS below). Everything else on the pictures is the real stand.
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');

const ROOT = path.resolve(__dirname, '../../..');
const DIR = process.env.WHATS_NEW_STAND_DIR || path.join(ROOT, 'AGENTS/tmp/whats-new-stand');
const BASE = `http://127.0.0.1:${process.env.WHATS_NEW_STAND_PORT || 3105}`;
const OUT = path.join(DIR, 'shots', 'features');
const IDS = JSON.parse(fs.readFileSync(path.join(DIR, 'ids.json'), 'utf8'));
const P = IDS.project;
const READY = '[data-testid="app-page"][data-state="ready"]';

const INVENTORY = 'Production';
const GROUPS = [
  { name: 'web', description: 'Web servers', variables: 'http_port: 8080\nnginx_workers: 4' },
  { name: 'db', description: 'PostgreSQL cluster', variables: 'postgres_version: 16' },
  { name: 'monitoring', description: 'Prometheus and Grafana', variables: '' },
];
const HOSTS = [
  ['web1', 'Frontend, zone A', ['web'], true, 'ansible_host: 10.0.1.11'],
  ['web2', 'Frontend, zone B', ['web'], true, 'ansible_host: 10.0.1.12'],
  ['web3', 'Being replaced', ['web'], false, 'ansible_host: 10.0.1.13'],
  ['db1', 'Primary', ['db'], true, 'ansible_host: 10.0.2.21\npostgres_role: primary'],
  ['db2', 'Replica', ['db'], true, 'ansible_host: 10.0.2.22\npostgres_role: replica'],
  ['grafana', 'Dashboards', ['monitoring'], true, 'ansible_host: 10.0.3.31'],
];
const WORKFLOW = 'Nightly deploy';

const ago = (hours) => new Date(Date.now() - hours * 3600 * 1000).toISOString();
// What GET /api/project/<id>/hosts of a licensed server returns for the Hosts page.
const hostRow = (id, name, status, task, template, hours, inventory, runs) => ({
  id,
  name,
  display_name: name,
  last_status: status,
  counted: true,
  decommissioned: false,
  last_task_id: task,
  last_template: { id: 1, name: template },
  runs,
  first_seen: ago(24 * 40 + id),
  last_seen: ago(hours),
  templates: [{ id: 1, name: template }],
  inventories: [{ id: 1, name: inventory }],
  projects: [],
});
const HOST_ROWS = [
  hostRow(1, 'web1', 'ok', 214, 'Deploy site', 1, INVENTORY, 48),
  hostRow(2, 'web2', 'ok', 214, 'Deploy site', 1, INVENTORY, 48),
  hostRow(3, 'web3', 'failed', 214, 'Deploy site', 1, INVENTORY, 31),
  hostRow(4, 'db1', 'ok', 209, 'Backup database', 7, INVENTORY, 112),
  hostRow(5, 'db2', 'unreachable', 209, 'Backup database', 7, INVENTORY, 109),
  hostRow(6, 'grafana', 'ok', 187, 'Update packages', 52, INVENTORY, 9),
  hostRow(7, 'build1', 'ok', 96, 'Update packages', 24 * 34, 'Staging', 3),
];

async function api(ctx, method, url, data) {
  const res = await ctx.request.fetch(`${BASE}/api${url}`, { method, data });
  if (res.status() >= 300) throw new Error(`${method} ${url}: ${res.status()} ${await res.text()}`);
  return res.status() === 204 ? null : res.json();
}

// Adds the managed inventory and the workflow the pictures show; skips what is there already.
async function seed(ctx) {
  const key = (await api(ctx, 'GET', `/project/${P}/keys`))[0].id;
  const inventories = await api(ctx, 'GET', `/project/${P}/inventory`);
  const inventory = inventories.find((i) => i.name === INVENTORY) || await api(ctx, 'POST', `/project/${P}/inventory`, {
    project_id: P, name: INVENTORY, type: 'managed', ssh_key_id: key, inventory: '',
  });
  const root = `/project/${P}/inventory/${inventory.id}`;
  const groups = await api(ctx, 'GET', `${root}/groups`);
  for (const group of GROUPS) {
    if (!groups.some((g) => g.name === group.name)) groups.push(await api(ctx, 'POST', `${root}/groups`, group));
  }
  const hosts = await api(ctx, 'GET', `${root}/hosts`);
  for (const [name, description, of, enabled, variables] of HOSTS) {
    if (!hosts.some((h) => h.name === name)) {
      await api(ctx, 'POST', `${root}/hosts`, {
        name, description, enabled, variables, add_groups: of.map((g) => groups.find((x) => x.name === g).id),
      });
    }
  }
  const workflows = await api(ctx, 'GET', `/project/${P}/workflows`);
  if (!workflows.some((w) => w.name === WORKFLOW)) {
    await api(ctx, 'POST', `/project/${P}/workflows`, {
      project_id: P, name: WORKFLOW, nodes: [{ template_id: IDS.template, kind: 'task' }], links: [],
    });
  }
  return { inventory: inventory.id };
}

// Makes the browser see the feature flags a license would set.
async function licensed(page) {
  await page.route('**/api/info', async (route) => {
    const res = await route.fetch();
    const info = await res.json();
    info.features = { ...info.features, hosts: true, workflow_schedules_management: true };
    await route.fulfill({ response: res, json: info });
  });
}

const pick = async (page, testid, text) => {
  await page.locator(`[data-testid="${testid}"]`).click();
  await page.locator('.v-overlay--active .v-list-item', { hasText: text }).last().click();
};
const type = (page, testid, text) => page.locator(`[data-testid="${testid}"] input, [data-testid="${testid}"] textarea`).first().fill(text);

// A page is shot without the navigation: the window is wider by the sidebar, which is cut off.
// Every other feature is a dialog.
const SIDEBAR = 260;
const PAGES = ['managed-inventory', 'hosts'];
const WIDTH = 1024;
// The colour the dialog puts around a picture (.WhatsNewSlide__shot).
const BACKDROP = '#eceff1';
const HEIGHT = 576;

const SHOTS = {
  async 'ai-agents'(page) {
    await page.goto(`${BASE}/project/${P}/templates`);
    await page.waitForSelector(READY);
    await page.locator('[data-testid="templates-new"]').click();
    await page.locator('[data-testid="templates-new-claude"]').click();
    await page.waitForSelector('[data-testid="templateForm-form"]');
    await type(page, 'templateForm-name', 'Fix failing tests');
    await pick(page, 'templateForm-repositoryId', 'local');
    await type(page, 'templateForm-agentPrompt',
      'Run the test suite. For every failing test, find the cause and fix it.\nOpen a pull request with the fix and a short summary of what was wrong.');
    await page.locator('[data-testid="editDialog-title"]').click();
  },

  async 'managed-inventory'(page, seeded) {
    await page.goto(`${BASE}/project/${P}/inventory/${seeded.inventory}/hosts`);
    await page.waitForSelector(READY);
  },

  async 'built-in-help'(page) {
    await page.goto(`${BASE}/project/${P}/keys`);
    await page.waitForSelector(READY);
    await page.locator('[data-testid="keystore-new"]').click();
    await page.locator('[data-testid="editDialog-docs"]').last().click();
    await page.waitForSelector('[data-testid="editDialog-docsPanel"]');
  },

  async hosts(page) {
    await licensed(page);
    await page.route(`**/api/project/${P}/hosts?*`, (route) => route.fulfill({
      json: HOST_ROWS,
      headers: { 'x-total-count': String(HOST_ROWS.length), 'access-control-expose-headers': 'x-total-count' },
    }));
    await page.goto(`${BASE}/project/${P}/hosts`);
    await page.waitForSelector(READY);
    await page.waitForSelector('[data-testid="hosts-name"]');
  },

  async 'workflow-schedules'(page) {
    await licensed(page);
    await page.goto(`${BASE}/project/${P}/schedule`);
    await page.waitForSelector(READY);
    await page.locator('[data-testid="schedule-new"]').click();
    await page.locator('[data-testid="schedule-new-cron"]').click();
    await page.waitForSelector('[data-testid="scheduleForm-target-workflow"]');
    await page.locator('[data-testid="scheduleForm-timezoneInfo"] button').click();
    await type(page, 'scheduleForm-name', 'Every night at 02:00');
    await page.locator('[data-testid="scheduleForm-target-workflow"]').click();
    await pick(page, 'scheduleForm-workflowId', WORKFLOW);
    await type(page, 'scheduleForm-cronFormat', '0 2 * * *');
    await page.locator('[data-testid="editDialog-title"]').last().click();
  },
};

(async () => {
  const wanted = process.argv.slice(2);
  const names = wanted.length ? wanted : Object.keys(SHOTS);
  fs.mkdirSync(OUT, { recursive: true });
  const browser = await chromium.launch({ channel: 'chrome' });
  const ctx = await browser.newContext({ viewport: { width: WIDTH, height: HEIGHT }, deviceScaleFactor: 2 });
  const login = await ctx.request.post(`${BASE}/api/auth/login`, { data: { auth: 'admin', password: 'admin123' } });
  if (login.status() !== 204) throw new Error(`login: ${login.status()}`);
  // The dialog itself must not open over the pages.
  const info = await api(ctx, 'GET', '/info');
  await api(ctx, 'POST', '/user/options', { key: 'whatsNew.seenVersion', value: JSON.stringify(info.release) });
  const seeded = await seed(ctx);
  let failed = 0;
  for (const name of names) {
    const page = await ctx.newPage();
    const wide = PAGES.includes(name);
    await page.setViewportSize({ width: WIDTH + (wide ? SIDEBAR : 0), height: HEIGHT });
    try {
      await SHOTS[name](page, seeded);
      // A dialog is shown on a plain background: the dimmed page behind it says nothing.
      if (!wide) await page.addStyleTag({ content: `.v-overlay__scrim { opacity: 1 !important; background: ${BACKDROP} !important; }` });
      await page.waitForTimeout(800);
      const file = path.join(OUT, `${name}.png`);
      await page.screenshot({
        path: file,
        clip: {
          x: wide ? SIDEBAR : 0, y: 0, width: WIDTH, height: HEIGHT,
        },
      });
      console.log(file);
    } catch (err) {
      failed += 1;
      console.log(`FAIL ${name}: ${err.message.split('\n')[0]}`);
      await page.screenshot({ path: path.join(OUT, `${name}-failed.png`) }).catch(() => {});
    }
    await page.close();
  }
  await browser.close();
  process.exit(failed ? 1 : 0);
})();
