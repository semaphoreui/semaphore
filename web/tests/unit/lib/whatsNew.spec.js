import { expect } from 'chai';
import {
  compareRelease,
  isLocked,
  isNeutralRoute,
  parseRelease,
  parseSeenRelease,
  pickRelease,
  shownReleases,
  tierRank,
  upgradeAction,
  visibleItems,
  UPGRADE_ACTIONS,
} from '@/lib/whatsNew';

const community = { id: 'community' };
const pro = { id: 'pro', edition: 'pro', feature: 'hosts' };
const enterprise = { id: 'enterprise', edition: 'enterprise', feature: 'high_availability' };

const r220 = { version: '2.20', items: [community] };
const r221 = { version: '2.21', items: [community, pro] };
const r222 = { version: '2.22', items: [community, pro, enterprise] };
const all = [r221, r222, r220];

describe('lib/whatsNew', () => {
  describe('parseRelease', () => {
    it('reads major and minor as numbers', () => {
      expect(parseRelease('2.21')).to.deep.equal([2, 21]);
      expect(parseRelease('10.0')).to.deep.equal([10, 0]);
    });

    ['', '2', '2.21.3', 'v2.21', '2.x', ' 2.21', 'undefined', null, undefined, 2.21, {}]
      .forEach((value) => {
        it(`refuses ${JSON.stringify(value)}`, () => {
          expect(parseRelease(value)).to.equal(null);
        });
      });
  });

  describe('compareRelease', () => {
    it('compares by number, not as text or as a fraction', () => {
      expect(compareRelease('2.9', '2.10')).to.be.below(0);
      expect(compareRelease('2.10', '2.9')).to.be.above(0);
      expect(compareRelease('2.21', '2.21')).to.equal(0);
      expect(compareRelease('3.0', '2.99')).to.be.above(0);
    });

    it('puts a value that is not a release below any release', () => {
      expect(compareRelease('', '0.0')).to.be.below(0);
      expect(compareRelease('2.21', '')).to.be.above(0);
      expect(compareRelease(undefined, null)).to.equal(0);
    });
  });

  describe('parseSeenRelease', () => {
    it('reads the option as the server stores it', () => {
      expect(parseSeenRelease('"2.21"')).to.equal('2.21');
    });

    [undefined, null, '', '2.21', '"abc"', '"2.21.1"', '{"v":"2.21"}', '["2.21"]', 'null', '"']
      .forEach((value) => {
        it(`treats ${JSON.stringify(value)} as nothing seen`, () => {
          expect(parseSeenRelease(value)).to.equal('');
        });
      });
  });

  describe('isLocked', () => {
    [
      // edition of the feature, tier of the license, locked
      [undefined, '', false],
      [undefined, 'pro', false],
      [undefined, 'enterprise', false],
      ['pro', '', true],
      ['pro', 'pro', false],
      ['pro', 'enterprise', false],
      ['enterprise', '', true],
      ['enterprise', 'pro', true],
      ['enterprise', 'enterprise', false],
    ].forEach(([edition, tier, locked]) => {
      it(`a ${edition || 'community'} feature with ${tier || 'no'} license is ${locked ? 'locked' : 'open'}`, () => {
        expect(isLocked(edition, tier)).to.equal(locked);
      });
    });

    it('treats an unknown tier as no license', () => {
      expect(tierRank('gold')).to.equal(0);
      expect(isLocked('pro', 'gold')).to.equal(true);
      expect(isLocked('pro', undefined)).to.equal(true);
    });
  });

  describe('visibleItems', () => {
    it('lists every feature in the all mode', () => {
      expect(visibleItems(r222, '', 'all')).to.deep.equal([community, pro, enterprise]);
    });

    it('lists every feature in the off mode: it only stops the dialog opening on its own', () => {
      expect(visibleItems(r222, '', 'off')).to.deep.equal([community, pro, enterprise]);
    });

    it('leaves out what the license does not include in the current_plan mode', () => {
      expect(visibleItems(r222, '', 'current_plan')).to.deep.equal([community]);
      expect(visibleItems(r222, 'pro', 'current_plan')).to.deep.equal([community, pro]);
      expect(visibleItems(r222, 'enterprise', 'current_plan'))
        .to.deep.equal([community, pro, enterprise]);
    });

    it('lists a feature the server has switched on in the current_plan mode', () => {
      expect(visibleItems(r222, '', 'current_plan', { hosts: true }))
        .to.deep.equal([community, pro]);
    });

    it('survives a missing release', () => {
      expect(visibleItems(null, '', 'all')).to.deep.equal([]);
    });
  });

  describe('shownReleases', () => {
    it('sorts the newest first and leaves out releases newer than the server', () => {
      expect(shownReleases(all, '2.21', '', 'all').map((r) => r.version))
        .to.deep.equal(['2.21', '2.20']);
    });

    it('lists every release of a development build, which has no release', () => {
      expect(shownReleases(all, '', '', 'all').map((r) => r.version))
        .to.deep.equal(['2.22', '2.21', '2.20']);
    });

    it('leaves out a release with nothing to list', () => {
      const paidOnly = { version: '2.23', items: [pro, enterprise] };
      expect(shownReleases([paidOnly, r220], '2.23', '', 'current_plan').map((r) => r.version))
        .to.deep.equal(['2.20']);
      expect(shownReleases([paidOnly, r220], '2.23', '', 'all').map((r) => r.version))
        .to.deep.equal(['2.23', '2.20']);
    });
  });

  describe('pickRelease', () => {
    const pick = (current, seen, tier = '', mode = 'all') => {
      const release = pickRelease(all, current, seen, tier, mode);
      return release && release.version;
    };

    it('picks nothing after a patch: the release is the one already seen', () => {
      // 2.21.3 -> 2.21.7: `release` is 2.21 before and after
      expect(pick('2.21', '2.21')).to.equal(null);
    });

    it('picks the next minor release', () => {
      expect(pick('2.22', '2.21')).to.equal('2.22');
    });

    it('picks the newest release when several were skipped', () => {
      expect(pick('2.22', '2.19')).to.equal('2.22');
    });

    it('picks the newest release for a user who has seen nothing', () => {
      expect(pick('2.21', '')).to.equal('2.21');
    });

    it('picks nothing after a downgrade', () => {
      expect(pick('2.21', '2.22')).to.equal(null);
    });

    it('never picks a release newer than the server', () => {
      expect(pick('2.20', '')).to.equal('2.20');
      expect(pick('2.19', '')).to.equal(null);
    });

    it('picks nothing for a development build', () => {
      expect(pick('', '')).to.equal(null);
      expect(pick(undefined, '2.20')).to.equal(null);
    });

    it('picks an older unseen release when the release of the server has no entry', () => {
      // 2.23 has nothing to announce; 2.22 was never seen
      expect(pick('2.23', '2.21')).to.equal('2.22');
      expect(pick('2.23', '2.22')).to.equal(null);
    });

    it('skips a release whose features are all hidden by the current_plan mode', () => {
      const paidOnly = { version: '2.23', items: [pro] };
      const list = [...all, paidOnly];
      expect(pickRelease(list, '2.23', '2.22', '', 'current_plan')).to.equal(null);
      expect(pickRelease(list, '2.23', '2.22', 'pro', 'current_plan').version).to.equal('2.23');
      expect(pickRelease(list, '2.23', '2.22', '', 'all').version).to.equal('2.23');
    });

    it('survives an empty list', () => {
      expect(pickRelease([], '2.21', '', '', 'all')).to.equal(null);
      expect(pickRelease(undefined, '2.21', '', '', 'all')).to.equal(null);
    });
  });

  describe('isNeutralRoute', () => {
    it('allows a page of a project', () => {
      expect(isNeutralRoute({ path: '/project/1/history', query: {} })).to.equal(true);
      expect(isNeutralRoute({ path: '/project/1/templates', query: { v: '2' } })).to.equal(true);
    });

    it('refuses the sign-in pages', () => {
      expect(isNeutralRoute({ path: '/auth/login', query: {} })).to.equal(false);
      expect(isNeutralRoute({ path: '/auth/logout', query: {} })).to.equal(false);
    });

    it('refuses a task or a workflow run opened by a link', () => {
      expect(isNeutralRoute({ path: '/project/1/history', query: { t: '12' } })).to.equal(false);
      expect(isNeutralRoute({ path: '/project/1/workflows', query: { w: '3/7' } }))
        .to.equal(false);
    });

    it('refuses a link that opens the new project dialog', () => {
      expect(isNeutralRoute({ path: '/project/1/history', query: { new_project: '' } }))
        .to.equal(false);
    });

    it('refuses a route that is not known yet', () => {
      expect(isNeutralRoute(null)).to.equal(false);
      expect(isNeutralRoute({})).to.equal(false);
    });
  });

  describe('upgradeAction', () => {
    const { none, dialog, contact } = UPGRADE_ACTIONS;

    [
      // license, manages the license, Pro feature, Enterprise feature
      ['', true, dialog, dialog],
      ['', false, contact, contact],
      ['pro', true, none, dialog],
      ['pro', false, none, contact],
      ['enterprise', true, none, none],
      ['enterprise', false, none, none],
    ].forEach(([tier, canUpgrade, forPro, forEnterprise]) => {
      const name = `${tier || 'no'} license, ${canUpgrade ? 'administrator' : 'user'}`;

      it(`${name}: Pro feature -> ${forPro}, Enterprise feature -> ${forEnterprise}`, () => {
        expect(upgradeAction({ edition: 'pro', tier, canUpgrade })).to.equal(forPro);
        expect(upgradeAction({ edition: 'enterprise', tier, canUpgrade }))
          .to.equal(forEnterprise);
        expect(upgradeAction({ tier, canUpgrade })).to.equal(none);
      });
    });

    it('offers nothing for a feature the server has switched on', () => {
      expect(upgradeAction({ edition: 'pro', enabled: true, canUpgrade: true })).to.equal(none);
    });

    it('has no action that leaves the application', () => {
      expect(Object.keys(UPGRADE_ACTIONS)).to.deep.equal(['none', 'dialog', 'contact']);
    });
  });
});
