import './setup';
import { expect } from 'chai';
import { h } from 'vue';
import { shallowMount, mount } from '@vue/test-utils';
import ItemListPageBase from '@/components/ItemListPageBase';
import ObjectRefsView from '@/components/ObjectRefsView.vue';
import { USER_PERMISSIONS } from '@/lib/constants';
import mockAxios from './helpers/axiosMock';

const Host = {
  mixins: [ItemListPageBase],
  render: () => h('div'),
  methods: {
    getHeaders() {
      return [{ title: 'Name', key: 'name' }];
    },
    getItemsUrl() {
      return `/api/project/${this.projectId}/repositories`;
    },
    getSingleItemUrl() {
      return `/api/project/${this.projectId}/repositories/${this.itemId}`;
    },
    getEventName() {
      return 'i-repository';
    },
  },
};

const sourceRefs = {
  templates: [],
  repositories: [],
  inventories: [],
  access_keys: [],
  schedules: [],
  host_configs: [],
  inventory_sources: [{ id: 3, name: 'Static servers' }],
};

describe('refs of a repository used by an inventory source', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond((config) => (config.url.endsWith('/refs') ? sourceRefs : []));
  });

  afterEach(() => {
    http.restore();
  });

  it('opens the refs dialog instead of the delete confirmation', async () => {
    const wrapper = shallowMount(Host, {
      props: { projectId: 7, userPermissions: USER_PERMISSIONS.manageProjectResources },
    });

    await wrapper.vm.askDeleteItem(5);

    expect(wrapper.vm.itemRefsDialog).to.equal(true);
    expect(wrapper.vm.deleteItemDialog).to.not.equal(true);
  });

  it('renders the source name', () => {
    const wrapper = mount(ObjectRefsView, {
      props: { objectRefs: sourceRefs, projectId: 7, objectTitle: 'repository' },
      global: { mocks: { $t: (k) => k }, stubs: { 'router-link': { template: '<a><slot /></a>' } } },
    });

    expect(wrapper.text()).to.contain('Inventory sources');
    expect(wrapper.text()).to.contain('Static servers');
  });
});

const groupRefs = {
  templates: [],
  repositories: [],
  inventories: [],
  access_keys: [],
  schedules: [],
  host_configs: [],
  inventory_sources: [],
  environments: [{ id: 22, name: 'Production secrets' }],
};

describe('refs of a secret storage used by a variable group', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond((config) => (config.url.endsWith('/refs') ? groupRefs : []));
  });

  afterEach(() => {
    http.restore();
  });

  it('opens the refs dialog instead of the delete confirmation', async () => {
    const wrapper = shallowMount(Host, {
      props: { projectId: 7, userPermissions: USER_PERMISSIONS.manageProjectResources },
    });

    await wrapper.vm.askDeleteItem(5);

    expect(wrapper.vm.itemRefsDialog).to.equal(true);
    expect(wrapper.vm.deleteItemDialog).to.not.equal(true);
  });

  it('renders the group name with a link to the variable groups page', () => {
    const links = [];
    const wrapper = mount(ObjectRefsView, {
      props: { objectRefs: groupRefs, projectId: 7, objectTitle: 'secret storage' },
      global: {
        mocks: { $t: (k) => k },
        stubs: {
          'router-link': {
            props: ['to'],
            created() {
              links.push(this.to);
            },
            template: '<a><slot /></a>',
          },
        },
      },
    });

    expect(wrapper.find('[data-testid="objectRefs-section-environments"]').exists()).to.equal(true);
    expect(wrapper.text()).to.contain('Production secrets');
    expect(links).to.deep.equal(['/project/7/environment/']);
  });
});

const scheduleRefs = {
  templates: [],
  repositories: [],
  inventories: [],
  access_keys: [],
  schedules: [{ id: 4, name: 'Nightly' }],
  integrations: [{ id: 9, name: 'Deploy hook' }],
};

describe('refs of an inventory used by a schedule and an integration', () => {
  it('links the schedule to the schedules page and the integration to its own', () => {
    const links = [];
    const wrapper = mount(ObjectRefsView, {
      props: { objectRefs: scheduleRefs, projectId: 7, objectTitle: 'inventory' },
      global: {
        mocks: { $t: (k) => k },
        stubs: {
          'router-link': {
            props: ['to'],
            created() {
              links.push(this.to);
            },
            template: '<a><slot /></a>',
          },
        },
      },
    });

    expect(wrapper.text()).to.contain('Nightly');
    expect(wrapper.text()).to.contain('Deploy hook');
    expect(links).to.deep.equal(['/project/7/integrations/9', '/project/7/schedule/']);
  });

  it('shows the ID of a schedule without a name', () => {
    const wrapper = mount(ObjectRefsView, {
      props: {
        objectRefs: { schedules: [{ id: 4, name: '' }] },
        projectId: 7,
        objectTitle: 'inventory',
      },
      global: { mocks: { $t: (k) => k }, stubs: { 'router-link': { template: '<a><slot /></a>' } } },
    });

    expect(wrapper.find('a').text()).to.equal('#4');
  });
});
