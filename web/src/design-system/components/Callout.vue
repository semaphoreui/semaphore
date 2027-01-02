<template>
  <!-- max-width: a Vuetify 2 card never grows past its container (`.v-card { max-width: 100% }`);
       the runner dialog gives this card 350 px, wider than the dialog on a phone -->
  <v-card
      style="background: rgb(var(--v-theme-surface-raised)); overflow: visible; max-width: 100%"
      class="Callout"
  >
    <div
        style="
              position: absolute;
              background: rgb(var(--v-theme-surface-raised));
              width: 28px;
              height: 28px;
              transform: rotate(45deg);
              top: -14px;
              border-radius: 0;
            "
        :style="{left: tickLeft}"
    ></div>
    <v-card-text :class="textClass">
      <slot></slot>
    </v-card-text>
  </v-card>
</template>
<script>
// A panel under a field with more of its settings: the corner points at the field.
export default {
  props: {
    // Left edge of the 28 px corner; a corner `N` px from the right edge is
    // `calc(100% - (N + 28)px)`.
    tickLeft: {
      type: String,
      default: 'calc(50% - 14px)',
    },
    // Classes of the card text. The default drops the bottom padding: the content ends with a
    // field whose details row already gives the gap.
    textClass: {
      type: String,
      default: 'pb-0',
    },
  },
};
</script>
<style lang="scss">
// Default spacing (`mb-6 pt-3`) as a rule of the layer `semaphore` (vite.config.mjs), not as
// utility classes: a utility class on the component (`mb-8`, `pt-2`) overrides it.
.Callout {
  margin-bottom: 24px;
  padding-top: 12px;
}
</style>
