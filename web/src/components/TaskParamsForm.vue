<template>
  <div :data-state="needInventory && inventory == null ? 'loading' : 'ready'">
    <v-text-field
      v-model="item.message"
      :label="$t('messageOptional')"
      variant="outlined"
      density="compact"
      data-testid="taskParams-message"
    />

    <SurveyFields
      v-if="editedEnvironment"
      data-testid="taskParams-survey"
      :vars="template.survey_vars || []"
      :value="editedEnvironment"
      :secret-value="editedSecretEnvironment"
      :workflow-vars="workflowVars"
      :survey-inputs="surveyInputs"
      @bind="(name, workflowVar) => $emit('bind', name, workflowVar)"
      @unbind="$emit('unbind', $event)"
    />

    <v-text-field
      v-model="git_branch"
      data-testid="taskParams-gitBranch"
      :label="fieldLabel('branch')"
      variant="outlined"
      density="compact"
      required
      v-if="needField('allow_override_branch') && template.allow_override_branch_in_task"
    />

    <v-autocomplete
      v-model="inventory_id"
      data-testid="taskParams-inventoryId"
      :label="fieldLabel('inventory')"
      :items="inventory"
      item-value="id"
      item-title="name"
      variant="outlined"
      density="compact"
      required
      v-if="inventory != null && needInventory"
    ></v-autocomplete>

    <!-- Vuetify 3 does not clip the bones of type="card" (206 px) to the height: overflow hidden,
         as Vuetify 2 drew it -->
    <v-skeleton-loader
      v-else-if="needInventory"
      data-testid="taskParams-loading"
      type="card"
      height="46"
      style="margin-bottom: 16px; margin-top: 4px; overflow: hidden"
    ></v-skeleton-loader>

    <TaskParamsAnsibleForm
      v-if="template.app === 'ansible'"
      data-testid="taskParams-ansible"
      v-model="item.params"
      :app="template.app"
      :template-params="template.task_params || {}"
    />

    <TaskParamsTerraformForm
      v-else-if="['terraform', 'tofu', 'terragrunt'].includes(template.app)"
      data-testid="taskParams-terraform"
      v-model="item.params"
      :app="template.app"
      :template-params="template.task_params || {}"
    />

    <!-- Keyed by the template: the field starts over with the prompt of the new one. -->
    <TaskParamsAgentForm
      v-else-if="isAgent"
      :key="template.id"
      v-model="item.params"
      :template-params="template.task_params || {}"
    />

    <ArgsPicker
      v-if="template.allow_override_args_in_task"
      test-id="taskParams-args"
      :vars="args"
      title="CLI args"
      @change="setArgs"
    />
  </div>
</template>
<script>
/* eslint-disable import/no-extraneous-dependencies,import/extensions */

import axios from 'axios';
import ArgsPicker from '@/components/ArgsPicker.vue';
import AppFieldsMixin from '@/components/AppFieldsMixin';
import TaskParamsAnsibleForm from '@/components/TaskParamsAnsibleForm.vue';
import TaskParamsTerraformForm from '@/components/TaskParamsTerraformForm.vue';
import TaskParamsAgentForm from '@/components/TaskParamsAgentForm.vue';
import SurveyFields from '@/components/SurveyFields.vue';
import { AGENT_APPS } from '@/lib/constants';

export default {
  mixins: [AppFieldsMixin],

  props: {
    modelValue: Object,
    template: Object,
    // Workflow task node only, passed through to SurveyFields: the workflow's
    // survey variables a field may be bound to (null = no binding UI) and the
    // node's current bindings (WorkflowNode.survey_inputs); `bind` and
    // `unbind` are re-emitted for the owner to store.
    workflowVars: { type: Array, default: null },
    surveyInputs: { type: Array, default: () => [] },
  },

  components: {
    TaskParamsAnsibleForm,
    TaskParamsTerraformForm,
    TaskParamsAgentForm,
    ArgsPicker,
    SurveyFields,
  },

  emits: ['bind', 'unbind', 'update:modelValue'],

  data() {
    return {
      item: null,
      editedEnvironment: null,
      editedSecretEnvironment: null,
      inventory: null,
    };
  },

  computed: {
    needInventory() {
      return this.template.task_params?.allow_override_inventory;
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
        return (this.item || {}).git_branch || this.template.git_branch;
      },
      set(newValue) {
        this.item.git_branch = newValue;
      },
    },
  },

  watch: {
    editedEnvironment: {
      handler(newVal, oldVal) {
        if (oldVal == null) {
          return;
        }
        this.item.environment = JSON.stringify(this.editedEnvironment);
        this.$emit('update:modelValue', this.item);
      },
      deep: true,
      immediate: true,
    },

    editedSecretEnvironment: {
      handler(newVal, oldVal) {
        if (oldVal == null) {
          return;
        }
        this.item.secret = JSON.stringify(this.editedSecretEnvironment);
        this.$emit('update:modelValue', this.item);
      },
      deep: true,
      immediate: true,
    },

    item: {
      handler(newVal, oldVal) {
        if (oldVal == null) {
          return;
        }
        this.$emit('update:modelValue', newVal);
      },
      deep: true,
      immediate: true,
    },

    // A schedule or an integration keeps this form while its template is changed. A prompt
    // kept from the previous template would be saved unseen where the new one shows no field,
    // and the server refuses every run for it; where it shows one, the task would run with a
    // prompt written for another template.
    'template.id': function onTemplateChange(id, oldId) {
      if (oldId != null && id !== oldId) {
        this.dropAgentPrompt();
        this.dropTemplateValues();
        this.loadTemplateData();
      }
    },

    needReset(val) {
      if (val) {
        // if (this.item) {
        //   this.item.template_id = this.template.id;
        // }
        this.buildTasks = null;
        this.inventory = null;
        // this.template = null;
      }
    },
  },

  async created() {
    await this.afterLoadData();
  },

  methods: {
    setArgs(args) {
      this.item.arguments = JSON.stringify(args || []);
    },

    assignItem(val) {
      const v = val || {};

      // Build the item in one assignment so every edited key is reactive and
      // the deep `item` watcher (which emits `update:modelValue`) fires on any change.
      // Keys added to an already-reactive object one by one are NOT reactive
      // in Vue 2, which silently swallowed edits of params/message/branch/etc.
      this.item = {
        message: '',
        arguments: null,
        git_branch: null,
        inventory_id: null,
        params: {},
        ...this.item,
        ...v,
      };

      this.editedEnvironment = JSON.parse(v.environment || '{}');
      this.editedSecretEnvironment = JSON.parse(v.secret || '{}');

      // Normalize select type variables to ensure they are arrays
      if (this.template && this.template.survey_vars) {
        this.template.survey_vars.forEach((surveyVar) => {
          if (surveyVar.type === 'select' && this.editedEnvironment[surveyVar.name] !== undefined) {
            const currentValue = this.editedEnvironment[surveyVar.name];
            if (!Array.isArray(currentValue)) {
              this.editedEnvironment[surveyVar.name] = currentValue == null || currentValue === '' ? [] : [currentValue];
            }
          }
        });
      }
    },

    isLoaded() {
      return this.item != null && this.template != null;
    },

    // Removes the task's own prompt, so that it runs with the prompt of the template.
    dropAgentPrompt() {
      if (this.item?.params && 'prompt' in this.item.params) {
        delete this.item.params.prompt;
      }
    },

    // Removes what belongs to the previous template: the inventory, the survey answers and the
    // params copied from it. The server passes every answer on, even one the survey does not ask.
    dropTemplateValues() {
      this.inventory = null;
      this.item.inventory_id = null;
      this.item.params = {
        ...this.item.params, tags: undefined, limit: undefined, skip_tags: undefined,
      };
      this.editedEnvironment = {};
      this.editedSecretEnvironment = {};
    },

    refreshItem() {
      this.assignItem(this.modelValue);

      if (!this.item.params) {
        this.item.params = {};
      }

      // A prompt saved while the template let a task replace it is not shown once the template
      // forbids that, and the server would refuse the task for it (like TaskForm.beforeSave).
      if (this.isAgent && !this.template.task_params?.allow_override_prompt) {
        this.dropAgentPrompt();
      }

      ['tags', 'limit', 'skip_tags'].forEach((param) => {
        if (!this.item.params[param]) {
          this.item.params[param] = (this.template.task_params || {})[param];
        }
      });
    },

    async afterLoadData() {
      this.refreshItem();
      await this.loadTemplateData();
    },

    async loadTemplateData() {
      // Filled before the requests, as the form can be saved while they are pending.
      ['tags', 'limit', 'skip_tags'].forEach((param) => {
        if (!this.item.params[param]) {
          this.item.params[param] = (this.template.task_params || {})[param];
        }
      });

      const defaultVars = (this.template.survey_vars || [])
        .filter((s) => s.default_value)
        .reduce(
          (res, curr) => ({
            ...res,
            [curr.name]: curr.default_value,
          }),
          {},
        );

      this.editedEnvironment = { ...defaultVars, ...this.editedEnvironment };

      // Ensure select type variables without values are initialized as empty arrays
      (this.template.survey_vars || []).forEach((surveyVar) => {
        if (surveyVar.type !== 'select') return;
        const cur = this.editedEnvironment[surveyVar.name];
        if (cur == null || cur === '') {
          this.editedEnvironment[surveyVar.name] = [];
        } else if (!Array.isArray(cur)) {
          this.editedEnvironment[surveyVar.name] = [cur];
        }
      });

      const templateId = this.template.id;
      const inventoryUrl = this.needInventory ? this.getInventoryUrl() : null;

      const [buildTasks, inventory] = await Promise.all([
        this.template.type === 'deploy'
          ? (
            await axios({
              keys: 'get',
              url: `/api/project/${this.template.project_id}/templates/${this.template.build_template_id}/tasks?status=success&limit=20`,
              responseType: 'json',
            })
          ).data.filter((task) => task.status === 'success')
          : [],

        inventoryUrl
          ? (
            await axios({
              keys: 'get',
              url: inventoryUrl,
              responseType: 'json',
            })
          ).data
          : [],
      ]);

      // The template was changed meanwhile: its own load fills the form.
      if (this.template?.id !== templateId) {
        return;
      }

      this.buildTasks = buildTasks;
      this.inventory = inventory;
    },

    getInventoryUrl() {
      let res = `/api/project/${this.template.project_id}/inventory?app=${this.app}`;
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
  },
};
</script>
