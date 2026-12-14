<template>
  <!-- max-width: a Vuetify 2 card never grows past its container (`.v-card { max-width: 100% }`);
       the runner dialog gives this card 350 px, wider than the dialog on a phone -->
  <v-card
      style="background: var(--highlighted-card-bg-color); overflow: visible; max-width: 100%"
      class="HighlightedCard"
  >
    <div
        style="
              position: absolute;
              background: var(--highlighted-card-bg-color);
              width: 28px;
              height: 28px;
              transform: rotate(45deg);
              top: -14px;
              border-radius: 0;
            "
        :style="{insetInlineStart: tickLeft}"
    ></div>
    <v-card-text :class="textClass">
      <slot></slot>
    </v-card-text>
  </v-card>
</template>
<script>
export default {
  props: {
    // Left edge of the 28 px corner; a corner `N` px from the right edge is
    // `calc(100% - (N + 28)px)`. In a right-to-left interface the card is mirrored: the
    // offset counts from the right edge, so the corner still points at the field it belongs
    // to, which is mirrored too.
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
.HighlightedCard {
  margin-bottom: 24px;
  padding-top: 12px;
}
</style>
