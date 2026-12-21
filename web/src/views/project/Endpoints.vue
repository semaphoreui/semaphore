<template xmlns:v-slot="http://www.w3.org/1999/XSL/Transform">
  <div
    v-if="items != null"
    data-testid="endpoints-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <EditDialog
      v-model="editDialog"
      test-id="endpointsDialog"
      help-doc="endpoint"
      :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
      :title="itemId === 'new' ? $t('NewEndpoint') : $t('EditEndpoint')"
      :max-width="450"
      :transition="false"
      @save="loadItems()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <EndpointForm
          :project-id="projectId"
          :item-id="itemId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <ObjectRefsDialog
      test-id="endpointsRefsDialog"
      :object-title="$t('endpoint')"
      :object-refs="itemRefs"
      :project-id="projectId"
      v-model="itemRefsDialog"
    />

    <YesNoDialog
      test-id="endpointsDeleteDialog"
      :title="$t('DeleteEndpoint')"
      :text="$t('DeleteEndpointMsg')"
      v-model="deleteItemDialog"
      @yes="deleteItem(itemId)"
    />

    <!-- Shown on the Endpoints tab of the Integrations page, the toolbar is that page's. -->
    <v-toolbar flat v-if="!embedded">
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="endpoints-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title
        class="flex-0-1"
        data-testid="endpoints-title"
      >{{ $t('endpoints') }}</v-toolbar-title>
      <v-spacer></v-spacer>
      <v-btn
        color="primary"
        variant="elevated"
        v-if="can(USER_PERMISSIONS.manageProjectResources)"
        @click="editItem('new')"
        data-testid="endpoints-new"
        >{{ $t('NewEndpoint') }}
      </v-btn>
    </v-toolbar>

    <v-divider v-if="!embedded" />

    <!-- One card per endpoint, laid out like the integrations: header, meta line, its items. -->
    <div class="px-4 py-4 Endpoints__list Integrations__groups" data-testid="endpoints-list">
      <div
        v-if="items.length === 0"
        class="text-medium-emphasis py-6 text-center"
        data-testid="endpoints-empty"
      >
        {{ $t('noEndpoints') }}
      </div>

      <v-card
        v-for="item of items"
        :key="item.id"
        flat
        border
        class="mb-4 Endpoints__card Integrations__group"
        :data-testid="`endpoint-${item.id}`"
      >
        <v-card-title class="d-flex align-center pb-2 Endpoints__cardHeader">
          <v-icon class="mr-2">mdi-webhook</v-icon>
          <span class="Endpoints__name" data-testid="endpoints-name">{{ item.name }}</span>

          <v-spacer></v-spacer>

          <template v-if="can(USER_PERMISSIONS.manageProjectResources)">
            <v-btn
              color="primary"
              size="small"
              variant="text"
              class="mr-1"
              :disabled="endpointAliases(item.id) == null"
              @click="addAlias(item.id)"
              data-testid="endpoints-addAlias"
            >
              <v-icon size="small" start>mdi-plus</v-icon>
              {{ $t('AddAlias') }}
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="text"
              class="mr-1"
              @click="editItem(item.id)"
              data-testid="endpoints-edit"
            >
              <v-icon size="small">mdi-pencil</v-icon>
            </v-btn>
            <v-btn
              icon
              size="small"
              variant="text"
              @click="askDeleteItem(item.id)"
              data-testid="endpoints-delete"
            >
              <v-icon size="small">mdi-delete</v-icon>
            </v-btn>
          </template>
        </v-card-title>

        <v-card-subtitle class="pb-2 Endpoints__cardMeta">
          <span class="mr-4" data-testid="endpoints-auth">
            <v-icon size="small" class="mr-1">mdi-shield-key-outline</v-icon>
            <b>{{ $t('authMethod') }}</b>: {{ authMethodTitle(item.auth_method) }}
          </span>
          <span
            v-if="item.description"
            class="Endpoints__description"
            data-testid="endpoints-description"
          >{{ item.description }}</span>
        </v-card-subtitle>

        <v-divider />

        <v-card-text
          class="Endpoints__aliases"
          data-testid="endpoints-aliases"
          :data-state="endpointAliases(item.id) == null
            ? 'loading' : (endpointAliases(item.id).length === 0 ? 'empty' : 'ready')"
        >
          <v-progress-circular
            v-if="endpointAliases(item.id) == null"
            indeterminate
            size="16"
            width="2"
          />

          <div
            v-else-if="endpointAliases(item.id).length === 0"
            class="text-medium-emphasis"
            data-testid="endpoints-aliasesEmpty"
          >{{ $t('noAliases') }}</div>

          <template v-else>
            <div
              v-for="alias of endpointAliases(item.id)"
              :key="alias.id"
              class="Endpoints__alias d-flex align-center"
              data-testid="endpoints-alias"
            >
              <code class="mr-2" data-testid="endpoints-aliasUrl">{{ alias.url }}</code>

              <CopyClipboardButton
                :text="alias.url"
                :success-message="$t('aliasUrlCopied')"
                test-id="endpoints-aliasCopy"
              />

              <v-btn
                v-if="can(USER_PERMISSIONS.manageProjectResources)"
                icon
                size="small"
                variant="text"
                @click="deleteAlias(item.id, alias.id)"
                data-testid="endpoints-aliasDelete"
              >
                <v-icon size="small">mdi-delete</v-icon>
              </v-btn>
            </div>
          </template>
        </v-card-text>
      </v-card>
    </div>
  </div>
</template>
<style lang="scss">
.Endpoints__list {
  //max-width: calc(var(--breakpoint-xl) - var(--nav-drawer-width) - 200px);
  //margin: auto;
}
</style>
<script>
import axios from 'axios';

import { USER_PERMISSIONS } from '@/lib/constants';
import { authMethodTitle } from '@/lib/integrationAuth';

import ItemListPageBase from '@/components/ItemListPageBase';
import EndpointForm from '@/components/EndpointForm.vue';
import EndpointAliasesBase from '@/views/project/EndpointAliasesBase';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';

export default {
  mixins: [ItemListPageBase, EndpointAliasesBase],
  components: { EndpointForm, CopyClipboardButton },

  props: {
    /** Rendered inside the Integrations page: no toolbar of its own. */
    embedded: Boolean,
  },

  methods: {
    allowActions() {
      return this.can(USER_PERMISSIONS.updateProject);
    },

    authMethodTitle(method) {
      return authMethodTitle(method, (key) => this.$t(key));
    },

    // The cards replace the table; the mixin still asks for headers.
    getHeaders() {
      return [];
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/endpoints`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/endpoints/${this.itemId}`;
    },

    getEventName() {
      return 'w-endpoint';
    },

    /**
     * Loads the endpoints with the aliases of each in one request: a project gets an endpoint
     * per webhook migrated from the old integrations, and a request per endpoint does not scale.
     */
    async loadItems() {
      const endpoints = (await axios({
        method: 'get',
        url: this.getItemsUrl(),
        params: { with_aliases: true },
        responseType: 'json',
      })).data || [];
      this.aliases = Object.fromEntries(endpoints.map((e) => [e.id, e.aliases || []]));
      this.items = endpoints;
    },

    /** An endpoint used by integrations cannot be deleted; show who uses it. */
    async askDeleteItem(itemId) {
      this.itemId = itemId;

      try {
        this.itemRefs = (await axios({
          method: 'get',
          url: `${this.getSingleItemUrl()}/refs`,
          responseType: 'json',
        })).data;

        if ((this.itemRefs.integration_groups || []).length > 0) {
          this.itemRefsDialog = true;
          return;
        }
      } catch (e) {
        // Fall through to the confirmation; the server refuses the delete if it must.
      }

      this.deleteItemDialog = true;
    },
  },
};
</script>
