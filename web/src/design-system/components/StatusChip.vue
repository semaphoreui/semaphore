<template>
  <v-chip
    v-if="status"
    class="StatusChip"
    :class="{
      'StatusChip--task': kind === 'task',
      'StatusChip--no-color': !look.color,
    }"
    :color="look.color"
    :size="kind === 'task' ? undefined : 'small'"
    :variant="kind === 'host' ? 'tonal' : 'flat'"
    :data-testid="kind === 'host' ? 'hostStatus' : undefined"
  >
    <IndeterminateProgressCircular
      v-if="look.spinner"
      style="margin-left: -5px;"
      :data-testid="iconTestId"
    />
    <v-icon
      v-else-if="look.icon"
      start
      :size="kind === 'task' ? 24 : 'small'"
      :icon="look.icon"
      :data-testid="iconTestId"
    />
    <slot>{{ look.label }}</slot>
  </v-chip>
</template>

<script>
import IndeterminateProgressCircular from '@/components/IndeterminateProgressCircular.vue';
import { statusKinds, statusLook } from '@/design-system/status';

// The one way to show a status. The default slot replaces the text, e.g. with a translation.
export default {
  components: { IndeterminateProgressCircular },

  props: {
    status: String,
    // Whose status it is: the same word may look different for a task and for a workflow.
    kind: {
      type: String,
      default: 'task',
      validator: (kind) => statusKinds.includes(kind),
    },
  },

  computed: {
    look() {
      return statusLook(this.status, this.kind);
    },

    iconTestId() {
      return this.kind === 'task' ? `taskStatus-${this.status}` : undefined;
    },
  },
};
</script>

<style lang="scss">
// Vuetify 2 look of the task chip: the chip is filled (VChip default `flat`; without a colour -
// the grey chip of Vuetify 2), its icon 24 px (`$chip-icon-size`; Vuetify 4 scales it to 18/21)
// and, on a chip without a colour, in the icon colour of the theme (`.theme--light.v-icon`:
// .54 / white), not in the text colour. The text line is 20 px (`$chip-line-height`), not the
// 21 px around the chip.
.v-chip.StatusChip--task {
  font-weight: bold;
  line-height: 20px;
}

.v-chip.StatusChip--task.StatusChip--no-color.v-theme--light .v-icon {
  color: rgba(0, 0, 0, .54);
}

.v-chip.StatusChip--task.StatusChip--no-color.v-theme--dark .v-icon {
  color: #fff;
}
</style>
