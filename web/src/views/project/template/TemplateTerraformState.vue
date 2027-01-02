<template>
  <div
    v-if="inventories != null"
    data-testid="templateState-page"
    :data-state="inventories.length === 0 ? 'empty' : 'ready'"
  >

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
      class="mt-4 CenteredTable MobileEndTable"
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
          <!-- Detach takes the workspace from this template only, the other templates attached
            to it keep it. Other templates may run in a workspace, so there is no delete here:
            the Inventory page deletes a workspace no template is attached to -->
          <v-btn
            title="Detach"
            :disabled="item.id === template.inventory_id"
            @click="detachInventory(item.id)"
            data-testid="templateState-rowDetach"
          >
            <v-icon>mdi-link-off</v-icon>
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
<script>

import axios from 'axios';
import EventBus from '@/event-bus';
import { getErrorMessage } from '@/lib/error';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import EditDialog from '@/design-system/components/EditDialog.vue';
import { APP_INVENTORY_TITLE } from '@/lib/constants';
import AppsMixin from '@/components/AppsMixin';
import ProjectMixin from '@/components/ProjectMixin';
import InventorySelectForm from '@/components/InventorySelectForm.vue';

/**
 * The Workspaces tab of a Terraform or OpenTofu template: the workspaces attached to the
 * template, each of which other templates may be attached to as well, and which of them its
 * tasks run in. The aliases and the state history of a workspace are on the page of the
 * workspace, which its name leads to.
 */
export default {
  mixins: [AppsMixin, ProjectMixin],
  computed: {
    APP_INVENTORY_TITLE() {
      return APP_INVENTORY_TITLE;
    },

    // What the display name of a workspace starts with when an earlier version created the
    // workspace for this template: such a name is not given any more, but is still stored.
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
      attachInventoryDialog: null,
      // The workspace of the dialog that is open.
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
    // display name of an earlier version says nothing on the page of the template, so the list
    // leaves it out.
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

    async attachInventory(id) {
      await this.change({
        method: 'post',
        url: `${this.templateUrl()}/inventory/${id}/attach`,
      });
    },

    async loadInventories() {
      // The workspaces attached to the template.
      this.inventories = (await axios({
        url: `/api/project/${this.template.project_id}/inventory?template_id=${this.template.id}`,
        responseType: 'json',
      })).data;
    },
  },
};
</script>
