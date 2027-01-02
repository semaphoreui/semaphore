<template>
  <v-alert variant="tonal" color="pro" class="ProNotice PageAlert">
    <!-- The content of an alert is a row with space between its parts (`PageAlert`). -->
    <span class="mr-2"><slot /></span>

    <v-btn
      v-if="canUpgrade"
      color="pro"
      :data-testid="testId && `${testId}-upgrade`"
      @click="upgrade()"
    >
      {{ $t('upgrade_to_pro') }}
    </v-btn>

    <span
      v-else
      class="font-weight-bold"
      :data-testid="testId && `${testId}-contactAdmin`"
    >
      {{ $t('contact_admin_to_upgrade') }}
    </span>
  </v-alert>
</template>

<script>
import EventBus from '@/event-bus';

// A strip over a part of a page or a form that the plan does not include. The slot says what is
// missing. A page that is not included as a whole shows ProFeatureEmpty instead.
export default {
  props: {
    // The key of the feature in `features`, passed to the subscription dialog.
    feature: { type: String, required: true },
    // Only an administrator can activate a subscription: anyone else is sent to one.
    canUpgrade: Boolean,
    // Prefix of the test ids of the button and the text in its place.
    testId: { type: String, default: undefined },
  },

  methods: {
    upgrade() {
      EventBus.$emit('i-subscription', { feature: this.feature });
    },
  },
};
</script>

<style lang="scss">
// The shadow of the button is not cut by the alert (Vuetify 4 clips `.v-alert__content`,
// Vuetify 2 did not).
.ProNotice > .v-alert__content {
  overflow: visible;
}
</style>
