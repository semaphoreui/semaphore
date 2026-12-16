import './setup';
import { expect } from 'chai';
import App from '@/App.vue';
import EventBus from '@/event-bus';
import { GLOBAL_PERMISSIONS } from '@/lib/constants';

// What App.vue gives the subscription dialog: the user and the state of the dialog.
function app(user) {
  const ctx = {
    user,
    subscriptionDialog: null,
    subscriptionDialog_feature: null,
    $t: (key) => key,
  };
  Object.defineProperty(ctx, 'canManageSubscription', {
    get: () => App.computed.canManageSubscription.call(ctx),
  });
  ctx.openSubscriptionDialog = App.methods.openSubscriptionDialog.bind(ctx);
  return ctx;
}

// The server opens /api/subscription only to an admin or a holder of the "manage the
// subscription" global permission, so the dialog, which reads it, opens only for them.
describe('App.vue subscription dialog', () => {
  let snackbars;
  const onSnackbar = (e) => snackbars.push(e);

  beforeEach(() => {
    snackbars = [];
    EventBus.$on('i-snackbar', onSnackbar);
  });

  afterEach(() => {
    EventBus.$off('i-snackbar', onSnackbar);
  });

  [
    ['an admin', { admin: true, global_permissions: 0 }],
    ['a holder of the permission', {
      admin: false, global_permissions: GLOBAL_PERMISSIONS.manageSubscription,
    }],
  ].forEach(([name, user]) => {
    it(`opens for ${name}`, () => {
      const ctx = app(user);

      ctx.openSubscriptionDialog('runners');

      expect(ctx.subscriptionDialog).to.equal(true);
      expect(ctx.subscriptionDialog_feature).to.equal('runners');
      expect(snackbars).to.deep.equal([]);
    });
  });

  [
    ['a user without global permissions', { admin: false, global_permissions: 0 }],
    ['a holder of every other global permission', {
      admin: false,
      global_permissions: GLOBAL_PERMISSIONS.manageUsers | GLOBAL_PERMISSIONS.manageRoles
        | GLOBAL_PERMISSIONS.manageSystem | GLOBAL_PERMISSIONS.readAudit,
    }],
  ].forEach(([name, user]) => {
    it(`stays closed for ${name}, who is sent to an admin`, () => {
      const ctx = app(user);

      ctx.openSubscriptionDialog('runners');

      expect(ctx.subscriptionDialog).to.equal(null);
      expect(ctx.subscriptionDialog_feature).to.equal(null);
      expect(snackbars).to.deep.equal([{ color: 'info', text: 'contact_admin_to_upgrade' }]);
    });
  });
});
