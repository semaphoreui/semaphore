<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="isLoaded"
    data-testid="integrationForm-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="integrationForm-error"
    >{{ formError }} </v-alert>

    <v-text-field
      v-model="item.name"
      label="Name"
      :rules="[(v) => !!v || 'Name is required']"
      required
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="integrationForm-name"
    ></v-text-field>

    <div
      v-if="workflowsEnabled"
      class="d-flex justify-space-between align-center mb-2 IntegrationForm__target"
      data-testid="integrationForm-target"
    >
      <b style="font-size: 13px; margin-left: 5px">{{ $t('integrationRunTarget') }}</b>
      <v-btn-toggle
        :model-value="target"
        @update:model-value="setTarget($event)"
        rounded="0"
        variant="text"
        class="IntegrationForm__targetToggle"
        mandatory
        :disabled="formSaving"
        data-testid="integrationForm-targetToggle"
      >
        <v-btn
          value="template"
          size="small"
          class="ma-0"
          style="border-radius: 4px"
          data-testid="integrationForm-target-template"
        >
          {{ $t('integrationTargetTemplate') }}
        </v-btn>
        <v-btn
          value="workflow"
          size="small"
          class="ma-0"
          style="border-radius: 4px"
          data-testid="integrationForm-target-workflow"
        >
          {{ $t('integrationTargetWorkflow') }}
        </v-btn>
      </v-btn-toggle>
    </div>

    <v-alert
      v-if="target === 'workflow' && !workflowsEnabled"
      type="info"
      variant="tonal"
      density="compact"
      class="IntegrationForm__workflowUnavailable"
      data-testid="integrationForm-workflowUnavailable"
    >
      {{ $t('integrationWorkflowTargetUnavailable', { id: item.workflow_id }) }}
    </v-alert>

    <div v-else-if="target === 'workflow'" style="position: relative">
      <!-- The lists of the two target autocompletes 1 px under the field and at most 304 px high,
           as the menus of Vuetify 2 (`menu-props`; Vuetify 4: flush with the field, 310 px). -->
      <v-autocomplete
        v-model="item.workflow_id"
        :label="$t('workflowToRun')"
        clearable
        :items="workflows"
        item-value="id"
        item-title="name"
        :rules="[(v) => !!v || $t('integrationTargetRequired')]"
        :disabled="formSaving || !workflowIntegrationsAvailable"
        variant="outlined"
        density="compact"
        class="IntegrationForm__workflow"
        :menu-props="{ maxHeight: 304, offset: 1 }"
        data-testid="integrationForm-workflowId"
      ></v-autocomplete>

      <v-chip
        v-if="!workflowIntegrationsAvailable"
        color="hsl(348deg, 86%, 61%)"
        variant="flat"
        size="small"
        label
        class="IntegrationForm__upgrade"
        style="position: absolute; top: 8px; inset-inline-end: 8px"
        @click="upgradeToPro('workflow_integrations_management')"
        data-testid="integrationForm-upgrade"
      >
        Upgrade to PRO
      </v-chip>
    </div>

    <v-autocomplete
      v-else
      v-model="item.template_id"
      label="Task Template to run"
      clearable
      :items="templates"
      item-value="id"
      item-title="name"
      :rules="[(v) => !!v || $t('integrationTargetRequired')]"
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      :menu-props="{ maxHeight: 304, offset: 1 }"
      data-testid="integrationForm-templateId"
    ></v-autocomplete>

    <v-card
      v-if="target === 'template' && item.template_id"
      style="background: var(--highlighted-card-bg-color); overflow: visible"
      class="mb-6 pt-3"
      data-testid="integrationForm-taskParamsCard"
    >
      <div
        style="
          position: absolute;
          background: var(--highlighted-card-bg-color);
          width: 28px;
          height: 28px;
          transform: rotate(45deg);
          left: calc(50% - 14px);
          top: -14px;
          border-radius: 0;
        "
      ></div>

      <v-card-text>
        <TaskParamsForm
          data-testid="integrationForm-taskParams"
          :template="templates.find((t) => t.id === item.template_id)"
          v-model="item.task_params"
        />
      </v-card-text>
    </v-card>

    <v-select
      v-model="item.auth_method"
      label="Auth method"
      :items="authMethods"
      item-value="id"
      item-title="title"
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="integrationForm-authMethod"
    ></v-select>

    <HighlightedCard v-if="item.auth_method" data-testid="integrationForm-auth">
      <v-text-field
          v-if="['token', 'hmac', 'hmac-sha512'].includes(item.auth_method)"
          v-model="item.auth_header"
          label="Auth header"
          :disabled="formSaving"
          variant="outlined"
          density="compact"
          data-testid="integrationForm-authHeader"
      ></v-text-field>

      <v-select
          v-model="item.auth_secret_id"
          :label="$t('integrationAuthSecret')"
          clearable
          :items="authSecretKeys"
          item-value="id"
          item-title="name"
          :disabled="formSaving"
          variant="outlined"
          density="compact"
          data-testid="integrationForm-authSecretId"
      ></v-select>
    </HighlightedCard>
  </v-form>
</template>
<style lang="scss">
// The Template / Workflow switch: the `v-btn-toggle tile group` of Vuetify 2 with `small` buttons
// and `ma-0` — a 28 px row of 28 px buttons, each with a thin transparent border; the inactive one
// at .8 opacity, the active one in the secondary text colour on its own .18 overlay
// (`.v-btn-toggle--group > .v-btn.v-btn--active::before`).
.IntegrationForm__targetToggle.v-btn-group {
  height: 28px;

  > .v-btn {
    height: 28px;
    min-width: auto;
    border: thin solid transparent;
    opacity: .8;

    &.v-btn--active {
      opacity: 1;
      color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));

      > .v-btn__overlay {
        opacity: .18;
      }
    }
  }
}

// The "Upgrade to PRO" chip as high as a small chip of Vuetify 2 (`.v-size--small`: 24 px);
// Vuetify 4 makes it 26 px.
.IntegrationForm__upgrade.v-chip {
  --v-chip-height: 24px;
}
</style>
<script>
import ItemFormBase from '@/components/ItemFormBase';
import axios from 'axios';
import TaskParamsForm from '@/components/TaskParamsForm.vue';
import HighlightedCard from '@/components/HighlightedCard.vue';

export default {
  components: { HighlightedCard, TaskParamsForm },
  mixins: [ItemFormBase],
  props: {
    /**
     * Server feature flags (`systemInfo.features`): `workflows` shows the workflow target,
     * `workflow_integrations_management` (Pro) lets the user pick a workflow.
     */
    features: Object,
  },
  data() {
    return {
      templates: [],
      workflows: [],
      /** What the integration runs: 'template' or 'workflow'. Derived from the item on load. */
      target: 'template',
      authMethods: [
        {
          id: '',
          title: 'None',
        },
        {
          id: 'github',
          title: 'GitHub Webhooks',
        },
        {
          id: 'bitbucket',
          title: 'Bitbucket Webhooks',
        },
        {
          id: 'token',
          title: 'Token',
        },
        {
          id: 'hmac',
          title: 'HMAC',
        },
        {
          id: 'hmac-sha512',
          title: 'HMAC (SHA-512)',
        },
        {
          id: 'basic',
          title: 'BasicAuth',
        },
      ],
      keys: null,
    };
  },
  async created() {
    this.templates = (
      await axios({
        method: 'get',
        url: `/api/project/${this.projectId}/templates`,
        responseType: 'json',
      })
    ).data;

    if (this.workflowsEnabled) {
      this.workflows = (
        await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/workflows`,
          responseType: 'json',
        })
      ).data || [];
    }
  },

  watch: {
    // A key picked for a token method may not fit BasicAuth: drop it rather
    // than send a pair the server rejects.
    'item.auth_method': function onAuthMethodChange() {
      if (this.item == null || this.item.auth_secret_id == null || this.authSecretKeys == null) {
        return;
      }
      if (!this.authSecretKeys.some((key) => key.id === this.item.auth_secret_id)) {
        this.item.auth_secret_id = null;
      }
    },
  },

  computed: {
    isLoaded() {
      return this.item && this.keys != null;
    },

    workflowsEnabled() {
      return !!(this.features && this.features.workflows);
    },

    /**
     * Whether this user may point an integration at a workflow. Without it the workflow
     * select is shown disabled with an "Upgrade to PRO" chip, and the server refuses the
     * target with 403 anyway.
     */
    workflowIntegrationsAvailable() {
      return !!(this.features && this.features.workflow_integrations_management);
    },

    // Token and HMAC-style methods verify one secret string, so a String key or
    // a login/password key fits; BasicAuth also needs a login, so only the latter.
    authSecretKeys() {
      if (this.keys == null) {
        return null;
      }
      const allowed = this.item && this.item.auth_method === 'basic'
        ? ['login_password']
        : ['login_password', 'string'];
      return this.keys.filter((key) => allowed.includes(key.type));
    },

    template() {
      return this.templates.find((t) => t.id === this.item.template_id);
    },
  },

  methods: {
    getNewItem() {
      return {
        template_id: null,
        workflow_id: null,
      };
    },

    getItemsUrl() {
      return `/api/project/${this.projectId}/integrations`;
    },

    getSingleItemUrl() {
      return `/api/project/${this.projectId}/integrations/${this.itemId}`;
    },

    /**
     * Switches the run target. Exactly one of template_id / workflow_id is kept;
     * task params only make sense for a template.
     */
    setTarget(target) {
      if (!target || target === this.target) {
        return;
      }
      this.target = target;
      if (target === 'workflow') {
        this.item.template_id = null;
        this.item.task_params = null;
      } else {
        this.item.workflow_id = null;
        if (this.item.task_params == null) {
          this.item.task_params = {};
        }
      }
    },

    async afterLoadData() {
      this.keys = (
        await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/keys`,
          responseType: 'json',
        })
      ).data;

      // The API omits workflow_id when it is null; add the key reactively so the
      // workflow autocomplete can bind to it.
      if (this.item.workflow_id === undefined) {
        this.item.workflow_id = null;
      }

      this.target = this.item.workflow_id ? 'workflow' : 'template';

      if (this.target === 'template' && this.item.task_params == null) {
        this.item.task_params = {};
      }
    },

    beforeSave() {
      if (this.target === 'workflow') {
        this.item.template_id = null;
        this.item.task_params = null;
      } else {
        this.item.workflow_id = null;
      }
    },
  },
};
</script>
