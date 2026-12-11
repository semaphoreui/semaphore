<template>
  <div data-testid="api-and-mcp-page" :data-state="pageState">
    <v-toolbar flat>
      <v-btn
        icon
        variant="text"
        class="mr-4"
        :aria-label="$t('host_back_to_projects')"
        @click="returnToProjects()"
        data-testid="tokens-back"
      >
        <v-icon>mdi-arrow-left</v-icon>
      </v-btn>
      <v-toolbar-title class="flex-0-1" data-testid="tokens-title">
        {{ $t('api_and_mcp') }}
      </v-toolbar-title>
      <v-spacer />

      <a
        :href="apiReference"
        class="mr-6"
        target="_blank"
        data-testid="tokens-apiReference"
      >
        {{ $t('api_reference') }}
      </a>

      <!-- A new token once the user sees the tokens they hold. -->
      <v-btn
        v-if="tab === 'tokens'"
        variant="elevated"
        color="primary"
        :disabled="!tokensReady"
        data-testid="tokens-new"
        @click="$refs.tokens.newToken()"
      >
        {{ $t('tokenNew') }}
      </v-btn>
    </v-toolbar>

    <v-tabs v-model="tab" class="px-4" data-testid="api-and-mcp-tabs">
      <v-tab key="tokens" value="tokens" data-testid="api-and-mcp-tab-tokens">
        {{ $t('api_and_mcp_tokens') }}
      </v-tab>
      <v-tab key="project" value="project" data-testid="mcp-tab-project">
        {{ $t('mcp_tab_project') }}
      </v-tab>
      <v-tab v-if="canUseAdminMcp" key="admin" value="admin" data-testid="mcp-tab-admin">
        {{ $t('mcp_tab_admin') }}
      </v-tab>
    </v-tabs>

    <v-divider style="margin-top: -1px" />

    <!-- The REST API accepts MCP tokens whatever the license, so the list shows the MCP tokens the
         user holds even while MCP is not available, for revoking. -->
    <v-alert
      v-if="tab === 'tokens' && tokensLoadError"
      type="error"
      variant="tonal"
      density="compact"
      class="ma-4"
      data-testid="tokens-loadError"
    >
      {{ $t('tokens_load_error', { error: tokensLoadError }) }}
    </v-alert>

    <Tokens
      v-if="tab === 'tokens'"
      ref="tokens"
      v-bind="$attrs"
      :user="user"
      :mcp-unavailable="mcpUnavailable"
      @ready="tokensReady = $event"
      @load-error="tokensLoadError = $event"
    />

    <template v-else-if="available">
      <!-- The project and the admin tabs: one layout, the set of the tab fills it. -->
      <div class="pa-4" :data-testid="`mcp-connect-${mcpSet.id}`">
        <p class="mb-4" data-testid="mcp-intro">{{ $t(`mcp_intro_${mcpSet.id}`) }}</p>

        <v-alert
          v-if="plainRemoteHttp"
          type="warning"
          icon="mdi-alert"
          density="compact"
          variant="tonal"
          class="mb-4"
          data-testid="mcp-plain-http"
        >
          {{ $t('mcp_plain_http_warning') }}
        </v-alert>

        <!-- How to connect a client. -->
        <v-row>
          <v-col cols="12" md="8">
            <div class="text-title-medium mb-5" data-testid="mcp-connection-title">
              {{ $t('mcp_connection_title') }}
            </div>

            <v-select
              v-model="clientId"
              :items="clients"
              item-title="name"
              item-value="id"
              :label="$t('mcp_client')"
              style="max-width: 400px"
              variant="outlined"
              density="compact"
              hide-details
              data-testid="mcp-client"
            />

            <div v-for="snippet in client.snippets" :key="snippet.title" class="mt-3">
              <div>{{ $t('mcp_snippet_label', { title: snippet.title }) }}</div>
              <div style="position: relative">
                <pre class="ApiAndMcp__code">{{ snippet.code }}</pre>
                <CopyClipboardButton
                  :text="snippet.code"
                  class="ApiAndMcp__copy"
                  test-id="mcp-snippet-copy"
                />
              </div>
            </div>

            <div v-if="client.note" class="mt-2 text-body-small">{{ client.note }}</div>
          </v-col>
        </v-row>

        <!-- Every tool of the set; those tools/list of this connection would not show — admin
             tools without the global permission they need — are greyed out with the reason. -->
        <v-divider class="mt-8 mb-6" />
        <div data-testid="mcp-tools" :data-state="toolsState">
          <div class="text-title-medium mb-1" data-testid="mcp-tools-title">
            {{ $t('mcp_tools_title') }}
          </div>
          <v-progress-linear
            v-if="toolsLoading"
            indeterminate
            height="2"
            color="primary"
            class="mt-2"
            data-testid="mcp-tools-loading"
          />
          <v-alert
            v-if="toolsError"
            type="error"
            density="compact"
            variant="tonal"
            class="mt-2"
            data-testid="mcp-tools-error"
          >
            {{ $t('mcp_tools_load_error', { error: toolsError }) }}
          </v-alert>
          <!-- Four in a row from lg; three below it, where four would push the badge under the
               name. -->
          <v-row density="compact">
            <v-col
              v-for="tool in tools || []"
              :key="tool.name"
              cols="12"
              sm="6"
              md="4"
              lg="3"
              class="py-2"
              data-testid="mcp-tool"
              :data-available="String(tool.available !== false)"
            >
              <!-- The icon has its own column, so the name and the summary share one left edge. -->
              <div class="d-flex align-start">
                <v-icon
                  :icon="toolIcon(tool.name)"
                  size="small"
                  :color="tool.available === false ? undefined : 'primary'"
                  class="ApiAndMcp__toolIcon mr-2"
                  :class="{ 'text-disabled': tool.available === false }"
                  data-testid="mcp-tool-icon"
                />
                <div class="ApiAndMcp__toolText">
                  <div class="d-flex flex-wrap align-center ga-1">
                    <div
                      class="ApiAndMcp__toolName"
                      :class="{ 'text-disabled': tool.available === false }"
                      data-testid="mcp-tool-name"
                    >{{ tool.name }}</div>
                    <v-chip
                      v-if="tool.available === false"
                      size="x-small"
                      label
                      class="ApiAndMcp__toolReason"
                      data-testid="mcp-tool-reason"
                    >{{ toolReason(tool) }}</v-chip>
                  </div>
                  <div
                    class="ApiAndMcp__toolSummary text-body-small"
                    :class="tool.available === false ? 'text-disabled' : 'text-medium-emphasis'"
                  >
                    {{ toolSummary(tool.description) }}
                  </div>
                </div>
              </div>
            </v-col>
          </v-row>
        </div>

      </div>
    </template>

    <v-alert
      v-else-if="needsProSeat"
      variant="tonal"
      color="hsl(348deg, 86%, 61%)"
      class="PageAlert"
      data-testid="mcp-needs-pro-seat"
    >
      <span v-html="$t('mcp_needs_pro_seat')"></span>
      <v-btn
        v-if="user && user.admin"
        class="ml-2 text-white"
        color="hsl(348deg, 86%, 61%)"
        to="/users"
        data-testid="mcp-assign-pro-seat"
      >
        {{ $t('mcp_assign_pro_seat') }}
      </v-btn>
      <span v-else style="font-weight: bold" data-testid="mcp-contact-admin-for-seat">
        {{ $t('mcp_contact_admin_for_seat') }}
      </span>
    </v-alert>

    <v-alert
      v-else-if="!features.mcp && !proLicenseWithoutSeat"
      variant="tonal"
      color="hsl(348deg, 86%, 61%)"
      class="PageAlert"
      data-testid="mcp-only-pro"
    >
      <span v-html="$t('mcp_only_pro')"></span>
      <v-btn
        v-if="canManageSubscription"
        class="ml-2 text-white"
        color="hsl(348deg, 86%, 61%)"
        @click="upgradeToPro('mcp')"
        data-testid="mcp-upgrade"
      >
        {{ $t('upgrade_to_pro_plan') }}
      </v-btn>
      <span v-else style="font-weight: bold" data-testid="mcp-contact-admin">
        {{ $t('contact_admin_to_upgrade') }}
      </span>
    </v-alert>

    <!-- Less prominent than the Pro banner above: the feature is paid, only switched off. -->
    <v-alert
      v-else
      variant="tonal"
      color="grey-darken-1"
      class="PageAlert"
      data-testid="mcp-disabled"
    >
      <span v-html="$t('mcp_disabled_banner')"></span>
    </v-alert>
  </div>
</template>

<script>
import EventBus from '@/event-bus';
import Tokens from '@/views/Tokens.vue';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';
import PageMixin from '@/components/PageMixin';
import { GLOBAL_PERMISSIONS } from '@/lib/constants';
import { hasGlobalPermission } from '@/lib/role-permissions';
import axios from 'axios';
import { getErrorMessage } from '@/lib/error';
import {
  MCP_SETS, MCP_TOOLS_URL, mcpClients, isPlainRemoteHttp, mcpToolIcon,
  mcpToolSummary, MCP_PERMISSION_LABELS,
} from '@/lib/mcpClients';

// The tab is the address.
const TAB_PATHS = {
  tokens: '/tokens',
  project: '/tokens/mcp/project',
  admin: '/tokens/mcp/admin',
};

// The tabs not every user sees, and the computed property that says who does.
const RESTRICTED_TABS = { admin: 'canUseAdminMcp' };

export default {
  mixins: [PageMixin],

  components: {
    Tokens,
    CopyClipboardButton,
  },

  inheritAttrs: false,

  props: {
    user: Object,
  },

  computed: {
    // The page issues MCP tokens and shows how to connect only when the user may use MCP and the
    // administrator has switched it on; otherwise the MCP tabs explain why not.
    available() {
      return !!this.features.mcp && !!this.systemInfo?.mcp?.enabled;
    },

    // Why the new token dialog offers no MCP token, in the words of the banner of the MCP tabs;
    // empty while MCP is available.
    mcpUnavailable() {
      if (this.available) {
        return '';
      }
      if (this.needsProSeat) {
        return this.$t('mcp_token_needs_pro_seat');
      }
      if (!this.features.mcp && !this.proLicenseWithoutSeat) {
        return this.$t('mcp_token_needs_pro');
      }
      return this.$t('mcp_token_switched_off');
    },

    // An active Pro or Enterprise license turns on task_summary for everyone, and an Enterprise
    // one turns on MCP for everyone too: so without MCP here the license is Pro and the user has
    // no Pro seat.
    proLicenseWithoutSeat() {
      return this.systemInfo?.subscription_state === 'active'
        && !!this.features.task_summary && !this.features.mcp;
    },

    // A seat gives nothing while MCP is switched off: the page says it is off instead.
    needsProSeat() {
      return this.proLicenseWithoutSeat && !!this.systemInfo?.mcp?.enabled;
    },

    canManageSubscription() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageSubscription);
    },

    // Every tool of the admin set needs a global permission, and the server hides the tools the
    // user's permissions do not cover: the tab is for an admin or anyone with at least one.
    canUseAdminMcp() {
      return !!this.user && (!!this.user.admin || !!this.user.global_permissions);
    },

    // The set of MCP tools the tab connects to; the tabs without one show the project set.
    mcpSet() {
      return MCP_SETS[this.tab] || MCP_SETS.project;
    },

    // The server mounts its routes under the path of web_host, so the endpoint keeps that path
    // (https://host/semaphore → https://host/semaphore/api/mcp/project) and drops a trailing slash
    // that would give "//api/mcp". Without web_host the routes are at the root of the page's
    // origin.
    endpoint() {
      const host = this.systemInfo?.web_host;
      const { path } = this.mcpSet;
      try {
        return new URL(path, host ? `${host.replace(/\/+$/, '')}/` : document.baseURI).href;
      } catch (e) {
        return new URL(path, document.baseURI).href;
      }
    },

    // The API reference is served at the root of web_host, without the slash a web_host may end
    // with; without web_host, at the root of the page's origin.
    apiReference() {
      return `${(this.systemInfo?.web_host || '').replace(/\/+$/, '')}/swagger/index.html`;
    },

    // The state of the page is the state of what its tab loads: the token list on the tokens tab,
    // the tool list on an MCP tab.
    pageState() {
      if (this.tab === 'tokens') {
        if (this.tokensLoadError) {
          return 'error';
        }
        return this.tokensReady ? 'ready' : 'loading';
      }
      // An MCP tab loads its tool list, or shows a banner and loads nothing.
      if (!this.available) {
        return 'ready';
      }
      return ['loading', 'error'].includes(this.toolsState) ? this.toolsState : 'ready';
    },

    toolsState() {
      if (this.toolsLoading) {
        return 'loading';
      }
      if (this.toolsError) {
        return 'error';
      }
      return this.tools?.length ? 'ready' : 'empty';
    },

    // The query of the tool list of the tab's connection: its set; null on a tab without a
    // connection.
    toolsQuery() {
      if (!this.available || !MCP_SETS[this.tab]) {
        return null;
      }
      return { set: this.mcpSet.id };
    },

    // A key of the query that changes only with its values, for the watcher.
    toolsQueryKey() {
      return JSON.stringify(this.toolsQuery);
    },

    clients() {
      return mcpClients(this.endpoint, {
        serverName: this.mcpSet.serverName,
        t: (key, values) => this.$t(key, values),
      });
    },

    client() {
      return this.clients.find((c) => c.id === this.clientId) || this.clients[0];
    },

    plainRemoteHttp() {
      return isPlainRemoteHttp(this.endpoint);
    },

    // The tab is the address, a trailing slash aside; a restricted tab falls back to the tokens
    // for anyone else.
    tab: {
      get() {
        const path = this.$route.path.replace(/\/+$/, '');
        const tab = Object.keys(TAB_PATHS).find((t) => TAB_PATHS[t] === path) || 'tokens';
        return RESTRICTED_TABS[tab] && !this[RESTRICTED_TABS[tab]] ? 'tokens' : tab;
      },
      set(value) {
        const path = TAB_PATHS[value] || TAB_PATHS.tokens;
        if (this.$route.path !== path) {
          this.$router.push(path);
        }
      },
    },
  },

  data() {
    return {
      clientId: 'claude-code',
      // The tools of the tab's connection, null before the first answer.
      tools: null,
      toolsLoading: false,
      toolsError: null,
      // The number of the last tool list request: an answer to an older one is dropped.
      toolsRequest: 0,
      // Whether the token list is loaded, and why it could not be read.
      tokensReady: false,
      tokensLoadError: null,
    };
  },

  watch: {
    toolsQueryKey: {
      handler() {
        this.loadTools();
      },
      immediate: true,
    },

    // The address follows the tab it shows: the tokens for a tab the user may not open, and
    // no trailing slash. Not before the user is known: the admin tab depends on them.
    '$route.path': {
      handler() {
        this.syncAddress();
      },
      immediate: true,
    },

    user() {
      this.syncAddress();
    },
  },

  methods: {
    // The server builds the list as for an MCP request of this user: the global permissions of
    // this moment.
    async loadTools() {
      this.toolsRequest += 1;
      const request = this.toolsRequest;
      const query = this.toolsQuery;
      if (!query) {
        this.tools = null;
        this.toolsLoading = false;
        this.toolsError = null;
        return;
      }
      // The tools of the other set never stand under this one's connection.
      this.tools = null;
      this.toolsLoading = true;
      this.toolsError = null;
      try {
        const { data } = await axios({
          method: 'get',
          url: MCP_TOOLS_URL,
          params: query,
          responseType: 'json',
        });
        if (request === this.toolsRequest) {
          this.tools = data?.tools || [];
        }
      } catch (err) {
        if (request === this.toolsRequest) {
          this.tools = null;
          this.toolsError = getErrorMessage(err);
        }
      } finally {
        if (request === this.toolsRequest) {
          this.toolsLoading = false;
        }
      }
    },

    syncAddress() {
      if (!this.user) {
        return;
      }
      const path = TAB_PATHS[this.tab];
      if (this.$route.path !== path) {
        // force: the router takes a path with a trailing slash for the same place, and skips it.
        this.$router.replace({ path, force: true });
      }
    },

    toolIcon: mcpToolIcon,

    toolSummary: mcpToolSummary,

    // Why a tool is not available, in words: the global permission GET /api/mcp/tools names as
    // missing, by its translated name, or by its catalog ID when the page lacks one.
    toolReason(tool) {
      if (tool.reason === 'permission') {
        const label = MCP_PERMISSION_LABELS[tool.permission];
        return this.$t('mcp_tool_needs_permission', {
          permission: label ? this.$t(label) : tool.permission,
        });
      }
      return tool.reason;
    },

    returnToProjects() {
      EventBus.$emit('i-open-last-project');
    },
  },
};
</script>

<style lang="scss">
.ApiAndMcp__code {
  overflow: auto;
  // A long one-line command wraps instead of scrolling under the copy button.
  white-space: pre-wrap;
  word-break: break-all;
  // The right side leaves room for the copy button.
  padding: 8px 48px 8px 8px;
  background: gray;
  color: white;
  border-radius: 10px;
  margin-top: 5px;
}

.ApiAndMcp__toolIcon {
  opacity: .75;
  // Centres the 20px icon on the first line of the name.
  margin-top: 3px;
}

// Lets the summary shrink and clamp inside the flex row instead of widening it.
.ApiAndMcp__toolText {
  min-width: 0;
}

.ApiAndMcp__toolName {
  font-family: monospace;
  font-size: .875rem;
  font-weight: 500;
}

// Smaller than Vuetify's x-small chip: a note next to the name, not a control.
.ApiAndMcp__toolReason.v-chip {
  height: 16px;
  padding: 0 5px;
  font-size: .625rem;
}

// The first sentence of the description in at most two lines.
.ApiAndMcp__toolSummary {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
}

.ApiAndMcp__copy {
  position: absolute;
  right: 6px;
  // Centres the 36px button on the first line of the block: padding 8px plus half of a 24px line.
  // The block's top margin collapses through the wrapper, so it does not count here.
  top: 2px;
  // The component wraps the button in an inline span, whose text baseline would push it down.
  display: flex;
}
</style>
