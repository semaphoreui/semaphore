import './setup';
import { expect } from 'chai';
import UserForm from '@/components/UserForm.vue';

describe('UserForm.vue', () => {
  const { itemId, tab } = UserForm.watch;
  const { canChangePro } = UserForm.computed;

  describe('Pro user checkbox', () => {
    const cases = [
      {
        name: 'is enabled for an admin under an active subscription',
        form: { isAdmin: true, hasActiveSubscription: true, item: { pro: false } },
        expected: true,
      },
      {
        name: 'is disabled without a subscription',
        form: { isAdmin: true, hasActiveSubscription: false, item: { pro: false } },
        expected: false,
      },
      {
        name: 'lets the flag be taken away without a subscription',
        form: { isAdmin: true, hasActiveSubscription: false, item: { pro: true } },
        expected: true,
      },
      {
        name: 'is disabled for a non-admin under an active subscription',
        form: { isAdmin: false, hasActiveSubscription: true, item: { pro: true } },
        expected: false,
      },
      {
        name: 'is disabled while the user is not loaded yet',
        form: { isAdmin: true, hasActiveSubscription: false, item: null },
        expected: false,
      },
    ];

    cases.forEach(({ name, form, expected }) => {
      it(name, () => {
        expect(canChangePro.call(form)).to.equal(expected);
      });
    });
  });

  it('loads the created user and opens the roles tab', async () => {
    const form = {
      canManageGlobalRoles: true, tab: 'settings', loaded: 0, async loadData() { this.loaded += 1; },
    };
    await itemId.call(form, 12, 'new');
    expect(form.loaded).to.equal(1);
    expect(form.tab).to.equal('global-roles');
  });

  it('stays on the settings when roles cannot be assigned', async () => {
    const form = {
      canManageGlobalRoles: false, tab: 'settings', loaded: 0, async loadData() { this.loaded += 1; },
    };
    await itemId.call(form, 12, 'new');
    expect(form.loaded).to.equal(1);
    expect(form.tab).to.equal('settings');
  });

  it('ignores other id changes', async () => {
    const form = {
      canManageGlobalRoles: true, tab: 'settings', loaded: 0, async loadData() { this.loaded += 1; },
    };
    await itemId.call(form, 13, 12);
    await itemId.call(form, 'new', 13);
    expect(form.loaded).to.equal(0);
  });

  it('shows the dialog buttons on the settings tab only', () => {
    const emitted = [];
    const form = { $emit: (name) => emitted.push(name) };
    tab.call(form, 'settings');
    tab.call(form, 'global-roles');
    expect(emitted).to.deep.equal(['show-action-buttons', 'hide-action-buttons']);
  });
});
