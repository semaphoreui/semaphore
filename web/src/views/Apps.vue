<template>
  <div
    v-if="items != null && isAppsLoaded"
    data-testid="apps-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <EditDialog
        v-model="editDialog"
        test-id="appsEditDialog"
        help-doc="app"
        save-button-text="Save"
        :title="$t('Edit App')"
        @save="loadItems()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <AppForm
            :project-id="projectId"
            :item-id="itemId"
            @save="onSave"
            @error="onError"
            :need-save="needSave"
            :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <YesNoDialog
        test-id="appsDeleteDialog"
        :title="$t('Delete App')"
        :text="$t('Do you really want to delete this app?')"
        v-model="deleteItemDialog"
        @yes="deleteItem(itemId)"
    />

    <PageHeader test-id="apps" back :title="$t('Applications')">
      <v-btn
          :disabled="!canManageSystem"
          color="primary"
          variant="elevated"
          @click="editItem('')"
          data-testid="apps-new"
      >{{ $t('New App') }}</v-btn>
    </PageHeader>

    <v-data-table
        :headers="headers"
        :items="items"
        class="mt-4 FixedPageSizeTable MobileFlexTable MobileFlexTable--right CellIconsTable"
        :items-per-page-options="[20]"
        :items-per-page="20"
        :page-text="items.length === 0 ? '–' : undefined"
        data-testid="apps-table"
        :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.active="{ item }">
        <v-switch
            :disabled="!canManageSystem"
            v-model="item.active"
            inset
            @update:model-value="setActive(item.id, $event)"
            data-testid="apps-rowActive"
        ></v-switch>
      </template>

      <template v-slot:item.title="{ item }">
        <v-icon
            class="mr-2"
            size="small"
            data-testid="apps-rowIcon"
        >
          {{ getAppIcon(item.id) }}
        </v-icon>

        {{ getAppTitle(item.id) }}
      </template>

      <template v-slot:item.id="{ item }">
        <code data-testid="apps-rowId">{{ item.id }}</code>
      </template>

      <template v-slot:item.actions="{ item }">
        <div style="white-space: nowrap" data-testid="apps-rowActions">
          <IconButton
            v-if="!isDefaultApp(item.id)"
            icon="mdi-delete"
            :label="$t('delete')"
            class="mr-1"
            @click="askDeleteItem(item.id)"
            :disabled="item.id === userId"
            data-testid="apps-rowDelete"
          />

          <IconButton
            icon="mdi-pencil"
            :label="$t('edit')"
            class="mr-1"
            @click="editItem(item.id)"
            data-testid="apps-rowEdit"
          />
        </div>
      </template>
    </v-data-table>
  </div>
</template>
<script>
import axios from 'axios';
import YesNoDialog from '@/design-system/components/YesNoDialog.vue';
import ItemListPageBase from '@/components/ItemListPageBase';
import EditDialog from '@/design-system/components/EditDialog.vue';
import PermissionsCheck from '@/components/PermissionsCheck';
import { hasGlobalPermission } from '@/lib/role-permissions';
import PageHeader from '@/design-system/components/PageHeader.vue';
import IconButton from '@/design-system/components/IconButton.vue';
import AppForm from '../components/AppForm.vue';
import { DEFAULT_APPS, GLOBAL_PERMISSIONS } from '../lib/constants';
import AppsMixin from '../components/AppsMixin';
import delay from '../lib/delay';

export default {
  mixins: [ItemListPageBase, AppsMixin, PermissionsCheck],

  components: {
    AppForm,
    YesNoDialog,
    EditDialog,
    PageHeader,
    IconButton,
  },

  computed: {
    canManageSystem() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageSystem);
    },
  },

  methods: {
    allowActions() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageSystem);
    },

    getHeaders() {
      return [{
        title: '',
        key: 'active',
      }, {
        title: this.$t('name'),
        key: 'title',
      }, {
        title: 'ID',
        key: 'id',
        width: '100%',
      }, {
        title: this.$t('actions'),
        key: 'actions',
        sortable: false,
      }];
    },

    async loadAppsDataFromBackend() {
      while (this.items == null) {
        // eslint-disable-next-line no-await-in-loop
        await delay(100);
      }

      return this.items;
    },

    getItemsUrl() {
      return '/api/apps';
    },

    getSingleItemUrl() {
      return `/api/apps/${this.itemId}`;
    },

    getEventName() {
      return 'i-app';
    },

    async setActive(appId, active) {
      await axios({
        method: 'post',
        url: `/api/apps/${appId}/active`,
        responseType: 'json',
        data: {
          active,
        },
      });
    },

    isDefaultApp(appId) {
      return DEFAULT_APPS.includes(appId);
    },
  },
};
</script>
