<template xmlns:v-slot="http://www.w3.org/1999/XSL/Transform">
  <div
    v-if="items != null"
    data-testid="history-page"
    :data-state="loading ? 'loading' : (items.length === 0 ? 'empty' : 'ready')"
  >
    <v-toolbar flat>
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="history-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title data-testid="history-title">
        {{ $t('dashboard2') }}
      </v-toolbar-title>
    </v-toolbar>

    <DashboardMenu
      :project-id="projectId"
      :project-type="projectType"
      :can-update-project="can(USER_PERMISSIONS.updateProject)"
      :can-read="can(USER_PERMISSIONS.readProject)"
    />

    <v-data-table
      :headers="headers"
      :items="items"
      :items-per-page="-1"
      :loading="loading"
      hide-default-footer
      class="mt-4 HistoryTable"
      data-testid="history-table"
      :data-state="loading ? 'loading' : (items.length === 0 ? 'empty' : 'ready')"
    >
      <!-- The loading bar of Vuetify 2 (`loader-height` 4, background at .3); Vuetify 4 draws
           a 2 px bar on a .12 background. -->
      <template v-slot:loader="{ color, isActive }">
        <v-progress-linear
          :active="isActive"
          :color="color"
          absolute
          indeterminate
          height="4"
          bg-opacity="0.3"
        />
      </template>

      <template v-slot:item.tpl_alias="{ item }">
        <div class="d-flex align-center">
          <v-icon class="HistoryTable__icon mr-3" size="small" data-testid="history-rowApp">
            {{ getAppIcon(item.tpl_app) }}
          </v-icon>

          <!--          <v-icon class="mr-3" small>-->
          <!--            {{ TEMPLATE_TYPE_ICONS[item.tpl_type] }}-->
          <!--          </v-icon>-->

          <TaskLink
            :label="'#' + item.id"
            :task-id="item.id"
            data-testid="history-rowTask"
          />

          <v-icon size="small" class="HistoryTable__icon ml-1 mr-1">mdi-arrow-left</v-icon>

          <router-link
            :to="'/project/' + item.project_id + '/templates/' + item.template_id"
            data-testid="history-rowTemplate"
          >{{ item.tpl_alias }}
          </router-link>
        </div>

        <div class="ml-7" style="font-size: 14px">
          <span v-if="item.message" data-testid="history-rowMessage">
            <v-icon size="x-small" class="HistoryTable__icon">mdi-message-outline</v-icon>
            {{ item.message }}
          </span>
          <span v-else-if="item.commit_hash" data-testid="history-rowCommit">
            <v-icon size="x-small" class="HistoryTable__icon">mdi-source-fork</v-icon>
            {{ item.commit_message }}
          </span>
        </div>
      </template>

      <template v-slot:item.version="{ item }">
        <TaskLink
          :disabled="item.tpl_type === 'build'"
          class="ml-2"
          v-if="item.tpl_type !== ''"
          :status="item.status"
          :label="item.tpl_type === 'build' ? item.version : (item.build_task || {}).version"
          :task-id="item.tpl_type === 'build' ? item.id : (item.build_task || {}).id"
          :tooltip="item.tpl_type === 'build' ? item.message : (item.build_task || {}).message"
          data-testid="history-rowVersion"
        />
        <div class="ml-2" v-else data-testid="history-rowVersionEmpty">&mdash;</div>
      </template>

      <template v-slot:item.status="{ item }">
        <TaskStatus :status="item.status" data-testid="history-rowStatus"/>
      </template>

      <template v-slot:item.start="{ item }">
        {{ $filters.formatDate(item.start) }}
      </template>

      <template v-slot:item.end="{ item }">
        {{ $filters.formatMilliseconds([item.start, item.end]) }}
      </template>
    </v-data-table>

    <div
      class="d-flex align-center justify-end mt-2 mr-2 mb-4 HistoryPagination"
      data-testid="history-pagination"
    >
      <span
        class="text-medium-emphasis mr-2"
        data-testid="history-perPageLabel"
      >{{ $t('rowsPerPage') }}</span>

      <v-select
        v-model="perPage"
        :disabled="loading"
        :items="perPageOptions"
        class="HistoryPerPage mr-4"
        density="compact"
        variant="underlined"
        hide-details
        style="max-width: 72px"
        data-testid="history-perPage"
      ></v-select>

      <v-btn
        :disabled="loading || pageIndex === 0"
        icon
        variant="text"
        @click="goPrev()"
        data-testid="history-prevPage"
      >
        <v-icon>mdi-chevron-left</v-icon>
      </v-btn>

      <span
        class="mx-2 text-medium-emphasis"
        data-testid="history-range"
      >{{ rangeStart }} - {{ rangeEnd }}</span>

      <v-btn
        :disabled="loading || !hasNext"
        icon
        variant="text"
        @click="goNext()"
        data-testid="history-nextPage"
      >
        <v-icon>mdi-chevron-right</v-icon>
      </v-btn>
    </div>
  </div>
</template>

<style lang="scss">
.HistoryTable tr:not(.v-data-table__tr--mobile) > td {
  height: 60px !important;
}

// Stacked rows grow with wrapped text; the 60 px desktop height would overlap the next row.
.HistoryTable tr.v-data-table__tr--mobile > td {
  height: auto !important;
  min-height: 40px;
  padding-top: 6px;
  padding-bottom: 6px;
}

// Vuetify 2 did not dim a loading table; Vuetify 4 fades its cells to the disabled opacity.
.HistoryTable.v-data-table--loading > .v-table__wrapper > table > :is(thead, tbody) > tr > * {
  opacity: 1;
}

// The header row in capitals (App.vue styles the last row of `thead`) also while the loading bar
// row of Vuetify 4 follows it.
.HistoryTable > .v-table__wrapper > table > thead > tr:not(.v-data-table-progress) > th {
  text-transform: uppercase;
  white-space: nowrap;
}

// Rows as cards on a phone (the table is mobile below 600 px): the value at the right end of the
// row, as the shrink-to-fit `.v-data-table__mobile-row__cell` of Vuetify 2; Vuetify 4 stretches it
// over the second grid column, so the task line started in the middle.
@media (max-width: 599.98px) {
  .HistoryTable .v-data-table__tr--mobile > td > .v-data-table__td-value {
    justify-self: end;
  }
}

// Icons without a colour in the secondary text colour of Vuetify 2 (`.theme--light.v-icon`: .54,
// white in the dark theme); Vuetify 4 draws them in the text colour.
.HistoryTable__icon.v-icon {
  &.v-theme--light {
    color: rgba(0, 0, 0, .54);
  }

  &.v-theme--dark {
    color: #fff;
  }
}
</style>

<script>
import axios from 'axios';
import ItemListPageBase from '@/components/ItemListPageBase';
import EventBus from '@/event-bus';
import TaskStatus from '@/components/TaskStatus.vue';
import TaskLink from '@/components/TaskLink.vue';
import socket from '@/socket';
import { TEMPLATE_TYPE_ICONS } from '@/lib/constants';
import AppsMixin from '@/components/AppsMixin';
import DashboardMenu from '@/components/DashboardMenu.vue';

export default {
  mixins: [ItemListPageBase, AppsMixin],

  data() {
    return {
      TEMPLATE_TYPE_ICONS,
      loading: false,
      // Keyset (cursor) pagination state. `cursors[i]` is the `before` task id
      // used to load page i (null for the first page). `hasNext` comes from the
      // backend X-Has-Next header so we never need an expensive total count.
      cursors: [null],
      pageIndex: 0,
      hasNext: false,
      perPage: 20,
      perPageOptions: [10, 20, 50, 100],
    };
  },

  components: { DashboardMenu, TaskStatus, TaskLink },

  computed: {
    // Positional range of the current page relative to the start of navigation
    // (page 1 = newest). Keyset pagination has no real offset, so this is the
    // virtual offset `pageIndex * perPage` .. that plus the rows actually
    // loaded on the current page.
    rangeStart() {
      return this.pageIndex * this.perPage;
    },

    rangeEnd() {
      return this.rangeStart + (this.items ? this.items.length : 0);
    },
  },

  watch: {
    async projectId() {
      await this.resetAndLoad();
    },

    async perPage() {
      await this.resetAndLoad();
    },
  },

  created() {
    this.itemsLoading = null;
    this.itemsReloadRequested = false;
    this.socketListenerId = socket.addListener((data) => this.onWebsocketDataReceived(data));
  },

  beforeUnmount() {
    socket.removeListener(this.socketListenerId);
    if (this.reloadTimer) {
      clearTimeout(this.reloadTimer);
      this.reloadTimer = null;
    }
  },

  methods: {
    showTaskLog(taskId) {
      EventBus.$emit('i-show-task', {
        taskId,
      });
    },

    async reloadItems() {
      // Coalesce concurrent reloads: share the in-flight request and
      // do at most one trailing reload for events received meanwhile.
      if (this.itemsLoading) {
        this.itemsReloadRequested = true;
        await this.itemsLoading;
        return;
      }

      this.itemsLoading = (async () => {
        try {
          do {
            this.itemsReloadRequested = false;
            // eslint-disable-next-line no-await-in-loop
            await this.loadItems();
          } while (this.itemsReloadRequested);
        } finally {
          this.itemsLoading = null;
        }
      })();

      await this.itemsLoading;
    },

    // Throttle reloads: a burst of websocket updates triggers at most one
    // reload per 5 seconds (with a trailing reload for events received while
    // the interval is cooling down).
    reloadItemsThrottled() {
      const RELOAD_INTERVAL = 5000;

      if (this.reloadTimer) {
        // A trailing reload is already scheduled — it will pick up this event.
        return;
      }

      const elapsed = Date.now() - this.lastReloadTime;
      const delay = Math.max(0, RELOAD_INTERVAL - elapsed);

      this.reloadTimer = setTimeout(async () => {
        this.reloadTimer = null;
        this.lastReloadTime = Date.now();
        await this.reloadItems();
      }, delay);
    },

    async onWebsocketDataReceived(data) {
      if (data.project_id !== this.projectId || data.type !== 'update') {
        return;
      }

      if (!this.items.some((item) => item.id === data.task_id)) {
        this.reloadItemsThrottled();
      }

      const task = this.items.find((item) => item.id === data.task_id);

      if (task) {
        Object.assign(task, {
          ...data,
          type: undefined,
        });
      }
    },

    getHeaders() {
      return [
        {
          title: this.$t('task2'),
          key: 'tpl_alias',
          sortable: false,
        },
        {
          title: this.$t('version'),
          key: 'version',
          sortable: false,
        },
        {
          title: this.$t('status'),
          key: 'status',
          sortable: false,
        },
        {
          title: this.$t('user'),
          key: 'user_name',
          sortable: false,
        },
        {
          title: this.$t('start'),
          key: 'start',
          sortable: false,
        },
        {
          title: this.$t('duration'),
          key: 'end',
          sortable: false,
        },
      ];
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/tasks/last`;
    },

    // Reset to the first page and reload. Used when the project or the page
    // size changes, since existing cursors become meaningless.
    async resetAndLoad() {
      this.cursors = [null];
      this.pageIndex = 0;
      await this.loadItems();
    },

    // Override ItemListPageBase.loadItems to fetch the current page using keyset
    // pagination. `hasNext` is read from the X-Has-Next header.
    async loadItems() {
      const before = this.cursors[this.pageIndex];

      let url = `${this.getItemsUrl()}?count=${this.perPage}`;
      if (before != null) {
        url += `&before=${before}`;
      }

      this.loading = true;
      try {
        const response = await axios({
          method: 'get',
          url,
          responseType: 'json',
        });

        this.items = response.data;
        this.hasNext = response.headers['x-has-next'] === 'true';
      } finally {
        this.loading = false;
      }
    },

    async goNext() {
      if (!this.hasNext || this.loading || this.items.length === 0) {
        return;
      }

      // Tasks are ordered by id desc, so the last row holds the smallest id on
      // the current page — that becomes the cursor for the next (older) page.
      const before = this.items[this.items.length - 1].id;

      // Drop any forward history before pushing the new cursor.
      this.cursors = this.cursors.slice(0, this.pageIndex + 1);
      this.cursors.push(before);
      this.pageIndex += 1;

      await this.loadItems();
    },

    async goPrev() {
      if (this.pageIndex === 0 || this.loading) {
        return;
      }

      this.pageIndex -= 1;
      await this.loadItems();
    },
  },
};
</script>
