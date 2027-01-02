<template xmlns:v-slot="http://www.w3.org/1999/XSL/Transform">
  <div
    v-if="items"
    data-testid="activity-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <PageHeader test-id="activity" :title="$t('dashboard')" />

    <DashboardMenu
      :project-id="projectId"
      :project-type="projectType"
      :can-update-project="can(USER_PERMISSIONS.updateProject)"
      :can-read="can(USER_PERMISSIONS.readProject)"
    />

    <v-data-table
      :headers="headers"
      :items="items"
      class="mt-4 CenterToScreen FixedPageSizeTable CenteredTable CenteredTable--narrow"
      :items-per-page-options="[20]"
      :items-per-page="20"
      data-testid="activity-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.created="{ item }">
        {{ $filters.formatDate(item.created) }}
      </template>
    </v-data-table>
  </div>
</template>
<script>
import ItemListPageBase from '@/components/ItemListPageBase';
import DashboardMenu from '@/components/DashboardMenu.vue';
import PageHeader from '@/design-system/components/PageHeader.vue';

export default {
  components: { DashboardMenu, PageHeader },

  mixins: [ItemListPageBase],

  methods: {
    getHeaders() {
      return [
        {
          title: this.$t('time'),
          key: 'created',
          sortable: false,
          width: '20%',
        },
        {
          title: this.$t('user'),
          key: 'username',
          sortable: false,
          width: '10%',
        },
        {
          title: this.$t('description'),
          key: 'description',
          sortable: false,
          width: '70%',
        },
      ];
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/events/last`;
    },
  },
};
</script>
