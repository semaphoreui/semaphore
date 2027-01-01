import './setup';
import { expect } from 'chai';
import { flushPromises, mount } from '@vue/test-utils';
import RepositoryForm from '@/components/RepositoryForm.vue';
import mockAxios from './helpers/axiosMock';

const repository = {
  id: 3,
  project_id: 7,
  name: 'Playbooks',
  git_url: 'ssh://git@example.com/playbooks.git',
  git_branch: 'main',
  ssh_key_id: 11,
};

describe('RepositoryForm.vue', () => {
  let http;

  beforeEach(() => {
    http = mockAxios();
    http.respond((c) => (c.url.endsWith('/keys') ? [] : { ...repository }));
  });

  afterEach(() => {
    http.restore();
  });

  async function mountForm(itemId) {
    const wrapper = mount(RepositoryForm, {
      props: { projectId: 7, itemId },
      global: { mocks: { $t: (k) => k } },
    });
    await flushPromises();
    return wrapper;
  }

  const clickType = (wrapper, type) => wrapper
    .find(`[data-testid="repository-urlType-${type}"]`).trigger('click');
  const url = (wrapper) => wrapper
    .find('[data-testid="repository-gitUrl"] input').element.value;

  [
    ['ssh', 'ssh://'],
    ['http', 'http://'],
    ['https', 'https://'],
    ['file', 'file://'],
    ['git', 'git://'],
    ['local', '/'],
  ].forEach(([type, expected]) => {
    it(`starts the empty URL of a new repository with the ${type} prefix`, async () => {
      const wrapper = await mountForm('new');

      await clickType(wrapper, type);

      expect(url(wrapper)).to.equal(expected);
    });
  });

  it('replaces the protocol of a URL that is already filled in', async () => {
    const wrapper = await mountForm(3);

    await clickType(wrapper, 'https');

    expect(url(wrapper)).to.equal('https://git@example.com/playbooks.git');
  });
});
