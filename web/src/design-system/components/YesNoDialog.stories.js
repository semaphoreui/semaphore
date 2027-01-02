import YesNoDialog from './YesNoDialog.vue';

export default {
  title: 'Design system/YesNoDialog',
  component: YesNoDialog,
  args: { title: 'Delete key', text: 'Are you sure you want to delete this key?' },
  // The dialog opens in the theme of its button.
  render: (args) => ({
    components: { YesNoDialog },
    setup: () => ({ args }),
    data: () => ({ open: false }),
    template: `
      <v-btn color="primary" variant="elevated" @click="open = true">Open the dialog</v-btn>
      <YesNoDialog v-bind="args" v-model="open" />
    `,
  }),
};

export const Default = {};
export const OwnButtons = { args: { yesButtonTitle: 'Delete', noButtonTitle: 'Keep' } };
// Only tells something.
export const OneButton = {
  args: {
    title: 'Key is in use', text: 'Two templates use it.', yesButtonTitle: 'OK', hideNoButton: true,
  },
};
export const LongTitle = {
  args: { title: 'Delete production-database-backup-service-account', maxWidth: 420 },
};
