<template>
  <div
    v-if="shown"
    data-testid="tokens-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <HelpDialog
      v-model="newTokenDialog"
      help-doc="token-new"
      :max-width="480"
      persistent
      v-slot="{ docs }"
    >
      <v-card
        class="TokensNewDialog"
        data-testid="tokensNewDialog"
        :data-state="creatingToken ? 'loading' : 'ready'"
      >
        <v-card-title class="d-flex align-center" data-testid="tokensNewDialog-title">
          {{ $t('tokenNew') }}
          <v-spacer></v-spacer>
          <HelpButton
            v-if="docs.available"
            :open="docs.open"
            data-testid="tokensNewDialog-docs"
            @click="docs.toggle()"
          />
        </v-card-title>
        <v-card-text class="pb-0 pt-4">
          <v-alert
            v-if="createError"
            type="error"
            variant="tonal"
            density="compact"
            class="mb-4"
            data-testid="tokensNewDialog-error"
          >
            {{ createError }}
          </v-alert>

          <v-select
            v-model="newTokenType"
            :items="tokenTypes"
            :label="$t('tokenType')"
            :hint="mcpUnavailable"
            :persistent-hint="!!mcpUnavailable"
            variant="outlined"
            density="compact"
            class="mb-4"
            data-testid="token-type"
          >
            <!-- The item slot draws the whole list item; in Vuetify 4 `item` is the option
                 itself. A PRO chip marks the MCP option while it is out of reach for want of
                 a PRO license. -->
            <template v-slot:item="{ item, props }">
              <v-list-item v-bind="props">
                <template v-if="item.value === 'mcp' && mcpNeedsPro" v-slot:append>
                  <v-chip
                    size="small"
                    color="hsl(348deg, 86%, 61%)"
                    variant="flat"
                    class="text-white"
                    data-testid="token-type-mcp-pro"
                  >PRO</v-chip>
                </template>
              </v-list-item>
            </template>
          </v-select>

          <v-text-field
            v-model="newTokenName"
            :label="$t('tokenName')"
            variant="outlined"
            density="compact"
            data-testid="token-name"
          />

          <v-select
            v-model="expiresInDays"
            :items="expiryOptions"
            item-title="text"
            :label="$t('tokenExpires')"
            variant="outlined"
            density="compact"
            data-testid="token-expires"
          />
          <v-text-field
            v-if="expiresInDays === 'custom'"
            v-model="customExpiresAt"
            type="datetime-local"
            :label="$t('tokenExpiresAt')"
            variant="outlined"
            density="compact"
            data-testid="token-expiresAt"
          />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn
            variant="text"
            color="primary"
            @click="newTokenDialog = false"
            :disabled="creatingToken"
            data-testid="tokensNewDialog-cancel"
          >
            {{ $t('cancel') }}
          </v-btn>
          <v-btn
            variant="text"
            color="primary"
            @click="createToken()"
            :loading="creatingToken"
            data-testid="tokensNewDialog-create"
          >
            {{ $t('create') }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </HelpDialog>

    <v-data-table
      :headers="headers"
      :items="items"
      item-value="key"
      class="mt-4 FixedPageSizeTable TokensTable"
      :items-per-page-options="[20]"
      :items-per-page="20"
      :page-text="items.length === 0 ? '–' : undefined"
      data-testid="tokens-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.id="{ item }">
        <code
          v-if="item.token_id && item.show_token_id"
          class="mr-2"
          data-testid="tokens-rowToken"
        >{{ item.token_id }}</code>
        <code v-else class="mr-2" data-testid="tokens-rowId">{{ item.id }}***</code>

        <v-btn
          icon
          variant="text"
          v-if="item.token_id && !item.show_token_id"
          @click="showToken(item.id)"
          data-testid="tokens-rowShow"
        >
          <v-icon>mdi-eye</v-icon>
        </v-btn>

        <CopyClipboardButton
          v-if="item.token_id"
          :text="item.token_id"
          success-message="The token has been copied to the clipboard."
          test-id="tokens-rowCopy"
        />
      </template>

      <template v-slot:item.name="{ item }">
        {{ item.name || '—' }}
      </template>

      <template v-slot:item.type="{ item }">
        <v-chip size="small" label data-testid="tokens-rowType">{{ typeTitle(item.type) }}</v-chip>
      </template>

      <template v-slot:item.created="{ item }">
        {{ $filters.formatDate(item.created) }}
      </template>

      <template v-slot:item.expires_at="{ item }">
        <span
          v-if="item.expires_at"
          data-testid="tokens-rowExpiresAt"
        >{{ $filters.formatDate(item.expires_at) }}</span>
        <span
          v-else
          class="text-disabled"
          data-testid="tokens-rowExpiresNever"
        >{{ $t('tokenNever') }}</span>
      </template>

      <template v-slot:item.expired="{ item }">
        <div class="pr-4">
          <v-chip
            v-if="item.expired"
            style="font-weight: bold"
            variant="flat"
            color="error"
            data-testid="tokens-rowStatus-revoked"
          >
            {{ $t('tokenRevoked') }}
          </v-chip>
          <v-chip
            v-else-if="isExpiredByTime(item)"
            style="font-weight: bold"
            variant="flat"
            color="warning"
            data-testid="tokens-rowStatus-expired"
          >
            {{ $t('tokenExpired') }}
          </v-chip>
          <v-chip
            v-else
            style="font-weight: bold"
            variant="flat"
            color="success"
            data-testid="tokens-rowStatus-active"
          >
            {{ $t('tokenActive') }}
          </v-chip>
        </div>
      </template>

      <template v-slot:item.actions="{ item }">
        <div style="white-space: nowrap" data-testid="tokens-rowActions">
          <v-btn
            icon
            variant="text"
            class="mr-1"
            @click="deleteToken(item)"
            data-testid="tokens-rowDelete"
          >
            <v-icon>mdi-delete</v-icon>
          </v-btn>
        </div>
      </template>
    </v-data-table>
  </div>
</template>
<style lang="scss">
// «Expiration date»: the calendar button at the right end of the input and the field 40 px high,
// as in Vuetify 2. The input of Vuetify 4 is a flex box, which leaves the button right after the
// date, and its 24 px line makes a date input 42 px high.
.TokensNewDialog input[type="datetime-local"].v-field__input {
  display: block;
  line-height: 20px;
}

// The tokens table as Vuetify 2 drew it.
.TokensTable {
  // Mobile rows: a flex row of Vuetify 2 (`.v-data-table__mobile-row`: space-between, the header
  // 16 px from the value, the value at the right end), not the two equal grid columns of
  // Vuetify 4 (a long token then stood 6 px closer to its header).
  .v-data-table__tr--mobile > td {
    display: flex;
    justify-content: space-between;
    column-gap: 0;

    > .v-data-table__td-title {
      padding-right: 16px;
    }

    > .v-data-table__td-value {
      text-align: right;
    }
  }
}
</style>
<script>
import ItemListPageBase from '@/components/ItemListPageBase';
import axios from 'axios';
import CopyClipboardButton from '@/components/CopyClipboardButton.vue';
import HelpButton from '@/components/HelpButton.vue';
import HelpDialog from '@/components/HelpDialog.vue';
import { getErrorMessage } from '@/lib/error';

// The kinds of user tokens; one set of routes lists, issues and revokes both, and every token
// says its type. The REST API takes both, the MCP endpoints only MCP tokens.
const TOKEN_TYPES = [
  { value: 'api', title: 'API' },
  { value: 'mcp', title: 'MCP' },
];

const TOKENS_URL = '/api/user/tokens';

export default {
  mixins: [ItemListPageBase],

  components: {
    CopyClipboardButton,
    HelpButton,
    HelpDialog,
  },

  props: {
    // Why the user may not issue an MCP token now; empty while they may. The page that shows the
    // list draws the toolbar and opens the new token dialog with newToken().
    mcpUnavailable: {
      type: String,
      default: '',
    },
    // Whether MCP is out of reach for want of a PRO license (or a PRO seat), not because an
    // administrator switched it off: the MCP option of the type select then carries a PRO chip.
    mcpNeedsPro: {
      type: Boolean,
      default: false,
    },
  },

  // ready: whether the list is loaded, so the page lets the user add a token only once they see
  // what they hold. load-error: why the list could not be read, null once it was.
  emits: ['ready', 'load-error'],

  watch: {
    shown: {
      handler(value) {
        this.$emit('ready', value);
      },
      immediate: true,
    },
  },

  computed: {
    shown() {
      return this.items != null;
    },

    tokenTypes() {
      return TOKEN_TYPES.map((t) => ({
        title: t.title,
        value: t.value,
        props: { disabled: t.value === 'mcp' && !!this.mcpUnavailable },
      }));
    },

    expiryOptions() {
      return [
        { text: this.$t('tokenNever'), value: 0 },
        { text: '30 days', value: 30 },
        { text: '90 days', value: 90 },
        { text: '1 year', value: 365 },
        { text: this.$t('tokenCustomExpiry'), value: 'custom' },
      ];
    },
  },

  data() {
    return {
      newTokenType: 'api',
      // The type of the token itemId names, for its revoke route.
      itemType: null,
      newTokenName: '',
      newTokenDialog: false,
      creatingToken: false,
      // Why the server refused the token, shown in the dialog.
      createError: null,
      expiresInDays: 0,
      customExpiresAt: null,
    };
  },

  methods: {
    // Tokens belong to the signed-in user, not to a project: the user may
    // always revoke their own, whatever their role in the current project.
    // ItemListPageBase calls this from data(), before computed properties exist.
    allowActions() {
      return true;
    },

    isExpiredByTime(item) {
      if (!item.expires_at) return false;
      return new Date(item.expires_at).getTime() <= Date.now();
    },

    async showToken(token) {
      const i = this.items.findIndex((item) => item.id === token);
      if (i === -1) {
        return;
      }

      this.items.splice(i, 1, {
        ...this.items[i],
        show_token_id: true,
      });
    },

    typeTitle(type) {
      return TOKEN_TYPES.find((t) => t.value === type)?.title || type;
    },

    // Both kinds in one list, newest first as the server sends them; key tells apart tokens of
    // two kinds whose shown prefixes are the same. A failure is reported to the page, not thrown:
    // the list read before stays.
    async loadItems() {
      try {
        const tokens = (await axios({ method: 'get', url: TOKENS_URL, responseType: 'json' })).data || [];
        this.items = tokens.map((token) => ({ ...token, key: `${token.type}-${token.id}` }));
        this.$emit('load-error', null);
      } catch (err) {
        this.$emit('load-error', getErrorMessage(err));
      }
    },

    deleteToken(item) {
      this.itemType = item.type;
      return this.deleteItem(item.id);
    },

    newToken() {
      this.newTokenType = 'api';
      this.newTokenName = '';
      this.expiresInDays = 0;
      this.customExpiresAt = null;
      this.createError = null;
      this.newTokenDialog = true;
    },

    async createToken() {
      let expiresAt = null;
      if (this.expiresInDays === 'custom') {
        if (!this.customExpiresAt) {
          return;
        }
        expiresAt = new Date(this.customExpiresAt).toISOString();
      } else if (this.expiresInDays > 0) {
        const d = new Date();
        d.setDate(d.getDate() + this.expiresInDays);
        expiresAt = d.toISOString();
      }

      const type = this.newTokenType;
      this.createError = null;
      this.creatingToken = true;
      let res;
      try {
        res = (
          await axios({
            method: 'post',
            url: TOKENS_URL,
            responseType: 'json',
            data: {
              type,
              expires_at: expiresAt,
              name: this.newTokenName,
            },
          })
        ).data;
      } catch (err) {
        // The dialog stays open with the reason, such as MCP switched off or no Pro seat.
        this.createError = getErrorMessage(err);
        return;
      } finally {
        this.creatingToken = false;
      }
      this.newTokenDialog = false;

      // The value is shown once: the token goes into the list even when the list cannot be read
      // again, or the user would create another one.
      await this.loadItems();
      const i = this.items.findIndex((item) => item.type === type && res.id.startsWith(item.id));
      if (i !== -1) {
        this.items.splice(i, 1, {
          ...this.items[i],
          token_id: res.id,
        });
      } else {
        const id = res.id.slice(0, 8);
        this.items = [{
          ...res, id, key: `${res.type}-${id}`, token_id: res.id,
        }, ...this.items];
      }
    },

    getHeaders() {
      return [
        {
          title: this.$t('name'),
          key: 'name',
        },
        {
          title: this.$t('tokenValue'),
          key: 'id',
        },
        {
          title: this.$t('tokenType'),
          key: 'type',
        },
        {
          title: this.$t('tokenCreated'),
          key: 'created',
        },
        {
          title: this.$t('tokenExpires'),
          key: 'expires_at',
        },
        {
          title: this.$t('status'),
          key: 'expired',
        },
        {
          title: '',
          key: 'actions',
          sortable: false,
          width: 70,
        },
      ];
    },

    // The type limits the revoke to the row's kind: two tokens of two kinds may share a prefix.
    getSingleItemUrl() {
      return `${TOKENS_URL}/${this.itemId}?type=${this.itemType}`;
    },

    getEventName() {
      return 'i-token';
    },
  },
};
</script>
