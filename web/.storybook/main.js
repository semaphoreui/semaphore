// The component catalogue. It builds with vite.config.mjs, so components get the same Vuetify
// settings, styles and aliases as in the application.
export default {
  framework: '@storybook/vue3-vite',
  stories: ['../src/**/*.stories.js'],
  core: {
    // Nothing about the project leaves the machine.
    disableTelemetry: true,
    disableWhatsNewNotifications: true,
  },
};
