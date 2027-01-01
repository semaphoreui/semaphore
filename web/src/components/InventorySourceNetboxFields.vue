<!-- eslint-disable vue/no-mutating-props -->
<template>
  <div data-testid="inventorySourceNetbox-fields">
    <v-text-field
      v-model.trim="item.params.url"
      :label="$t('inventory_sources_netbox_url')"
      :rules="[v => !!v || $t('inventory_sources_netbox_url_required')]"
      placeholder="https://netbox.example.com"
      persistent-placeholder
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceNetbox-url"
    ></v-text-field>

    <v-autocomplete
      v-model="item.key_id"
      :label="$t('inventory_sources_netbox_token')"
      :items="keys || []"
      item-value="id"
      item-title="name"
      :rules="[v => !!v || $t('inventory_sources_netbox_token_required')]"
      :loading="keys == null"
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceNetbox-key"
    ></v-autocomplete>

    <v-radio-group
      v-model="item.params.include"
      :label="$t('inventory_sources_netbox_include')"
      :disabled="disabled"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceNetbox-include"
    >
      <v-radio :label="$t('inventory_sources_netbox_include_all')" value="all"></v-radio>
      <v-radio :label="$t('inventory_sources_netbox_include_devices')" value="devices"></v-radio>
      <v-radio
        :label="$t('inventory_sources_netbox_include_virtual_machines')"
        value="virtual_machines"
      ></v-radio>
    </v-radio-group>

    <div class="mb-1">{{ $t('inventory_sources_netbox_filters') }}</div>
    <div
      v-for="(row, i) in item.params.filters"
      :key="i"
      class="d-flex align-start"
    >
      <v-combobox
        v-model="row.name"
        :items="filterNames"
        :label="$t('inventory_sources_netbox_filter_name')"
        :rules="[v => !blank(v) || blank(row.value) || $t('value_required')]"
        :disabled="disabled"
        variant="outlined"
        density="compact"
        class="mr-2"
        :data-testid="`inventorySourceNetbox-filterName-${i}`"
      ></v-combobox>
      <v-text-field
        v-model="row.value"
        :label="$t('inventory_sources_netbox_filter_value')"
        :rules="[v => !blank(v) || blank(row.name) || $t('value_required')]"
        :disabled="disabled"
        variant="outlined"
        density="compact"
        :data-testid="`inventorySourceNetbox-filterValue-${i}`"
      ></v-text-field>
      <IconButton
        icon="mdi-close"
        :label="$t('inventory_sources_netbox_remove')"
        density="comfortable"
        :disabled="disabled"
        :data-testid="`inventorySourceNetbox-filterRemove-${i}`"
        @click="item.params.filters.splice(i, 1)"
      />
    </div>
    <v-btn
      variant="text"
      prepend-icon="mdi-plus"
      :disabled="disabled"
      class="mb-2"
      data-testid="inventorySourceNetbox-filterAdd"
      @click="item.params.filters.push({ name: '', value: '' })"
    >{{ $t('inventory_sources_netbox_filter_add') }}</v-btn>

    <v-combobox
      :model-value="item.params.group_by"
      @update:model-value="item.params.group_by = filled($event)"
      :label="$t('inventory_sources_netbox_group_by')"
      :items="groupings"
      multiple
      chips
      closable-chips
      :disabled="disabled"
      variant="outlined"
      density="compact"
      class="mb-2"
      data-testid="inventorySourceNetbox-groupBy"
    ></v-combobox>

    <v-expansion-panels variant="accordion" class="mb-2">
      <v-expansion-panel data-testid="inventorySourceNetbox-advanced">
        <v-expansion-panel-title>
          {{ $t('inventory_sources_netbox_advanced') }}
        </v-expansion-panel-title>
        <v-expansion-panel-text eager>
          <v-checkbox
            :model-value="!item.params.skip_tls_verify"
            @update:model-value="item.params.skip_tls_verify = !$event"
            :label="$t('inventory_sources_netbox_verify_certificate')"
            :disabled="disabled"
            hide-details
            density="compact"
            class="mt-2 mb-2"
            data-testid="inventorySourceNetbox-verifyCertificate"
          ></v-checkbox>

          <v-textarea
            v-model="item.params.ca_cert"
            :label="$t('inventory_sources_netbox_ca_cert')"
            placeholder="-----BEGIN CERTIFICATE-----"
            persistent-placeholder
            rows="3"
            auto-grow
            :disabled="disabled || item.params.skip_tls_verify"
            variant="outlined"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceNetbox-caCert"
          ></v-textarea>

          <v-radio-group
            v-model="item.params.address"
            :label="$t('inventory_sources_netbox_address')"
            :disabled="disabled"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceNetbox-address"
          >
            <v-radio
              :label="$t('inventory_sources_netbox_address_primary')"
              value="primary"
            ></v-radio>
            <v-radio :label="$t('inventory_sources_netbox_address_oob')" value="oob"></v-radio>
          </v-radio-group>

          <v-radio-group
            :model-value="ownHostName"
            @update:model-value="setOwnHostName($event)"
            :label="$t('inventory_sources_netbox_host_name')"
            :disabled="disabled"
            density="compact"
            data-testid="inventorySourceNetbox-hostName"
          >
            <v-radio
              :label="$t('inventory_sources_netbox_host_name_record')"
              :value="false"
            ></v-radio>
            <v-radio
              :label="$t('inventory_sources_netbox_host_name_field')"
              :value="true"
            ></v-radio>
          </v-radio-group>
          <v-text-field
            v-if="ownHostName"
            v-model.trim="item.params.host_name_field"
            :label="$t('inventory_sources_netbox_host_name_path')"
            :rules="[v => !!v || $t('value_required')]"
            placeholder="custom_fields.fqdn"
            persistent-placeholder
            :disabled="disabled"
            variant="outlined"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceNetbox-hostNameField"
          ></v-text-field>

          <v-checkbox
            v-model="item.params.network_os"
            :label="$t('inventory_sources_netbox_network_os')"
            :disabled="disabled"
            hide-details
            density="compact"
            data-testid="inventorySourceNetbox-networkOs"
          ></v-checkbox>

          <v-checkbox
            v-model="item.params.config_context"
            :label="$t('inventory_sources_netbox_config_context')"
            :disabled="disabled"
            hide-details
            density="compact"
            data-testid="inventorySourceNetbox-configContext"
          ></v-checkbox>

          <v-checkbox
            v-model="item.params.plural_names"
            :label="$t('inventory_sources_netbox_plural_names')"
            :hint="$t('inventory_sources_netbox_plural_names_hint')"
            persistent-hint
            :disabled="disabled"
            density="compact"
            class="mb-2"
            data-testid="inventorySourceNetbox-pluralNames"
          ></v-checkbox>

          <v-checkbox
            v-model="item.params.raw_group_names"
            :label="$t('inventory_sources_netbox_raw_group_names')"
            :hint="$t('inventory_sources_netbox_raw_group_names_hint')"
            persistent-hint
            :disabled="disabled"
            density="compact"
            class="mb-4"
            data-testid="inventorySourceNetbox-rawGroupNames"
          ></v-checkbox>

          <div class="mb-1">{{ $t('inventory_sources_netbox_variables') }}</div>
          <div
            v-for="(row, i) in item.params.variables"
            :key="i"
            class="d-flex align-start"
          >
            <v-text-field
              v-model="row.name"
              :label="$t('inventory_sources_netbox_variable_name')"
              :rules="[v => !blank(v) || blank(row.path) || $t('value_required')]"
              placeholder="bgp_asn"
              persistent-placeholder
              :disabled="disabled"
              variant="outlined"
              density="compact"
              class="mr-2"
              :data-testid="`inventorySourceNetbox-variableName-${i}`"
            ></v-text-field>
            <v-text-field
              v-model="row.path"
              :label="$t('inventory_sources_netbox_variable_path')"
              :rules="[v => !blank(v) || blank(row.name) || $t('value_required')]"
              placeholder="custom_fields.asn"
              persistent-placeholder
              :disabled="disabled"
              variant="outlined"
              density="compact"
              :data-testid="`inventorySourceNetbox-variablePath-${i}`"
            ></v-text-field>
            <IconButton
              icon="mdi-close"
              :label="$t('inventory_sources_netbox_remove')"
              density="comfortable"
              :disabled="disabled"
              :data-testid="`inventorySourceNetbox-variableRemove-${i}`"
              @click="item.params.variables.splice(i, 1)"
            />
          </div>
          <v-btn
            variant="text"
            prepend-icon="mdi-plus"
            :disabled="disabled"
            data-testid="inventorySourceNetbox-variableAdd"
            @click="item.params.variables.push({ name: '', path: '' })"
          >{{ $t('inventory_sources_netbox_variable_add') }}</v-btn>
        </v-expansion-panel-text>
      </v-expansion-panel>
    </v-expansion-panels>
  </div>
</template>
<script>
import ProjectMixin from '@/components/ProjectMixin';
import { getErrorMessage } from '@/lib/error';
import IconButton from '@/design-system/components/IconButton.vue';

export default {
  components: { IconButton },

  mixins: [ProjectMixin],

  emits: ['error'],

  props: {
    item: Object,
    disabled: Boolean,
  },

  data() {
    return {
      keys: null,
      ownHostName: !!this.item.params.host_name_field,
      filterNames: ['status', 'has_primary_ip', 'role', 'tag', 'site', 'tenant', 'platform'],
      groupings: [
        'site', 'role', 'platform', 'tenant', 'tag', 'device_type', 'manufacturer', 'status',
        'region', 'site_group', 'location', 'rack', 'cluster', 'cluster_type', 'cluster_group',
        'is_virtual',
      ],
    };
  },

  watch: {
    // The form is reused for another source, which brings its own params
    'item.params': function onParams(params) {
      this.ownHostName = !!params?.host_name_field;
    },
  },

  methods: {
    // A row with one part filled would be dropped, a lost filter makes the source read every record
    blank(value) {
      return !(value ?? '').trim();
    },

    // A chip of spaces is dropped as it is entered
    filled(values) {
      return values.map((value) => (value ?? '').trim()).filter(Boolean);
    },

    // The record name is the default, so the field is forgotten when it is chosen
    setOwnHostName(own) {
      this.ownHostName = own;
      // eslint-disable-next-line vue/no-mutating-props
      if (!own) this.item.params.host_name_field = '';
    },
  },

  async created() {
    try {
      const keys = await this.loadProjectResources('keys');
      this.keys = keys.filter((key) => key.type === 'string');
    } catch (err) {
      this.keys = [];
      this.$emit('error', getErrorMessage(err));
    }
  },
};
</script>
