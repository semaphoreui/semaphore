<template>
  <div
    class="pb-3"
    data-testid="taskDetails-panel"
    :data-state="template == null ? 'loading' : 'ready'"
  >
    <v-row>
      <v-col cols="12" md="6">
        <v-card
          v-if="template"
          :color="cardColor"
          :style="cardStyle"
          data-testid="taskDetails-templateCard"
        >
          <v-card-title>Template info</v-card-title>
          <v-card-text>
            <v-table
              class="TaskDetails__table"
              data-testid="taskDetails-templateTable"
            >
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>App</b></td>
                  <td data-testid="taskDetails-app">{{ getAppTitle(template.app) }}</td>
                </tr>
                <tr>
                  <td><b>Template</b></td>
                  <td>
                    <RouterLink
                      :to="`/project/${projectId}/templates/${template.id}`"
                      data-testid="taskDetails-templateLink"
                    >
                      {{ template.name }}
                    </RouterLink>
                  </td>
                </tr>
                <tr v-if="item.params?.retry_failed_task_id">
                  <td><b>{{ $t('retryOfTask') }}</b></td>
                  <td>
                    <TaskLink
                      :task-id="item.params.retry_failed_task_id"
                      :label="`#${item.params.retry_failed_task_id}`"
                      data-testid="taskDetails-retryOf"
                    />
                  </td>
                </tr>
                </tbody>
              </template>
            </v-table>
          </v-card-text>
        </v-card>
      </v-col>

      <v-col cols="12" md="6">
        <v-card
          v-if="item.commit_hash"
          :color="cardColor"
          :style="cardStyle"
          data-testid="taskDetails-commitCard"
        >
          <v-card-title>Commit info</v-card-title>

          <v-card-text>
            <v-table
              class="TaskDetails__table"
              data-testid="taskDetails-commitTable"
            >
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>Message</b></td>
                  <td data-testid="taskDetails-commitMessage">{{ item.commit_message }}</td>
                </tr>
                <tr>
                  <td><b>Hash</b></td>
                  <td data-testid="taskDetails-commitHash">{{ item.commit_hash }}</td>
                </tr>
                </tbody>
              </template>
            </v-table>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>

    <v-row>
      <v-col cols="12" md="6">
        <v-card
          :color="cardColor"
          :style="cardStyle"
          class="mb-5"
          data-testid="taskDetails-runningCard"
        >
          <v-card-title>Running info</v-card-title>
          <v-card-text>
            <v-table
              class="pa-0 TaskDetails__table"
              data-testid="taskDetails-runningTable"
            >
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>Message</b></td>
                  <td data-testid="taskDetails-message">{{ item.message || '—' }}</td>
                </tr>
                <tr v-if="item.user_id != null">
                  <td><b>{{ $t('author') }}</b></td>
                  <td data-testid="taskDetails-author">{{ user?.name || '—' }}</td>
                </tr>
                <tr v-else-if="item.integration_id != null">
                  <td><b>{{ $t('integration') }}</b></td>
                  <td>
                    <router-link
                      v-if="isReady(integration)"
                      :to="`/project/${projectId}/integrations/${item.integration_id}`"
                      data-testid="taskDetails-integrationLink"
                    >{{ integration.data.name }}</router-link>
                    <span
                      v-else
                      :data-testid="`taskDetails-integration-${integration?.status || 'none'}`"
                    >{{ originLabel(integration, item.integration_id) }}</span>
                  </td>
                </tr>
                <tr v-else-if="item.schedule_id != null">
                  <td><b>{{ $t('schedule') }}</b></td>
                  <td>
                    <!-- Schedules have no detail page, so link to the list. -->
                    <router-link
                      v-if="isReady(schedule)"
                      :to="`/project/${projectId}/schedule`"
                      data-testid="taskDetails-scheduleLink"
                    >{{ schedule.data.name || $t('unnamedSchedule') }}</router-link>
                    <span
                      v-else
                      :data-testid="`taskDetails-schedule-${schedule?.status || 'none'}`"
                    >{{ originLabel(schedule, item.schedule_id) }}</span>
                  </td>
                </tr>
                <tr>
                  <td><b>{{ $t('created') }}</b></td>
                  <td data-testid="taskDetails-created">{{ $filters.formatDate(item.created) }}</td>
                </tr>
                <tr>
                  <td><b>{{ $t('started') }}</b></td>
                  <td data-testid="taskDetails-started">{{ $filters.formatDate(item.start) }}</td>
                </tr>
                <tr>
                  <td><b>{{ $t('end') }}</b></td>
                  <td data-testid="taskDetails-end">{{ $filters.formatDate(item.end) }}</td>
                </tr>
                <tr>
                  <td><b>{{ $t('duration') }}</b></td>
                  <td
                    data-testid="taskDetails-duration"
                  >{{ $filters.formatMilliseconds([item.start, item.end]) }}</td>
                </tr>
                <tr v-if="item.used_runner_name">
                  <td><b>Runner</b></td>
                  <td data-testid="taskDetails-runner">{{ item.used_runner_name }}</td>
                </tr>
                <!-- Copied to the task when it was created: an edit or a removal of the environment
                     does not change what an old task shows. -->
                <template v-if="item.execution_environment_image">
                  <tr>
                    <td><b>{{ $t('executionEnvironment') }}</b></td>
                    <td data-testid="taskDetails-executionEnvironment">
                      {{ item.execution_environment_name || `#${item.execution_environment_id}` }}
                    </td>
                  </tr>
                  <tr>
                    <td><b>{{ $t('executionEnvironment_image') }}</b></td>
                    <td class="TaskDetails__image">
                      <code
                        data-testid="taskDetails-executionImage"
                      >{{ item.execution_environment_image }}</code>
                    </td>
                  </tr>
                  <tr>
                    <td><b>{{ $t('executionEnvironment_pullPolicy') }}</b></td>
                    <td data-testid="taskDetails-executionPullPolicy">{{
                      $t(pullPolicyKey(item.execution_environment_pull_policy))
                    }}</td>
                  </tr>
                </template>
                </tbody>
              </template>
            </v-table>
          </v-card-text>
        </v-card>
      </v-col>
      <v-col cols="12" md="6">
        <v-card
          v-if="item?.params"
          :color="cardColor"
          :style="cardStyle"
          class="mb-5"
          data-testid="taskDetails-paramsCard"
        >
          <v-card-title>Task parameters</v-card-title>
          <v-card-text>
            <v-table
              class="pa-0 TaskDetails__table"
              data-testid="taskDetails-paramsTable"
            >
              <template v-slot:default>
                <tbody>
                <tr>
                  <td><b>Branch</b></td>
                  <td data-testid="taskDetails-branch">
                    {{ item.get_branch || '—' }}
                  </td>
                </tr>
                <tr>
                  <td><b>Limit</b></td>
                  <td data-testid="taskDetails-limit">
                    <span v-if="Array.isArray(item.params.limit) && item.params.limit.length > 0">
                      {{ item.params.limit.join(', ') }}</span>
                    <span v-else>'No'</span>
                  </td>
                </tr>
                <tr>
                  <td><b>Debug</b></td>
                  <td data-testid="taskDetails-debug">
                    {{ item.params.debug ? 'Yes' : 'No' }}
                  </td>
                </tr>
                <tr>
                  <td><b>Debug level</b></td>
                  <td data-testid="taskDetails-debugLevel">{{ item.params.debug_level || '—' }}</td>
                </tr>
                <tr>
                  <td><b>Diff</b> <code>--diff</code></td>
                  <td data-testid="taskDetails-diff">{{ item.params.diff ? 'Yes' : 'No' }}</td>
                </tr>
                <tr>
                  <td><b>Dry run</b> <code>--check</code></td>
                  <td data-testid="taskDetails-dryRun">{{ item.params.dry_run ? 'Yes' : 'No' }}</td>
                </tr>
                <!-- An agent task's own prompt; without one it ran with the template's. -->
                <tr v-if="item.params.prompt">
                  <td><b>{{ $t('agentPrompt') }}</b></td>
                  <td
                    class="TaskDetails__prompt"
                    data-testid="taskDetails-prompt"
                  >{{ item.params.prompt }}</td>
                </tr>
                <tr>
                  <td><b>Environment</b></td>
                  <td data-testid="taskDetails-environment">
                    {{ !item.environment || item.environment === '{}' ? '—' : item.environment }}
                  </td>
                </tr>
                </tbody>
              </template>
            </v-table>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>

    <v-row v-if="outputs">
      <v-col cols="12">
        <v-card
          :color="cardColor"
          :style="cardStyle"
          class="mb-5"
          data-testid="taskDetails-outputsCard"
        >
          <v-card-title>
            {{ $t('workflowOutputs') }}
            <v-tooltip location="bottom" max-width="360">
              <template v-slot:activator="{ props }">
                <v-icon
                  size="small"
                  class="TaskDetails__hint ml-2"
                  v-bind="props"
                  data-testid="taskDetails-outputsHint"
                >
                  mdi-information-outline
                </v-icon>
              </template>
              <span>{{ $t('workflowOutputsHint') }}</span>
            </v-tooltip>
          </v-card-title>
          <v-card-text>
            <v-table
              v-if="outputs.values.length"
              density="compact"
              class="TaskDetails__table"
              data-testid="taskDetails-outputsTable"
            >
              <tbody>
                <tr v-for="row in outputs.values" :key="row.name">
                  <td
                    class="TaskDetails__outputName"
                    data-testid="taskDetails-outputName"
                  >{{ row.name }}</td>
                  <td>
                    <pre
                      class="TaskDetails__artifacts"
                      data-testid="taskDetails-outputValue"
                    >{{ row.value }}</pre>
                  </td>
                </tr>
              </tbody>
            </v-table>
            <div
              v-if="outputs.skipped.length"
              class="mt-3"
              data-testid="taskDetails-outputsSkipped"
            >
              <div class="text-body-small text-medium-emphasis mb-1">
                {{ $t('workflowOutputsSkipped') }}
              </div>
              <v-chip
                v-for="row in outputs.skipped"
                :key="`skipped-${row.name}`"
                size="x-small"
                label
                variant="outlined"
                class="mr-1 mb-1"
                :title="row.reason"
                data-testid="taskDetails-outputSkipped"
              >
                <v-icon size="x-small" start>mdi-eye-off-outline</v-icon>
                {{ row.name }} — {{ row.reason }}
              </v-chip>
            </div>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </div>
</template>

<style lang="scss">
.TaskDetails__table {
  .v-table__wrapper {
    padding-left: 0 !important;
    padding-right: 0 !important;
  }

  // Links of a table are not underlined until hovered (App.vue `.v-data-table a`: in Vuetify 2
  // the simple table was a `.v-data-table` too, in Vuetify 4 `v-table` is not).
  a {
    text-decoration-line: none;

    &:hover {
      text-decoration-line: underline;
    }
  }
}

// A long reference to an image wraps instead of widening the card.
.TaskDetails__table .v-table__wrapper .TaskDetails__image {
  white-space: normal;
  overflow-wrap: anywhere;
}

// A prompt wraps and keeps its line breaks, against the nowrap App.vue gives every table cell.
.TaskDetails__table .v-table__wrapper .TaskDetails__prompt {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

// The hint icon in the icon colour of Vuetify 2 (`.theme--light.v-icon`: .54, white in the dark
// theme), not the colour of the card title.
.TaskDetails__hint.v-theme--light {
  color: rgba(0, 0, 0, .54);
}

.TaskDetails__hint.v-theme--dark {
  color: #fff;
}

.TaskDetails__artifacts {
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  margin: 0;
}

.TaskDetails__outputName {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  white-space: nowrap;
  width: 1%;
}

</style>

<script>

import ProjectMixin from '@/components/ProjectMixin';
import AppsMixin from '@/components/AppsMixin';
import { pullPolicyKey } from '@/lib/executionEnvironments';
import TaskLink from '@/components/TaskLink.vue';

export default {
  components: { TaskLink },

  props: {
    item: Object,
    user: Object,
    // { status: 'loading' | 'ready' | 'missing' | 'error', data } for the
    // schedule or integration that started the task; null when a person did.
    schedule: Object,
    integration: Object,
    projectId: Number,
  },

  mixins: [ProjectMixin, AppsMixin],

  data() {
    return {
      template: null,
    };
  },

  watch: {
    async item() {
      if (this.item?.template_id !== this.template?.id) {
        await this.loadData();
      }
    },
  },

  computed: {
    // The light card is the white surface of the theme with its text colour (.87), as the
    // `color="white"` card of Vuetify 2 was; the class `bg-white` of Vuetify 4 would make the
    // card titles pure black.
    cardColor() {
      return this.$vuetify.theme.current.dark ? '#212121' : undefined;
    },

    // The tinted background of the cards shows in the dark theme only: in the light theme the
    // card is white. Up to Vuetify 3 the class `bg-white` of `color="white"` carried `!important`
    // and beat the inline background; the Vuetify 4 utilities do not.
    cardStyle() {
      return this.$vuetify.theme.current.dark ? { background: '#8585850f' } : undefined;
    },

    // The outputs document of a workflow task: {values, skipped}. A document
    // written before that shape existed is a flat map and is shown as values.
    outputs() {
      const raw = this.item?.artifacts;
      if (raw == null || raw === '') return null;
      let doc = raw;
      if (typeof raw === 'string') {
        try {
          doc = JSON.parse(raw);
        } catch (e) {
          return null;
        }
      }
      if (!doc || typeof doc !== 'object' || Array.isArray(doc)) return null;
      const hasShape = doc.values && typeof doc.values === 'object';
      const values = hasShape ? doc.values : doc;
      const skipped = hasShape && doc.skipped && typeof doc.skipped === 'object' ? doc.skipped : {};
      const rows = Object.keys(values).sort().map((name) => ({
        name,
        value: typeof values[name] === 'string' ? values[name] : JSON.stringify(values[name]),
      }));
      const skippedRows = Object.keys(skipped).sort().map((name) => ({
        name,
        reason: this.skipReason(skipped[name]),
      }));
      if (rows.length === 0 && skippedRows.length === 0) return null;
      return { values: rows, skipped: skippedRows };
    },
  },

  async created() {
    await this.loadData();
  },

  methods: {
    pullPolicyKey,

    skipReason(reason) {
      const key = `workflowOutputSkipped_${reason}`;
      return this.$te(key) ? this.$t(key) : reason;
    },

    isReady(origin) {
      return origin != null && origin.status === 'ready';
    },

    // Only a confirmed 404 says "deleted"; while loading or after an unrelated
    // failure the id alone is all we can honestly show.
    originLabel(origin, id) {
      if (origin != null && origin.status === 'missing') {
        return this.$t('deletedOrigin', { id });
      }
      return `#${id}`;
    },

    async loadData() {
      this.template = await this.loadProjectResource('templates', this.item.template_id);
    },
  },
};
</script>
