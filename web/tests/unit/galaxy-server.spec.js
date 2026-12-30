import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import i18n from '@/plugins/i18';
import { filters } from '@/plugins/filters';
import EventBus from '@/event-bus';
import GalaxyServer from '@/views/GalaxyServer.vue';
import mockAxios from './helpers/axiosMock';

const URL = '/api/galaxy_collections';
const UPLOADED = {
  id: 1, namespace: 'acme', name: 'tools', version: '1.0.0', source: 'upload', size: 2048, created: '2026-12-29T10:00:00Z',
};
const CACHED = {
  id: 2, namespace: 'community', name: 'general', version: '12.1.0', source: 'cache', size: 2.5 * 1024 * 1024, created: '2026-12-29T10:00:00Z',
};

async function flush() {
  await new Promise((resolve) => { setTimeout(resolve, 0); });
}

describe('GalaxyServer.vue', () => {
  let http;
  let wrapper;
  let snackbars;
  const onSnackbar = (e) => snackbars.push(e);

  beforeEach(() => {
    snackbars = [];
    EventBus.$on('i-snackbar', onSnackbar);
    http = mockAxios();
    http.respond((config) => (config.method === 'get' ? [UPLOADED, CACHED] : UPLOADED));
  });

  afterEach(() => {
    EventBus.$off('i-snackbar', onSnackbar);
    http.restore();
    wrapper.unmount();
  });

  async function open(features = { galaxy_server: true }, enabled = true) {
    wrapper = mount(GalaxyServer, {
      props: {
        isAdmin: true,
        systemInfo: { features, galaxy: { enabled, cache_max_bytes: 5 * 1024 ** 3 } },
        user: { admin: true },
      },
      global: {
        plugins: [i18n],
        mocks: { $filters: filters },
        stubs: { YesNoDialog: true },
      },
    });
    await flush();
  }

  it('lists uploaded and cached collections with their size', async () => {
    await open();
    const rows = wrapper.findAll('tbody tr').map((r) => r.text());
    expect(rows).to.have.length(2);
    expect(rows[0]).to.contain('acme.tools').and.contain('Uploaded').and.contain('2 KB');
    expect(rows[1]).to.contain('community.general').and.contain('Cached').and.contain('2.5 MB');
    const cache = wrapper.find('[data-testid="galaxyServer-cache"]').text();
    expect(cache).to.equal('Cache: 2.5 MB of 5.0 GB', 'uploads do not count');
  });

  it('shows the Pro page and asks the server nothing without the feature', async () => {
    await open({});
    expect(wrapper.find('[data-testid="proFeatureEmpty"]').exists()).to.equal(true);
    expect(wrapper.find('[data-testid="galaxyServer-upload"]').exists()).to.equal(false);
    expect(http.requests).to.deep.equal([]);
  });

  it('says how to turn the server on and asks it nothing while it is off', async () => {
    await open({ galaxy_server: true }, false);
    expect(wrapper.find('[data-testid="galaxyServer-disabledAlert"]').text()).to.contain('turned off');
    const snippet = () => wrapper.find('[data-testid="galaxyServer-snippet"]').text();
    expect(snippet()).to.equal('SEMAPHORE_GALAXY_ENABLED=true');
    await wrapper.find('[data-testid="galaxyServer-tab-config"]').trigger('click');
    expect(JSON.parse(snippet())).to.deep.equal({ galaxy: { enabled: true } });
    await wrapper.find('[data-testid="galaxyServer-tab-docker"]').trigger('click');
    expect(snippet()).to.contain('SEMAPHORE_GALAXY_ENABLED: "true"');
    expect(wrapper.find('[data-testid="galaxyServer-upload"]').exists()).to.equal(false);
    expect(wrapper.find('[data-testid="galaxyServer-table"]').exists()).to.equal(false);
    expect(http.requests).to.deep.equal([]);
  });

  it('sends the picked file and reloads the list', async () => {
    await open();
    const file = new File(['x'], 'acme-tools-1.0.0.tar.gz');
    const target = { files: [file], value: 'picked' };
    await wrapper.vm.upload({ target });

    const post = http.requests.find((r) => r.method === 'post');
    expect(post.url).to.equal(URL);
    expect(post.data.get('file').name).to.equal('acme-tools-1.0.0.tar.gz');
    expect(http.requests.filter((r) => r.method === 'get')).to.have.length(2);
    expect(target.value).to.equal('');
  });

  it('shows why the server refused a file', async () => {
    await open();
    http.respond(() => {
      const err = new Error('400');
      err.response = { data: { error: 'The archive has no MANIFEST.json' } };
      throw err;
    });
    await wrapper.vm.upload({ target: { files: [new File(['x'], 'a.tar.gz')], value: '' } });
    expect(snackbars).to.deep.equal([{ color: 'error', text: 'The archive has no MANIFEST.json' }]);
    expect(wrapper.vm.uploading).to.equal(false);
  });

  it('deletes a version', async () => {
    await open();
    await wrapper.findAll('[data-testid="galaxyServer-rowDelete"]')[1].trigger('click');
    expect(wrapper.vm.deleteItemDialog).to.equal(true);
    await wrapper.vm.deleteItem(wrapper.vm.itemId);
    expect(http.requests.filter((r) => r.method === 'delete').map((r) => r.url)).to.deep.equal([`${URL}/2`]);
  });
});
