<!-- eslint-disable vue/no-mutating-props -->
<template>
  <div>
    <v-select
      v-model="item.repository_id"
      :label="$t('repository')"
      :items="repositories"
      item-value="id"
      item-title="name"
      :rules="[v => !!v || $t('repository_required')]"
      required
      :disabled="disabled"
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
      :disabled="disabled"
      variant="outlined"
      density="compact"
      data-testid="inventorySourceForm-path"
    ></v-text-field>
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
      repositories: [],
    };
  },

  async created() {
    try {
      this.repositories = await this.loadProjectResources('repositories');
    } catch (err) {
      this.$emit('error', getErrorMessage(err));
    }
  },
};
</script>
