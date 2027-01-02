import IconButton from './IconButton.vue';

export default {
  title: 'Design system/IconButton',
  component: IconButton,
  args: { icon: 'mdi-pencil', label: 'Edit' },
};

export const Default = {};
export const Small = { args: { size: 'small' } };
export const Disabled = { args: { disabled: true } };
export const Filled = {
  args: {
    icon: 'mdi-plus', label: 'Add', variant: 'flat', color: 'primary',
  },
};
// An icon with a colour of its own goes to the slot.
export const OwnIcon = {
  args: { icon: undefined, label: 'Save', size: 'small' },
  render: (args) => ({
    components: { IconButton },
    setup: () => ({ args }),
    template: '<IconButton v-bind="args"><v-icon color="green">mdi-check</v-icon></IconButton>',
  }),
};
