import './setup';
import { expect } from 'chai';
import App from '@/App.vue';
import { releases } from '@/whats-new';
import { compareRelease, parseRelease } from '@/lib/whatsNew';
import mockAxios, { httpError } from './helpers/axiosMock';

// The newest release of the build, the one before it and the one after it. The release before
// has no entry of its own; it only stands for "what the user has seen".
const newest = [...releases()].sort((a, b) => compareRelease(b.version, a.version))[0].version;
const [major, minor] = parseRelease(newest);
const before = `${major}.${minor - 1}`;
const after = `${major}.${minor + 1}`;

// What App.vue gives the "What's new" methods: the user, the answer of GET /api/info, the
// route, the dialogs of the application and the state of the dialog itself.
function app(extra = {}) {
  const ctx = {
    user: { id: 1 },
    systemInfo: { release: newest, plan_tier: '', whats_new_mode: 'all' },
    $route: { path: '/project/1/history', query: {} },
    newProjectDialog: null,
    userDialog: null,
    subscriptionDialog: null,
    systemInfoDialog: null,
    restoreProjectDialog: null,
    restoreProjectResultDialog: null,
    taskLogDialog: null,
    workflowRunPanel: false,
    whatsNewDialog: false,
    whatsNewVersion: '',
    whatsNewSeen: before,
    whatsNewOffered: false,
    ...extra,
  };
  ['whatsNewReleases', 'whatsNewPending'].forEach((name) => {
    Object.defineProperty(ctx, name, { get: () => App.computed[name].call(ctx) });
  });
  ['isAppDialogOpen', 'offerWhatsNew', 'openWhatsNew', 'onWhatsNewToggle', 'markWhatsNewSeen']
    .forEach((name) => {
      ctx[name] = App.methods[name].bind(ctx);
    });
  return ctx;
}

describe('App.vue "What\'s new"', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond((config) => config.data);
  });

  afterEach(() => {
    http.restore();
  });

  describe('opening on its own', () => {
    it('opens for a user who has not seen the release of the server', () => {
      const ctx = app();

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(true);
      expect(ctx.whatsNewVersion).to.equal(newest);
      expect(ctx.whatsNewOffered).to.equal(true);
      expect(http.requests, 'opening writes nothing').to.have.length(0);
    });

    it('opens for a user who has no value at all: an account older than the feature', () => {
      const ctx = app({ whatsNewSeen: '' });

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(true);
    });

    it('stays closed after a patch: the release is the one already seen', () => {
      const ctx = app({ whatsNewSeen: newest });

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(false);
      expect(ctx.whatsNewOffered).to.equal(false);
    });

    it('stays closed after a downgrade', () => {
      const ctx = app({ whatsNewSeen: after });

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(false);
    });

    it('stays closed for a development build, which has no release', () => {
      const ctx = app({
        systemInfo: { release: '', plan_tier: '', whats_new_mode: 'all' },
        whatsNewSeen: '',
      });

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(false);
    });

    it('stays closed when the administrator turned it off', () => {
      const ctx = app({ systemInfo: { release: newest, plan_tier: '', whats_new_mode: 'off' } });

      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(false);
      expect(ctx.whatsNewOffered).to.equal(false);
    });

    it('stays closed before the user and the server information are loaded', () => {
      const noUser = app({ user: null });
      const noInfo = app({ systemInfo: null });

      noUser.offerWhatsNew();
      noInfo.offerWhatsNew();

      expect(noUser.whatsNewDialog).to.equal(false);
      expect(noInfo.whatsNewDialog).to.equal(false);
    });

    [
      ['a task opened by a link', { path: '/project/1/history', query: { t: '12' } }],
      ['a workflow run opened by a link', { path: '/project/1/workflows', query: { w: '3/7' } }],
      ['the sign-in page', { path: '/auth/login', query: {} }],
      ['a link to the new project dialog', { path: '/project/1', query: { new_project: '' } }],
    ].forEach(([name, route]) => {
      it(`waits on ${name}, and opens on the next page`, () => {
        const ctx = app({ $route: route });

        ctx.offerWhatsNew();
        expect(ctx.whatsNewDialog).to.equal(false);
        expect(ctx.whatsNewOffered, 'the offer is put off, not spent').to.equal(false);

        ctx.$route = { path: '/project/1/templates', query: {} };
        ctx.offerWhatsNew();
        expect(ctx.whatsNewDialog).to.equal(true);
      });
    });

    [
      'newProjectDialog', 'userDialog', 'subscriptionDialog', 'systemInfoDialog',
      'restoreProjectDialog', 'restoreProjectResultDialog', 'taskLogDialog', 'workflowRunPanel',
    ].forEach((dialog) => {
      it(`waits while ${dialog} is open`, () => {
        const ctx = app({ [dialog]: true });

        ctx.offerWhatsNew();
        expect(ctx.whatsNewDialog).to.equal(false);

        ctx[dialog] = false;
        ctx.offerWhatsNew();
        expect(ctx.whatsNewDialog).to.equal(true);
      });
    });

    it('opens once per page load, whatever happens to the stored value', async () => {
      const ctx = app();
      ctx.offerWhatsNew();
      ctx.whatsNewDialog = false;
      // the server refused to store the release, and the options were loaded again
      ctx.whatsNewSeen = before;

      ctx.$route = { path: '/project/1/templates', query: {} };
      ctx.offerWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(false);
    });
  });

  describe('closing', () => {
    it('stores the release as seen by the user', async () => {
      const ctx = app();
      ctx.offerWhatsNew();

      ctx.whatsNewDialog = false;
      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(1);
      expect(http.requests[0].method).to.equal('post');
      expect(http.requests[0].url).to.equal('/api/user/options');
      expect(http.requests[0].data).to.deep.equal({
        key: 'whatsNew.seenVersion',
        value: JSON.stringify(newest),
      });
      expect(ctx.whatsNewSeen).to.equal(newest);
      expect(ctx.whatsNewPending).to.equal(null);
    });

    it('writes nothing when the dialog opens', async () => {
      const ctx = app();

      await ctx.onWhatsNewToggle(true);

      expect(http.requests).to.have.length(0);
    });

    it('writes nothing for a release the user has already seen', async () => {
      const ctx = app({ whatsNewSeen: newest });
      ctx.openWhatsNew();
      expect(ctx.whatsNewDialog).to.equal(true);

      ctx.whatsNewDialog = false;
      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(0);
      expect(ctx.whatsNewSeen).to.equal(newest);
    });

    it('never lowers the stored release', async () => {
      const ctx = app({ whatsNewSeen: after });
      ctx.openWhatsNew();

      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(0);
      expect(ctx.whatsNewSeen).to.equal(after);
    });

    it('writes nothing for a development build', async () => {
      const ctx = app({
        systemInfo: { release: '', plan_tier: '', whats_new_mode: 'all' },
        whatsNewSeen: '',
      });
      ctx.openWhatsNew();
      expect(ctx.whatsNewDialog).to.equal(true);

      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(0);
    });

    it('stores the release when the dialog was opened by hand in the off mode', async () => {
      const ctx = app({ systemInfo: { release: newest, plan_tier: '', whats_new_mode: 'off' } });
      ctx.openWhatsNew();

      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(1);
      expect(http.requests[0].data.value).to.equal(JSON.stringify(newest));
    });

    it('stays quiet and closed when the server refuses to store the release', async () => {
      // a node of the previous version during a rolling upgrade does not know the key
      http.respond(() => { throw httpError(400, { error: 'unknown user option key' }); });
      const ctx = app();
      ctx.offerWhatsNew();

      ctx.whatsNewDialog = false;
      await ctx.onWhatsNewToggle(false);

      expect(http.requests).to.have.length(1);
      expect(ctx.whatsNewSeen, 'seen for the rest of this page').to.equal(newest);
      ctx.$route = { path: '/project/1/templates', query: {} };
      ctx.offerWhatsNew();
      expect(ctx.whatsNewDialog).to.equal(false);
    });
  });

  describe('opening by hand', () => {
    it('shows the newest release and does not spend the automatic offer', () => {
      const ctx = app({ whatsNewSeen: newest });

      ctx.openWhatsNew();

      expect(ctx.whatsNewDialog).to.equal(true);
      expect(ctx.whatsNewVersion).to.equal(newest);
      expect(ctx.whatsNewOffered).to.equal(false);
      expect(http.requests).to.have.length(0);
    });

    it('does nothing when the build has nothing to show', () => {
      // an older server than every entry of the build
      const ctx = app({ systemInfo: { release: '0.1', plan_tier: '', whats_new_mode: 'all' } });

      ctx.openWhatsNew();

      expect(ctx.whatsNewReleases).to.deep.equal([]);
      expect(ctx.whatsNewDialog).to.equal(false);
    });
  });
});
