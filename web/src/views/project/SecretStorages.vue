<template>
  <div
    v-if="items != null"
    data-testid="secretStorages-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <ObjectRefsDialog
      test-id="secretStoragesRefsDialog"
      object-title="storage"
      :object-refs="itemRefs"
      :project-id="projectId"
      v-model="itemRefsDialog"
    />

    <YesNoDialog
      test-id="secretStoragesDeleteDialog"
      :title="$t('deleteStorage')"
      :text="$t('askDeleteStorage')"
      v-model="deleteItemDialog"
      @yes="deleteItem(itemId)"
    />

    <EditDialog
      v-model="editDialog"
      test-id="secretStoragesDialog"
      help-doc="secret-storage"
      :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
      :title="`${itemId === 'new' ? $t('nnew') : $t('edit')} ${itemType} Storage`"
      :max-width="450"
      @save="loadItems()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <SecretStorageForm
          :project-id="projectId"
          :item-id="itemId"
          :item-type="itemType"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <v-toolbar flat>
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="secretStorages-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title class="flex-0-1" data-testid="secretStorages-title">
        {{ $t('keyStore') }}
      </v-toolbar-title>
      <v-spacer></v-spacer>

      <!-- The menu is wider than the button: Vuetify 2 pushed it against the 12 px margin of the
           window, Vuetify 4 lines it up with the end of the button, 4 px further left. -->
      <v-menu location="bottom" :offset="[0, 4]">
        <template v-slot:activator="{ props }">
          <v-btn
            class="pr-2"
            v-bind="props"
            color="primary"
            variant="elevated"
            v-if="!locked && can(USER_PERMISSIONS.manageProjectResources)"
            data-testid="secretStorages-new"
          >
            New Storage
            <v-icon>mdi-chevron-down</v-icon>
          </v-btn>
        </template>
        <v-list class="SecretStoragesNewMenu" data-testid="secretStorages-newMenu">
          <v-list-item
            link
            @click="
              editItem('new');
              itemType = 'vault';
            "
            :disabled="!features.secret_storage_management"
            data-testid="secretStorages-new-vault"
          >
            <template v-slot:prepend>
              <v-icon>$hashicorp_vault</v-icon>
            </template>
            <v-list-item-title>Hashicorp Vault</v-list-item-title>
          </v-list-item>

          <v-list-item
            link
            @click="
              editItem('new');
              itemType = 'openbao';
            "
            :disabled="!features.secret_storage_management"
            data-testid="secretStorages-new-openbao"
          >
            <template v-slot:prepend>
              <v-icon>$openbao</v-icon>
            </template>
            <v-list-item-title>OpenBao</v-list-item-title>
          </v-list-item>

          <div
            data-testid="secretStorages-newEnterpriseGroup"
            :class="{
              SecretStoragesEnterpriseMenu:
                features.secret_storage_management && !features.secret_storage_management_ex,
            }"
            :style="{
              backgroundColor:
                features.secret_storage_management && !features.secret_storage_management_ex
                  ? $vuetify.theme.current.dark
                    ? '#3f3f3f'
                    : '#f0f0f0'
                  : '',
            }"
          >
            <v-list-item
              link
              @click="
                editItem('new');
                itemType = 'aws_sm';
              "
              :disabled="!features.secret_storage_management_ex"
              data-testid="secretStorages-new-aws_sm"
            >
              <template v-slot:prepend>
                <v-icon>$aws_sm</v-icon>
              </template>
              <v-list-item-title>AWS Secrets Manager</v-list-item-title>
            </v-list-item>

            <v-list-item
              link
              @click="
                editItem('new');
                itemType = 'azure_kv';
              "
              :disabled="!features.secret_storage_management_ex"
              data-testid="secretStorages-new-azure_kv"
            >
              <template v-slot:prepend>
                <v-icon>$azure_kv</v-icon>
              </template>
              <v-list-item-title>Azure Key Vault</v-list-item-title>
            </v-list-item>

            <v-list-item
              link
              @click="
                editItem('new');
                itemType = 'dvls';
              "
              :disabled="!features.secret_storage_management_ex"
              data-testid="secretStorages-new-dvls"
            >
              <template v-slot:prepend>
                <v-icon>$dvls</v-icon>
              </template>
              <v-list-item-title>Devolutions Server</v-list-item-title>
            </v-list-item>

            <a
              v-if="features.secret_storage_management && !features.secret_storage_management_ex"
              class="SecretStoragesEnterpriseMenu__overlay"
              href="https://semaphoreui.com/enterprise"
              target="_blank"
              data-testid="secretStorages-enterpriseLink"
            >
              <div class="SecretStoragesEnterpriseMenu__button">
                Enterprise
                <v-icon color="white" size="small" class="ml-1">mdi-arrow-right</v-icon>
              </div>
            </a>
          </div>
        </v-list>
      </v-menu>
    </v-toolbar>

    <PageTabs
      class="pl-4"
      :tabs="[
        { to: `/project/${projectId}/keys`, title: 'Keys', testId: 'keystore-keys' },
        {
          to: `/project/${projectId}/secret_storages`,
          title: 'Storages',
          testId: 'keystore-storages',
        },
      ]"
      data-testid="secretStorages-tabs"
    />

    <v-divider style="margin-top: -1px" />

    <ProFeatureEmpty
      v-if="locked"
      icon="mdi-safe"
      :title="$t('secret_storage_pro_title')"
      :text="$t('secret_storage_pro_text')"
      feature="secret_storage_management"
      :can-upgrade="isAdmin"
      :plan-tier="(systemInfo || {}).plan_tier"
      :pro-user="!!(user || {}).pro"
    >
      <div class="SecretStoragesLogos" data-testid="secretStorages-logos">
        <div
          v-for="kind in STORAGE_KINDS"
          :key="kind.type"
          class="SecretStoragesLogos__item"
          :data-testid="`secretStorages-logo-${kind.type}`"
        >
          <v-icon size="40">{{ `$${kind.type}` }}</v-icon>
          <div class="mt-2 text-body-small">{{ kind.name }}</div>
          <div v-if="kind.comingSoon" class="text-body-small text-medium-emphasis">
            {{ $t('secret_storage_coming_soon') }}
          </div>
          <div v-else-if="kind.enterprise" class="text-body-small text-medium-emphasis">
            Enterprise
          </div>
        </div>
      </div>
    </ProFeatureEmpty>

    <!-- Without the feature the storages the project already has stay listed: the plan only
         stops adding more. -->
    <v-data-table
      v-if="!locked || items.length > 0"
      :headers="headers"
      :items="items"
      hide-default-footer
      class="mt-4 SecretStoragesTable"
      :items-per-page="-1"
      data-testid="secretStorages-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.name="{ item }">
        <v-icon class="mr-3" size="small" :data-testid="`secretStorages-rowIcon-${item.type}`">
          {{ getIcon(item.type) }}
        </v-icon>

        <span class="mr-2" data-testid="secretStorages-rowName">{{ item.name }}</span>

        <v-chip
          v-if="item.readonly"
          class="SecretStoragesReadonly"
          style="transform: translateY(-1px)"
          color="info"
          size="small"
          data-testid="secretStorages-rowReadonly"
        >
          Read only
        </v-chip>
      </template>

      <template v-slot:item.type="{ item }">
        <code data-testid="secretStorages-rowType">{{ item.type }}</code>
      </template>

      <template v-slot:item.actions="{ item }">
        <v-btn-group
          density="compact"
          data-testid="secretStorages-rowActions"
        >
          <v-btn
            v-if="item.sync_enabled"
            @click="syncItem(item.id)"
            :disabled="!(item.sync_paths && item.sync_paths.length > 0)"
            data-testid="secretStorages-rowSync"
          >
            <v-icon>mdi-sync</v-icon>
          </v-btn>
          <v-btn @click="askDeleteItem(item.id)" data-testid="secretStorages-rowDelete">
            <v-icon>mdi-delete</v-icon>
          </v-btn>
          <v-btn @click="editItem(item.id)" data-testid="secretStorages-rowEdit">
            <v-icon>mdi-pencil</v-icon>
          </v-btn>
        </v-btn-group>
      </template>
    </v-data-table>
  </div>
</template>

<style scoped lang="scss">
.SecretStoragesLogos {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 24px;
}

.SecretStoragesLogos__item {
  width: 96px;
  line-height: 1.2;
}

// Not an inline style: the utility `mt-4` of Vuetify 4 has no `!important` and would lose to it.
.SecretStoragesTable {
  max-width: calc(var(--breakpoint-xl) - var(--nav-drawer-width) - 200px);
  margin: auto;
}

// The storage logos of the menu in their own colours, as the SVG icons of Vuetify 2 were (the
// grey of `.v-list-item__icon` does not touch an SVG fill); Vuetify 4 dims the icon in front of an
// item to the medium emphasis.
.v-list.SecretStoragesNewMenu :deep(.v-list-item__prepend > .v-icon) {
  opacity: 1;
}

// A disabled item (no licence) has its text in the disabled text colour and its logo as it is
// (`.theme--light.v-list-item--disabled`: color .38); Vuetify 4 fades the whole item to .6.
.v-list.SecretStoragesNewMenu :deep(.v-list-item--disabled) {
  opacity: 1;
  color: rgba(var(--v-theme-on-surface), var(--v-disabled-opacity));
}

// The small chip of Vuetify 2 is 24 px high (`$chip-sizes` small), not 26.
.SecretStoragesReadonly.v-chip {
  --v-chip-height: 24px;
}

.SecretStoragesEnterpriseMenu {
  position: relative;
  cursor: not-allowed;
}

.SecretStoragesEnterpriseMenu__overlay {
  text-decoration: none !important;
  transition: 0.3s;
  z-index: 1;
  backdrop-filter: blur(5px);
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;

  display: flex;
  justify-content: center;
  align-content: center;
  flex-wrap: wrap;
  opacity: 0;
  &:hover {
    opacity: 1;
  }
}

.SecretStoragesEnterpriseMenu__button {
  background: orange;
  color: white;
  font-weight: bold;
  border-radius: 100px;
  padding: 6px 16px;
}
</style>

<script>
import axios from 'axios';
import ItemListPageBase from '@/components/ItemListPageBase';
import SecretStorageForm from '@/components/SecretStorageForm.vue';
import PageTabs from '@/components/PageTabs.vue';
import ProFeatureEmpty from '@/components/ProFeatureEmpty.vue';
import EventBus from '@/event-bus';
import { getErrorMessage } from '@/lib/error';

// The kinds of storage the New Storage menu offers, shown on the page of a plan without them,
// and the ones still to come (`comingSoon`), which the menu does not offer yet.
// The names are product names and stay untranslated.
const STORAGE_KINDS = [
  { type: 'hashicorp_vault', name: 'HashiCorp Vault' },
  { type: 'openbao', name: 'OpenBao' },
  { type: 'aws_sm', name: 'AWS Secrets Manager', enterprise: true },
  { type: 'azure_kv', name: 'Azure Key Vault', enterprise: true },
  { type: 'dvls', name: 'Devolutions Server', enterprise: true },
  { type: 'cyberark', name: 'CyberArk', comingSoon: true },
];

export default {
  components: { SecretStorageForm, PageTabs, ProFeatureEmpty },
  mixins: [ItemListPageBase],
  data() {
    return {
      itemType: 'vault',
      STORAGE_KINDS,
    };
  },

  props: {
    systemInfo: Object,
  },

  computed: {
    features() {
      return this.systemInfo?.features || {};
    },

    // A plan without secret storages: the page shows what they give instead of an empty table.
    locked() {
      return !this.features.secret_storage_management;
    },
  },

  methods: {
    async syncItem(itemId) {
      try {
        const item = this.items.find((x) => x.id === itemId);
        await axios({
          method: 'post',
          url: `/api/project/${this.projectId}/secret_storages/${itemId}/sync`,
          data: item,
          responseType: 'json',
        });
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: 'Secrets synced successfully',
        });
        await this.loadItems();
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      }
    },

    getIcon(type) {
      switch (type) {
        case 'vault':
          return '$hashicorp_vault';
        case 'openbao':
          return '$openbao';
        case 'dvls':
          return '$dvls';
        case 'aws_sm':
          return '$aws_sm';
        case 'azure_kv':
          return '$azure_kv';
        default:
          return '';
      }
    },

    getHeaders() {
      return [
        {
          title: this.$t('name'),
          key: 'name',
          width: '60%',
        },
        {
          title: this.$t('type'),
          key: 'type',
          width: '40%',
        },
        {
          key: 'actions',
          sortable: false,
          width: '0%',
          align: 'end',
        },
      ];
    },
    getItemsUrl() {
      return `/api/project/${this.projectId}/secret_storages`;
    },
    getSingleItemUrl() {
      return `/api/project/${this.projectId}/secret_storages/${this.itemId}`;
    },
    getEventName() {
      return 'i-secret-storage';
    },
  },
};
</script>
