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
      variant="underlined"
      density="default"
      v-model="item.inventory"
      label="Workspace name"
      :rules="[v => !!v || $t('path_required')]"
      required
      :disabled="formSaving"
      data-testid="tfWorkspace-inventory"
      @update:model-value="followWorkspaceName()"
    ></v-text-field>

    <!-- Follows the workspace name until it is typed over; left empty, it is that name again,
      shown as the placeholder -->
    <v-text-field
      variant="underlined"
      density="default"
      v-model="item.name"
      label="Display name"
      :placeholder="defaultName"
      :persistent-placeholder="!!defaultName"
      :disabled="formSaving"
      data-testid="tfWorkspace-name"
      @update:model-value="nameFollows = false"
    ></v-text-field>

    <v-select
      variant="underlined"
      v-model="item.ssh_key_id"
      label="SSH key for private modules *"
      :rules="[v => !!v || 'Key is required']"
      required
      :items="sshKeys"
      item-value="id"
      item-title="name"
      :disabled="formSaving"
      :menu-props="keyMenu"
      class="TerraformInventoryForm__key"
      data-testid="tfWorkspace-sshKeyId"
    ></v-select>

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
    type: String,
    // The template of the page the form is on: a workspace created there is attached to it.
    // The Inventory page gives none.
    templateId: Number,
  },

  components: {
  },

  data() {
    return {
      keys: null,
      // The id of the workspace this form has created for its template. The save goes on to
      // attach it, and that can fail: the next save then saves and attaches this workspace, and
      // does not create another one.
      createdId: null,
      // The display name is the default one, so it changes with the workspace name; a name the
      // user typed stays as typed.
      nameFollows: true,
      // The list over the field from its top edge (the default of plugins/vuetify.js), at most
      // 304 px high (Vuetify 2 `menuProps`; Vuetify 4: 310).
      keyMenu: { location: 'top', origin: 'top', maxHeight: 304 },
    };
  },

  computed: {
    // Over the one of ItemFormBase: a workspace the form has already created is saved with PUT.
    isNew() {
      return this.itemId === 'new' && this.createdId == null;
    },

    // A string key is a bare value with no login or private key, so it can not
    // authenticate a user; the picker offers only the types the executor accepts.
    sshKeys() {
      if (this.keys == null) {
        return null;
      }
      return this.keys.filter((key) => ['ssh', 'login_password', 'none'].includes(key.type));
    },

    // The display name of a workspace that was given none: the workspace name. A workspace
    // belongs to no template, so the name of none is in it.
    defaultName() {
      return this.item?.inventory || '';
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
      // A stored name is the default one when it is the workspace name.
      this.nameFollows = this.isNew || this.item.name === this.defaultName;
    },

    // The workspace was renamed: a default display name changes with it.
    followWorkspaceName() {
      if (this.nameFollows) {
        this.item.name = this.defaultName;
      }
    },

    async beforeSave() {
      // A display name left empty is the default one.
      this.item.name = (this.item.name || '').trim() || this.defaultName;
      this.item.type = this.type;
    },

    // The form is opened again: the workspace of a save that failed is no longer its concern.
    afterReset() {
      this.createdId = null;
    },

    async afterSave(item) {
      // A workspace made on the page of a template is attached to it. The server creates it
      // attached to nothing, as on the Inventory page.
      if (this.itemId !== 'new' || this.templateId == null) {
        return;
      }

      if (this.createdId == null) {
        // The workspace exists from here on, whatever becomes of the attach.
        this.createdId = item.id;
        this.item.id = item.id;
      } else if (await this.isAttached()) {
        // The answer of the first attach was lost, not the attach: a second one is refused.
        return;
      }

      await axios({
        method: 'post',
        url: `/api/project/${this.projectId}/templates/${this.templateId}/inventory/${this.createdId}/attach`,
      });
    },

    async isAttached() {
      const inventories = (await axios({
        method: 'get',
        url: `/api/project/${this.projectId}/inventory?template_id=${this.templateId}`,
        responseType: 'json',
      })).data;
      return inventories.some((inventory) => inventory.id === this.createdId);
    },

    // A save repeated after a failed attach still makes a new workspace for the page.
    getSaveAction() {
      return this.itemId === 'new' ? 'new' : 'edit';
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/inventory`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/inventory/${this.createdId ?? this.itemId}`;
    },
  },
};
</script>
