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
      variant="outlined"
      density="compact"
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
      variant="outlined"
      density="compact"
    ></v-text-field>

    <v-text-field
      v-model="item.alert_chat"
      :label="$t('telegramChatIdOptional')"
      :disabled="formSaving"
      data-testid="newProject-tg"
      variant="outlined"
      density="compact"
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
      style="position: absolute; inset-inline-start: 24px; bottom: 15px"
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
  },
  methods: {
    getItemsUrl() {
      return '/api/projects';
    },
    getSingleItemUrl() {
      return `/api/project/${this.itemId}`;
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
