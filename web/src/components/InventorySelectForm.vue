<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="items != null"
    class="InventorySelectForm"
    data-testid="workspaceSelect-form"
    :data-state="formError ? 'error' : 'ready'"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="workspaceSelect-error"
    >{{ formError }}
    </v-alert>

    <v-select
      variant="underlined"
      density="default"
      :rules="[v => !!v || $t('inventory_required')]"
      :items="items"
      v-model="itemId"
      label="Workspace"
      item-value="id"
      item-title="name"
      :menu-props="underlinedMenu"
      data-testid="workspaceSelect-inventoryId"
    />
  </v-form>
</template>
<script>
/* eslint-disable import/no-extraneous-dependencies,import/extensions */

import axios from 'axios';
import { getErrorMessage } from '@/lib/error';

export default {

  props: {
    app: String,
    projectId: Number,
    // The workspaces already attached to the template the list is for.
    excludeIds: {
      type: Array,
      default: () => [],
    },
    needSave: Boolean,
    needReset: Boolean,
  },

  components: {},

  emits: ['error', 'save'],

  watch: {
    async needSave(val) {
      if (val) {
        await this.save();
      }
    },
    async needReset(val) {
      if (val) {
        await this.reset();
      }
    },
  },

  data() {
    return {
      itemId: null,
      items: null,
      formValid: false,
      formError: null,
      // The list of an underlined select opens over the input, below the label (Vuetify 2: the
      // menu covers `.v-input__slot`, 16 px under the top of the field), not over the label;
      // at most 304 px high (Vuetify 2 `menuProps`; Vuetify 4: 310).
      underlinedMenu: {
        location: 'top', origin: 'top', offset: -16, maxHeight: 304,
      },
    };
  },

  async created() {
    await this.loadData();
  },

  methods: {
    async loadData() {
      this.formError = null;
      try {
        // The workspaces of the app in the project. Each can be attached to several templates,
        // so only those the template already has are left out.
        this.items = (await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/inventory?app=${this.app}`,
          responseType: 'json',
        })).data.filter((inventory) => !this.excludeIds.includes(inventory.id));
      } catch (err) {
        this.formError = getErrorMessage(err);
        this.$emit('error', {
          message: this.formError,
        });
      }
    },

    async reset() {
      this.itemId = null;
      this.formError = null;
      if (this.$refs.form) {
        this.$refs.form.resetValidation();
      }
      await this.loadData();
    },

    async save() {
      this.formError = null;

      const { valid } = await this.$refs.form.validate();
      if (!valid) {
        this.$emit('error', {});
        return null;
      }

      this.$emit('save', {
        itemId: this.itemId,
      });

      return this.itemId;
    },

  },
};
</script>
