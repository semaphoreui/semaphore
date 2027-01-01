import EditDialog from './EditDialog.vue';

export default {
  title: 'Design system/EditDialog',
  component: EditDialog,
  args: { title: 'New Key', saveButtonText: 'Create' },
  // The dialog opens in the theme of its button. The form saves as soon as it is asked to;
  // a real one sends its data first (see ItemFormBase.js).
  render: (args) => ({
    components: {
      EditDialog,
      StoryForm: {
        props: { needSave: Boolean },
        emits: ['save'],
        watch: {
          needSave(val) {
            if (val) this.$emit('save', { item: {} });
          },
        },
        template: `
          <v-text-field
            label="Name" model-value="Deploy key" variant="outlined" density="compact" class="mt-2"
          />
        `,
      },
    },
    setup: () => ({ args }),
    data: () => ({ open: false }),
    template: `
      <v-btn color="primary" variant="elevated" @click="open = true">Open the dialog</v-btn>
      <EditDialog v-bind="args" v-model="open">
        <template v-slot:form="{ onSave, needSave }">
          <StoryForm :need-save="needSave" @save="onSave" />
        </template>
      </EditDialog>
    `,
  }),
};

export const Default = {};
export const WithIcon = { args: { icon: 'mdi-key-change', title: 'Edit Key', saveButtonText: 'Save' } };
// Without a save button: shows something, there is nothing to save.
export const ReadOnly = {
  args: { title: 'Public key', saveButtonText: undefined, cancelButtonText: 'Close' },
};
// The side edges can be dragged, the button in the title opens the dialog on the whole window.
export const Resizable = { args: { resizable: true, expandable: true, name: 'story' } };
// Escape asks before it closes the dialog.
export const ConfirmEscape = { args: { confirmEscape: true } };
