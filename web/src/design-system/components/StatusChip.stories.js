import StatusChip from './StatusChip.vue';
import { statusKinds, statusesOf } from '../status';

export default {
  title: 'Design system/StatusChip',
  component: StatusChip,
  argTypes: {
    kind: { control: 'select', options: statusKinds },
    status: { control: 'text' },
  },
};

// Every status of a kind, straight from the map: a new one shows up by itself.
const all = (kind) => ({
  args: { kind },
  argTypes: { status: { control: false }, kind: { control: false } },
  render: (args) => ({
    components: { StatusChip },
    setup: () => ({ kind: args.kind, statuses: statusesOf(args.kind) }),
    template: `
      <div class="d-flex flex-wrap ga-3">
        <StatusChip v-for="status in statuses" :key="status" :kind="kind" :status="status" />
      </div>
    `,
  }),
});

export const Playground = { args: { kind: 'task', status: 'success' } };
export const Task = all('task');
export const Host = all('host');
export const Workflow = all('workflow');
export const InventorySource = all('inventorySource');
// A status the interface does not know keeps its raw name on a grey chip.
export const Unknown = { args: { kind: 'task', status: 'something_new' } };
