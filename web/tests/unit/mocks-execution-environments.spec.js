import './setup';
import { expect } from 'chai';
import { createMock } from '@/mocks/executionEnvironments';

describe('mocks/executionEnvironments', () => {
  let saved;

  beforeEach(() => {
    saved = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
    const store = {};
    Object.defineProperty(globalThis, 'localStorage', {
      configurable: true,
      value: {
        getItem: (key) => store[key] ?? null,
        setItem: (key, value) => { store[key] = value; },
      },
    });
  });

  afterEach(() => {
    if (saved) Object.defineProperty(globalThis, 'localStorage', saved);
    else delete globalThis.localStorage;
  });

  it('forgets the choice of a template only when the server has deleted it', async () => {
    let refuse = true;
    const mock = createMock(async (config) => {
      if (config.method === 'delete' && refuse) throw new Error('refused');
      return { status: 200, data: config.url === '/api/projects' ? [{ id: 7, name: 'Demo' }] : { id: 2 } };
    });
    const send = (method, url, data) => mock({ method, url, data: data && JSON.stringify(data) });
    const users = async () => (await send('get', '/api/execution_environments/1/refs')).data.projects;
    const template = '/api/project/7/templates/2';

    await send('post', '/api/execution_environments', { name: 'EE', image: 'alpine:3' });
    await send('put', template, { id: 2, execution_environment_id: 1 });

    const error = await send('delete', template).catch((e) => e);
    expect(error.message).to.equal('refused');
    expect(await users()).to.deep.equal([{ id: 7, name: 'Demo' }]);

    refuse = false;
    await send('delete', template);
    expect(await users()).to.deep.equal([]);
  });
});
