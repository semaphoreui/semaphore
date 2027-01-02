<template>
  <PageTabs class="pl-4" :tabs="tabs" />
</template>

<script>
import PageTabs from '@/design-system/components/PageTabs.vue';

export default {
  components: { PageTabs },

  props: {
    projectId: Number,
  },

  computed: {
    tabs() {
      const path = `/project/${this.projectId}/integrations`;
      return [
        {
          to: path, title: this.$t('integrations'), testId: 'integrations-tab', exact: true,
        },
        { to: `${path}/endpoints`, title: this.$t('endpoints'), testId: 'integrations-endpointsTab' },
        { to: `${path}/history`, title: this.$t('history'), testId: 'integrations-historyTab' },
      ];
    },
  },

};
</script>
