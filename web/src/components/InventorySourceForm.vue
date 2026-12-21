<template>
  <v-form
    ref="form"
    v-model="formValid"
    data-testid="inventorySourceForm-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="inventorySourceForm-error"
    >{{ formError }}</v-alert>

    <template v-if="item != null">
      <v-text-field
        v-model.trim="item.name"
        :label="$t('name')"
        :rules="[v => !!v || $t('name_required')]"
        required
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mb-2"
        data-testid="inventorySourceForm-name"
      ></v-text-field>

      <InventorySourceGitFields
        v-if="item.type === 'git'"
        :item="item"
        :project-id="projectId"
        :disabled="formSaving"
        @error="formError = $event"
      />

      <InventorySourceAdFields
        v-else-if="item.type === 'active_directory'"
        :item="item"
        :project-id="projectId"
        :disabled="formSaving"
        @error="formError = $event"
      />

      <InventorySourceNetboxFields
        v-else-if="item.type === 'netbox'"
        :item="item"
        :project-id="projectId"
        :disabled="formSaving"
        @error="formError = $event"
      />

      <div v-if="external" class="mt-4 mb-3">
        <v-btn
          variant="tonal"
          :loading="checking"
          :disabled="formSaving"
          data-testid="inventorySourceForm-check"
          @click="check"
        >{{ $t('inventory_sources_check') }}</v-btn>

        <v-alert
          v-if="checkResult"
          :color="checkResult.error ? 'error' : 'success'"
          variant="tonal"
          density="compact"
          class="mt-3"
          data-testid="inventorySourceForm-checkResult"
        >
          <div
            v-for="line in checkLines"
            :key="line"
            data-testid="inventorySourceForm-checkLine"
          >{{ line }}</div>
        </v-alert>
      </div>

      <v-checkbox
        v-model="item.sync_enabled"
        :label="$t('inventory_sources_sync_enabled')"
        :disabled="formSaving"
        hide-details
        density="compact"
        data-testid="inventorySourceForm-syncEnabled"
      ></v-checkbox>

      <v-text-field
        v-if="item.sync_enabled"
        v-model.number="item.sync_interval"
        type="number"
        min="1"
        max="525600"
        :label="$t('inventory_sources_sync_interval')"
        :suffix="$t('inventory_sources_minutes')"
        :rules="[v => validInterval(v) || $t('inventory_sources_sync_interval_invalid')]"
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mt-2"
        style="width: 200px"
        data-testid="inventorySourceForm-syncInterval"
      ></v-text-field>
    </template>
  </v-form>
</template>
<script>
import axios from 'axios';
import { getErrorMessage } from '@/lib/error';
import ItemFormBase from '@/components/ItemFormBase';
import InventorySourceGitFields from '@/components/InventorySourceGitFields.vue';
import InventorySourceAdFields from '@/components/InventorySourceAdFields.vue';
import InventorySourceNetboxFields from '@/components/InventorySourceNetboxFields.vue';

const AD_DEFAULTS = { encryption: 'ldaps', windows_connection: 'winrm' };
const AD_LISTS = { servers: [], search_bases: [], extra_attributes: [] };
const NETBOX_DEFAULTS = { include: 'all', address: 'primary' };
const NETBOX_LISTS = { filters: [], group_by: [], variables: [] };
const DEFAULTS = { active_directory: AD_DEFAULTS, netbox: NETBOX_DEFAULTS };

export default {
  mixins: [ItemFormBase],

  components: { InventorySourceGitFields, InventorySourceAdFields, InventorySourceNetboxFields },

  props: {
    inventoryId: [Number, String],
    // The type of a new source, an existing one keeps its own
    type: { type: String, default: 'git' },
  },

  emits: ['error'],

  data() {
    return {
      checking: false,
      checkResult: null,
      checkSeq: 0,
    };
  },

  computed: {
    // A source read over the network, a restored one of an unknown type is not
    external() {
      return Object.hasOwn(DEFAULTS, this.item.type);
    },

    checkLines() {
      const r = this.checkResult;
      if (r.error) return [r.error];
      const lines = [
        this.$t('inventory_sources_check_found', { hosts: r.hosts, groups: r.groups }),
        (r.sample || []).join(', ') + (r.hosts > (r.sample || []).length ? ', …' : ''),
      ];
      if (r.adopted) lines.push(this.$t('inventory_sources_check_adopted', { count: r.adopted }));
      if (r.removed) lines.push(this.$t('inventory_sources_check_removed', { count: r.removed }));
      return lines;
    },
  },

  watch: {
    // A schedule turned on for the first time starts with an hour
    'item.sync_enabled': function onSchedule(on) {
      if (on && !this.validInterval(this.item.sync_interval)) this.item.sync_interval = 60;
    },

    // An answer belongs to the settings it was asked with
    'item.key_id': 'forgetCheck',
    'item.params': { handler: 'forgetCheck', deep: true },
  },

  methods: {
    // A check still running is stopped, it holds a place on the server
    forgetCheck() {
      if (this.checkAbort) this.checkAbort.abort();
      this.checkResult = null;
      this.checking = false;
      this.checkSeq += 1;
    },

    // The form is reused for the next source
    afterReset() {
      this.forgetCheck();
    },

    afterLoadData() {
      // A source made over the API can hold null where the form has a list
      const saved = Object.fromEntries(
        Object.entries(this.item.params ?? {}).filter(([, v]) => v != null),
      );
      if (this.item.type === 'active_directory') {
        this.item.params = { ...AD_LISTS, ...AD_DEFAULTS, ...saved };
      }
      if (this.item.type === 'netbox') {
        this.item.params = { ...structuredClone(NETBOX_LISTS), ...NETBOX_DEFAULTS, ...saved };
      }
    },

    validInterval(v) {
      return Number.isInteger(v) && v >= 1 && v <= 525600;
    },

    // The interval field is hidden while the schedule is off, so a wrong value there is not sent
    beforeSave() {
      const { item } = this;
      if (!item.sync_enabled && !this.validInterval(item.sync_interval)) item.sync_interval = 0;
    },

    // An external source sends no params that are empty or at their default, a list is trimmed
    // and a row with an empty part is dropped
    externalParams() {
      const defaults = DEFAULTS[this.item.type];
      const params = {};
      // A cleared field can hold null
      const trim = (x) => (typeof x === 'string' ? x.trim() : (x ?? ''));
      Object.entries(this.item.params).forEach(([key, value]) => {
        let v = trim(value);
        if (Array.isArray(v)) {
          v = v.map((x) => (typeof x === 'object' && x !== null ? Object.fromEntries(
            Object.entries(x).map(([k, part]) => [k, trim(part)]),
          ) : trim(x)));
          v = v.filter((x) => (typeof x === 'string' ? x : Object.values(x).every(Boolean)));
        }
        if (v !== '' && v !== false && v !== defaults[key] && !(Array.isArray(v) && v.length === 0)) params[key] = v;
      });
      return params;
    },

    save() {
      if (!this.item || !this.external) return ItemFormBase.methods.save.call(this);
      return ItemFormBase.methods.save.call(this, { params: this.externalParams() });
    },

    // Reads the source with the settings on the screen, nothing is saved
    async check() {
      this.forgetCheck();
      const { valid } = await this.$refs.form.validate();
      if (!valid) return;

      const seq = this.checkSeq;
      this.checkAbort = new AbortController();
      this.checking = true;
      let result;
      try {
        result = (await axios.post(`${this.getItemsUrl()}/check`, {
          id: this.isNew ? 0 : this.itemId,
          name: this.item.name,
          type: this.item.type,
          key_id: this.item.key_id,
          params: this.externalParams(),
        }, { signal: this.checkAbort.signal })).data;
      } catch (err) {
        result = { error: getErrorMessage(err) };
      }
      if (seq !== this.checkSeq) return;
      this.checkResult = result;
      this.checking = false;
    },

    getNewItem() {
      const item = {
        name: '', type: this.type, sync_enabled: false, sync_interval: 0,
      };
      if (this.type === 'active_directory') {
        item.key_id = null;
        item.params = { ...AD_LISTS, ...AD_DEFAULTS };
      } else if (this.type === 'netbox') {
        item.key_id = null;
        item.params = { ...structuredClone(NETBOX_LISTS), ...NETBOX_DEFAULTS };
      } else {
        item.repository_id = null;
        item.params = { path: '' };
      }
      return item;
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/inventory/${this.inventoryId}/sources`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/inventory/${this.inventoryId}/sources/${this.itemId}`;
    },
  },
};
</script>
