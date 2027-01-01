<template>
  <v-card
    variant="outlined"
    class="ExecutionEnvironmentDefault"
    data-testid="executionEnvironmentDefault"
    :data-state="saving ? 'loading' : 'ready'"
  >
    <div class="ExecutionEnvironmentDefault__text">
      <div class="font-weight-medium" data-testid="executionEnvironmentDefault-title">
        {{ $t(isGlobal
          ? 'executionEnvironment_defaultSystem' : 'executionEnvironment_defaultProject') }}
      </div>
      <div class="text-body-small text-medium-emphasis">
        {{ $t(isGlobal
          ? 'executionEnvironment_defaultSystemHint' : 'executionEnvironment_defaultProjectHint') }}
      </div>
    </div>

    <v-select
      :model-value="currentId"
      :items="items"
      :disabled="!canEdit"
      :loading="saving"
      variant="outlined"
      density="compact"
      hide-details
      class="ExecutionEnvironmentDefault__select"
      :aria-label="$t('executionEnvironment_default')"
      data-testid="executionEnvironmentDefault-select"
      @update:model-value="save"
    ></v-select>
  </v-card>
</template>
<style lang="scss">
.ExecutionEnvironmentDefault.v-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px 24px;
  padding: 16px;
  border-color: rgba(var(--v-border-color), var(--v-border-opacity));
}

.ExecutionEnvironmentDefault__text {
  flex: 1 1 260px;
}

.ExecutionEnvironmentDefault__select {
  flex: 0 1 340px;
  min-width: 240px;
}
</style>
<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import { getErrorMessage } from '@/lib/error';

/**
 * The environment of the templates that choose none: of a project, or of the whole system when
 * there is no `projectId`. A change is saved at once.
 */
export default {
  props: {
    projectId: Number,
    // The environments of the page, in the project including the global ones.
    environments: { type: Array, required: true },
    canEdit: Boolean,
  },

  emits: ['save'],

  data() {
    return {
      saving: false,
      // What was saved last, until the page has read the environments again.
      savedId: undefined,
    };
  },

  computed: {
    isGlobal() {
      return this.projectId == null;
    },

    systemDefault() {
      return this.environments.find((env) => env.system_default);
    },

    currentId() {
      if (this.savedId !== undefined) {
        return this.savedId;
      }
      const flag = this.isGlobal ? 'system_default' : 'project_default';
      return this.environments.find((env) => env[flag])?.id ?? null;
    },

    items() {
      return [
        {
          value: null,
          title: !this.isGlobal && this.systemDefault
            ? this.$t('executionEnvironment_systemDefaultIs', { name: this.systemDefault.name })
            : this.$t('executionEnvironment_noDefault'),
        },
        ...this.environments.map((env) => ({ value: env.id, title: env.name })),
      ];
    },
  },

  watch: {
    environments() {
      this.savedId = undefined;
    },
  },

  methods: {
    async save(id) {
      if (this.saving || id === this.currentId) {
        return;
      }
      this.saving = true;
      try {
        await (this.isGlobal ? this.saveSystemDefault(id) : this.saveProjectDefault(id));
        this.savedId = id;
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: this.$t('executionEnvironment_defaultSaved'),
        });
        this.$emit('save');
      } catch (err) {
        EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
      } finally {
        this.saving = false;
      }
    },

    // The project is read again first: the request replaces all its settings.
    async saveProjectDefault(id) {
      const url = `/api/project/${this.projectId}`;
      const project = (await axios({ method: 'get', url, responseType: 'json' })).data;
      await axios({
        method: 'put',
        url,
        responseType: 'json',
        data: { ...project, default_execution_environment_id: id },
      });
    },

    // The server keeps one system default: setting it takes the mark off the previous one.
    async saveSystemDefault(id) {
      const url = `/api/execution_environments/${id ?? this.currentId}`;
      const env = (await axios({ method: 'get', url, responseType: 'json' })).data;
      await axios({
        method: 'put',
        url,
        responseType: 'json',
        data: { ...env, system_default: id != null },
      });
    },
  },
};
</script>
