import { expect } from 'chai';

// A string `redirect` is a path, not a template: `/project/:projectId/…` would be opened
// literally. Redirects that carry a route param are built from the params of the route.
describe('router redirects', () => {
  let router;

  beforeAll(async () => {
    Object.defineProperty(global, 'localStorage', {
      configurable: true,
      value: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
    });
    router = (await import('@/router')).default;
  });

  it('sends the short endpoints URL to the Endpoints tab of the same project', async () => {
    await router.push('/project/5/endpoints');

    expect(router.currentRoute.value.path).to.equal('/project/5/integrations/endpoints');
    expect(router.currentRoute.value.params.projectId).to.equal('5');
  });

  it('keeps the query and the hash of the short endpoints URL', async () => {
    await router.push('/project/12/endpoints?highlight=3#aliases');

    expect(router.currentRoute.value.fullPath)
      .to.equal('/project/12/integrations/endpoints?highlight=3#aliases');
  });

  it('leaves no route param unresolved in a string redirect', () => {
    const literal = router.getRoutes()
      .filter((r) => typeof r.redirect === 'string' && r.redirect.includes(':'))
      .map((r) => `${r.path} -> ${r.redirect}`);

    expect(literal).to.deep.equal([]);
  });
});
