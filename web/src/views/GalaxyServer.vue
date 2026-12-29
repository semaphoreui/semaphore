<template>
  <div
    v-if="items != null"
    data-testid="galaxyServer-page"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <YesNoDialog
      :title="$t('deleteGalaxyCollection')"
      :text="$t('askDeleteGalaxyCollection')"
      v-model="deleteItemDialog"
      test-id="galaxyServerDeleteDialog"
      @yes="deleteItem(itemId)"
    />

    <v-toolbar flat>
      <v-btn
        icon
        variant="text"
        class="mr-4"
        @click="returnToProjects()"
        data-testid="galaxyServer-back"
      >
        <v-icon>mdi-arrow-left</v-icon>
      </v-btn>
      <v-toolbar-title
        class="flex-0-1"
        data-testid="galaxyServer-title"
      >{{ $t('galaxyServer') }}</v-toolbar-title>
      <v-spacer></v-spacer>
      <v-btn
        v-if="usable"
        color="primary"
        variant="elevated"
        :loading="uploading"
        @click="$refs.file.click()"
        data-testid="galaxyServer-upload"
      >{{ $t('uploadGalaxyCollection') }}</v-btn>
      <input
        ref="file"
        type="file"
        accept=".gz"
        hidden
        :aria-label="$t('uploadGalaxyCollection')"
        data-testid="galaxyServer-file"
        @change="upload($event)"
      />
    </v-toolbar>

    <v-divider />

    <ProFeatureEmpty
      v-if="!available"
      icon="mdi-package-variant-closed"
      :title="$t('galaxyServer')"
      :text="$t('galaxy_server_pro_text')"
      feature="galaxy_server"
      :can-upgrade="isAdmin"
      :plan-tier="(systemInfo || {}).plan_tier"
      :pro-user="!!(user || {}).pro"
    />

    <v-alert
      v-else-if="!enabled"
      type="info"
      variant="tonal"
      class="PageAlert"
      data-testid="galaxyServer-disabled"
    >
      <span v-html="$t('galaxyServerDisabled')"></span>
    </v-alert>

    <template v-else>
      <v-text-field
        v-model="search"
        :label="$t('search')"
        prepend-inner-icon="mdi-magnify"
        variant="outlined"
        density="compact"
        hide-details
        clearable
        class="mx-4 mt-4"
        style="max-width: 360px"
        data-testid="galaxyServer-search"
      />

      <v-data-table
        :headers="headers"
        :items="rows"
        :search="search || ''"
        class="mt-4 FixedPageSizeTable"
        :items-per-page-options="[20]"
        :items-per-page="20"
        :page-text="items.length === 0 ? '–' : undefined"
        data-testid="galaxyServer-table"
      >
        <template v-slot:item.source="{ item }">
          <v-chip
            size="small"
            label
            :color="item.source === 'upload' ? 'primary' : undefined"
            data-testid="galaxyServer-rowSource"
          >{{ $t(item.source === 'upload' ? 'galaxySourceUpload' : 'galaxySourceCache') }}</v-chip>
        </template>
        <template v-slot:item.size="{ item }">{{ formatSize(item.size) }}</template>
        <template v-slot:item.created="{ item }">{{ $filters.formatDate(item.created) }}</template>
        <template v-slot:item.actions="{ item }">
          <v-btn
            icon
            variant="text"
            @click="askDelete(item.id)"
            data-testid="galaxyServer-rowDelete"
          >
            <v-icon>mdi-delete</v-icon>
          </v-btn>
        </template>
      </v-data-table>
    </template>
  </div>
</template>
<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import ItemListPageBase from '@/components/ItemListPageBase';
import ProFeatureEmpty from '@/components/ProFeatureEmpty.vue';
import { getErrorMessage } from '@/lib/error';

export default {
  mixins: [ItemListPageBase],

  components: { ProFeatureEmpty },

  props: {
    systemInfo: Object,
    isAdmin: Boolean,
  },

  data() {
    return { search: '', uploading: false };
  },

  computed: {
    available() {
      return !!((this.systemInfo || {}).features || {}).galaxy_server;
    },

    // Set by an administrator in the server configuration.
    enabled() {
      return !!((this.systemInfo || {}).galaxy || {}).enabled;
    },

    usable() {
      return this.available && this.enabled;
    },

    rows() {
      return this.items.map((c) => ({ ...c, collection: `${c.namespace}.${c.name}` }));
    },
  },

  watch: {
    // The page can open before the system info is loaded, or a license can be activated on it.
    usable() {
      this.loadItems();
    },
  },

  methods: {
    // The page needs a global permission, not one of a project.
    allowActions() {
      return true;
    },

    getHeaders() {
      return [
        { title: this.$t('galaxyCollection'), key: 'collection' },
        { title: this.$t('version'), key: 'version' },
        { title: this.$t('galaxySource'), key: 'source' },
        { title: this.$t('galaxySize'), key: 'size' },
        { title: this.$t('galaxyAdded'), key: 'created' },
        { title: this.$t('actions'), key: 'actions', sortable: false },
      ];
    },

    formatSize(bytes) {
      return bytes < 1024 * 1024
        ? `${Math.max(1, Math.round(bytes / 1024))} KB`
        : `${(bytes / 1024 / 1024).toFixed(1)} MB`;
    },

    async loadItems() {
      if (!this.usable) {
        this.items = [];
        return;
      }
      try {
        this.items = (await axios.get(this.getItemsUrl())).data;
      } catch (err) {
        this.items = this.items || [];
        this.showError(err);
      }
    },

    async upload(event) {
      const input = event.target;
      const [file] = input.files;
      if (!file) {
        return;
      }
      const form = new FormData();
      form.append('file', file);
      this.uploading = true;
      try {
        const { data } = await axios.post(this.getItemsUrl(), form);
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: `${data.namespace}.${data.name} ${data.version}`,
        });
        await this.loadItems();
      } catch (err) {
        this.showError(err);
      } finally {
        this.uploading = false;
        // The same file can be picked again after an error.
        input.value = '';
      }
    },

    askDelete(id) {
      this.itemId = id;
      this.deleteItemDialog = true;
    },

    showError(err) {
      EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
    },

    returnToProjects() {
      EventBus.$emit('i-open-last-project');
    },

    getItemsUrl() {
      return '/api/galaxy_collections';
    },

    getSingleItemUrl() {
      return `/api/galaxy_collections/${this.itemId}`;
    },

    getEventName() {
      return 'i-galaxy-collection';
    },
  },
};
</script>
