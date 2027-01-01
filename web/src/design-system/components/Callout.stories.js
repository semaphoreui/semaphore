import Callout from './Callout.vue';

export default {
  title: 'Design system/Callout',
  component: Callout,
};

// The place the component is for: the settings of the field above it.
const underField = (args) => ({
  components: { Callout },
  setup: () => ({ args }),
  template: `
    <div style="max-width: 420px">
      <v-checkbox label="Advanced options" :model-value="true" hide-details class="mb-4" />
      <Callout v-bind="args">
        <v-text-field
          label="Check interval"
          model-value="60"
          variant="outlined"
          density="compact"
          hint="How often the runner checks for new jobs."
          persistent-hint
        />
      </Callout>
    </div>
  `,
});

export const UnderCheckbox = { args: { tickLeft: '10px' }, render: underField };
export const Centred = { render: underField };
// Text that does not end with a field keeps the padding of a card.
export const Text = {
  args: { textClass: '' },
  render: (args) => ({
    components: { Callout },
    setup: () => ({ args }),
    template: '<Callout v-bind="args" style="max-width: 420px">Applies to new tasks only.</Callout>',
  }),
};
