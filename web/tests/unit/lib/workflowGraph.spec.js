import { expect } from 'chai';
import {
  wouldCreateCycle, nextNodeId, formatDuration, formatDurationLong, escapeHtml,
  statusKind, isFinishedStatus, edgeConditionMet, edgeRunState,
} from '@/lib/workflowGraph';

const edge = (from, to) => ({ source_node_id: from, destination_node_id: to });

describe('lib/workflowGraph', () => {
  describe('wouldCreateCycle', () => {
    const chain = [edge(1, 2), edge(2, 3)];

    const tests = [
      {
        name: 'forward edge in a chain', edges: chain, source: 3, dest: 4, expected: false,
      },
      {
        name: 'back edge to the root', edges: chain, source: 3, dest: 1, expected: true,
      },
      {
        name: 'back edge to the parent', edges: chain, source: 2, dest: 1, expected: true,
      },
      {
        name: 'self loop', edges: chain, source: 2, dest: 2, expected: true,
      },
      {
        name: 'parallel branch', edges: chain, source: 1, dest: 3, expected: false,
      },
      {
        name: 'empty graph', edges: [], source: 1, dest: 2, expected: false,
      },
      {
        name: 'missing edges', edges: undefined, source: 1, dest: 2, expected: false,
      },
      {
        name: 'diamond join',
        edges: [edge(1, 2), edge(1, 3), edge(2, 4), edge(3, 4)],
        source: 4,
        dest: 1,
        expected: true,
      },
      {
        name: 'existing cycle elsewhere',
        edges: [edge(5, 6), edge(6, 5)],
        source: 1,
        dest: 2,
        expected: false,
      },
    ];

    tests.forEach(({
      name, edges, source, dest, expected,
    }) => {
      it(`${name} -> ${expected}`, () => {
        expect(wouldCreateCycle(edges, source, dest)).to.equal(expected);
      });
    });
  });

  describe('nextNodeId', () => {
    const tests = [
      { ids: [], expected: 1 },
      { ids: undefined, expected: 1 },
      { ids: [1, 2, 3], expected: 4 },
      { ids: [7, 2], expected: 8 },
      { ids: [0], expected: 1 },
      { ids: ['5', null, undefined], expected: 6 },
    ];
    tests.forEach(({ ids, expected }) => {
      it(`${JSON.stringify(ids)} -> ${expected}`, () => {
        expect(nextNodeId(ids)).to.equal(expected);
      });
    });
  });

  describe('formatDuration', () => {
    const tests = [
      { ms: 0, expected: '0s' },
      { ms: 1, expected: '1s' },
      { ms: 999, expected: '1s' },
      { ms: 1000, expected: '1s' },
      { ms: 59000, expected: '59s' },
      { ms: 60000, expected: '1m 0s' },
      { ms: 61500, expected: '1m 2s' },
      { ms: 3600000, expected: '60m 0s' },
    ];
    tests.forEach(({ ms, expected }) => {
      it(`${ms}ms -> ${expected}`, () => {
        expect(formatDuration(ms)).to.equal(expected);
      });
    });
  });

  describe('escapeHtml', () => {
    const tests = [
      { value: '<script>alert(1)</script>', expected: '&lt;script&gt;alert(1)&lt;/script&gt;' },
      { value: 'a & b', expected: 'a &amp; b' },
      { value: '&lt;', expected: '&amp;lt;' },
      { value: 'plain', expected: 'plain' },
      { value: null, expected: '' },
      { value: undefined, expected: '' },
      { value: 42, expected: '42' },
    ];
    tests.forEach(({ value, expected }) => {
      it(`${JSON.stringify(value)} -> ${expected}`, () => {
        expect(escapeHtml(value)).to.equal(expected);
      });
    });
  });

  describe('formatDurationLong', () => {
    const tests = [
      { ms: 0, expected: '0s' },
      { ms: 59000, expected: '59s' },
      { ms: 61500, expected: '1m 2s' },
      { ms: 3600000, expected: '1h 0m' },
      { ms: 5400000, expected: '1h 30m' },
      { ms: -5, expected: '0s' },
    ];
    tests.forEach(({ ms, expected }) => {
      it(`${ms}ms -> ${expected}`, () => {
        expect(formatDurationLong(ms)).to.equal(expected);
      });
    });
  });

  describe('statusKind', () => {
    const tests = [
      { status: 'success', expected: 'success' },
      { status: 'approved', kind: 'approval', expected: 'success' },
      { status: 'error', expected: 'error' },
      { status: 'stopped', expected: 'error' },
      { status: 'rejected', kind: 'approval', expected: 'error' },
      { status: 'confirmed', expected: 'waiting' },
      { status: 'rejected', expected: 'waiting' },
      { status: 'waiting_confirmation', expected: 'waiting' },
      { status: 'running', expected: 'running' },
      { status: 'starting', expected: 'running' },
      { status: 'waiting', expected: 'waiting' },
      { status: 'pending', expected: 'pending' },
      { status: 'waiting', kind: 'inventory_sync', expected: 'running' },
      { status: 'success', kind: 'inventory_sync', expected: 'success' },
      { status: 'failed', kind: 'inventory_sync', expected: 'error' },
      { status: 'stopped', kind: 'inventory_sync', expected: 'error' },
      { status: undefined, expected: null },
      { status: 'weird', expected: null },
    ];
    tests.forEach(({ status, kind, expected }) => {
      it(`${kind || 'task'} ${status} -> ${expected}`, () => {
        expect(statusKind(status, kind)).to.equal(expected);
      });
    });

    it('isFinishedStatus is true only for terminal states', () => {
      expect(isFinishedStatus('success')).to.equal(true);
      expect(isFinishedStatus('error')).to.equal(true);
      expect(isFinishedStatus('stopped')).to.equal(true);
      expect(isFinishedStatus('approved', 'approval')).to.equal(true);
      expect(isFinishedStatus('rejected', 'approval')).to.equal(true);
      expect(isFinishedStatus('confirmed')).to.equal(false);
      expect(isFinishedStatus('rejected')).to.equal(false);
      expect(isFinishedStatus('waiting_confirmation')).to.equal(false);
      expect(isFinishedStatus('running')).to.equal(false);
      expect(isFinishedStatus(null)).to.equal(false);
    });
  });

  describe('edgeConditionMet', () => {
    const tests = [
      { condition: 'on_success', status: 'success', expected: true },
      { condition: 'on_success', status: 'error', expected: false },
      { condition: 'on_failure', status: 'error', expected: true },
      { condition: 'on_failure', status: 'success', expected: false },
      { condition: 'always', status: 'success', expected: true },
      { condition: 'always', status: 'error', expected: true },
      { condition: 'always', status: 'running', expected: false },
    ];
    tests.forEach(({ condition, status, expected }) => {
      it(`${condition} after ${status} -> ${expected}`, () => {
        expect(edgeConditionMet(condition, status)).to.equal(expected);
      });
    });

    ['waiting_confirmation', 'confirmed', 'rejected'].forEach((status) => {
      ['on_success', 'on_failure', 'always'].forEach((condition) => {
        it(`does not take ${condition} after task ${status}`, () => {
          expect(edgeConditionMet(condition, status)).to.equal(false);
        });
      });
    });

    ['approved', 'rejected'].forEach((status) => {
      it(`evaluates conditions after approval ${status}`, () => {
        expect(edgeConditionMet('always', status, 'approval')).to.equal(true);
        expect(edgeConditionMet('on_success', status, 'approval')).to.equal(status === 'approved');
        expect(edgeConditionMet('on_failure', status, 'approval')).to.equal(status === 'rejected');
      });
    });
  });

  describe('edgeRunState', () => {
    const e = (condition = 'on_success') => ({
      source_node_id: 1, destination_node_id: 2, condition,
    });
    const tests = [
      {
        name: 'source running', runs: { 1: { status: 'running' } }, edge: e(), expected: 'dim',
      },
      {
        name: 'source done, destination running',
        runs: { 1: { status: 'success' }, 2: { status: 'running' } },
        edge: e(),
        expected: 'active',
      },
      {
        name: 'source done, destination pending approval',
        runs: { 1: { status: 'success' }, 2: { status: 'pending' } },
        edge: e(),
        expected: 'active',
      },
      {
        name: 'both done',
        runs: { 1: { status: 'success' }, 2: { status: 'error' } },
        edge: e(),
        expected: 'passed',
      },
      {
        name: 'source done, destination not started',
        runs: { 1: { status: 'success' } },
        edge: e(),
        expected: 'dim',
      },
      {
        name: 'failure branch not taken after success',
        runs: { 1: { status: 'success' }, 2: { status: 'running' } },
        edge: e('on_failure'),
        expected: 'dim',
      },
      {
        name: 'no runs at all', runs: {}, edge: e(), expected: 'dim',
      },
    ];
    tests.forEach((tt) => {
      it(tt.name, () => {
        expect(edgeRunState(tt.edge, tt.runs)).to.equal(tt.expected);
      });
    });

    ['confirmed', 'rejected'].forEach((status) => {
      ['on_success', 'on_failure', 'always'].forEach((condition) => {
        ['running', 'success'].forEach((destStatus) => {
          it(`dims ${condition} from task ${status} to ${destStatus}`, () => {
            const runs = { 1: { status }, 2: { status: destStatus } };
            expect(edgeRunState(e(condition), runs)).to.equal('dim');
          });
        });
      });

      it(`keeps an incoming edge active for task ${status}`, () => {
        const runs = { 1: { status: 'success' }, 2: { status } };
        expect(edgeRunState(e(), runs)).to.equal('active');
      });
    });

    ['approved', 'rejected'].forEach((status) => {
      const condition = status === 'approved' ? 'on_success' : 'on_failure';
      it(`activates the matching edge after approval ${status}`, () => {
        const runs = { 1: { status }, 2: { status: 'running' } };
        expect(edgeRunState(e(condition), runs, { 1: { kind: 'approval' } })).to.equal('active');
      });

      it(`marks an incoming edge passed for approval ${status}`, () => {
        const runs = { 1: { status: 'success' }, 2: { status } };
        expect(edgeRunState(e(), runs, { 2: { kind: 'approval' } })).to.equal('passed');
      });
    });
  });
});
