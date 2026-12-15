<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="item != null && keys != null"
    class="TerraformInventoryForm"
    data-testid="tfWorkspace-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="tfWorkspace-error"
    >{{ formError }}</v-alert>

    <v-text-field
      v-model="item.inventory"
      label="Workspace name"
      :rules="[v => !!v || $t('path_required')]"
      required
      :disabled="formSaving"
      data-testid="tfWorkspace-inventory"
    ></v-text-field>

    <v-select
      v-model="item.ssh_key_id"
      label="SSH key for private modules *"
      :rules="[v => !!v || 'Key is required']"
      density="compact"
      required
      :items="sshKeys"
      item-value="id"
      item-title="name"
      :disabled="formSaving"
      :menu-props="keyMenu"
      class="TerraformInventoryForm__key"
      data-testid="tfWorkspace-sshKeyId"
    ></v-select>

    <!-- One-way: a workspace that is already shared keeps the box ticked and locked -->
    <v-checkbox
      v-model="item.shared"
      label="Shared"
      hint="Several templates can be attached to it. Sharing can not be undone."
      persistent-hint
      density="compact"
      :disabled="formSaving || wasShared"
      data-testid="tfWorkspace-shared"
    ></v-checkbox>

  </v-form>
</template>
<style lang="scss">
// The dense underlined select of Vuetify 2 (`v-select dense`): 4 px over the field
// (`.v-text-field` margin-top), a 26 px line (Vuetify 4 compact: 32 px under no margin) with the
// selection 2 px down, the arrow at its top, the resting label centred on the line and the floating
// one 18 px over the resting one, scaled to .75.
.TerraformInventoryForm__key {
  margin-top: 4px;

  .v-field__input {
    min-height: 26px;
    padding-top: 2px;
  }

  .v-field__append-inner {
    padding-top: 0;
  }

  .v-field-label {
    top: 2px;
  }

  .v-field-label.v-field-label--floating {
    top: 1px;
  }
}
</style>
<script>
/* eslint-disable import/no-extraneous-dependencies,import/extensions */

import ItemFormBase from '@/components/ItemFormBase';
import axios from 'axios';

export default {
  mixins: [ItemFormBase],

  props: {
    // What the name of a workspace a template owns starts with; a shared workspace and one made
    // on the Inventory page have none.
    namePrefix: {
      type: String,
      default: '',
    },
    type: String,
    templateId: Number,
  },

  components: {
  },

  data() {
    return {
      keys: null,
      // The workspace was shared when the form loaded it: the server never takes that back.
      wasShared: false,
      // The list over the field from its top edge (the default of plugins/vuetify.js), at most
      // 304 px high (Vuetify 2 `menuProps`; Vuetify 4: 310).
      keyMenu: { location: 'top', origin: 'top', maxHeight: 304 },
    };
  },

  computed: {
    // A string key is a bare value with no login or private key, so it can not
    // authenticate a user; the picker offers only the types the executor accepts.
    sshKeys() {
      if (this.keys == null) {
        return null;
      }
      return this.keys.filter((key) => ['ssh', 'login_password', 'none'].includes(key.type));
    },
  },

  async created() {
    this.keys = (await axios({
      method: 'get',
      url: `/api/project/${this.projectId}/keys`,
      responseType: 'json',
    })).data;
  },

  methods: {
    afterLoadData() {
      this.wasShared = !!this.item.shared;
    },

    async beforeSave() {
      const shared = !!this.item.shared;
      // A shared workspace belongs to no template: it leaves its owner and the name of that
      // template goes from its own name. One that is not shared belongs to the template of the
      // page, or to none on the Inventory page: a free workspace, which a template can take.
      this.item.name = (shared ? '' : this.namePrefix) + this.item.inventory;
      this.item.type = this.type;
      this.item.shared = shared;
      this.item.template_id = shared ? null : (this.templateId ?? this.item.template_id ?? null);
    },

    async afterSave(item) {
      // A shared workspace made on the page of a template is attached to it; one that has just
      // left its owner is kept attached to it by the server.
      if (this.isNew && this.item.shared && this.templateId != null) {
        await axios({
          method: 'post',
          url: `/api/project/${this.projectId}/templates/${this.templateId}/inventory/${item.id}/attach`,
        });
      }
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/inventory`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/inventory/${this.itemId}`;
    },
  },
};
</script>
