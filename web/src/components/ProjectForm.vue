<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="item != null"
    class="project-form"
    data-testid="newProject-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="newProject-error"
    >{{ formError }}</v-alert>

    <v-text-field
      v-model="item.name"
      :label="$t(projectNameTitle)"
      :rules="[(v) => !!v || $t('project_name_required')]"
      required
      :disabled="formSaving"
      data-testid="newProject-name"
    ></v-text-field>

    <v-text-field
      v-model.number="item.max_parallel_tasks"
      :label="$t('maxNumberOfParallelTasksOptional')"
      :disabled="formSaving"
      :rules="[
        (v) => v == null || v === '' || Math.floor(v) === v || $t('mustBeInteger'),
        (v) => v == null || v === '' || v >= 0 || $t('mustBe0OrGreater'),
      ]"
      hint="Should be 0 or greater, 0 - unlimited."
      type="number"
      :step="1"
      data-testid="newProject-maxParallelTasks"
    ></v-text-field>

    <v-select
      v-if="hasDefaultExecutionEnvironment"
      v-model="item.default_execution_environment_id"
      :label="$t('executionEnvironment_defaultProject')"
      :items="executionEnvironmentItems"
      :hint="$t('executionEnvironment_defaultProjectHint')"
      persistent-hint
      class="mb-4"
      :disabled="formSaving"
      data-testid="newProject-defaultExecutionEnvironment"
    ></v-select>

    <v-text-field
      v-model="item.alert_chat"
      :label="$t('telegramChatIdOptional')"
      :disabled="formSaving"
      data-testid="newProject-tg"
    ></v-text-field>

    <v-checkbox
      class="mt-0"
      v-model="item.alert"
      :label="$t('allowAlertsForThisProject')"
      data-testid="newProject-alert"
    ></v-checkbox>

    <v-switch
      data-testid="newProject-demo"
      v-if="itemId === 'new' && !hideDemoSwitch"
      v-model="item.demo"
      label="Demo"
      style="position: absolute; left: 24px; bottom: 15px"
      hide-details
    />
  </v-form>
</template>
<script>
import ItemFormBase from '@/components/ItemFormBase';

export default {
  mixins: [ItemFormBase],
  props: {
    projectNameTitle: {
      type: String,
      default: 'projectName',
    },
    hideDemoSwitch: Boolean,
    features: Object,
  },

  data() {
    return {
      executionEnvironments: [],
      savedDefault: null,
    };
  },

  computed: {
    // A new project has no environments to choose from yet.
    hasDefaultExecutionEnvironment() {
      return !this.isNew && (this.canChooseDefault || this.savedDefault != null);
    },

    // Without the plan, and in the open-source build, a default left from before still applies to
    // the tasks, so it can be cleared.
    canChooseDefault() {
      return this.isPro && !!this.features?.execution_environments;
    },

    executionEnvironmentItems() {
      return [
        { value: null, title: this.$t('executionEnvironment_noDefault') },
        ...this.executionEnvironments.filter((env) => this.canChooseDefault
          || env.id === this.savedDefault).map((env) => ({ value: env.id, title: env.name })),
      ];
    },
  },

  methods: {
    getItemsUrl() {
      return '/api/projects';
    },
    getSingleItemUrl() {
      return `/api/project/${this.itemId}`;
    },
    async afterLoadData() {
      this.savedDefault = this.item.default_execution_environment_id ?? null;
      if (this.hasDefaultExecutionEnvironment) {
        this.item.default_execution_environment_id ??= null;
        this.executionEnvironments = await this.loadEndpoint(
          `${this.getSingleItemUrl()}/execution_environments`,
        );
      }
    },
    beforeSave() {
      if (this.item.max_parallel_tasks === '') {
        this.item.max_parallel_tasks = 0;
      }
    },
  },
};
</script>

<style lang="scss">
// The label of the alerts checkbox in the secondary text colour, as every `.v-label` of Vuetify 2
// (`.theme--light.v-label`: .6, .7 dark); Vuetify 4 writes it in the colour around it, .87 on the
// New Project page.
.project-form .v-checkbox .v-label {
  color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
  opacity: 1;
}
</style>
