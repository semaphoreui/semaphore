<!--
The button that opens the built-in help of a dialog or a page (HelpDocsHost). The class, the
`data-testid` and the click handler given to it go to the button itself.
-->
<template>
  <IconButton
    icon="mdi-help-circle-outline"
    :label="label"
    :aria-pressed="open ? 'true' : 'false'"
  />
</template>
<script>
import IconButton from '@/design-system/components/IconButton.vue';

export default {
  components: { IconButton },

  props: {
    // Whether the help panel is open.
    open: Boolean,
    // The help of a page, not of a dialog: the button is labelled so.
    page: Boolean,
  },

  computed: {
    label() {
      return this.$t(this.page ? 'helpPanelOpenPage' : 'helpPanelOpen');
    },
  },
};
</script>
