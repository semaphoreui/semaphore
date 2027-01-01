import PageTabs from './PageTabs.vue';

// Every tab is a link to a page. The catalogue has no pages: the router of preview.js only
// remembers the path.
export default {
  title: 'Design system/PageTabs',
  component: PageTabs,
  args: {
    tabs: [
      { to: '/', title: 'History', exact: true },
      { to: '/activity', title: 'Activity' },
      { to: '/settings', title: 'Settings' },
    ],
  },
};

export const Default = {};
