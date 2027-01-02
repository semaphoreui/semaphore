import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import StatusChip from '@/design-system/components/StatusChip.vue';
import themeColors from '@/design-system/tokens/colors';
import { statusKinds, statusLook, statusesOf } from '@/design-system/status';

const cases = {
  // Every status of pkg/task_logger/task_logger.go.
  task: {
    waiting: ['Waiting', undefined, 'mdi-alarm'],
    starting: ['Starting...', 'warning', 'mdi-play-circle'],
    waiting_confirmation: ['Waiting confirmation', 'warning', 'mdi-pause-circle'],
    confirmed: ['Confirmed', 'warning', 'mdi-check-circle'],
    rejected: ['Rejected', 'error', 'mdi-close-circle'],
    running: ['Running', 'primary', undefined],
    stopping: ['Stopping...', undefined, 'mdi-stop-circle'],
    stopped: ['Stopped', undefined, 'mdi-stop-circle'],
    success: ['Success', 'success', 'mdi-check-circle'],
    error: ['Failed', 'error', 'mdi-information'],
  },
  host: {
    ok: ['ok', 'success', 'mdi-check-circle'],
    changed: ['changed', 'warning', 'mdi-pencil-circle'],
    failed: ['failed', 'error', 'mdi-close-circle'],
    unreachable: ['unreachable', 'error', 'mdi-lan-disconnect'],
  },
  // Every `WorkflowRunStatus` of db/Workflow.go.
  workflow: {
    running: ['running', 'primary', undefined],
    approval: ['approval', 'warning', undefined],
    success: ['success', 'success', undefined],
    stopped: ['stopped', 'error', undefined],
    failed: ['failed', 'error', undefined],
  },
  inventorySource: {
    syncing: ['syncing', 'primary', undefined],
    success: ['success', 'success', undefined],
    failed: ['failed', 'error', undefined],
  },
};

const chip = (props, options = {}) => mount(StatusChip, { props, ...options });

describe('StatusChip', () => {
  it('covers every kind', () => {
    expect(Object.keys(cases)).to.have.members(statusKinds);
    statusKinds.forEach((kind) => {
      expect(Object.keys(cases[kind])).to.have.members(statusesOf(kind));
    });
  });

  Object.entries(cases).forEach(([kind, statuses]) => {
    Object.entries(statuses).forEach(([status, [label, color, icon]]) => {
      it(`draws the ${kind} status "${status}"`, () => {
        const wrapper = chip({ status, kind });

        expect(wrapper.text()).to.equal(label);
        expect(statusLook(status, kind).color).to.equal(color);
        if (color) {
          expect(themeColors.light).to.have.property(color);
          expect(wrapper.classes()).to.contain(`${kind === 'host' ? 'text' : 'bg'}-${color}`);
        }
        expect(wrapper.classes('StatusChip--no-color')).to.equal(!color);
        expect(wrapper.find('.v-icon').exists()).to.equal(!!icon);
        if (icon) expect(wrapper.get('.v-icon').classes()).to.contain(icon);
      });
    });
  });

  it('spins for a running task only', () => {
    expect(chip({ status: 'running' }).find('.v-progress-circular').exists()).to.equal(true);
    expect(chip({ status: 'running', kind: 'workflow' }).find('.v-progress-circular').exists())
      .to.equal(false);
  });

  it.each(Object.keys(cases))('shows an unknown %s status as a grey chip with its name', (kind) => {
    ['bogus', 'constructor'].forEach((status) => {
      const wrapper = chip({ status, kind });
      expect(wrapper.text()).to.equal(status);
      expect(wrapper.classes()).to.contain('StatusChip--no-color');
    });
  });

  it('draws nothing without a status', () => {
    expect(chip({ status: '' }).find('.v-chip').exists()).to.equal(false);
  });

  it('takes its text from the slot', () => {
    const wrapper = chip({ status: 'failed', kind: 'inventorySource' }, { slots: { default: 'Ошибка' } });
    expect(wrapper.text()).to.equal('Ошибка');
  });
});
