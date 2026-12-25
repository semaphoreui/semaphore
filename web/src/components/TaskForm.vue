<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="isLoaded()"
    @submit.prevent="save()"
    data-testid="newTask-form"
    :data-state="formSaving ? 'loading' : (formError
      ? 'error'
      : ((template.type === 'deploy' && buildTasks == null)
        || (needInventory && inventory == null) ? 'loading' : 'ready'))"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="newTask-error"
    >{{ formError }}
    </v-alert>

    <v-alert
      color="blue"
      theme="dark"
      closable
      density="compact"
      @update:model-value="item.commit_hash=null"
      v-model="hasCommit"
      class="overflow-hidden mt-2 TaskForm__commit"
      data-testid="newTask-commit"
    >
      <div
        style="font-weight: bold;"
        data-testid="newTask-commitHash"
      >
        <v-icon size="small">mdi-source-fork</v-icon>
        {{ (item.commit_hash || '').substr(0, 10) }}
      </div>
      <div
        v-if="sourceTask && sourceTask.commit_message"
        data-testid="newTask-commitMessage"
      >
        {{ sourceTask.commit_message.substring(0, 50) }}
      </div>
    </v-alert>

    <v-autocomplete
      v-if="buildTasks != null && template.type === 'deploy'"
      v-model="item.build_task_id"
      :label="$t('buildVersion')"
      :items="buildTasks"
      item-value="id"
      :item-title="(itm) => getTaskMessage(itm)"
      :rules="[v => !!v || $t('build_version_required')]"
      required
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="newTask-buildTaskId"
    />

    <v-skeleton-loader
      v-else-if="template.type === 'deploy'"
      type="card"
      height="54"
      class="overflow-hidden"
      data-testid="newTask-buildTaskLoading"
      style="margin-bottom: 16px; margin-top: 4px;"
    ></v-skeleton-loader>

    <v-text-field
      v-model="item.message"
      :label="$t('messageOptional')"
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="newTask-message"
    />

    <div v-for="(v) in template.survey_vars || []" :key="v.name">

      <v-text-field
        v-if="v.type === 'secret'"
        :label="v.title"
        :hint="v.description"
        v-model="editedSecretEnvironment[v.name]"
        :required="v.required"
        class="masked-secret-input"
        :data-testid="`newTask-survey-${v.name}`"
        :rules="[
            val => !v.required || !!val || v.title + $t('isRequired'),
          ]"
        variant="outlined"
        density="compact"
      />

      <v-select
        clearable
        v-else-if="v.type === 'enum' || v.type === 'select'"
        :label="v.title + (v.required ? ' *' : '')"
        :hint="v.description"
        v-model="editedEnvironment[v.name]"
        :required="v.required"
        :rules="[
          val => !v.required || (Array.isArray(val) ? val.length > 0 : val != null)
          || v.title + ' ' + $t('isRequired')
        ]"
        :items="v.values"
        item-title="name"
        item-value="value"
        variant="outlined"
        density="compact"
        :multiple="v.type === 'select'"
        :chips="v.type === 'select'"
        class="TaskForm__select"
        :data-testid="`newTask-survey-${v.name}`"
      >
      <template v-if="v.type === 'select'" v-slot:chip="{ item, index }">
        <v-chip
          size="small"
          closable
          @click:close="deleteItem(v.name, index)"
          :data-testid="`newTask-surveyChip-${v.name}`"
        >
          {{ item && item.name ? item.name : String(item) }}
        </v-chip>
      </template>
    </v-select>

      <v-textarea
        v-else-if="v.type === 'text'"
        :label="v.title + (v.required ? ' *' : '')"
        :hint="v.description"
        v-model="editedEnvironment[v.name]"
        :required="v.required"
        :rules="[
          val => !v.required || !!val || v.title + ' ' + $t('isRequired'),
        ]"
        rows="3"
        auto-grow
        variant="outlined"
        density="compact"
        class="TaskForm__text"
        :data-testid="`newTask-survey-${v.name}`"
      />

      <v-text-field
        v-else
        :label="v.title + (v.required ? ' *' : '')"
        :hint="v.description"
        v-model="editedEnvironment[v.name]"
        :required="v.required"
        :rules="[
          val => !v.required || !!val || v.title + ' ' + $t('isRequired'),
          val => !val || v.type !== 'int' || /^-?\d+$/.test(val) ||
          v.title + ' ' + $t('mustBeInteger'),
        ]"
        variant="outlined"
        density="compact"
        :data-testid="`newTask-survey-${v.name}`"
      />
    </div>

    <v-text-field
      v-model="git_branch"
      :label="fieldLabel('branch')"
      variant="outlined"
      density="compact"
      required
      :disabled="formSaving"
      v-if="canOverrideBranch"
      data-testid="newTask-gitBranch"
    />

    <v-autocomplete
      v-model="inventory_id"
      :label="fieldLabel('inventory')"
      :items="inventory"
      item-value="id"
      item-title="name"
      variant="outlined"
      density="compact"
      required
      :disabled="formSaving"
      v-if="inventory != null && needInventory"
      data-testid="newTask-inventoryId"
    ></v-autocomplete>

    <v-skeleton-loader
      v-else-if="needInventory"
      type="card"
      height="46"
      class="overflow-hidden"
      data-testid="newTask-inventoryLoading"
      style="margin-bottom: 16px; margin-top: 4px;"
    ></v-skeleton-loader>

    <v-checkbox
      v-if="failedHostCount > 0"
      v-model="retryFailed"
      class="mt-0"
      hide-details
      data-testid="newTask-retryFailed"
      :label="`${$t('retryFailedHosts')} (${failedHostCount})`"
    />

    <TaskParamsAnsibleForm
      v-if="template.app === 'ansible'"
      data-testid="newTask-ansible"
      v-model="item.params"
      :app="template.app"
      :hide-limit="retryFailed"
      :template-params="template.task_params || {}"
    />

    <TaskParamsTerraformForm
      v-else-if="['terraform', 'tofu', 'terragrunt'].includes(template.app)"
      data-testid="newTask-terraform"
      v-model="item.params"
      :app="template.app"
      :template-params="template.task_params || {}"
    />

    <TaskParamsAgentForm
      v-else-if="isAgent"
      v-model="item.params"
      :template-params="template.task_params || {}"
      test-id="newTask-agentPrompt"
    />

    <ArgsPicker
      v-if="template.allow_override_args_in_task"
      :vars="args"
      title="CLI args"
      test-id="newTask-args"
      data-testid="newTask-args"
      @change="setArgs"
    />

  </v-form>
</template>
<script>
/* eslint-disable import/no-extraneous-dependencies,import/extensions */

import ItemFormBase from '@/components/ItemFormBase';
import axios from 'axios';
import ArgsPicker from '@/components/ArgsPicker.vue';
import AppFieldsMixin from '@/components/AppFieldsMixin';
import TaskParamsAnsibleForm from '@/components/TaskParamsAnsibleForm.vue';
import TaskParamsTerraformForm from '@/components/TaskParamsTerraformForm.vue';
import TaskParamsAgentForm from '@/components/TaskParamsAgentForm.vue';
import { AGENT_APPS } from '@/lib/constants';

export default {
  mixins: [ItemFormBase, AppFieldsMixin],

  props: {
    template: Object,
    sourceTask: Object,
    // Without read_project nothing is listed to pick from, the template's own values are used.
    canRead: Boolean,
  },

  components: {
    TaskParamsAnsibleForm,
    TaskParamsTerraformForm,
    TaskParamsAgentForm,
    ArgsPicker,
  },

  data() {
    return {
      buildTasks: null,
      hasCommit: null,
      editedEnvironment: null,
      editedSecretEnvironment: null,
      cmOptions: {
        tabSize: 2,
        mode: 'application/json',
        lineNumbers: true,
        line: true,
        lint: true,
        indentWithTabs: false,
      },
      inventory: null,
      repository: null,
      failedHostCount: 0,
      retryFailed: false,
    };
  },

  computed: {
    needInventory() {
      return this.canRead && this.needField('inventory') && this.template.task_params?.allow_override_inventory;
    },

    // A monorepo is shared by every template on the repository's own branch, so
    // the task may not pick one even if the template still says it may.
    canOverrideBranch() {
      return this.needField('allow_override_branch')
        && this.template.allow_override_branch_in_task
        && !this.repository?.monorepo;
    },

    args() {
      let res = this.item.arguments;

      if (res == null) {
        res = this.template.arguments;
      }

      if (res == null) {
        res = '[]';
      }

      return JSON.parse(res);
    },

    app() {
      return this.template.app;
    },

    isAgent() {
      return AGENT_APPS.includes(this.template.app);
    },

    inventory_id: {
      get() {
        return (this.item || {}).inventory_id || this.template.inventory_id;
      },
      set(newValue) {
        this.item.inventory_id = newValue;
      },
    },

    git_branch: {
      get() {
        // A cleared field keeps '' (sent as is): fall back to the template's branch only while
        // the task has none — in Vue 3 the getter re-runs after every edit.
        return (this.item || {}).git_branch ?? this.template.git_branch;
      },
      set(newValue) {
        this.item.git_branch = newValue;
      },
    },
  },

  watch: {
    needReset(val) {
      if (val) {
        if (this.item) {
          this.item.template_id = this.template.id;
        }
        this.buildTasks = null;
        this.inventory = null;
        // this.template = null;
      }
    },

    template(val) {
      if (this.item) {
        this.item.template_id = val?.id;
      }
    },

    sourceTask(val) {
      this.assignItem(val);
    },

    hasCommit(val) {
      if (val == null) {
        this.commit_hash = null;
      }
    },
  },

  created() {
    this.refreshItem();
  },

  methods: {

    setArgs(args) {
      this.item.arguments = JSON.stringify(args || []);
    },

    deleteItem(name, index) {
      if (Array.isArray(this.editedEnvironment?.[name])) {
        this.editedEnvironment[name].splice(index, 1);
      }
    },

    getTaskMessage(task) {
      let buildTask = task;

      while (buildTask.version == null && buildTask.build_task != null) {
        buildTask = buildTask.build_task;
      }

      if (!buildTask) {
        return '';
      }

      return buildTask.version + (buildTask.message ? ` — ${buildTask.message}` : '');
    },

    assignItem(val) {
      const v = val || {};

      if (this.item == null) {
        this.item = {};
      }

      Object.keys(v).forEach((field) => {
        this.item[field] = v[field];
      });

      this.editedEnvironment = JSON.parse(v.environment || '{}');
      this.editedSecretEnvironment = JSON.parse(v.secret || '{}');
      this.hasCommit = v.commit_hash != null;

      this.normalizeSelectValues();
    },

    isLoaded() {
      return this.item != null && this.template != null;
    },

    beforeSave() {
      this.item.environment = JSON.stringify(this.editedEnvironment);
      this.item.secret = JSON.stringify(this.editedSecretEnvironment);

      // A re-run copies the params of the source task. A prompt the template does not let a task
      // replace (any more) is not shown, and the server would refuse the task for it.
      if (this.isAgent && !this.template.task_params?.allow_override_prompt && this.item.params) {
        delete this.item.params.prompt;
      }

      // A re-run of a retry copies the task that one retried, this task names its own source.
      if (this.item.params) {
        this.item.params = { ...this.item.params };
        delete this.item.params.retry_failed_task_id;
        if (this.retryFailed) {
          this.item.params.retry_failed_task_id = this.sourceTask.id;
        }
      }
    },

    // A task can be retried on the hosts it failed on, when it has such hosts.
    async loadFailedHostCount() {
      if (!this.sourceTask?.id || this.template.app !== 'ansible') {
        return 0;
      }
      try {
        return (await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/tasks/${this.sourceTask.id}/ansible/hosts?failed=1`,
          responseType: 'json',
        })).data.length;
      } catch (e) {
        // The dialog still runs the whole task when the hosts cannot be read.
        return 0;
      }
    },

    refreshItem() {
      this.assignItem(this.sourceTask);

      this.item.template_id = this.template.id;

      if (!this.item.params) {
        this.item.params = {};
      }

      ['tags', 'limit', 'skip_tags'].forEach((param) => {
        if (!this.item.params[param]) {
          this.item.params[param] = (this.template.task_params || {})[param];
        }
      });
    },

    // The build template may be hidden from the member, then there is nothing to pick from.
    async loadBuildTasks() {
      try {
        return (await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/templates/${this.template.build_template_id}/tasks?status=success&limit=20`,
          responseType: 'json',
        })).data.filter((task) => task.status === 'success');
      } catch (e) {
        if (e.response && e.response.status === 404) {
          return [];
        }
        throw e;
      }
    },

    async afterLoadData() {
      this.refreshItem();

      this.retryFailed = false;
      this.failedHostCount = 0;
      const { sourceTask } = this;
      const failedHostCount = this.loadFailedHostCount();

      [
        this.buildTasks,
        this.inventory,
        this.repository,
      ] = await Promise.all([

        this.template.type === 'deploy' ? await this.loadBuildTasks() : [],

        this.needInventory ? (await axios({
          keys: 'get',
          url: this.getInventoryUrl(),
          responseType: 'json',
        })).data : [],

        // The template carries only the repository id, and the monorepo flag
        // decides whether the branch prompt is shown at all.
        this.canRead && this.template.allow_override_branch_in_task ? (await axios({
          keys: 'get',
          url: `/api/project/${this.projectId}/repositories`,
          responseType: 'json',
        })).data.find((r) => r.id === this.template.repository_id) || null : null,
      ]);

      if (this.item.build_task_id == null
        && this.buildTasks.length > 0
        && this.buildTasks.length > 0) {
        this.item.build_task_id = this.buildTasks[0].id;
      }

      ['tags', 'limit', 'skip_tags'].forEach((param) => {
        if (!this.item.params[param]) {
          this.item.params[param] = (this.template.task_params || {})[param];
        }
      });

      const defaultVars = (this.template.survey_vars || [])
        .filter((s) => s.default_value)
        .reduce((res, curr) => ({
          ...res,
          [curr.name]: curr.default_value,
        }), {});

      this.editedEnvironment = {
        ...defaultVars,
        ...this.editedEnvironment,
      };

      this.normalizeSelectValues();

      // The count is asked for at once and shown after the defaults are in place.
      // The dialog may show another task by the time the answer comes.
      const count = await failedHostCount;
      if (sourceTask === this.sourceTask) {
        this.failedHostCount = count;
      }
    },

    getInventoryUrl() {
      let res = `/api/project/${this.projectId}/inventory?app=${this.app}`;
      switch (this.app) {
        case 'terraform':
        case 'tofu':
          res += `&template_id=${this.template.id}`;
          break;
        default:
          break;
      }
      return res;
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/tasks`;
    },

    normalizeSelectValues() {
      if (!this.template || !this.template.survey_vars) return;
      this.template.survey_vars.forEach((sv) => {
        if (sv.type !== 'select') return;
        const cur = this.editedEnvironment[sv.name];
        if (cur == null || cur === '') {
          this.editedEnvironment[sv.name] = [];
        } else if (!Array.isArray(cur)) {
          this.editedEnvironment[sv.name] = [cur];
        }
      });
    },
  },
};
</script>
<style lang="scss">
// The close button of the commit alert, as `.v-alert__dismissible` of Vuetify 2: centred on the
// alert's height and pulled 8 px into its padding (margin -16px -8px -16px 8px). Vuetify 4 puts it
// in the first row of the alert grid, 16 px from the text.
.TaskForm__commit > .v-alert__close {
  grid-row: 1 / -1;
  align-self: center;
  margin-inline: 8px -8px;
}

.TaskForm__commit > .v-alert__close > .v-btn {
  margin-block: 0;
}

// The text survey variable: the dense outlined auto-grow textarea of Vuetify 2 (`.v-textarea
// textarea`) — lines of 28 px, 6 px above the text, none below, at least rows × 24 px high (its
// `rowHeight`): a 78 px box for three rows, not 88 px.
.TaskForm__text.v-textarea--field-sizing textarea.v-field__input {
  line-height: 28px;
  padding-top: 6px;
  padding-bottom: 0;
  min-height: calc(3 * 24px + 6px);
}

// Its resting label stays 8 px down, where it was.
.TaskForm__text .v-field-label:not(.v-field-label--floating) {
  top: 8px;
}

// The chips of a multiple survey select 4 px apart from the field edge and from each other
// (`.v-select__selections .v-chip`: margin 0 4px), not 0 and 2 px with a 2 px column gap of the
// field input as in Vuetify 4.
.TaskForm__select.v-select--chips {
  .v-field__input {
    column-gap: 0;
  }

  .v-select__selection {
    margin-inline: 4px;
  }
}
</style>
