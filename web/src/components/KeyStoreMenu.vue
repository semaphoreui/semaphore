<template>
  <div data-testid="keystore-menu">
    <PageTabs class="pl-4" :tabs="tabs" />
    <v-divider style="margin-top: -1px;" />
  </div>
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
      const path = `/project/${this.projectId}`;
      return [
        { to: `${path}/keys`, title: 'Keys', testId: 'keystore-keys' },
        { to: `${path}/secret_storages`, title: 'Storages', testId: 'keystore-storages' },
      ];
    },
  },

};
</script>
