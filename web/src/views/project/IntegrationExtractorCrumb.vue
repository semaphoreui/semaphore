<template>
  <div v-if="integration != null" data-testid="integration-header">
    <v-toolbar flat>
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="integration-drawerToggle"
      ></v-app-bar-nav-icon>

      <v-toolbar-title class="breadcrumbs flex-0-1" data-testid="integration-breadcrumbs">
        <router-link
          class="breadcrumbs__item breadcrumbs__item--link"
          :to="`/project/${projectId}/integrations/`"
          data-testid="integration-backToList"
        >
          {{ $t('integrations') }}
        </router-link>
        <v-icon class="NavigationIcon">mdi-chevron-right</v-icon>
        <span
          class="breadcrumbs__item"
          data-testid="integration-title"
        >{{ integration.name }}</span>
      </v-toolbar-title>

      <v-spacer></v-spacer>
    </v-toolbar>
  </div>
</template>
<script>

import ItemListPageBase from '@/components/ItemListPageBase';

export default {
  mixins: [ItemListPageBase],
  components: { },
  props: {
    integration: Object,
    integrationId: Number,
  },
  data() {
    return {
      extractor: null,
    };
  },

  methods: {
    allowActions() {
      return true;
    },
    getHeaders() {
      return [];
    },
    getItemsUrl() {
      return `/api/project/${this.projectId}/integrations`;
    },
    getSingleItemUrl() {
      return `/api/project/${this.projectId}/integrations/${this.integrationId}`;
    },
    getEventName() {
      return 'w-integration-matcher';
    },
  },
};
</script>
