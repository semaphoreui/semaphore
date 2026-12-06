<template>
  <!-- What a page shows in place of its content when the plan lacks the feature: the same
       centred empty state as NoProjects, saying what the page would give and how to get it. -->
  <div
    class="text-center"
    style="margin: auto; max-width: 600px; padding: 64px 16px;"
    data-testid="proFeatureEmpty"
  >
    <v-icon size="64" color="grey" data-testid="proFeatureEmpty-icon">{{ icon }}</v-icon>

    <div class="text-headline-small mt-4" data-testid="proFeatureEmpty-title">
      {{ title }}
      <v-chip
        size="small"
        color="hsl(348deg, 86%, 61%)"
        variant="flat"
        class="ml-1 text-white"
        style="vertical-align: middle; line-height: 1; transform: translateY(-2px)"
      >PRO</v-chip>
    </div>

    <div class="mt-2" data-testid="proFeatureEmpty-text">{{ text }}</div>

    <!-- What the page would show or work with, e.g. the logos of the supported services. -->
    <div v-if="$slots.default" class="mt-6" data-testid="proFeatureEmpty-extra">
      <slot />
    </div>

    <v-btn
      v-if="canUpgrade"
      class="mt-6 text-white"
      color="hsl(348deg, 86%, 61%)"
      data-testid="proFeatureEmpty-upgrade"
      @click="upgrade()"
    >
      {{ $t('upgrade_to_pro_plan') }}
    </v-btn>

    <div v-else class="mt-6 text-grey" data-testid="proFeatureEmpty-contactAdmin">
      {{ $t('contact_admin_to_upgrade') }}
    </div>
  </div>
</template>

<script>
import EventBus from '@/event-bus';

export default {
  props: {
    icon: { type: String, required: true },
    title: { type: String, required: true },
    text: { type: String, required: true },
    // The key of the feature in `features`, passed to the subscription dialog.
    feature: { type: String, required: true },
    // Only an administrator can activate a subscription; anyone else is sent to one.
    canUpgrade: Boolean,
  },

  methods: {
    upgrade() {
      EventBus.$emit('i-subscription', { feature: this.feature });
    },
  },
};
</script>
