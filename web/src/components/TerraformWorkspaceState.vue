<template>
  <!-- The inside of a card: the page that shows it draws the card and its title -->
  <div class="TerraformWorkspaceState" data-testid="workspaceState">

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
          :project-id="projectId"
          :item-id="aliasId"
          :inventory-id="inventoryId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <v-alert
      v-if="!hasBackend"
      variant="tonal"
      color="hsl(348deg, 86%, 61%)"
      class="PageAlert"
      data-testid="workspaceState-proAlert"
    >
      <span
        class="mr-1"
        v-html="$t('terraform_backend_only_pro')"
        data-testid="workspaceState-proAlertText"
      ></span>

      <v-btn
        variant="flat"
        v-if="isAdmin"
        color="hsl(348deg, 86%, 61%)"
        @click="upgradeToPro('terraform_backend')"
        data-testid="workspaceState-upgrade"
      >
        {{ $t('upgrade_to_pro') }}
      </v-btn>

      <span v-else style="font-weight: bold" data-testid="workspaceState-contactAdmin">
        {{ $t('contact_admin_to_upgrade') }}
      </span>
    </v-alert>

    <v-card-text>

      <h3 data-testid="workspaceState-aliasesTitle">Aliases</h3>
      <div
        class="mb-6"
        data-testid="workspaceState-aliasesHint"
      >Unique endpoints (aliases) to access your Terraform HTTP backend.</div>

      <div
        v-for="alias of (aliases || [])"
        :key="alias.id"
        data-testid="workspaceState-alias"
      >
        <code class="mr-2" data-testid="workspaceState-aliasUrl">{{ alias.url }}</code>
        <CopyClipboardButton
          :text="alias.url"
          :success-message="$t('aliasUrlCopied')"
          test-id="workspaceState-aliasCopy"
        />
        <v-btn
          icon
          variant="text"
          @click="editAlias(alias.id)"
          data-testid="workspaceState-aliasEdit"
        >
          <v-icon>mdi-pencil</v-icon>
        </v-btn>
        <v-btn
          icon
          variant="text"
          @click="deleteAlias(alias.id)"
          data-testid="workspaceState-aliasDelete"
        >
          <v-icon>mdi-delete</v-icon>
        </v-btn>
      </div>

      <v-btn
        color="primary"
        @click="addAlias()"
        :disabled="!hasBackend"
        class="mb-8"
        data-testid="workspaceState-addAlias"
        :data-state="aliases == null ? 'error' : (aliases.length === 0 ? 'empty' : 'ready')"
      >
        {{ aliases == null ? $t('LoadAlias') : $t('AddAlias') }}
      </v-btn>

      <v-divider class="mb-4" />

      <h3 data-testid="workspaceState-historyTitle">State history</h3>
      <div
        class="mb-6"
        data-testid="workspaceState-historyHint"
      >Chronological history of the workspace state changes.</div>

      <v-data-table
        style="
          background: transparent;
        "
        v-if="hasBackend"
        :headers="headers"
        :items="states || []"
        :items-per-page-options="[20]"
        :items-per-page="20"
        show-expand
        v-model:expanded="expanded"
        expand-strategy="single"
        class="mt-4 TaskListTable TaskListTable TerraformStateTable FixedPageSizeTable"
        data-testid="workspaceState-table"
        :data-state="states == null ? 'loading' : (states.length === 0 ? 'empty' : 'ready')"
      >
        <template v-slot:item.id="{ item }">
          #{{ item.id }}
        </template>

        <template v-slot:item.task_id="{ item }">
          <TaskLink
            v-if="item.task_id"
            :task-id="item.task_id"
            :label="'#' + item.task_id"
            data-testid="workspaceState-rowTask"
          />
          <div v-else data-testid="workspaceState-rowNoTask">&mdash;</div>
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
              data-testid="workspaceState-rowState"
            >
              <TerraformStateView
                class="mb-1"
                :project-id="projectId"
                :inventory-id="inventoryId"
                :state-id="item.id"
              />
            </td>
          </tr>
        </template>
      </v-data-table>

      <v-container v-else data-testid="workspaceState-noBackend">
        <div style="text-align: center; color: grey;">No state available.</div>
      </v-container>

    </v-card-text>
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
</style>
<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import EditDialog from '@/components/EditDialog.vue';
import TerraformAliasForm from '@/components/TerraformAliasForm.vue';
import TaskStatus from '@/components/TaskStatus.vue';
import TaskLink from '@/components/TaskLink.vue';
import TerraformStateView from '@/components/TerraformStateView.vue';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';

/**
 * The state of a Terraform or OpenTofu workspace in the HTTP backend of Semaphore: the aliases
 * the backend is reached by and the history of the state. The page of a workspace shows it; the
 * Workspaces tab of a template leads there from the name of a workspace.
 */
export default {
  components: {
    CopyClipboardButton,
    TerraformStateView,
    TaskLink,
    TaskStatus,
    TerraformAliasForm,
    EditDialog,
  },

  props: {
    projectId: Number,
    // The workspace: an inventory of the type `terraform-workspace` or `tofu-workspace`.
    inventoryId: Number,
    features: Object,
    // Only an administrator can activate a subscription; anyone else is sent to one.
    isAdmin: Boolean,
  },

  data() {
    return {
      // null: the aliases could not be loaded
      aliases: [],
      // null: the history is being loaded
      states: null,
      aliasId: null,
      editDialog: null,
      // Counts the workspaces shown: the answers of the one shown before must not land on this
      // one.
      loadSeq: 0,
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
    };
  },

  computed: {
    // The HTTP backend is a paid feature: without it the workspace has no state in Semaphore.
    hasBackend() {
      return !!this.features?.terraform_backend;
    },

    baseUrl() {
      return `/api/project/${this.projectId}/inventory/${this.inventoryId}/terraform`;
    },
  },

  watch: {
    async inventoryId() {
      await this.load();
    },
    async projectId() {
      await this.load();
    },
  },

  async created() {
    await this.load();
  },

  methods: {
    upgradeToPro(feature) {
      EventBus.$emit('i-subscription', { feature });
    },

    async load() {
      this.loadSeq += 1;
      this.expanded = [];
      await this.loadAliases();
      await this.loadStates();
    },

    async loadStates() {
      const seq = this.loadSeq;
      if (!this.inventoryId) {
        this.states = [];
        return;
      }
      const states = (await axios.get(`${this.baseUrl}/states`)).data;
      if (seq === this.loadSeq) {
        this.states = states;
      }
    },

    async loadAliases() {
      const seq = this.loadSeq;
      if (!this.inventoryId) {
        this.aliases = [];
        return;
      }
      let aliases;
      try {
        aliases = (await axios({
          url: `${this.baseUrl}/aliases`,
          responseType: 'json',
        })).data;
      } catch {
        aliases = null;
      }
      if (seq === this.loadSeq) {
        this.aliases = aliases;
      }
    },

    async deleteAlias(alias) {
      await axios({
        method: 'delete',
        url: `${this.baseUrl}/aliases/${alias}`,
      });
      await this.loadAliases();
    },

    editAlias(alias) {
      this.aliasId = alias;
      this.editDialog = true;
    },

    addAlias() {
      this.aliasId = 'new';
      this.editDialog = true;
    },
  },
};
</script>
