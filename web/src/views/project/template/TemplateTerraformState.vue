<template>
  <div
    v-if="inventories != null"
    class="pt-8"
    style="background: var(--highlighted-card-bg-color); min-height: calc(100vh - 133px);"
    data-testid="templateState-page"
    :data-state="inventories.length === 0 ? 'empty' : 'ready'"
  >

    <YesNoDialog
      :title="$t('deleteInventory')"
      :text="$t('askDeleteInv')"
      v-model="deleteInventoryDialog"
      test-id="tfWorkspaceDeleteDialog"
      @yes="deleteInventory()"
    />

    <EditDialog
      v-model="inventoryDialog"
      :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
      :icon="getAppIcon(template.app)"
      :icon-color="getAppColor(template.app)"
      :title="`${itemId === 'new' ? $t('nnew') : $t('edit')} ${APP_INVENTORY_TITLE[template.app]}`"
      :max-width="450"
      test-id="tfWorkspaceDialog"
      help-doc="terraform-workspace"
      @save="onNewInventory"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <TerraformInventoryForm
          :template-id="template.id"
          :project-id="template.project_id"
          :name-prefix="namePrefix"
          :item-id="itemId"
          :type="`${template.app}-workspace`"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <EditDialog
      v-model="attachInventoryDialog"
      :save-button-text="$t('Attach')"
      :icon="getAppIcon(template.app)"
      :icon-color="getAppColor(template.app)"
      :max-width="450"
      title="Choose workspace to attach"
      test-id="tfWorkspaceAttachDialog"
      help-doc="workspace-attach-inventory"
      @save="attachInventory($event.itemId)"
    >
      <template v-slot:form="{ onSave, needSave, needReset }">
        <InventorySelectForm
          :app="template.app"
          :project-id="template.project_id"
          :exclude-ids="inventories.map((inv) => inv.id)"
          @save="onSave"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <div
      class="px-4 py-3 CenterToScreen"
      style="max-width: 1000px; margin: auto;"
    >
      <div class="mb-6">
        <v-btn-toggle
          density="compact"
          v-model="inventoryId"
          v-if="inventories.length > 0"
          mandatory="force"
          style="overflow: auto"
          class="TerraformState__workspaces mb-2"
          data-testid="templateState-workspaces"
        >
          <v-btn
            v-for="inv in inventories"
            :key="inv.id"
            :value="inv.id"
            style="border-radius: 0"
            data-testid="templateState-workspace"
          >
            {{ workspaceLabel(inv) }}
            <v-icon
              v-if="inv.id === template.inventory_id"
              class="ml-1"
              color="success"
              data-testid="templateState-workspaceDefault"
            >mdi-check
            </v-icon>
          </v-btn>
        </v-btn-toggle>

        <span v-else data-testid="templateState-empty">No workspaces.</span>

        <v-menu location="bottom">
          <template v-slot:activator="{ props }">
            <!-- `fab small` of Vuetify 2: a round 40 px button (shadow: .TerraformState__fab) -->
            <v-btn
              color="primary"
              icon
              size="40"
              class="TerraformState__fab ml-3"
              v-bind="props"
              data-testid="templateState-new"
            >
              <v-icon>mdi-plus</v-icon>
            </v-btn>
          </template>
          <v-list>
            <v-list-item
              @click="itemId = 'new'; inventoryDialog = true"
              data-testid="templateState-new-workspace"
            >
              <template v-slot:prepend>
                <v-icon>mdi-pencil</v-icon>
              </template>
              <v-list-item-title>New workspace</v-list-item-title>
            </v-list-item>
            <v-list-item
              @click="attachInventoryDialog = true"
              data-testid="templateState-new-attach"
            >
              <template v-slot:prepend>
                <v-icon>mdi-connection</v-icon>
              </template>
              <v-list-item-title>Attach existing workspace</v-list-item-title>
            </v-list-item>
          </v-list>
        </v-menu>
      </div>

      <v-card
        v-if="inventories.length > 0"
        data-testid="templateState-workspaceCard"
      >

        <!-- flex-wrap, text-wrap: v-card__title of Vuetify 2 wrapped on narrow screens -->
        <v-card-title
          class="d-flex flex-wrap text-wrap justify-space-between align-center"
          style="font-weight: normal;"
        >

          <span data-testid="templateState-workspaceTitle">Workspace: <strong
            data-testid="templateState-workspaceName"
          >{{ inventory.inventory }}</strong>
            <v-chip
              v-if="inventory.shared"
              size="small"
              class="ml-2"
              data-testid="templateState-workspaceSharedChip"
            >Shared</v-chip>
          </span>

          <div>

            <v-btn
              class="mr-4"
              :disabled="inventoryId === template.inventory_id"
              color="success"
              @click="setDefaultInventory()"
              data-testid="templateState-makeDefault"
            >
              Make default
            </v-btn>

            <!-- Detach takes a shared workspace from this template only, the other templates
              attached to it keep it; a workspace the template owns becomes free -->
            <v-btn
              class="mr-4"
              color="primary"
              :disabled="inventoryId === template.inventory_id"
              @click="detachInventory()"
              data-testid="templateState-detach"
            >
              Detach
            </v-btn>

            <!-- Other templates may run in a shared workspace: the Inventory page deletes it -->
            <v-btn
              icon
              variant="text"
              class="mr-2"
              color="error"
              :disabled="inventoryId === template.inventory_id || inventory.shared"
              @click="deleteInventoryDialog = true;"
              data-testid="templateState-delete"
            >
              <v-icon>mdi-delete</v-icon>
            </v-btn>

            <v-btn
              icon
              variant="text"
              @click="itemId = inventoryId; inventoryDialog = true;"
              data-testid="templateState-edit"
            >
              <v-icon>mdi-pencil</v-icon>
            </v-btn>
          </div>

        </v-card-title>

        <v-divider />

        <!-- The aliases and the state history of the selected workspace; the page of a workspace
          shows the same -->
        <TerraformWorkspaceState
          :project-id="template.project_id"
          :inventory-id="inventoryId"
          :features="features"
          :is-admin="isAdmin"
        />
      </v-card>

    </div>

  </div>
</template>
<style lang="scss">
// The workspace toggle on the text baseline of its line, as `.v-item-group` of Vuetify 2
// (Vuetify 4: `vertical-align: middle`): the line is 45 px high and the "+" sits 1 px over the
// toggle's top.
.TerraformState__workspaces {
  vertical-align: baseline;
  .v-btn:first-child {
    border-top-left-radius: 6px !important;
    border-bottom-left-radius: 6px !important;
  }
  .v-btn:last-child {
    border-top-right-radius: 6px !important;
    border-bottom-right-radius: 6px !important;
  }
}

// The shadow of a Vuetify 2 fab: elevation 6 (`.v-btn--fab`); Vuetify 4 has elevation classes up
// to 5 only, and the elevated variant draws level 2.
.v-btn.TerraformState__fab {
  box-shadow: 0 3px 5px -1px rgba(0, 0, 0, .2), 0 6px 10px 0 rgba(0, 0, 0, .14),
    0 1px 18px 0 rgba(0, 0, 0, .12);
}
</style>
<script>

import axios from 'axios';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import EditDialog from '@/components/EditDialog.vue';
import { APP_INVENTORY_TITLE } from '@/lib/constants';
import AppsMixin from '@/components/AppsMixin';
import ProjectMixin from '@/components/ProjectMixin';
import YesNoDialog from '@/components/YesNoDialog.vue';
import InventorySelectForm from '@/components/InventorySelectForm.vue';
import TerraformWorkspaceState from '@/components/TerraformWorkspaceState.vue';

export default {
  mixins: [AppsMixin, ProjectMixin],
  computed: {
    APP_INVENTORY_TITLE() {
      return APP_INVENTORY_TITLE;
    },

    // What the default display name of a workspace of this template starts with.
    namePrefix() {
      return `${this.template.name} - `;
    },
  },

  components: {
    TerraformWorkspaceState,
    InventorySelectForm,
    YesNoDialog,
    EditDialog,
    TerraformInventoryForm,
  },

  props: {
    template: Object,
    features: Object,
    canRead: Boolean,
    // Only an administrator can activate a subscription; anyone else is sent to one.
    isAdmin: Boolean,
  },

  emits: ['update-template'],

  watch: {
    async inventoryId() {
      if (!this.canRead) {
        return;
      }
      this.inventory = (this.inventories || []).find((inv) => inv.id === this.inventoryId);
    },
  },

  data() {
    return {
      inventory: null,
      inventories: null,
      inventoryDialog: null,
      inventoryId: null,
      deleteInventoryDialog: null,
      attachInventoryDialog: null,
      itemId: null,
    };
  },

  async created() {
    this.inventoryId = this.template.inventory_id;
    if (!this.canRead) {
      return;
    }
    await this.loadInventories();
    this.inventory = this.inventories.find((inv) => inv.id === this.inventoryId);
  },

  methods: {

    // The display name of a workspace on its tab. The name of this template in front of a
    // default display name says nothing on the page of the template, so the tab leaves it out.
    workspaceLabel(inv) {
      const name = inv.name || inv.inventory;
      return name.startsWith(this.namePrefix) ? name.slice(this.namePrefix.length) : name;
    },

    async setDefaultInventory() {
      await axios({
        method: 'post',
        url: `/api/project/${this.template.project_id}/templates/${this.template.id}/inventory/${this.inventoryId}/set_default`,
      });
      this.$emit('update-template', {});
    },

    async detachInventory() {
      await axios({
        method: 'post',
        url: `/api/project/${this.template.project_id}/templates/${this.template.id}/inventory/${this.inventoryId}/detach`,
      });
      await this.loadInventories();
    },

    async deleteInventory() {
      await axios({
        method: 'delete',
        url: `/api/project/${this.template.project_id}/inventory/${this.inventoryId}`,
      });
      await this.loadInventories();
    },

    async onNewInventory(e) {
      await this.loadInventories();
      this.inventoryId = e.item.id;
    },

    async attachInventory(inventoryId) {
      await axios({
        method: 'post',
        url: `/api/project/${this.template.project_id}/templates/${this.template.id}/inventory/${inventoryId}/attach`,
      });
      await this.loadInventories();
      this.inventoryId = inventoryId;
    },

    async loadInventories() {
      // The workspaces the template owns and the shared ones attached to it.
      this.inventories = (await axios({
        url: `/api/project/${this.template.project_id}/inventory?template_id=${this.template.id}`,
        responseType: 'json',
      })).data;

      if (
        (this.inventoryId == null
          || !this.inventories.some((inv) => inv.id === this.inventoryId))
        && this.inventories.length > 0) {
        this.inventoryId = this.inventories[0].id;
      }

      // The selected workspace as it is now: a save may have renamed or shared it.
      this.inventory = this.inventories.find((inv) => inv.id === this.inventoryId);
    },
  },
};
</script>
