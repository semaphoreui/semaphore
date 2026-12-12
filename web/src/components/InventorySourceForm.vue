<template>
  <v-form
    ref="form"
    v-model="formValid"
    data-testid="inventorySourceForm-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="inventorySourceForm-error"
    >{{ formError }}</v-alert>

    <template v-if="item != null">
      <v-text-field
        v-model.trim="item.name"
        :label="$t('name')"
        :rules="[v => !!v || $t('name_required')]"
        required
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mb-2"
        data-testid="inventorySourceForm-name"
      ></v-text-field>

      <InventorySourceGitFields
        v-if="item.type === 'git'"
        :item="item"
        :project-id="projectId"
        :disabled="formSaving"
        @error="formError = $event"
      />

      <InventorySourceAdFields
        v-else-if="item.type === 'active_directory'"
        :item="item"
        :project-id="projectId"
        :disabled="formSaving"
        @error="formError = $event"
      />

      <v-checkbox
        v-model="item.sync_enabled"
        :label="$t('inventory_sources_sync_enabled')"
        :disabled="formSaving"
        hide-details
        density="compact"
        data-testid="inventorySourceForm-syncEnabled"
      ></v-checkbox>

      <v-text-field
        v-if="item.sync_enabled"
        v-model.number="item.sync_interval"
        type="number"
        min="1"
        max="525600"
        :label="$t('inventory_sources_sync_interval')"
        :suffix="$t('inventory_sources_minutes')"
        :rules="[v => validInterval(v) || $t('inventory_sources_sync_interval_invalid')]"
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mt-2"
        style="width: 200px"
        data-testid="inventorySourceForm-syncInterval"
      ></v-text-field>
    </template>
  </v-form>
</template>
<script>
import ItemFormBase from '@/components/ItemFormBase';
import InventorySourceGitFields from '@/components/InventorySourceGitFields.vue';
import InventorySourceAdFields from '@/components/InventorySourceAdFields.vue';

const AD_DEFAULTS = { encryption: 'ldaps', windows_connection: 'winrm' };
const AD_LISTS = { servers: [], search_bases: [], extra_attributes: [] };

export default {
  mixins: [ItemFormBase],

  components: { InventorySourceGitFields, InventorySourceAdFields },

  props: {
    inventoryId: [Number, String],
    // The type of a new source, an existing one keeps its own
    type: { type: String, default: 'git' },
  },

  emits: ['error'],

  watch: {
    // A schedule turned on for the first time starts with an hour
    'item.sync_enabled': function onSchedule(on) {
      if (on && !this.validInterval(this.item.sync_interval)) this.item.sync_interval = 60;
    },
  },

  methods: {
    afterLoadData() {
      if (this.item.type === 'active_directory') {
        this.item.params = { ...AD_LISTS, ...AD_DEFAULTS, ...this.item.params };
      }
    },

    validInterval(v) {
      return Number.isInteger(v) && v >= 1 && v <= 525600;
    },

    // The interval field is hidden while the schedule is off, so a wrong value there is not sent
    beforeSave() {
      const { item } = this;
      if (!item.sync_enabled && !this.validInterval(item.sync_interval)) item.sync_interval = 0;
    },

    // A directory source sends no params that are empty or at their default, a list is trimmed
    save() {
      if (!this.item || this.item.type !== 'active_directory') return ItemFormBase.methods.save.call(this);
      const params = {};
      Object.entries(this.item.params).forEach(([key, value]) => {
        let v = typeof value === 'string' ? value.trim() : value;
        if (Array.isArray(v)) v = v.map((x) => x.trim()).filter(Boolean);
        if (v !== '' && v !== false && v !== AD_DEFAULTS[key] && !(Array.isArray(v) && v.length === 0)) params[key] = v;
      });
      return ItemFormBase.methods.save.call(this, { params });
    },

    getNewItem() {
      const item = {
        name: '', type: this.type, sync_enabled: false, sync_interval: 0,
      };
      if (this.type === 'active_directory') {
        item.key_id = null;
        item.params = { ...AD_LISTS, ...AD_DEFAULTS };
      } else {
        item.repository_id = null;
        item.params = { path: '' };
      }
      return item;
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/inventory/${this.inventoryId}/sources`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/inventory/${this.inventoryId}/sources/${this.itemId}`;
    },
  },
};
</script>
