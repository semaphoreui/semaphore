import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import RepositoryForm from '@/components/RepositoryForm.vue';
import en from '@/lang/en';
import mockAxios, { httpError } from './helpers/axiosMock';

async function flush() {
  for (let i = 0; i < 3; i += 1) {
    // eslint-disable-next-line no-await-in-loop
    await new Promise((resolve) => { setTimeout(resolve, 0); });
  }
}

describe('RepositoryForm.vue connection test', () => {
  let http;
  let answer;
  const wrappers = [];

  const saved = {
    id: 3, project_id: 7, name: 'ops', git_url: 'https://h/ops.git', git_branch: 'main', ssh_key_id: 5,
  };

  beforeEach(() => {
    answer = () => ({ status: 'ok' });
    http = mockAxios();
    http.respond((c) => {
      if (c.url.endsWith('/repositories/test')) return answer();
      if (c.url.endsWith('/keys')) return [{ id: 5, name: 'bot', type: 'login_password' }, { id: 6, name: 'None', type: 'none' }];
      return { ...saved };
    });
  });

  afterEach(() => {
    wrappers.splice(0).forEach((w) => w.unmount());
    http.restore();
  });

  async function mountForm(itemId = 3) {
    const wrapper = mount(RepositoryForm, {
      props: { projectId: 7, itemId },
      global: { mocks: { $t: (k) => en[k] || k } },
    });
    wrappers.push(wrapper);
    await flush();
    return wrapper;
  }

  const button = (w) => w.find('[data-testid="repository-testConnection"]');
  const result = (w) => w.find('[data-testid="repository-testResult"]');
  const tests = () => http.requests.filter((r) => r.url.endsWith('/repositories/test'));

  it('sends the values of the form, not the saved ones, and saves nothing', async () => {
    const wrapper = await mountForm();
    wrapper.vm.item.git_url = 'https://h/new.git';
    wrapper.vm.item.git_branch = 'dev';
    wrapper.vm.item.ssh_key_id = 6;
    await flush();
    await button(wrapper).trigger('click');
    await flush();

    expect(tests()).to.have.length(1);
    expect(tests()[0].url).to.equal('/api/project/7/repositories/test');
    expect(tests()[0].data).to.deep.equal({ git_url: 'https://h/new.git', git_branch: 'dev', ssh_key_id: 6 });
    expect(http.requests.filter((r) => ['post', 'put'].includes(r.method))).to.have.length(1);
    expect(result(wrapper).text()).to.contain(en.repositoryTest_ok);
  });

  it('works for a new repository once the fields are filled in', async () => {
    const wrapper = await mountForm('new');
    expect(button(wrapper).attributes('disabled')).to.not.equal(undefined);

    Object.assign(wrapper.vm.item, { git_url: 'git@h:ops.git', git_branch: 'main', ssh_key_id: 5 });
    await flush();

    expect(button(wrapper).attributes('disabled')).to.equal(undefined);
  });

  [
    'branch_not_found', 'invalid_key', 'auth_failed', 'host_key_failed', 'unreachable', 'timeout', 'failed',
  ].forEach((status) => {
    it(`explains ${status}`, async () => {
      answer = () => ({ status });
      const wrapper = await mountForm();
      await button(wrapper).trigger('click');
      await flush();

      const text = en[`repositoryTest_${status}`];
      expect(text).to.be.a('string');
      expect(result(wrapper).text()).to.contain(text);
    });
  });

  it('shows the error of a rejected request', async () => {
    answer = () => { throw httpError(400, { error: 'repository branch name is invalid' }); };
    const wrapper = await mountForm();
    await button(wrapper).trigger('click');
    await flush();

    expect(result(wrapper).text()).to.contain('repository branch name is invalid');
  });

  it('forgets the result when a tested value changes', async () => {
    const wrapper = await mountForm();
    await button(wrapper).trigger('click');
    await flush();
    wrapper.vm.item.git_branch = 'dev';
    await flush();

    expect(result(wrapper).exists()).to.equal(false);
  });

  it('ignores the answer for values which have changed meanwhile', async () => {
    let finish;
    answer = () => new Promise((resolve) => { finish = resolve; });
    const wrapper = await mountForm();
    await button(wrapper).trigger('click');
    await flush();
    wrapper.vm.item.git_url = 'https://h/other.git';
    await flush();
    finish({ status: 'ok' });
    await flush();

    expect(result(wrapper).exists()).to.equal(false);
    expect(wrapper.vm.testing).to.equal(false);
  });

  ['/srv/ops', 'D:\\ops', 'file:///srv/ops.git'].forEach((url) => {
    it(`has no button for ${url}`, async () => {
      const wrapper = await mountForm();
      wrapper.vm.item.git_url = url;
      await flush();

      expect(button(wrapper).exists()).to.equal(false);
    });
  });

  it('offers nothing for a relative path', async () => {
    const wrapper = await mountForm();
    wrapper.vm.item.git_url = '../ops';
    await flush();
    await wrapper.vm.loadRefs();

    expect(button(wrapper).attributes('disabled')).to.not.equal(undefined);
    expect(tests()).to.have.length(0);
  });

  it('stops both requests when the dialog closes', async () => {
    answer = () => new Promise(() => {});
    const wrapper = await mountForm();
    await wrapper.setProps({ needReset: true });
    await flush();
    await button(wrapper).trigger('click');
    wrapper.vm.loadRefs();
    await flush();
    const aborts = [wrapper.vm.testAbort, wrapper.vm.refsAbort];
    await wrapper.setProps({ needReset: false });

    expect(aborts.map((a) => a.signal.aborted)).to.deep.equal([true, true]);
    expect(wrapper.vm.testing).to.equal(false);
    expect(wrapper.vm.refsLoading).to.equal(false);
  });

  describe('list of branches and tags', () => {
    const field = (w) => w.findComponent('[data-testid="repository-gitBranch"]');
    const open = async (w) => {
      w.vm.loadRefs();
      await flush();
    };
    const names = (w) => w.vm.refItems.map((i) => i.title);

    beforeEach(() => {
      answer = () => ({ status: 'ok', branches: ['dev', 'main'], tags: ['main', 'v1.0'] });
    });

    it('asks for it when the list is opened, once for the same repository', async () => {
      const wrapper = await mountForm();
      expect(tests()).to.have.length(0);

      const combobox = wrapper.findComponent({ name: 'VCombobox' });
      combobox.vm.$emit('update:menu', true);
      await flush();
      expect(tests()).to.have.length(1);

      combobox.vm.$emit('update:menu', false);
      combobox.vm.$emit('update:menu', true);
      await flush();

      expect(tests()).to.have.length(1);
      expect(tests()[0].data).to.deep.equal({ git_url: saved.git_url, git_branch: '', ssh_key_id: 5 });
      expect(names(wrapper)).to.deep.equal([en.branches, 'dev', 'main', en.tags, 'v1.0']);
      expect(result(wrapper).exists()).to.equal(false);
    });

    ['git_url', 'ssh_key_id'].forEach((name) => {
      it(`forgets it when ${name} changes`, async () => {
        const wrapper = await mountForm();
        await open(wrapper);
        wrapper.vm.item[name] = name === 'git_url' ? 'https://h/new.git' : 6;
        await flush();
        expect(wrapper.vm.refs).to.equal(null);

        await open(wrapper);
        expect(tests()[1].data[name]).to.equal(wrapper.vm.item[name]);
      });
    });

    it('keeps it when another branch is chosen', async () => {
      const wrapper = await mountForm();
      await open(wrapper);
      wrapper.vm.item.git_branch = 'dev';
      await flush();

      expect(wrapper.vm.refs).to.not.equal(null);
    });

    it('explains a failure and asks again at the next opening', async () => {
      answer = () => ({ status: 'auth_failed', branches: [], tags: [] });
      const wrapper = await mountForm();
      await open(wrapper);
      expect(wrapper.vm.refsText).to.equal(en.repositoryTest_auth_failed);

      await open(wrapper);
      expect(tests()).to.have.length(2);
    });

    it('asks nothing without a key or for a repository which is not remote', async () => {
      const wrapper = await mountForm();
      wrapper.vm.item.ssh_key_id = null;
      await flush();
      await open(wrapper);
      expect(wrapper.vm.refsText).to.equal(en.branchListHint);

      Object.assign(wrapper.vm.item, { ssh_key_id: 6, git_url: 'file:///srv/ops.git' });
      await flush();
      await open(wrapper);
      expect(tests()).to.have.length(0);
    });

    it('saves a typed name which is not in the list', async () => {
      const wrapper = await mountForm();
      await open(wrapper);
      await field(wrapper).find('input[role=combobox]').setValue('feature/new');
      await flush();
      await wrapper.setProps({ needSave: true });
      await flush();

      const put = http.requests.filter((r) => r.method === 'put');
      expect(put).to.have.length(1);
      expect(put[0].data.git_branch).to.equal('feature/new');
    });
  });

  it('still saves after a failed test', async () => {
    answer = () => ({ status: 'unreachable' });
    const wrapper = await mountForm();
    await button(wrapper).trigger('click');
    await flush();
    await wrapper.setProps({ needSave: true });
    await flush();

    expect(http.requests.filter((r) => r.method === 'put')).to.have.length(1);
    expect(wrapper.emitted('save')).to.have.length(1);
  });
});
