import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import KeyForm from '@/components/KeyForm.vue';
import mockAxios from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

describe('KeyForm.vue', () => {
  let http;
  let prevBuildType;
  const wrappers = [];

  beforeEach(() => {
    prevBuildType = process.env.VUE_APP_BUILD_TYPE;
    http = mockAxios();
    http.respond((c) => (c.url.includes('secret_storages') ? [] : {}));
  });

  afterEach(() => {
    wrappers.splice(0).forEach((w) => w.unmount());
    http.restore();
    if (prevBuildType === undefined) {
      delete process.env.VUE_APP_BUILD_TYPE;
    } else {
      process.env.VUE_APP_BUILD_TYPE = prevBuildType;
    }
  });

  function mountKeyForm(props = {}) {
    const wrapper = mount(KeyForm, {
      props: { projectId: 7, itemId: 'new', ...props },
      global: {
        mocks: { $t: (k) => k },
      },
    });
    wrappers.push(wrapper);
    return wrapper;
  }

  it('selects env, file, and local source_storage_type accurately in non-Pro builds', async () => {
    delete process.env.VUE_APP_BUILD_TYPE;
    const wrapper = mountKeyForm();
    await flush();

    expect(wrapper.find('[data-testid="key-tab-storage"]').exists()).to.equal(false);

    await wrapper.find('[data-testid="key-tab-file"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal('file');
    expect(wrapper.find('[data-testid="key-sourceStorageKey-file"]').exists()).to.equal(true);

    await wrapper.find('[data-testid="key-tab-env"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal('env');
    expect(wrapper.find('[data-testid="key-sourceStorageKey-env"]').exists()).to.equal(true);

    await wrapper.find('[data-testid="key-tab-local"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal(undefined);
  });

  it('activates the File tab when opening an existing file key in non-Pro builds', async () => {
    delete process.env.VUE_APP_BUILD_TYPE;
    http.respond((c) => {
      if (c.url.includes('secret_storages')) return [];
      return {
        id: 12,
        project_id: 7,
        name: 'deploy-key',
        type: 'ssh',
        source_storage_type: 'file',
        source_storage_key: '/run/secrets/id_ed25519',
      };
    });

    const wrapper = mountKeyForm({ itemId: 12 });
    await flush();

    expect(wrapper.vm.sourceStorageTab).to.equal('file');
    expect(wrapper.find('[data-testid="key-tab-file"]').attributes('aria-selected')).to.equal('true');
    expect(wrapper.find('[data-testid="key-tab-local"]').attributes('aria-selected')).to.equal('false');
    expect(wrapper.find('[data-testid="key-sourceStorageKey-file"] input').element.value)
      .to.equal('/run/secrets/id_ed25519');
  });

  it('selects vault, env, file, and local source_storage_type accurately in Pro builds', async () => {
    process.env.VUE_APP_BUILD_TYPE = 'pro_selfhosted';
    const wrapper = mountKeyForm({ supportStorages: true });
    await flush();

    expect(wrapper.find('[data-testid="key-tab-storage"]').exists()).to.equal(true);

    await wrapper.find('[data-testid="key-tab-storage"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal('vault');

    await wrapper.find('[data-testid="key-tab-file"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal('file');

    await wrapper.find('[data-testid="key-tab-env"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal('env');

    await wrapper.find('[data-testid="key-tab-local"]').trigger('click');
    await flush();
    expect(wrapper.vm.item.source_storage_type).to.equal(undefined);
  });
});
