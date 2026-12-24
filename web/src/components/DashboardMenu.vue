<template>
  <div class="DashboardMenu" data-testid="dashboard-menu">
    <PageTabs class="pl-4" :tabs="tabs" data-testid="dashboard-tabs" />

    <v-divider style="margin-top: -1px;" />
  </div>
</template>
<style lang="scss">
.DashboardMenu {
  max-width: 100%;
  min-width: 0;
}
</style>
<script>
import PageTabs from '@/components/PageTabs.vue';

export default {
  components: { PageTabs },

  props: {
    projectId: Number,
    projectType: String,
    canUpdateProject: Boolean,
    canRead: Boolean,
  },

  computed: {
    tabs() {
      const path = `/project/${this.projectId}`;
      return [
        this.projectType === '' && {
          to: `${path}/history`, title: this.$t('history'), testId: 'dashboard-history',
        },
        this.projectType === '' && {
          to: `${path}/stats`, title: this.$t('project_stats'), testId: 'dashboard-stats',
        },
        this.canRead && {
          to: `${path}/activity`, title: this.$t('activity'), testId: 'dashboard-activity',
        },
        this.canUpdateProject && {
          to: `${path}/settings`, title: this.$t('settings'), testId: 'dashboard-settings',
        },
      ].filter(Boolean);
    },
  },

  data() {
    return {
      id: null,
    };
  },

};
</script>
