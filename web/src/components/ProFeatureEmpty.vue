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

    <!-- The license is there, the user has no Pro seat: nothing to upgrade, an admin gives it. -->
    <div v-if="needsProUser" class="mt-6 text-grey" data-testid="proFeatureEmpty-askProUser">
      <slot name="pro-seat">{{ $t('contact_admin_to_make_pro_user') }}</slot>
    </div>

    <v-btn
      v-else-if="canUpgrade"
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
    // The edition the license unlocks: `plan_tier` of GET /api/info, empty without a license.
    planTier: { type: String, default: '' },
    // Whether the user is a Pro user: `pro` of GET /api/user.
    proUser: Boolean,
  },

  computed: {
    // On a Pro plan a feature of this page is given to Pro users only, so with a license the
    // user lacks it for want of the Pro flag, not of a plan.
    needsProUser() {
      return !!this.planTier && !this.proUser;
    },
  },

  methods: {
    upgrade() {
      EventBus.$emit('i-subscription', { feature: this.feature });
    },
  },
};
</script>
