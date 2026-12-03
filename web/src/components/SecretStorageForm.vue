<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="item != null"
    data-testid="secretStorage-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      type="error"
      class="mb-6"
      closable
      data-testid="secretStorage-error"
    >{{ formError }} </v-alert>

    <v-text-field
      v-model="item.name"
      :label="$t('name')"
      :rules="[(v) => !!v || $t('name_required')]"
      required
      :disabled="formSaving"
      data-testid="secretStorage-name"
      variant="outlined"
      density="compact"
    ></v-text-field>

    <v-text-field
      v-if="item.type !== 'aws_sm' && item.type !== 'azure_kv'"
      v-model="item.params.url"
      dir="ltr"
      :label="$t('Server URL')"
      :disabled="formSaving"
      :rules="[(v) => !!v || $t('url_required')]"
      required
      data-testid="secretStorage-vaultURL"
      variant="outlined"
      density="compact"
    ></v-text-field>

    <div
      v-if="item.type === 'vault' || item.type === 'openbao'"
      data-testid="secretStorage-vaultFields"
    >
      <v-text-field
        v-model="item.params.mount"
        :label="$t('Mount')"
        hint="'secret' by default"
        :disabled="formSaving"
        data-testid="secretStorage-vaultMount"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-text-field
        v-model="item.params.namespace"
        :label="$t('Namespace')"
        :hint="item.type === 'openbao'
          ? 'OpenBao namespaces (v2.3+)'
          : 'For Vault Enterprise and HCP Dedicated only'"
        :disabled="formSaving"
        data-testid="secretStorage-vaultNamespace"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <SecretSourceToggle
        v-model="secretStorage"
        :label="$t('secretStorageToken')"
        :disabled="formSaving"
      />

      <v-text-field
        v-if="secretStorage === 'database'"
        class="masked-secret-input"
        v-model="item.secret"
        :label="$t('secretStorageToken')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('token_required')]"
        required
        data-testid="secretStorage-vaultToken"
        variant="outlined"
        density="compact"
        append-inner-icon="mdi-lock"
      ></v-text-field>

      <v-text-field
        v-else
        v-model="item.secret"
        :label="secretStorage === 'env' ? $t('secretSourceEnvName') : $t('secretSourceFilePath')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('envvar_required')]"
        required
        data-testid="secretStorage-vaultTokenSource"
        variant="outlined"
        density="compact"
      ></v-text-field>
    </div>

    <div v-else-if="item.type === 'dvls'" data-testid="secretStorage-dvlsFields">
      <v-checkbox
        class="pt-0 mb-2"
        style="margin-top: -5px"
        v-model="item.params.insecure_tls"
        label="Skip TLS certificate verification (insecure)"
        :disabled="formSaving"
        data-testid="secretStorage-dvlsInsecureTls"
      />

      <v-text-field
        v-model="item.params.vault_id"
        :label="$t('Vault ID')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('key_required')]"
        required
        data-testid="secretStorage-dvlsKey"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-text-field
        v-model="item.params.app_key"
        :label="$t('App Key')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('key_required')]"
        required
        data-testid="secretStorage-dvlsAppKey"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <SecretSourceToggle
        v-model="secretStorage"
        :label="$t('secretStorageAppSecret')"
        :disabled="formSaving"
      />

      <v-text-field
        v-if="secretStorage === 'database'"
        class="TextInput TextInput--no-legend masked-secret-input"
        v-model="item.secret"
        :label="$t('Secret')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('secret_required')]"
        required
        data-testid="secretStorage-dvlsSecret"
        variant="outlined"
        density="compact"
        append-inner-icon="mdi-lock"
      ></v-text-field>

      <v-text-field
        v-else
        class="TextInput TextInput--no-legend"
        v-model="item.secret"
        :label="secretStorage === 'env' ? $t('secretSourceEnvName') : $t('secretSourceFilePath')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('envvar_required')]"
        required
        data-testid="secretStorage-dvlsEnv"
        variant="outlined"
        density="compact"
      ></v-text-field>
    </div>

    <div v-else-if="item.type === 'aws_sm'" data-testid="secretStorage-awsFields">
      <v-text-field
        v-model="item.params.region"
        :label="$t('awsRegion')"
        :disabled="formSaving"
        :rules="[(v) => !!v || $t('awsRegionRequired')]"
        required
        placeholder="us-east-1"
        data-testid="secretStorage-awsRegion"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-text-field
        v-model="item.params.endpoint_url"
        dir="ltr"
        :label="$t('awsEndpointUrl')"
        :disabled="formSaving"
        :hint="$t('awsEndpointHint')"
        data-testid="secretStorage-awsEndpointURL"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-checkbox
        class="pt-0 mb-2"
        style="margin-top: -5px"
        v-model="item.params.use_iam_role"
        :label="$t('awsUseIamRole')"
        :disabled="formSaving"
        data-testid="secretStorage-awsUseIamRole"
      />

      <div
        :class="{ 'aws-credentials--inactive': useIamRole }"
        data-testid="secretStorage-awsCredentials"
      >
        <v-text-field
          v-model="item.params.access_key_id"
          :label="$t('awsAccessKeyId')"
          :disabled="formSaving || useIamRole"
          :rules="[(v) => !!v || useIamRole || $t('awsAccessKeyIdRequired')]"
          required
          data-testid="secretStorage-awsAccessKeyId"
          variant="outlined"
          density="compact"
        ></v-text-field>

        <SecretSourceToggle
          v-model="secretStorage"
          :label="$t('awsSecretKey')"
          :disabled="formSaving || useIamRole"
        />

        <v-text-field
          v-if="secretStorage === 'database'"
          class="TextInput TextInput--no-legend masked-secret-input"
          v-model="item.secret"
          :label="$t('awsSecretAccessKey')"
          :disabled="formSaving || useIamRole"
          :rules="[(v) => !!v || !awsSecretRequired || $t('awsSecretAccessKeyRequired')]"
          required
          data-testid="secretStorage-awsSecretKey"
          variant="outlined"
          density="compact"
          append-inner-icon="mdi-lock"
        ></v-text-field>

        <v-text-field
          v-else
          class="TextInput TextInput--no-legend"
          v-model="item.secret"
          :label="secretStorage === 'env' ? $t('secretSourceEnvName') : $t('secretSourceFilePath')"
          :disabled="formSaving || useIamRole"
          :rules="[(v) => !!v || !awsSecretRequired || $t('envvar_required')]"
          required
          data-testid="secretStorage-awsSecretKeySource"
          variant="outlined"
          density="compact"
        ></v-text-field>
      </div>
    </div>

    <div v-else-if="item.type === 'azure_kv'" data-testid="secretStorage-azureFields">
      <v-text-field
        v-model="item.params.vault_url"
        dir="ltr"
        label="Vault URL"
        :disabled="formSaving"
        :rules="[(v) => !!v || 'Vault URL is required']"
        required
        placeholder="https://my-vault.vault.azure.net"
        data-testid="secretStorage-azureVaultURL"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-text-field
        v-model="item.params.tenant_id"
        label="Tenant ID"
        :disabled="formSaving"
        :rules="[(v) => !!v || 'Tenant ID is required']"
        required
        data-testid="secretStorage-azureTenantId"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <v-text-field
        v-model="item.params.client_id"
        label="Client ID"
        :disabled="formSaving"
        :rules="[(v) => !!v || 'Client ID is required']"
        required
        data-testid="secretStorage-azureClientId"
        variant="outlined"
        density="compact"
      ></v-text-field>

      <SecretSourceToggle
        v-model="secretStorage"
        :label="$t('secretStorageClientSecret')"
        :disabled="formSaving"
      />

      <v-text-field
        v-if="secretStorage === 'database'"
        class="TextInput TextInput--no-legend masked-secret-input"
        v-model="item.secret"
        :label="$t('secretStorageClientSecret')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || 'Client Secret is required']"
        required
        data-testid="secretStorage-azureClientSecret"
        variant="outlined"
        density="compact"
        append-inner-icon="mdi-lock"
      ></v-text-field>

      <v-text-field
        v-else
        class="TextInput TextInput--no-legend"
        v-model="item.secret"
        :label="secretStorage === 'env' ? $t('secretSourceEnvName') : $t('secretSourceFilePath')"
        :disabled="formSaving"
        :rules="[(v) => !!v || itemId !== 'new' || $t('envvar_required')]"
        required
        data-testid="secretStorage-azureClientSecretSource"
        variant="outlined"
        density="compact"
      ></v-text-field>
    </div>

    <v-checkbox
      v-model="item.readonly"
      :label="$t('Read only')"
      :disabled="formSaving"
      hide-details
      style="position: absolute; bottom: 15px; margin: 0; inset-inline-start: 25px"
      data-testid="secretStorage-readonly"
    />

    <div class="d-flex items-center justify-space-between">
      <v-checkbox
        class="mt-0"
        v-model="item.sync_enabled"
        :label="$t('Sync keys enabled')"
        :disabled="formSaving"
        data-testid="secretStorage-syncEnabled"
      />

      <v-btn
        style="margin-right: -10px"
        variant="text"
        color="primary"
        @click="syncSettingsDialog = true"
        :disabled="formSaving"
        v-if="item.sync_enabled"
        data-testid="secretStorage-syncPaths"
      >
        <v-icon start>mdi-cog-sync</v-icon>
        Sync paths
        <v-chip
          class="ml-2 SecretStorageSyncPathsCount"
          variant="outlined"
          style="transform: translateY(-1px)"
          color="primary"
          size="small"
          data-testid="secretStorage-syncPathsCount"
        >
          {{ item.sync_paths.length }}</v-chip
        >
      </v-btn>
    </div>

    <HelpDialog
      v-model="syncSettingsDialog"
      help-doc="secret-sync-paths"
      max-width="500"
      persistent
      v-slot="{ docs }"
    >
      <v-card data-testid="secretStorageSyncDialog">
        <v-card-title class="d-flex align-center" data-testid="secretStorageSyncDialog-title">
          Sync paths
          <v-spacer></v-spacer>
          <HelpButton
            v-if="docs.available"
            :open="docs.open"
            data-testid="secretStorageSyncDialog-docs"
            @click="docs.toggle()"
          />
        </v-card-title>
        <v-card-text class="pt-4 pb-0">
          <v-text-field
            style="width: 140px"
            v-if="item.sync_enabled"
            v-model.number="item.sync_interval"
            min="0"
            :label="$t('Auto-sync interval')"
            persistent-hint
            :disabled="formSaving"
            suffix="minutes"
            class="SecretStorageSyncInterval"
            data-testid="secretStorageSync-syncInterval"
            variant="outlined"
            density="compact"
          ></v-text-field>

          <SecretStorageSyncOptionsForm
            v-model="item.sync_paths"
            data-testid="secretStorageSync-paths"
          />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn
            variant="text"
            color="blue-darken-1"
            @click="syncSettingsDialog = false"
            data-testid="secretStorageSyncDialog-close"
          >
            {{ $t('close') }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </HelpDialog>
  </v-form>
</template>
<script>
import ItemFormBase from '@/components/ItemFormBase';
import SecretStorageSyncOptionsForm from '@/components/SecretStorageSyncOptionsForm.vue';
import SecretSourceToggle from '@/components/SecretSourceToggle.vue';
import HelpButton from '@/components/HelpButton.vue';
import HelpDialog from '@/components/HelpDialog.vue';

export default {
  components: {
    SecretStorageSyncOptionsForm, SecretSourceToggle, HelpButton, HelpDialog,
  },

  props: {
    itemType: String,
  },

  mixins: [ItemFormBase],

  data() {
    return {
      secretStorage: 'database',
      secretStorageReady: false,
      syncSettingsDialog: false,
      // IAM role state of the storage at load time.
      initialUseIamRole: false,
    };
  },

  methods: {
    getNewItem() {
      return {
        sync_enabled: false,
        sync_interval: 0,
        sync_paths: [],
        params: {},
      };
    },

    afterLoadData() {
      if (!this.item.params) {
        this.item.params = {};
      }

      if (!this.item.sync_paths) {
        this.item.sync_paths = [];
      }

      if (this.itemId === 'new') {
        this.item.type = this.itemType;
      }

      if (this.item.type === 'aws_sm' && this.item.params.use_iam_role === undefined) {
        // Storages created before the IAM role option always had an access key.
        const useIamRole = this.itemId !== 'new' && !this.item.params.access_key_id;
        this.item.params.use_iam_role = useIamRole;
      }

      this.initialUseIamRole = !!this.item.params.use_iam_role;

      this.secretStorageReady = false;
      this.secretStorage = this.item.source_storage_type || 'database';
      this.$nextTick(() => {
        this.secretStorageReady = true;
      });
    },

    beforeSave() {
      if (this.useIamRole) {
        // Credentials are taken from the environment, don't send the disabled
        // secret fields to the server.
        this.item.secret = '';
        this.item.source_storage_type = undefined;
      }
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/secret_storages`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/secret_storages/${this.itemId}`;
    },
  },

  computed: {
    useIamRole() {
      return this.item?.params?.use_iam_role;
    },

    awsSecretRequired() {
      if (this.useIamRole) {
        return false;
      }

      // Switching the IAM role off removes the previously stored credentials,
      // so a new secret must be provided.
      return this.itemId === 'new' || this.initialUseIamRole;
    },
  },

  watch: {
    secretStorage(value, oldValue) {
      this.item.source_storage_type = value === 'database' ? undefined : value;

      if (!this.secretStorageReady || value === oldValue) {
        return;
      }

      this.item.secret = '';
    },
  },
};
</script>
<style lang="scss" scoped>
.aws-credentials--inactive {
  position: relative;
  &::after {
    content: "";
    position: absolute;
    background: white;
    left: 0;
    right: 0;
    top: 0;
    bottom: 0;
    opacity: 0.65;
  }
}

// The path counter: the small chip of Vuetify 2 is 24 px high (`$chip-sizes` small), not 26.
.SecretStorageSyncPathsCount.v-chip {
  --v-chip-height: 24px;
}

// The "minutes" suffix in the field text colour (`.theme--light.v-input input`: .87), not the
// secondary colour of Vuetify 4.
.SecretStorageSyncInterval :deep(.v-field:not(.v-field--disabled) .v-text-field__suffix) {
  color: rgba(var(--v-theme-on-surface), var(--v-high-emphasis-opacity));
}

.v-theme--dark {
  .aws-credentials--inactive {
    position: relative;
    &::after {
      background: #1E1E1E;
    }
  }
}

</style>
