// What a status looks like, for every kind of thing that has one. The colour is a theme colour;
// without one the chip is grey. StatusChip draws it.
const SUCCESS = 'success';
const ERROR = 'error';
const ACTIVE = 'primary';
const ATTENTION = 'warning';

const looks = {
  // pkg/task_logger/task_logger.go
  task: {
    waiting: { icon: 'mdi-alarm', label: 'Waiting' },
    starting: { color: ATTENTION, icon: 'mdi-play-circle', label: 'Starting...' },
    waiting_confirmation: {
      color: ATTENTION, icon: 'mdi-pause-circle', label: 'Waiting confirmation',
    },
    confirmed: { color: ATTENTION, icon: 'mdi-check-circle', label: 'Confirmed' },
    rejected: { color: ERROR, icon: 'mdi-close-circle', label: 'Rejected' },
    running: { color: ACTIVE, spinner: true, label: 'Running' },
    stopping: { icon: 'mdi-stop-circle', label: 'Stopping...' },
    stopped: { icon: 'mdi-stop-circle', label: 'Stopped' },
    success: { color: SUCCESS, icon: 'mdi-check-circle', label: 'Success' },
    error: { color: ERROR, icon: 'mdi-information', label: 'Failed' },
  },
  // The result of the last run on an Ansible host.
  host: {
    ok: { color: SUCCESS, icon: 'mdi-check-circle' },
    changed: { color: ATTENTION, icon: 'mdi-pencil-circle' },
    failed: { color: ERROR, icon: 'mdi-close-circle' },
    unreachable: { color: ERROR, icon: 'mdi-lan-disconnect' },
  },
  // `WorkflowRunStatus` of db/Workflow.go
  workflow: {
    running: { color: ACTIVE },
    approval: { color: ATTENTION },
    success: { color: SUCCESS },
    stopped: { color: ERROR },
    failed: { color: ERROR },
  },
  inventorySource: {
    syncing: { color: ACTIVE },
    success: { color: SUCCESS },
    failed: { color: ERROR },
  },
};

export const statusKinds = Object.freeze(Object.keys(looks));

export const statusesOf = (kind) => Object.keys(looks[kind]);

/**
 * The look of `status`: `{ color, icon, spinner, label }`. A status this version of the interface
 * does not know is a grey chip with its raw name: one row must not break the whole page.
 */
export function statusLook(status, kind = 'task') {
  const known = Object.hasOwn(looks[kind], status) ? looks[kind][status] : {};
  return { label: status, ...known };
}
