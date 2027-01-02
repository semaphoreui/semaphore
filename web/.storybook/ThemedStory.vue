<template>
  <v-theme-provider
    v-for="theme in themes"
    :key="theme"
    :theme="theme"
    with-background
    class="pa-6"
    :data-testid="`story-${theme}`"
  >
    <slot />
  </v-theme-provider>
</template>

<script>
// A story on the background of each of the themes, one under another.
export default {
  props: {
    themes: { type: Array, required: true },
  },
};
</script>
