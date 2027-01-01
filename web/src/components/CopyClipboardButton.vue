<template>
  <span>
    <!-- eslint-disable-next-line vuejs-accessibility/form-control-has-label -->
    <textarea
      style="position: absolute; left: -9999px; top: -9999px"
      ref="copy_to_clipboard_textarea"
      :data-testid="`${testId}-buffer`"
    ></textarea>

    <!-- variant text: `icon` of Vuetify 2 was a flat button; the elevated default of Vuetify 3
         puts a white circle under the icon (a white icon disappears on it) -->
    <IconButton
      :label="$t('copy')"
      @click="copy()"
      :size="large ? 'large' : undefined"
      :data-testid="testId"
    >
      <!-- a large icon button of Vuetify 2: a 28 px icon (`.v-btn--icon.v-size--large .v-icon`) -->
      <v-icon :color="color" :size="large ? 28 : undefined">mdi-content-copy</v-icon>
    </IconButton>
  </span>
</template>

<script>
import EventBus from '@/event-bus';
import IconButton from '@/design-system/components/IconButton.vue';

export default {
  components: { IconButton },

  props: {
    text: String,
    successMessage: {
      type: String,
      default: 'Text copied to clipboard!',
    },
    large: Boolean,
    color: String,
    testId: {
      type: String,
      default: 'copyButton',
    },
  },
  methods: {
    copy() {
      try {
        const el = this.$refs.copy_to_clipboard_textarea;
        el.value = this.text;
        el.focus();
        el.select();
        const successful = document.execCommand('copy');

        if (!successful) {
          throw new Error('Fallback copy failed');
        }

        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: this.successMessage,
        });
      } catch (e) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: `Can't copy to clipboard: ${e.message}`,
        });
      }
    },
  },
};
</script>
