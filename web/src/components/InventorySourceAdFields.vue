<!-- eslint-disable vue/no-mutating-props -->
<template>
  <div data-testid="inventorySourceAd-fields">
    <v-combobox
      :model-value="item.params.servers"
      @update:model-value="item.params.servers = filled($event)"
      :label="$t('inventory_sources_ad_controllers')"
      :rules="[v => (v || []).length > 0 || $t('inventory_sources_ad_controllers_required')]"
      multiple
      chips
      closable-chips
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      placeholder="dc01.corp.example.com"
      persistent-placeholder
      data-testid="inventorySourceAd-servers"
    ></v-combobox>

    <v-autocomplete
      v-model="item.key_id"
      :label="$t('inventory_sources_ad_account')"
      :items="keys || []"
      item-value="id"
      item-title="name"
      :rules="[v => !!v || $t('inventory_sources_ad_account_required')]"
      :loading="keys == null"
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceAd-key"
    ></v-autocomplete>

    <v-combobox
      :model-value="item.params.search_bases"
      @update:model-value="item.params.search_bases = filled($event)"
      :label="$t('inventory_sources_ad_folders')"
      :hint="$t('inventory_sources_ad_folders_hint')"
      persistent-hint
      multiple
      chips
      closable-chips
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      placeholder="OU=Servers,DC=corp,DC=example,DC=com"
      persistent-placeholder
      data-testid="inventorySourceAd-searchBases"
    ></v-combobox>

    <v-select
      v-model="item.params.windows_connection"
      :label="$t('inventory_sources_ad_windows_connection')"
      :items="connections"
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceAd-windowsConnection"
    ></v-select>

    <v-expansion-panels variant="accordion" class="mb-2">
      <v-expansion-panel data-testid="inventorySourceAd-advanced">
        <v-expansion-panel-title>{{ $t('inventory_sources_ad_advanced') }}</v-expansion-panel-title>
        <v-expansion-panel-text>
          <v-select
            v-model="item.params.encryption"
            :label="$t('inventory_sources_ad_encryption')"
            :items="encryptions"
            :disabled="disabled"
            variant="outlined"
            density="compact"
            class="mt-2 mb-2"
            data-testid="inventorySourceAd-encryption"
          ></v-select>

          <v-textarea
            v-model="item.params.ca_cert"
            dir="ltr"
            :label="$t('inventory_sources_ad_ca_cert')"
            placeholder="-----BEGIN CERTIFICATE-----"
            persistent-placeholder
            rows="3"
            auto-grow
            :disabled="disabled"
            variant="outlined"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceAd-caCert"
          ></v-textarea>

          <v-checkbox
            v-model="item.params.include_disabled"
            :label="$t('inventory_sources_ad_include_disabled')"
            :disabled="disabled"
            hide-details
            density="compact"
            class="mb-4"
            data-testid="inventorySourceAd-includeDisabled"
          ></v-checkbox>

          <v-text-field
            v-model.trim="item.params.filter"
            dir="ltr"
            :label="$t('inventory_sources_ad_filter')"
            placeholder="(objectCategory=computer)"
            persistent-placeholder
            :disabled="disabled"
            variant="outlined"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceAd-filter"
          ></v-text-field>

          <v-text-field
            v-model.trim="item.params.host_name_attribute"
            dir="ltr"
            :label="$t('inventory_sources_ad_host_name_attribute')"
            placeholder="dNSHostName"
            persistent-placeholder
            :disabled="disabled"
            variant="outlined"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceAd-hostNameAttribute"
          ></v-text-field>

          <v-combobox
            :model-value="item.params.extra_attributes"
            @update:model-value="item.params.extra_attributes = filled($event)"
            :label="$t('inventory_sources_ad_extra_attributes')"
            multiple
            chips
            closable-chips
            :disabled="disabled"
            variant="outlined"
            density="compact"
            placeholder="description"
            persistent-placeholder
            data-testid="inventorySourceAd-extraAttributes"
          ></v-combobox>
        </v-expansion-panel-text>
      </v-expansion-panel>
    </v-expansion-panels>
  </div>
</template>
<script>
import ProjectMixin from '@/components/ProjectMixin';
import { getErrorMessage } from '@/lib/error';

export default {
  mixins: [ProjectMixin],

  emits: ['error'],

  props: {
    item: Object,
    disabled: Boolean,
  },

  data() {
    return {
      keys: null,
    };
  },

  computed: {
    connections() {
      return [
        { title: 'WinRM (5985)', value: 'winrm' },
        { title: 'SSH', value: 'ssh' },
        { title: this.$t('inventory_sources_ad_connection_none'), value: 'none' },
      ];
    },

    encryptions() {
      return [
        { title: 'LDAPS (636)', value: 'ldaps' },
        { title: 'StartTLS (389)', value: 'starttls' },
      ];
    },
  },

  methods: {
    // A chip of spaces is dropped as it is entered
    filled(values) {
      return values.map((value) => value.trim()).filter(Boolean);
    },
  },

  async created() {
    try {
      const keys = await this.loadProjectResources('keys');
      this.keys = keys.filter((key) => key.type === 'login_password');
    } catch (err) {
      this.keys = [];
      this.$emit('error', getErrorMessage(err));
    }
  },
};
</script>
