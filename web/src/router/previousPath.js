// Remembers, on every route, the path of the page it was opened from (`$route.meta.fromPath`).
// PageTabs.vue reads it: tabs that link to separate pages are mounted anew on every page, and
// start their slider at the tab of the page the user came from.
export default function trackPreviousPath(router) {
  router.afterEach((to, from, failure) => {
    if (!failure) {
      // `meta` is built anew for every resolved location, so this marks one navigation only.
      const { meta } = to;
      meta.fromPath = from.path;
    }
  });
}
