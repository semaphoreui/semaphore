<template>
  <div
    v-if="items != null"
    data-testid="integrationMatcher-section"
    :data-state="items.length === 0 ? 'empty' : 'ready'"
  >
    <EditDialog
      v-model="editDialog"
      test-id="integrationMatcherDialog"
      help-doc="integration-matcher"
      :save-button-text="itemId === 'new' ? 'Create' : 'Save'"
      :title="`${itemId === 'new' ? 'New' : 'Edit'} Matcher`"
      :max-width="450"
      :transition="false"
      @save="loadItems"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <IntegrationMatcherForm
          :project-id="projectId"
          :integration-id="integrationId"
          :item-id="itemId"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <ObjectRefsDialog
      test-id="integrationMatcherRefsDialog"
      object-title="matcher"
      :object-refs="itemRefs"
      :integration-id="integrationId"
      v-model="itemRefsDialog"
    />

    <YesNoDialog
      test-id="integrationMatcherDeleteDialog"
      title="Delete Integration Matcher"
      text="Are you sure you want to delete this Integration Matcher?"
      v-model="deleteItemDialog"
      @yes="deleteItem(itemId)"
    />

    <div class="PagePanel">
      <div class="PagePanel__main">
        <h3>Matcher</h3>
        <v-spacer></v-spacer>
        <v-btn
            v-if="can(USER_PERMISSIONS.manageProjectResources)"
            color="primary"
            variant="elevated"
            @click="editItem('new')"
            data-testid="integrationMatcher-new"
        >New Matcher</v-btn
        >
      </div>
    </div>

    <v-divider />

    <!-- A run without matchers never starts; one with only Always starts on every request. -->
    <v-alert
      v-if="items.length === 0"
      type="warning"
      variant="tonal"
      density="compact"
      data-testid="integrationMatcher-noneWarning"
    >{{ $t('matchersNoneWarning') }}
    </v-alert>

    <!-- A dash for the range of an empty table, as the footer of Vuetify 2 wrote it. -->
    <v-data-table
      :headers="headers"
      :items="items"
      class="mt-4 IntegrationExtractorTable"
      :items-per-page="-1"
      :items-per-page-text="$t('rowsPerPage')"
      :page-text="items.length === 0 ? '–' : undefined"
      data-testid="integrationMatcher-table"
      :data-state="items.length === 0 ? 'empty' : 'ready'"
    >
      <template v-slot:item.name="{ item }">
        {{ item.name }}
      </template>
      <template v-slot:item.match_type="{ item }">
        <code data-testid="integrationMatcher-rowMatchType">{{ item.match_type }}</code>
      </template>
      <template v-slot:item.method="{ item }">
        <code data-testid="integrationMatcher-rowMethod">{{ item.method }}</code>
      </template>
      <template v-slot:item.body_data_type="{ item }">
        {{ item.body_data_type || 'N/A' }}
      </template>
      <template v-slot:item.key="{ item }">
        <code data-testid="integrationMatcher-rowKey">{{ item.key }}</code>
      </template>
      <template v-slot:item.value="{ item }">
        <code data-testid="integrationMatcher-rowValue">{{ item.value }}</code>
      </template>

      <template v-slot:item.actions="{ item }">
        <div style="white-space: nowrap" data-testid="integrationMatcher-rowActions">
          <v-btn
            icon
            variant="text"
            class="mr-1"
            @click="askDeleteItem(item.id)"
            data-testid="integrationMatcher-rowDelete"
          >
            <v-icon>mdi-delete</v-icon>
          </v-btn>

          <v-btn
            icon
            variant="text"
            class="mr-1"
            @click="editItem(item.id)"
            data-testid="integrationMatcher-rowEdit"
          >
            <v-icon>mdi-pencil</v-icon>
          </v-btn>
        </div>
      </template>
    </v-data-table>
  </div>
</template>
<script>
import ItemListPageBase from '@/components/ItemListPageBase';

import IntegrationMatcherForm from '@/components/IntegrationMatcherForm.vue';

export default {
  mixins: [ItemListPageBase],
  components: { IntegrationMatcherForm },
  computed: {
    // projectId() {
    //   if (/^-?\d+$/.test(this.$route.params.projectId)) {
    //     return parseInt(this.$route.params.projectId, 10);
    //   }
    //   return this.$route.params.projectId;
    // },
    integrationId() {
      if (/^-?\d+$/.test(this.$route.params.integrationId)) {
        return parseInt(this.$route.params.integrationId, 10);
      }
      return this.$route.params.integrationId;
    },

    /** Every matcher is Always: nothing filters the requests the group lets through. */
    onlyAlways() {
      return (this.items || []).length > 0
        && this.items.every((m) => m.match_type === 'always');
    },
  },
  methods: {
    allowActions() {
      return true;
    },
    getHeaders() {
      return [
        {
          title: 'Name',
          key: 'name',
          sortable: true,
        },
        {
          title: 'Match Type',
          key: 'match_type',
          sortable: true,
        },
        {
          title: 'Body Data Type',
          key: 'body_data_type',
          sortable: false,
        },
        {
          title: 'Key',
          key: 'key',
          sortable: true,
        },
        {
          title: 'Method',
          key: 'method',
          sortable: true,
        },
        {
          title: 'Value',
          key: 'value',
          sortable: true,
        },
        {
          title: '',
          key: 'actions',
          sortable: false,
        },
      ];
    },
    getItemsUrl() {
      return `/api/project/${this.projectId}/integrations/${this.integrationId}/matchers`;
    },
    getSingleItemUrl() {
      return `/api/project/${this.projectId}/integrations/${this.integrationId}/matchers/${this.itemId}`;
    },
    getEventName() {
      return 'w-integration-matcher';
    },
  },
};
</script>
