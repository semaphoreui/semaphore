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

      <v-select
        v-model="item.repository_id"
        :label="$t('repository')"
        :items="repositories"
        item-value="id"
        item-title="name"
        :rules="[v => !!v || $t('repository_required')]"
        required
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mb-2"
        data-testid="inventorySourceForm-repository"
      ></v-select>

      <v-text-field
        v-model.trim="item.params.path"
        dir="ltr"
        :label="$t('path')"
        :rules="[v => !!v || $t('path_required')]"
        required
        placeholder="inventory/prod.yml"
        persistent-placeholder
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        data-testid="inventorySourceForm-path"
      ></v-text-field>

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

export default {
  mixins: [ItemFormBase],

  props: {
    inventoryId: [Number, String],
  },

  emits: ['error'],

  data() {
    return {
      repositories: [],
    };
  },

  watch: {
    // A schedule turned on for the first time starts with an hour
    'item.sync_enabled': function onSchedule(on) {
      if (on && !this.validInterval(this.item.sync_interval)) this.item.sync_interval = 60;
    },
  },

  methods: {
    async beforeLoadData() {
      this.repositories = await this.loadProjectResources('repositories');
    },

    validInterval(v) {
      return Number.isInteger(v) && v >= 1 && v <= 525600;
    },

    // The interval field is hidden while the schedule is off, so a wrong value there is not sent
    beforeSave() {
      const { item } = this;
      if (!item.sync_enabled && !this.validInterval(item.sync_interval)) item.sync_interval = 0;
    },

    getNewItem() {
      return {
        name: '', type: 'git', repository_id: null, params: { path: '' }, sync_enabled: false, sync_interval: 0,
      };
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
