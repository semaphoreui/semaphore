<template>
  <v-btn
    icon
    variant="text"
    :title="noTitle ? undefined : label"
    :aria-label="label"
  >
    <slot><v-icon>{{ icon }}</v-icon></slot>
  </v-btn>
</template>

<script>
// A button with an icon and no text. Its name is required: a screen reader says it, and the browser
// shows it on hover. Everything else (`variant`, `size`, `disabled`, the click) goes to `v-btn`.
export default {
  props: {
    label: { type: String, required: true },
    // `mdi-…`. The default slot replaces it, for an icon with a size or a colour of its own.
    icon: { type: String, default: undefined },
    // The button has a tooltip (`v-tooltip`): no second one from the browser.
    noTitle: Boolean,
  },
};
</script>
