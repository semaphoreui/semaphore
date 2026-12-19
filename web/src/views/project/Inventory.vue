<template>
  <div
    v-if="items != null"
    data-testid="inventory-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >

    <EditDialog
      v-model="attachInventoryDialog"
      test-id="inventoryAttachDialog"
      help-doc="workspace-attach-template"
      :save-button-text="$t('Attach')"
      :icon="getAppIcon(itemApp)"
      :icon-color="getAppColor(itemApp)"
      :max-width="450"
      title="Choose workspace to attach"
      @save="attachInventory($event.itemId)"
    >
      <template v-slot:form="{ onSave, needSave, needReset }">
        <TemplateSelectForm
          :app="itemApp"
          :project-id="projectId"
          @save="onSave"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <EditDialog
      v-model="editDialog"
      test-id="inventoryDialog"
      :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
      :icon="kindIcon(itemApp)"
      :icon-color="kindColor(itemApp)"
      :title="`${itemId === 'new' ? $t('nnew') : $t('edit')} ${kindTitle(itemApp)}`"
      :max-width="itemApp === MCP_INVENTORY.type ? 760 : 450"
      :help-doc="isAnsibleInventory
        ? 'inventory-ansible' : (isWorkspace ? 'terraform-workspace' : null)"
      @save="loadItems"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <McpInventoryForm
          v-if="itemApp === MCP_INVENTORY.type"
          :project-id="projectId"
          :item-id="itemId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
          :features="features"
        />
        <TerraformInventoryForm
          v-else-if="isWorkspace"
          :project-id="projectId"
          :item-id="itemId"
          :type="`${itemApp}-workspace`"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
        <InventoryForm
          v-else
          :project-id="projectId"
          :item-id="itemId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
          :features="features"
        />
      </template>
    </EditDialog>

    <ObjectRefsDialog
      test-id="inventoryRefsDialog"
      object-title="inventory"
      :object-refs="itemRefs"
      :project-id="projectId"
      v-model="itemRefsDialog"
    />

    <YesNoDialog
      test-id="inventoryDeleteDialog"
      :title="$t('deleteInventory')"
      :text="$t('askDeleteInv')"
      v-model="deleteItemDialog"
      @yes="deleteItem(itemId)"
    />

    <v-toolbar flat>
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="inventory-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title
        class="flex-0-1"
        data-testid="inventory-title"
      >{{ $t('inventory') }}</v-toolbar-title>
      <v-spacer></v-spacer>

      <!-- `offset-y` of Vuetify 2: the menu, wider than the button, is pushed back into the
        window up to 12 px from its edge, 4 px past the end of the button (16 px from the edge);
        Vuetify 4 flips it to the end of the button instead -->
      <v-menu
        location="bottom end"
        :offset="[0, 4]"
      >
        <template v-slot:activator="{ props }">
          <v-btn
            class="pr-2"
            v-bind="props"
            color="primary"
            variant="elevated"
            v-if="can(USER_PERMISSIONS.manageProjectResources)"
            data-testid="inventory-new"
          >{{ $t('newInventory') }}
            <v-icon>mdi-chevron-down</v-icon>
          </v-btn>
        </template>
        <v-list data-testid="inventory-newMenu">
          <v-list-item
            v-for="item in kinds"
            :key="item"
            link
            @click="itemApp = item; editItem('new');"
            :data-testid="`inventory-new-${item}`"
          >
            <template v-slot:prepend>
              <v-icon
                :color="kindColor(item)"
              >{{ kindIcon(item) }}
              </v-icon>
            </template>
            <v-list-item-title>{{ kindTitle(item) }}</v-list-item-title>
          </v-list-item>
        </v-list>
      </v-menu>
    </v-toolbar>

    <v-divider />

    <v-data-table
      :headers="headers"
      :items="items"
      hide-default-footer
      class="mt-4 InventoryTable"
      :items-per-page="-1"
      data-testid="inventory-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.name="{ item }">
        <v-icon class="mr-3 InventoryTable__appIcon" size="small" data-testid="inventory-rowIcon">
          {{ kindIcon(getAppByType(item.type)) }}
        </v-icon>

        <router-link
          v-if="item.type === 'managed'"
          :to="`/project/${projectId}/inventory/${item.id}`"
          data-testid="inventory-rowLink"
        >{{ item.name }}</router-link>
        <router-link
          v-else-if="features?.hosts && ['static', 'static-yaml', 'file'].includes(item.type)"
          :to="`/project/${projectId}/hosts?inventory=${item.id}`"
          data-testid="inventory-rowHostsLink"
        >{{ item.name }}</router-link>
        <!-- A workspace opens on its aliases and its state history -->
        <router-link
          v-else-if="WORKSPACE_INVENTORY_TYPES.includes(item.type)"
          :to="`/project/${projectId}/inventory/${item.id}/state`"
          data-testid="inventory-rowStateLink"
        >{{ item.name }}</router-link>
        <template v-else>{{ item.name }}</template>

        <v-chip
          v-if="item.shared"
          size="x-small"
          class="ml-2"
          data-testid="inventory-rowShared"
        >Shared</v-chip>
      </template>

      <template v-slot:item.type="{ item }">
        <code data-testid="inventory-rowType">{{ item.type }}</code>
      </template>
      <template v-slot:item.inventory="{ item }">
        {{
          ['file', 'terraform-workspace', 'tofu-workspace'].includes(item.type)
            ? item.inventory : '&mdash;'
        }}
      </template>
      <template v-slot:item.actions="{ item }">
        <v-btn-group
          density="compact"
          data-testid="inventory-rowActions"
        >
          <!-- The page lists the workspaces no template owns. A shared one is attached to several
            templates and stays here; any other becomes the template's own and leaves the page -->
          <v-btn
              v-if="WORKSPACE_APPS.includes(getAppByType(item.type))"
              @click="
              itemId = item.id;
              itemApp = getAppByType(item.type);
              attachInventoryDialog = true;
            "
              data-testid="inventory-rowAttach"
          >
            <v-icon>mdi-connection</v-icon>
          </v-btn>
          <v-btn
            @click="askDeleteItem(item.id)"
            data-testid="inventory-rowDelete"
          >
            <v-icon>mdi-delete</v-icon>
          </v-btn>
          <v-btn
            @click="itemApp = getAppByType(item.type); editItem(item.id)"
            data-testid="inventory-rowEdit"
          >
            <v-icon>mdi-pencil</v-icon>
          </v-btn>
        </v-btn-group>
      </template>
    </v-data-table>
  </div>

</template>
<style lang="scss">
// Not an inline style: the utility `mt-4` of Vuetify 4 has no `!important` and would lose to it.
.InventoryTable {
  max-width: calc(var(--breakpoint-xl) - var(--nav-drawer-width) - 200px);
  margin: auto;
}

// The app icon in front of the name: an icon without a colour is grey (.54) in the light theme and
// white in the dark one (`.theme--light.v-icon`), not the text colour of the cell (as Templates).
.InventoryTable__appIcon.v-theme--light {
  color: rgba(0, 0, 0, .54);
}

.InventoryTable__appIcon.v-theme--dark {
  color: #fff;
}
</style>
<script>
import ItemListPageBase from '@/components/ItemListPageBase';
import InventoryForm from '@/components/InventoryForm.vue';
import McpInventoryForm from '@/components/McpInventoryForm.vue';
import TerraformInventoryForm from '@/components/TerraformInventoryForm.vue';
import {
  AGENT_APPS, APP_INVENTORY_TITLE, MCP_INVENTORY, WORKSPACE_APPS, WORKSPACE_INVENTORY_TYPES,
} from '@/lib/constants';
import AppsMixin from '@/components/AppsMixin';
import axios from 'axios';
import TemplateSelectForm from '@/components/TemplateSelectForm.vue';

export default {
  computed: {
    MCP_INVENTORY() {
      return MCP_INVENTORY;
    },

    WORKSPACE_APPS() {
      return WORKSPACE_APPS;
    },

    WORKSPACE_INVENTORY_TYPES() {
      return WORKSPACE_INVENTORY_TYPES;
    },

    // The kinds of inventory the menu creates: the Ansible inventory, a workspace of each active
    // app that has them, and the MCP servers once an AI agent app is active (one kind for all of
    // them).
    kinds() {
      const kinds = ['ansible'];
      WORKSPACE_APPS.forEach((app) => {
        if (this.appsMixin.activeAppIds.includes(app)) {
          kinds.push(app);
        }
      });
      if (AGENT_APPS.some((app) => this.appsMixin.activeAppIds.includes(app))) {
        kinds.push(MCP_INVENTORY.type);
      }
      return kinds;
    },

    // Computed properties, not comparisons in the template: the build takes every string literal
    // of a `help-doc` expression for the key of a document (vite/help).
    isAnsibleInventory() {
      return this.itemApp === 'ansible';
    },

    isWorkspace() {
      return WORKSPACE_APPS.includes(this.itemApp);
    },
  },
  mixins: [ItemListPageBase, AppsMixin],
  components: {
    TemplateSelectForm, InventoryForm, McpInventoryForm, TerraformInventoryForm,
  },

  props: {
    features: Object,
  },

  data() {
    return {
      itemApp: '',
      attachInventoryDialog: null,
    };
  },

  methods: {
    async attachInventory(templateId) {
      await axios({
        method: 'post',
        url: `/api/project/${this.projectId}/templates/${templateId}/inventory/${this.itemId}/attach`,
      });
      await this.loadItems();
    },

    // A kind is an app, or `mcp` for the inventory every agent app shares.
    kindIcon(kind) {
      return kind === MCP_INVENTORY.type ? MCP_INVENTORY.icon : this.getAppIcon(kind);
    },

    kindColor(kind) {
      return kind === MCP_INVENTORY.type ? undefined : this.getAppColor(kind);
    },

    kindTitle(kind) {
      return kind === MCP_INVENTORY.type ? MCP_INVENTORY.title : APP_INVENTORY_TITLE[kind];
    },

    getAppByType(type) {
      switch (type) {
        case MCP_INVENTORY.type:
          return MCP_INVENTORY.type;
        case 'tofu-workspace':
          return 'tofu';
        case 'terraform-workspace':
          return 'terraform';
        case '':
        case 'ansible':
          return 'ansible';
        default:
          return 'ansible';
      }
    },

    getHeaders() {
      return [{
        title: this.$t('name'),
        key: 'name',
        width: '30%',
      },
      {
        title: this.$t('type'),
        key: 'type',
        width: '20%',
      },
      {
        title: this.$t('path'),
        key: 'inventory',
        width: '50%',
      },
      {
        key: 'actions',
        sortable: false,
        width: '0%',
        align: 'end',
      },
      ];
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/inventory`;
    },
    getSingleItemUrl() {
      return `/api/project/${this.projectId}/inventory/${this.itemId}`;
    },
    getEventName() {
      return 'i-inventory';
    },
  },
};
</script>
