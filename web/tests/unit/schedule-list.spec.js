import './setup';
import { expect } from 'chai';
import { mount, shallowMount } from '@vue/test-utils';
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

  async function mountList(rows, respond) {
    http.respond((config) => (config.url.endsWith('/schedules') ? rows() : []));
    const wrapper = shallowMount(Schedule, {
      props: { projectId: 7, userPermissions: USER_PERMISSIONS.manageProjectResources },
      global: { mocks: { $t: (key) => key } },
    });
    await flush();
    http.respond(respond);
    return wrapper;
  }

  // What the switch does on a click: v-model writes the row, then setActive saves it.
  function toggle(wrapper, id, active) {
    const row = wrapper.vm.items.find((item) => item.id === id);
    row.active = active;
    return wrapper.vm.setActive(id, active);
  }

  const states = (wrapper) => wrapper.vm.items.map((item) => [item.id, item.active]);

  it('puts the switch back when the reload fails too', async () => {
    const wrapper = await mountList(() => [{ id: 3, active: false }], () => {
      throw httpError(503, { error: 'unavailable' });
    });

    await toggle(wrapper, 3, true);

    expect(states(wrapper)).to.deep.equal([[3, false]]);
    expect(messages).to.deep.equal([{ color: 'error', text: 'unavailable' }]);
  });

  it('keeps a toggle saved while the refused one is being reloaded', async () => {
    const rows = () => [{ id: 3, active: false }, { id: 4, active: false }];
    let answer;
    const wrapper = await mountList(rows, (config) => {
      if (config.method === 'put') {
        if (config.url.includes('/schedules/3/')) {
          throw httpError(400, { error: 'run_at must be in the future' });
        }
        return {};
      }
      // The reload is answered with the list as it was before the second toggle.
      return new Promise((resolve) => { answer = () => resolve(rows()); });
    });

    const refused = toggle(wrapper, 3, true);
    await flush();
    await toggle(wrapper, 4, true);
    answer();
    await refused;

    expect(states(wrapper)).to.deep.equal([[3, false], [4, true]]);
  });

  it('takes the saved state of a refused row from the reload', async () => {
    const wrapper = await mountList(() => [{ id: 3, active: false }], (config) => {
      if (config.method === 'put') {
        throw httpError(500, { error: 'failed' });
      }
      return [{ id: 3, active: true }];
    });

    await toggle(wrapper, 3, true);

    expect(states(wrapper)).to.deep.equal([[3, true]]);
  });

  it('drops a refused row that no longer exists', async () => {
    const wrapper = await mountList(() => [{ id: 3, active: false }], (config) => {
      if (config.method === 'put') {
        throw httpError(404, { error: 'not found' });
      }
      return [];
    });

    await toggle(wrapper, 3, true);

    expect(states(wrapper)).to.deep.equal([]);
  });

  it('ignores clicks on a switch that is still being saved', async () => {
    http.respond((config) => (config.url.endsWith('/schedules') ? [{ id: 3, active: false }] : []));
    // Mounted in full: the click goes through the real switch.
    const wrapper = mount(Schedule, {
      props: { projectId: 7, userPermissions: USER_PERMISSIONS.manageProjectResources },
      global: {
        mocks: { $t: (key) => key },
        stubs: {
          EditDialog: true, ObjectRefsDialog: true, YesNoDialog: true, RouterLink: true,
        },
      },
    });
    await flush();
    let puts = 0;
    http.respond((config) => {
      if (config.method === 'put') {
        puts += 1;
      }
      throw httpError(503, { error: 'unavailable' });
    });
    const input = wrapper.find('input[type="checkbox"]');

    await input.setValue(true);
    await input.setValue(false);
    await flush();

    expect(puts).to.equal(1);
    expect(states(wrapper)).to.deep.equal([[3, false]]);

    await input.setValue(true);
    await flush();

    expect(puts).to.equal(2);
  });
});
