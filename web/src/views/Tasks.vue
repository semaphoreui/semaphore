<template>
  <div
    v-if="items != null"
    data-testid="activeTasks-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <PageHeader test-id="activeTasks" back :title="$t('activeTasks')" />

    <v-divider />

    <v-data-table
      :headers="headers"
      :items="items"
      class="mt-4 FixedPageSizeTable ActiveTasksTable"
      :items-per-page-options="[20]"
      :items-per-page="20"
      :page-text="items.length === 0 ? '–' : undefined"
      data-testid="activeTasks-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.task_id="{ item }">
        <router-link
          :to="'/project/' + item.project_id + '?t=' + item.task_id"
          data-testid="activeTasks-rowTask"
        >
          #{{ item.task_id }}
        </router-link>
      </template>

      <template v-slot:item.project_id="{ item }">
        <router-link
          :to="'/project/' + item.project_id"
          data-testid="activeTasks-rowProject"
        >
          #{{ item.project_id }}
        </router-link>
      </template>

      <template v-slot:item.status="{item}">
        <div class="pr-4">
          <StatusChip :status="item.status" data-testid="activeTasks-rowStatus"/>
        </div>
      </template>

      <template v-slot:item.location="{item}">
        <div
          v-if="item.location === 'queue'"
          data-testid="activeTasks-rowLocation-queue"
        >Queue</div>
        <div
          v-else-if="item.runner_id"
          data-testid="activeTasks-rowLocation-runner"
        >
          Runner #{{ item.runner_id }}
        </div>
        <div v-else data-testid="activeTasks-rowLocation-local">Local Running</div>
      </template>

      <template v-slot:item.actions="{ item }">
        <div style="white-space: nowrap">
          <IconButton
            icon="mdi-stop"
            :label="$t('stop')"
            class="mr-1"
            @click="deleteItem(item.task_id)"
            data-testid="activeTasks-rowStop"
          />
        </div>
      </template>
    </v-data-table>
  </div>
</template>
<script>
import ItemListPageBase from '@/components/ItemListPageBase';
import StatusChip from '@/design-system/components/StatusChip.vue';
import PageHeader from '@/design-system/components/PageHeader.vue';
import IconButton from '@/design-system/components/IconButton.vue';

export default {
  mixins: [ItemListPageBase],

  components: {
    StatusChip, PageHeader, IconButton,
  },

  props: {
  },

  computed: {
  },

  data() {
    return {
      newRunnerTokenDialog: null,
      newRunner: null,
      updateTimer: null,
    };
  },

  created() {
    this.updateTimer = setInterval(() => {
      this.loadItems();
    }, 10000);
  },

  unmounted() {
    clearInterval(this.updateTimer);
  },

  methods: {
    getHeaders() {
      return [{
        title: this.$t('task', {}),
        key: 'task_id',
      }, {
        title: this.$t('project'),
        key: 'project_id',
      }, {
        title: this.$t('username'),
        key: 'username',
      }, {
        title: this.$t('status'),
        key: 'status',
      }, {
        title: this.$t('location'),
        key: 'location',
      }, {
        title: this.$t('actions'),
        key: 'actions',
        sortable: false,
        width: 70,
      }];
    },

    getItemsUrl() {
      return '/api/tasks';
    },

    getSingleItemUrl() {
      return `/api/tasks/${this.itemId}`;
    },

    getEventName() {
      return 'i-task';
    },
  },
};
</script>
