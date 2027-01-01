<template>
  <v-toolbar flat>
    <IconButton
      v-if="back"
      icon="mdi-arrow-left"
      :label="$t('host_back_to_projects')"
      class="mr-4"
      :data-testid="`${testId}-back`"
      @click="openLastProject()"
    />
    <v-app-bar-nav-icon
      v-else-if="!noMenu"
      :aria-label="$t('openMenu')"
      :data-testid="`${testId}-drawerToggle`"
      @click="showDrawer()"
    />

    <v-toolbar-title :class="titleClass" :data-testid="`${testId}-title`">
      <slot name="title">{{ title }}</slot>
    </v-toolbar-title>

    <slot name="after-title" />
    <v-spacer />
    <slot />
  </v-toolbar>
</template>

<script>
import EventBus from '@/event-bus';
import IconButton from './IconButton.vue';

// The top of a page: the button of the side menu on a small screen, the title, and the actions of
// the page (default slot) at the end.
export default {
  components: { IconButton },

  props: {
    // Prefix of the test ids: `<testId>-title`, `-drawerToggle`, `-back`.
    testId: { type: String, required: true },
    title: { type: String, default: undefined },
    titleClass: { type: String, default: undefined },
    // A page outside a project: an arrow back to the last project instead of the menu button.
    back: Boolean,
    // Neither button, e.g. in a panel.
    noMenu: Boolean,
  },

  methods: {
    showDrawer() {
      EventBus.$emit('i-show-drawer');
    },

    openLastProject() {
      EventBus.$emit('i-open-last-project');
    },
  },
};
</script>
