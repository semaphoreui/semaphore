<template>
  <div
    v-if="inventories != null && states != null"
    class="pt-8"
    style="background: var(--highlighted-card-bg-color); min-height: calc(100vh - 133px);"
    data-testid="templateState-page"
    :data-state="inventories.length === 0 ? 'empty' : 'ready'"
  >

    <EditDialog
      v-model="editDialog"
      :save-button-text="aliasId === 'new' ? $t('create') : $t('save')"
      :title="`${aliasId === 'new' ? $t('nnew') : $t('edit')} Key`"
      :max-width="450"
      test-id="tfAliasDialog"
      help-doc="terraform-alias"
      @save="loadAliases()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <TerraformAliasForm
          :project-id="template.project_id"
          :item-id="aliasId"
          :inventory-id="inventoryId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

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

        <v-alert
          v-if="!features.terraform_backend"
          variant="tonal"
          color="hsl(348deg, 86%, 61%)"
          class="PageAlert"
          data-testid="templateState-proAlert"
        >
          <span
            class="mr-1"
            v-html="$t('terraform_backend_only_pro')"
            data-testid="templateState-proAlertText"
          ></span>

          <v-btn
            variant="flat"
            v-if="isAdmin"
            color="hsl(348deg, 86%, 61%)"
            @click="upgradeToPro('terraform_backend')"
            data-testid="templateState-upgrade"
          >
            {{ $t('upgrade_to_pro') }}
          </v-btn>

          <span v-else style="font-weight: bold" data-testid="templateState-contactAdmin">
            {{ $t('contact_admin_to_upgrade') }}
          </span>
        </v-alert>
        <v-card-text>

          <h3 data-testid="templateState-aliasesTitle">Aliases</h3>
          <div
            class="mb-6"
            data-testid="templateState-aliasesHint"
          >Unique endpoints (aliases) to access your Terraform HTTP backend.</div>

          <div
            v-for="alias of (aliases || [])"
            :key="alias.id"
            data-testid="templateState-alias"
          >
            <code class="mr-2" data-testid="templateState-aliasUrl">{{ alias.url }}</code>
            <CopyClipboardButton
              :text="alias.url"
              :success-message="$t('aliasUrlCopied')"
              test-id="templateState-aliasCopy"
            />
            <v-btn
              icon
              variant="text"
              @click="editAlias(alias.id)"
              data-testid="templateState-aliasEdit"
            >
              <v-icon>mdi-pencil</v-icon>
            </v-btn>
            <v-btn
              icon
              variant="text"
              @click="deleteAlias(alias.id)"
              data-testid="templateState-aliasDelete"
            >
              <v-icon>mdi-delete</v-icon>
            </v-btn>
          </div>

          <v-btn
            color="primary"
            @click="addAlias()"
            :disabled="!features.terraform_backend"
            class="mb-8"
            data-testid="templateState-addAlias"
            :data-state="aliases == null ? 'error' : (aliases.length === 0 ? 'empty' : 'ready')"
          >
            {{ aliases == null ? $t('LoadAlias') : $t('AddAlias') }}
          </v-btn>

          <v-divider class="mb-4" />

          <h3 data-testid="templateState-historyTitle">State history</h3>
          <div
            class="mb-6"
            data-testid="templateState-historyHint"
          >Chronological history of the workspace state changes.</div>

          <v-data-table
            style="
              background: transparent;
            "
            v-if="features.terraform_backend"
            :headers="headers"
            :items="states"
            :items-per-page-options="[20]"
            :items-per-page="20"
            show-expand
            v-model:expanded="expanded"
            expand-strategy="single"
            class="mt-4 TaskListTable TaskListTable TerraformStateTable FixedPageSizeTable"
            data-testid="templateState-table"
            :data-state="states.length === 0 ? 'empty' : 'ready'"
          >
            <template v-slot:item.id="{ item }">
              #{{ item.id }}
            </template>

            <template v-slot:item.task_id="{ item }">
              <TaskLink
                v-if="item.task_id"
                :task-id="item.task_id"
                :label="'#' + item.task_id"
                data-testid="templateState-rowTask"
              />
              <div v-else data-testid="templateState-rowNoTask">&mdash;</div>
            </template>

            <template v-slot:item.status="{ item }">
              <TaskStatus :status="item.status" />
            </template>

            <template v-slot:item.created="{ item }">
              {{ $filters.formatDate(item.created) }}
            </template>

            <!-- the slot draws the whole row: Vuetify 3 does not wrap it in a <tr> -->
            <template v-slot:expanded-row="{ columns, item }">
              <tr>
                <td
                  :colspan="columns.length"
                  style="max-width: 400px"
                  data-testid="templateState-rowState"
                >
                  <TerraformStateView
                    class="mb-1"
                    :project-id="template.project_id"
                    :inventory-id="inventoryId"
                    :state-id="item.id"
                  />
                </td>
              </tr>
            </template>
          </v-data-table>

          <v-container v-else data-testid="templateState-noBackend">
            <div style="text-align: center; color: grey;">No state available.</div>
          </v-container>

        </v-card-text>
      </v-card>

    </div>

  </div>
</template>
<style lang="scss">
.TerraformStateTable {

  .v-table__wrapper {
    padding-left: 0 !important;
    padding-right: 0 !important;
  }

  .v-data-table-footer {
    margin-left: 0 !important;
    margin-right: 0 !important;
  }

  // The line over the footer as wide as the footer: here the whole card (the shared footer —
  // assets/scss/vuetify2.scss — insets it 16 px with the footer of App.vue).
  &.v-data-table > .v-divider {
    margin: 0;
  }

  // The expand column of Vuetify 2: the 24 px chevron icon (`.v-data-table__expand-icon`) in a
  // cell padded 2 px (App.vue) and 16 px, not a small icon button of 28 px in a 48 px cell.
  > .v-table__wrapper > table > thead > tr > th:first-child,
  .v-data-table__td--expanded-row {
    padding-right: 16px;
  }

  .v-data-table__td--expanded-row > .v-btn {
    width: 24px;
    height: 24px;

    // A focused toggle (after a click, too) in a circle 1.3 times its size at .12, as the link
    // icon of Vuetify 2 (`.v-icon--link::after`); Vuetify 4 shows the overlay on
    // `:focus-visible` only.
    &:focus > .v-btn__overlay {
      border-radius: 50%;
      opacity: .12;
      transform: scale(1.3);
    }
  }

  // Rows as cards on a phone: the value at the right end of the row, as the shrink-to-fit
  // `.v-data-table__mobile-row__cell` of Vuetify 2 (the expand chevron, too); Vuetify 4 stretches
  // it over the second grid column.
  @media (max-width: 599.98px) {
    .v-data-table__tr--mobile > td > .v-data-table__td-value {
      justify-self: end;
    }

    .v-data-table__tr--mobile > .v-data-table__td--expanded-row {
      justify-content: end;
    }
  }
}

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
import TerraformAliasForm from '@/components/TerraformAliasForm.vue';
import TaskStatus from '@/components/TaskStatus.vue';
import TaskLink from '@/components/TaskLink.vue';
import TerraformStateView from '@/components/TerraformStateView.vue';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';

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
    CopyClipboardButton,
    TerraformStateView,
    TaskLink,
    TaskStatus,
    TerraformAliasForm,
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
      await this.loadAliases();
      await this.loadStates();
    },
  },

  data() {
    return {
      aliases: [],
      states: null,
      inventory: null,
      inventories: null,
      inventoryDialog: null,
      inventoryId: null,
      deleteInventoryDialog: null,
      attachInventoryDialog: null,
      aliasId: null,
      editDialog: null,
      // single-expand of Vuetify 2 (expand-strategy="single"): one expanded row at a time
      expanded: [],
      headers: [
        // the expand column first, as Vuetify 2 drew it (Vuetify 3 adds it last), and as narrow
        // as its toggle (`width: '1px'` of the Vuetify 2 expand header)
        {
          key: 'data-table-expand',
          width: '1px',
        },
        {
          title: 'ID',
          key: 'id',
          sortable: false,
        },
        {
          title: this.$t('taskId'),
          key: 'task_id',
          sortable: false,
        },
        {
          title: this.$t('created'),
          key: 'created',
          sortable: false,
        },
        {
          key: 'actions',
          sortable: false,
          width: '0%',
        },
      ],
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
    await this.loadAliases();
    await this.loadStates();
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

    async loadStates() {
      if (!this.inventoryId) {
        this.states = [];
        return;
      }
      this.states = (await axios.get(`/api/project/${this.template.project_id}/inventory/${this.inventoryId}/terraform/states`)).data;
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

    async loadAliases() {
      if (!this.inventoryId) {
        this.aliases = [];
        return;
      }
      try {
        this.aliases = (await axios({
          url: `/api/project/${this.template.project_id}/inventory/${this.inventoryId}/terraform/aliases`,
          responseType: 'json',
        })).data;
      } catch {
        this.aliases = null;
      }
    },

    async deleteAlias(alias) {
      await axios({
        method: 'delete',
        url: `/api/project/${this.template.project_id}/inventory/${this.inventoryId}/terraform/aliases/${alias}`,
      });
      await this.loadAliases();
    },

    editAlias(alias) {
      this.aliasId = alias;
      this.editDialog = true;
    },

    async addAlias() {
      this.aliasId = 'new';
      this.editDialog = true;
    },
  },
};
</script>
