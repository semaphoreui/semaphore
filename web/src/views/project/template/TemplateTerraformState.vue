<template>
  <div
    v-if="inventories != null"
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
      @save="loadInventories()"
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

    <div class="PagePanel">
      <div class="PagePanel__main">
        <v-spacer></v-spacer>

        <v-menu location="bottom end" :offset="[0, 4]">
          <template v-slot:activator="{ props }">
            <v-btn
                class="pr-2"
                color="primary"
                v-bind="props"
                data-testid="templateState-new"
            >Add Workspace
              <v-icon>mdi-chevron-down</v-icon>
            </v-btn>
          </template>
          <v-list data-testid="templateState-newMenu">
            <v-list-item
                @click="editInventory('new')"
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
    </div>

    <v-divider />

    <v-data-table
      :headers="headers"
      :items="inventories"
      hide-default-footer
      class="mt-4 TemplateWorkspacesTable"
      :items-per-page="-1"
      data-testid="templateState-table"
      :data-state="inventories.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.name="{ item }">
        <!-- The page of the workspace: its aliases and its state history -->
        <router-link
          :to="`/project/${template.project_id}/inventory/${item.id}/state`"
          data-testid="templateState-rowLink"
        >{{ workspaceLabel(item) }}</router-link>

        <v-chip
          v-if="item.shared"
          size="x-small"
          class="ml-2"
          data-testid="templateState-rowShared"
        >Shared</v-chip>
      </template>

      <template v-slot:item.inventory="{ item }">
        <code data-testid="templateState-rowWorkspace">{{ item.inventory }}</code>
      </template>

      <template v-slot:item.default="{ item }">
        <!-- A template always has a default workspace: the switch of that one is on and does
          not turn off, the switch of any other one makes it the default -->
        <v-switch
          :model-value="item.id === template.inventory_id"
          inset
          :readonly="item.id === template.inventory_id"
          :disabled="settingDefaultId != null"
          :loading="settingDefaultId === item.id"
          @update:model-value="setDefaultInventory(item.id)"
          data-testid="templateState-rowDefault"
        ></v-switch>
      </template>

      <template v-slot:item.actions="{ item }">
        <v-btn-group
          density="compact"
          data-testid="templateState-rowActions"
        >
          <!-- Detach takes a shared workspace from this template only, the other templates
            attached to it keep it; a workspace the template owns becomes free -->
          <v-btn
            title="Detach"
            :disabled="item.id === template.inventory_id"
            @click="detachInventory(item.id)"
            data-testid="templateState-rowDetach"
          >
            <v-icon>mdi-link-off</v-icon>
          </v-btn>
          <!-- Other templates may run in a shared workspace: the Inventory page deletes it -->
          <v-btn
            :disabled="item.id === template.inventory_id || item.shared"
            @click="askDeleteInventory(item.id)"
            data-testid="templateState-rowDelete"
          >
            <v-icon>mdi-delete</v-icon>
          </v-btn>
          <v-btn
            @click="editInventory(item.id)"
            data-testid="templateState-rowEdit"
          >
            <v-icon>mdi-pencil</v-icon>
          </v-btn>
        </v-btn-group>
      </template>
    </v-data-table>

  </div>
</template>
<style lang="scss">
.TemplateWorkspacesTable {
  max-width: calc(var(--breakpoint-xl) - var(--nav-drawer-width) - 200px);
  margin: auto;

  // The inset switch of Vuetify 2 (`.v-input--switch--inset`): the control 48 × 24 px and 8 px
  // after it, the track (48 × 28) 4 px out to the left at .32, a white thumb when off. Vuetify 4
  // makes the control 40 px high (a row 16 px higher) and starts the track at the control.
  // The column of the switch keeps its width: a Vuetify 4 `v-input` may shrink to 0 px beside
  // the wide name column.
  .v-switch--inset {
    min-width: max-content;

    .v-selection-control__wrapper {
      height: 24px;
      margin-inline: -4px 12px;
    }

    .v-switch__track {
      opacity: .32;
    }
  }

  .v-switch--inset.v-theme--light
    .v-selection-control:not(.v-selection-control--dirty) .v-switch__thumb {
    background-color: #fff;
  }

  // Mobile rows: the value at the right end of the row (`.v-data-table__mobile-row__cell`, a
  // shrink-to-fit flex item); Vuetify 4 stretches it over the second grid column.
  .v-data-table__tr--mobile > td > .v-data-table__td-value {
    justify-self: end;
  }
}
</style>
<script>

import axios from 'axios';
import EventBus from '@/event-bus';
import { getErrorMessage } from '@/lib/error';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import EditDialog from '@/components/EditDialog.vue';
import { APP_INVENTORY_TITLE } from '@/lib/constants';
import AppsMixin from '@/components/AppsMixin';
import ProjectMixin from '@/components/ProjectMixin';
import YesNoDialog from '@/components/YesNoDialog.vue';
import InventorySelectForm from '@/components/InventorySelectForm.vue';

/**
 * The Workspaces tab of a Terraform or OpenTofu template: the workspaces the template owns and
 * the shared ones attached to it, and which of them its tasks run in. The aliases and the state
 * history of a workspace are on the page of the workspace, which its name leads to.
 */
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

    // The switch first, as in the other tables with one. The column of the buttons has no
    // title: the «Add Workspace» button lies over its header.
    headers() {
      return [{
        title: this.$t('name'),
        key: 'name',
        width: '50%',
      }, {
        title: 'Workspace',
        key: 'inventory',
        width: '50%',
      }, {
        title: this.$t('default'),
        key: 'default',
        sortable: false,
      }, {
        key: 'actions',
        sortable: false,
      }];
    },
  },

  components: {
    InventorySelectForm,
    YesNoDialog,
    EditDialog,
    TerraformInventoryForm,
  },

  // The view gives every tab the same props; this one needs the template only.
  props: {
    template: Object,
    features: Object,
    canRead: Boolean,
    isAdmin: Boolean,
  },

  emits: ['update-template'],

  data() {
    return {
      inventories: null,
      inventoryDialog: null,
      deleteInventoryDialog: null,
      attachInventoryDialog: null,
      // The workspace of the dialog that is open: the one edited or asked about.
      itemId: null,
      // The workspace being made the default one, until the server has answered.
      settingDefaultId: null,
    };
  },

  async created() {
    if (!this.canRead) {
      return;
    }
    await this.loadInventories();
  },

  methods: {

    // The display name of a workspace in the list. The name of this template in front of a
    // default display name says nothing on the page of the template, so the list leaves it out.
    workspaceLabel(inv) {
      const name = inv.name || inv.inventory;
      return name.startsWith(this.namePrefix) ? name.slice(this.namePrefix.length) : name;
    },

    templateUrl() {
      return `/api/project/${this.template.project_id}/templates/${this.template.id}`;
    },

    // What the server refused is said in the snackbar; the list is read again either way.
    async change(request) {
      try {
        await axios(request);
      } catch (err) {
        EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
      }
      await this.loadInventories();
    },

    editInventory(id) {
      this.itemId = id;
      this.inventoryDialog = true;
    },

    askDeleteInventory(id) {
      this.itemId = id;
      this.deleteInventoryDialog = true;
    },

    // The view reads the template again, and the switches follow its default workspace.
    async setDefaultInventory(id) {
      if (id === this.template.inventory_id || this.settingDefaultId != null) {
        return;
      }
      this.settingDefaultId = id;
      try {
        await axios({
          method: 'post',
          url: `${this.templateUrl()}/inventory/${id}/set_default`,
        });
        this.$emit('update-template', {});
      } catch (err) {
        EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
      } finally {
        this.settingDefaultId = null;
      }
    },

    async detachInventory(id) {
      await this.change({
        method: 'post',
        url: `${this.templateUrl()}/inventory/${id}/detach`,
      });
    },

    async deleteInventory() {
      await this.change({
        method: 'delete',
        url: `/api/project/${this.template.project_id}/inventory/${this.itemId}`,
      });
    },

    async attachInventory(id) {
      await this.change({
        method: 'post',
        url: `${this.templateUrl()}/inventory/${id}/attach`,
      });
    },

    async loadInventories() {
      // The workspaces the template owns and the shared ones attached to it.
      this.inventories = (await axios({
        url: `/api/project/${this.template.project_id}/inventory?template_id=${this.template.id}`,
        responseType: 'json',
      })).data;
    },
  },
};
</script>
