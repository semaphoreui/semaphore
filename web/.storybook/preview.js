// The same order as in src/main.js: Vuetify first, the application styles last.
// eslint-disable-next-line import/extensions
import 'vuetify/styles';
import { setup } from '@storybook/vue3-vite';
import { createMemoryHistory, createRouter } from 'vue-router';
import * as vuetifyComponents from 'vuetify/components';
import vuetify from '@/plugins/vuetify';
import '@mdi/font/css/materialdesignicons.css';
import '@/assets/scss/main.scss';
import i18n from '@/plugins/i18';
import { filters } from '@/plugins/filters';
import ThemedStory from './ThemedStory.vue';

setup((app) => {
  // For components with links: any path leads to an empty page and the address stays as it is.
  app.use(createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:path(.*)*', component: { render: () => null } }],
  }));
  app.use(vuetify);
  app.use(i18n);
  // The build adds the imports of Vuetify to .vue files only. A template inside a story
  // finds the components by name.
  Object.entries(vuetifyComponents).forEach(([name, component]) => {
    if (/^V[A-Z]/.test(name)) app.component(name, component);
  });
  Object.assign(app.config.globalProperties, { $filters: filters });
});

export default {
  parameters: { layout: 'fullscreen' },
  initialGlobals: { theme: 'both' },
  globalTypes: {
    theme: {
      description: 'Theme of the component',
      toolbar: {
        title: 'Theme',
        icon: 'contrast',
        dynamicTitle: true,
        items: [
          { value: 'both', title: 'Both themes' },
          { value: 'light', title: 'Light theme' },
          { value: 'dark', title: 'Dark theme' },
        ],
      },
    },
  },
  decorators: [
    (story, { globals }) => ({
      components: { ThemedStory, story },
      setup: () => ({
        themes: globals.theme === 'both' ? ['light', 'dark'] : [globals.theme],
      }),
      template: '<ThemedStory :themes="themes"><story /></ThemedStory>',
    }),
  ],
};
