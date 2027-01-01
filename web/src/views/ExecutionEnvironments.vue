<template>
  <div
    v-if="items != null"
    data-testid="executionEnvironments-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <EditDialog
      v-model="editDialog"
      test-id="executionEnvironmentsDialog"
      help-doc="execution-environment"
      :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
      :title="$t(itemId === 'new'
        ? 'executionEnvironment_titleNew' : 'executionEnvironment_titleEdit')"
      :max-width="500"
      @save="loadItems()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <ExecutionEnvironmentForm
          :project-id="projectId"
          :item-id="itemId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <ObjectRefsDialog
      test-id="executionEnvironmentsRefsDialog"
      :object-title="$t('executionEnvironment_objectTitle')"
      :object-refs="itemRefs"
      :project-id="projectId"
      v-model="itemRefsDialog"
    />

    <YesNoDialog
      test-id="executionEnvironmentsDeleteDialog"
      :title="$t('executionEnvironment_delete')"
      :text="$t('executionEnvironment_askDelete')"
      v-model="deleteItemDialog"
      @yes="deleteItem(itemId)"
    />

    <v-toolbar flat>
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="executionEnvironments-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title
        class="flex-0-1"
        data-testid="executionEnvironments-title"
      >{{ $t('executionEnvironments') }}</v-toolbar-title>
      <v-spacer></v-spacer>
      <v-btn
        v-if="!locked && canManage"
        color="primary"
        variant="elevated"
        @click="editItem('new')"
        data-testid="executionEnvironments-new"
      >{{ $t('executionEnvironment_new') }}</v-btn>
    </v-toolbar>

    <v-divider />

    <ProFeatureEmpty
      v-if="locked"
      icon="mdi-package-variant-closed"
      :title="$t('executionEnvironment_pro_title')"
      :text="$t('executionEnvironment_pro_text')"
      feature="execution_environments"
      :can-upgrade="isAdmin"
      :plan-tier="(systemInfo || {}).plan_tier"
      :pro-user="!!(user || {}).pro"
    />

    <div
      v-else-if="items.length === 0"
      class="text-center ExecutionEnvironments__empty"
      data-testid="executionEnvironments-empty"
    >
      <v-icon size="64" color="grey">mdi-package-variant-closed</v-icon>
      <div class="text-headline-small mt-4">{{ $t('executionEnvironment_empty') }}</div>
      <div class="mt-2">{{ $t('executionEnvironment_emptyText') }}</div>
    </div>

    <!-- Without the feature the environments stay listed: a template may still use one. -->
    <div v-if="items.length > 0" class="CenteredTable CenteredTable--wide">
      <ExecutionEnvironmentDefault
        v-if="!locked"
        class="mt-6 mx-4"
        :project-id="projectId"
        :environments="items"
        :can-edit="canSetDefault"
        @save="loadItems()"
      />

      <v-data-table
        :headers="headers"
        :items="items"
        hide-default-footer
        class="mt-4 TallRowsTable MobileFlexTable"
        :items-per-page="-1"
        data-testid="executionEnvironments-table"
      >
        <template v-slot:item.name="{ item }">
          <div class="py-2 ExecutionEnvironments__name">
            <div class="d-flex flex-wrap align-center" style="column-gap: 8px">
              <span data-testid="executionEnvironments-rowName">{{ item.name }}</span>
              <v-chip
                v-if="item.project_default"
                size="x-small"
                color="primary"
                data-testid="executionEnvironments-rowDefault"
              >{{ $t('executionEnvironment_default') }}</v-chip>
            </div>
            <div
              v-if="item.description"
              class="text-body-small text-medium-emphasis"
              data-testid="executionEnvironments-rowDescription"
            >{{ item.description }}</div>
          </div>
        </template>

        <template v-slot:item.image="{ item }">
          <code
            class="ExecutionEnvironments__image"
            data-testid="executionEnvironments-rowImage"
          >{{ item.image }}</code>
        </template>

        <template v-slot:item.pull_policy="{ item }">
          {{ $t(pullPolicyKey(item.pull_policy)) }}
        </template>

        <template v-slot:item.registry_key_id="{ item }">
          {{ keyName(item.registry_key_id) }}
        </template>

        <template v-slot:item.actions="{ item }">
          <v-btn-group
            density="compact"
            data-testid="executionEnvironments-rowActions"
          >
            <v-btn
              @click="askDeleteItem(item.id)"
              data-testid="executionEnvironments-rowDelete"
            >
              <v-icon>mdi-delete</v-icon>
            </v-btn>
            <v-btn
              @click="editItem(item.id)"
              :disabled="locked"
              data-testid="executionEnvironments-rowEdit"
            >
              <v-icon>mdi-pencil</v-icon>
            </v-btn>
          </v-btn-group>
        </template>
      </v-data-table>
    </div>
  </div>
</template>
<style lang="scss">
.ExecutionEnvironments__empty {
  margin: auto;
  max-width: 600px;
  padding: 64px 16px;
}

.ExecutionEnvironments__name,
.ExecutionEnvironments__image {
  white-space: normal;
  overflow-wrap: anywhere;
}
</style>
<script>
import axios from 'axios';
import ItemListPageBase from '@/components/ItemListPageBase';
import PageMixin from '@/components/PageMixin';
import ProFeatureEmpty from '@/components/ProFeatureEmpty.vue';
import ExecutionEnvironmentDefault from '@/components/ExecutionEnvironmentDefault.vue';
import ExecutionEnvironmentForm from '@/components/ExecutionEnvironmentForm.vue';
import { USER_PERMISSIONS } from '@/lib/constants';
import { pullPolicyKey } from '@/lib/executionEnvironments';

export default {
  components: { ExecutionEnvironmentDefault, ExecutionEnvironmentForm, ProFeatureEmpty },

  mixins: [ItemListPageBase, PageMixin],

  data() {
    return {
      keys: [],
      loads: 0,
    };
  },

  computed: {
    locked() {
      return !this.features.execution_environments;
    },

    canManage() {
      return this.allowActions();
    },

    canSetDefault() {
      return this.can(USER_PERMISSIONS.updateProject, null);
    },
  },

  methods: {
    pullPolicyKey,

    async beforeLoadItems() {
      this.keys = await this.loadProjectResources('keys');
    },

    // Only the last request counts: an earlier one may be answered after a change of the default.
    async loadItems() {
      this.loads += 1;
      const load = this.loads;
      const { data } = await axios({ method: 'get', url: this.getItemsUrl(), responseType: 'json' });
      if (load === this.loads) {
        this.items = data;
      }
    },

    keyName(id) {
      return id == null ? '—' : this.keys.find((key) => key.id === id)?.name || `#${id}`;
    },

    getHeaders() {
      return [
        { title: this.$t('name'), key: 'name', width: '35%' },
        {
          title: this.$t('executionEnvironment_image'), key: 'image', width: '40%', minWidth: 240,
        },
        { title: this.$t('executionEnvironment_pullPolicy'), key: 'pull_policy' },
        { title: this.$t('executionEnvironment_registryKey'), key: 'registry_key_id' },
        {
          title: this.$t('actions'), key: 'actions', sortable: false, width: '0%',
        },
      ];
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/execution_environments`;
    },

    getSingleItemUrl() {
      return `${this.getItemsUrl()}/${this.itemId}`;
    },

    isReferenced(refs) {
      return [refs.templates, refs.projects].some((list) => list?.length > 0);
    },

    getEventName() {
      return 'i-execution-environment';
    },
  },
};
</script>
