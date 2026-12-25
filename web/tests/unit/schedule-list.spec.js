import './setup';
import { expect } from 'chai';
import { shallowMount } from '@vue/test-utils';
import Schedule from '@/views/project/Schedule.vue';
import EventBus from '@/event-bus';
import { USER_PERMISSIONS } from '@/lib/constants';
import mockAxios, { httpError } from './helpers/axiosMock';

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

describe('Schedule list', () => {
  let http;
  let messages;
  const onSnackbar = (message) => messages.push(message);

  beforeEach(() => {
    messages = [];
    http = mockAxios();
    EventBus.$on('i-snackbar', onSnackbar);
  });

  afterEach(() => {
    EventBus.$off('i-snackbar', onSnackbar);
    http.restore();
  });

  it('shows the error and reloads the list when the switch is refused', async () => {
    let listLoads = 0;
    http.respond((config) => {
      if (config.method === 'put') {
        throw httpError(400, { error: 'run_at must be in the future' });
      }
      if (config.url.endsWith('/schedules')) {
        listLoads += 1;
      }
      return [];
    });
    const wrapper = shallowMount(Schedule, {
      props: { projectId: 7, userPermissions: USER_PERMISSIONS.manageProjectResources },
      global: { mocks: { $t: (key) => key } },
    });
    await flush();
    const before = listLoads;

    await wrapper.vm.setActive(3, true);

    expect(messages).to.deep.equal([{ color: 'error', text: 'run_at must be in the future' }]);
    expect(listLoads).to.equal(before + 1);
  });
});
