<template>
  <div
    class="WorkflowRunView"
    :class="{ 'WorkflowRunView--panel': panel }"
    data-testid="workflowRun-page"
    :data-state="state"
  >
    <v-toolbar flat class="WorkflowRunView__toolbar">
      <v-app-bar-nav-icon
        v-if="!panel"
        @click="showDrawer()"
        data-testid="workflowRun-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title class="flex-0-1" data-testid="workflowRun-title">
        <router-link
          v-if="!panel"
          :to="`/project/${projectId}/workflows`"
          data-testid="workflowRun-backToList"
        >
          {{ $t('workflows') }}
        </router-link>
        <span :class="{ 'ml-2': !panel }" data-testid="workflowRun-name">
          <!-- The panel lies over a page of its own, so its title leads to the workflow instead
               of the list. -->
          <template v-if="panel">
            <router-link
              v-if="workflow"
              :to="`/project/${projectId}/workflows/${workflowId}`"
              data-testid="workflowRun-workflowLink"
            >{{ workflow.name }}</router-link>
            <template v-else>{{ $t('workflowRun') }}</template>
            #{{ runId }}
          </template>
          <template v-else>
            / {{ workflow ? workflow.name : $t('workflowRun') }} #{{ runId }}
          </template>
          <span
            v-if="details && details.run.version"
            class="text-medium-emphasis"
            data-testid="workflowRun-version"
          >
            · {{ details.run.version }}
          </span>
          <span
            v-if="details && details.revision"
            class="text-medium-emphasis"
            :title="$t('workflowRunRevisionHint')"
            data-testid="workflowRun-revision"
          >
            · {{ $t('workflowRevisionLabel', { number: details.revision }) }}
          </span>
          <span
            v-if="details && details.run.rerun_of_run_id"
            class="text-medium-emphasis"
            :title="$t('workflowRerunOfHint', { id: details.run.rerun_of_run_id })"
            data-testid="workflowRun-rerunOf"
          >
            ·
            <router-link
              :to="runLocation(details.run.rerun_of_run_id)"
              data-testid="workflowRun-rerunOfLink"
            >{{ $t('workflowRerunOf', { id: details.run.rerun_of_run_id }) }}</router-link>
          </span>
        </span>
      </v-toolbar-title>

      <v-spacer></v-spacer>

      <v-chip
        v-if="details"
        :color="statusColor(details.run.status)"
        size="small"
        class="WorkflowRun__status mr-3"
        :data-testid="`workflowRun-status-${details.run.status}`"
      >{{ details.run.status }}</v-chip>

      <v-btn
        v-if="canStopRun"
        color="error"
        size="small"
        variant="outlined"
        class="mr-3"
        :loading="stopping"
        @click="stopRun()"
        data-testid="workflowRun-stop"
      >
        <v-icon start size="small">mdi-stop</v-icon>
        {{ $t('stop') }}
      </v-btn>

      <v-menu v-if="canRerun" location="bottom end">
        <template v-slot:activator="{ props }">
          <v-btn
            v-bind="props"
            size="small"
            variant="outlined"
            class="mr-3 pr-1"
            :loading="rerunning"
            data-testid="workflowRun-rerun"
          >
            <v-icon start size="small">mdi-replay</v-icon>
            {{ $t('workflowRerun') }}
            <v-icon size="small">mdi-chevron-down</v-icon>
          </v-btn>
        </template>
        <v-list density="compact" data-testid="workflowRun-rerunMenu">
          <v-list-item
            @click="rerun('all')"
            data-testid="workflowRun-rerun-all"
          >
            <template v-slot:prepend>
              <v-icon>mdi-replay</v-icon>
            </template>
            <v-list-item-title>{{ $t('workflowRerunAll') }}</v-list-item-title>
          </v-list-item>
          <v-list-item
            :disabled="!hasFailedNodes"
            @click="rerun('failed')"
            data-testid="workflowRun-rerun-failed"
          >
            <template v-slot:prepend>
              <v-icon>mdi-skip-next-circle-outline</v-icon>
            </template>
            <v-list-item-title>{{ $t('workflowRerunFailed') }}</v-list-item-title>
          </v-list-item>
        </v-list>
      </v-menu>

      <v-btn
        icon
        variant="text"
        @click="loadData()"
        :title="$t('refresh')"
        data-testid="workflowRun-refresh"
      >
        <v-icon>mdi-refresh</v-icon>
      </v-btn>

      <v-btn
        v-if="panel"
        icon
        variant="text"
        @click="$emit('close')"
        :title="$t('close')"
        data-testid="workflowRun-close"
      >
        <v-icon>mdi-close</v-icon>
      </v-btn>
    </v-toolbar>

    <v-divider />

    <div
      v-if="runVariables.length > 0"
      class="WorkflowRun__vars px-4 py-2"
      data-testid="workflowRun-vars"
    >
      <span
        class="text-body-small text-medium-emphasis mr-2"
        data-testid="workflowRun-varsTitle"
      >{{ $t('workflowRunVariables') }}</span>
      <v-chip
        v-for="v in runVariables"
        :key="v.name"
        size="x-small"
        label
        variant="outlined"
        class="WorkflowRun__var mr-1 mb-1"
        :title="`${v.name} = ${v.value}`"
        :data-testid="`workflowRun-var-${v.name}`"
      >
        <span class="WorkflowRun__varName" data-testid="workflowRun-varName">{{ v.name }}</span>
        <span class="mx-1">=</span>
        <span class="WorkflowRun__varValue" data-testid="workflowRun-varValue">{{ v.value }}</span>
      </v-chip>
    </div>

    <div class="WorkflowRun__body">
      <template v-if="details != null">
        <div class="WorkflowRun__graph">
          <WorkflowGraph
            v-if="workflow"
            data-testid="workflowRun-graph"
            ref="graph"
            :nodes="workflow.nodes || []"
            :edges="workflow.edges || []"
            :templates="templates"
            :inventories="inventories"
            :node-runs="nodeRuns"
            :can-resolve-approvals="canResolveApprovals"
            :editable="false"
            @node-click="onNodeClicked"
            @resolve-approval="onResolveApproval"
          />

          <!-- Narrow screens: the in-card buttons are hard to hit, keep the bar. -->
          <div
            v-if="canResolveApprovals && pendingApprovals.length && $vuetify.display.smAndDown"
            class="WorkflowRun__approvals"
            data-testid="workflowRun-approvals"
          >
            <v-card
              v-for="a in pendingApprovals"
              :key="`approval-${a.nodeId}`"
              class="WorkflowRun__approval px-3 py-2"
              border
              data-testid="workflowRun-approval"
            >
              <div class="WorkflowRun__approvalText" data-testid="workflowRun-approvalText">
                <strong>#{{ a.nodeId }}</strong>
                <span class="ml-2">{{ a.message || $t('workflowApprovalPending') }}</span>
              </div>
              <v-spacer />
              <v-btn
                size="small"
                color="success"
                class="ml-3"
                @click="resolveApproval(a.nodeId, 'approved')"
                data-testid="workflowRun-approvalApprove"
              >{{ $t('workflowApprove') }}</v-btn>
              <v-btn
                size="small"
                color="error"
                class="ml-2"
                @click="resolveApproval(a.nodeId, 'rejected')"
                data-testid="workflowRun-approvalReject"
              >{{ $t('workflowReject') }}</v-btn>
            </v-card>
          </div>
        </div>
      </template>

      <v-alert
        v-else-if="error != null"
        type="error"
        variant="tonal"
        class="ma-4 flex-grow-0"
        data-testid="workflowRun-error"
      >{{ error }}</v-alert>

      <div v-else class="pa-4 text-center" data-testid="workflowRun-loading">
        <v-progress-circular indeterminate color="primary" />
      </div>
    </div>

    <v-dialog
      :model-value="syncError != null"
      max-width="700"
      scrollable
      @update:model-value="syncError = null"
    >
      <v-card v-if="syncError" data-testid="workflowRun-syncError">
        <v-card-title>{{ syncError.title }}</v-card-title>
        <v-card-text class="WorkflowRun__syncError">{{ syncError.text }}</v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn variant="text" @click="syncError = null">{{ $t('close') }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<style lang="scss">
// In the panel the view fills the height it is given, and the graph takes what the toolbar and
// the variables leave; on the page the body keeps the height of the window below the toolbar.
.WorkflowRun__syncError {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-family: monospace;
  font-size: 13px;
}

.WorkflowRunView--panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;

  .WorkflowRunView__toolbar {
    flex: 0 0 auto;
  }

  .WorkflowRun__body {
    height: auto;
  }
}

.WorkflowRun {
  &__vars {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    border-bottom: 1px solid rgba(133, 133, 133, 0.25);
  }

  // The status chip: a small chip of Vuetify 2 is 24 px high (`$chip-sizes`), Vuetify 4 makes it
  // 26 px.
  &__status.v-chip {
    --v-chip-height: 24px;
  }

  // A variable chip: an x-small chip of Vuetify 2 is 16 px high (`.v-chip.v-size--x-small`), not
  // 20, with the 20 px line of every chip; an outlined chip without a colour has the thin border of
  // the theme (`.theme--light.v-chip`: rgba(0, 0, 0, .12)), not one in the text colour.
  &__var.v-chip {
    --v-chip-height: 16px;
    line-height: 20px;
    border-color: rgba(var(--v-border-color), var(--v-border-opacity));
  }

  &__varName {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }

  &__varValue {
    max-width: 240px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__body {
    height: calc(100vh - 65px);
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  &__graph {
    position: relative;
    flex: 1 1 auto;
    min-height: 0;
  }

  &__approvals {
    position: absolute;
    left: 50%;
    bottom: 16px;
    transform: translateX(-50%);
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-width: 92%;
    z-index: 5;
  }

  &__approval {
    display: flex;
    align-items: center;
    border-left: 3px solid #ff9800 !important;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.25) !important;
  }

  &__approvalText {
    font-size: 13px;
    word-break: break-word;
  }
}
</style>

<script>
import axios from 'axios';
import EventBus from '@/event-bus';
import { getErrorMessage } from '@/lib/error';
import PermissionsCheck from '@/components/PermissionsCheck';
import WorkflowGraph from '@/components/WorkflowGraph.vue';
import { USER_PERMISSIONS } from '@/lib/constants';
import { workflowRunLocation } from '@/lib/workflowRunQuery';

// Number of output values a task stored (task.artifacts is the
// {values, skipped} document, as a JSON string or already parsed).
function countOutputs(raw) {
  if (!raw) return 0;
  try {
    const doc = typeof raw === 'string' ? JSON.parse(raw) : raw;
    const values = doc && typeof doc === 'object' ? doc.values : null;
    return values && typeof values === 'object' ? Object.keys(values).length : 0;
  } catch (err) {
    return 0;
  }
}

// The view of one workflow run: the graph of the revision the run executes with the state of
// every node, the variables of the run, Stop, Re-run and the approvals. It is the body of the run
// page and of the run panel (`panel`); either names the run by its workflow and its own id.
export default {
  components: { WorkflowGraph },
  mixins: [PermissionsCheck],
  props: {
    projectId: Number,
    runId: Number,
    workflowId: Number,
    panel: Boolean,
  },
  emits: ['close'],
  data() {
    return {
      details: null,
      // Why the run could not be loaded; set only while there is nothing to show.
      error: null,
      workflow: null,
      templates: [],
      inventories: [],
      syncError: null,
      pollHandle: null,
      stopping: false,
      rerunning: false,
      USER_PERMISSIONS,
    };
  },
  computed: {
    // The survey answers the run was started with (run.environment): a value
    // per variable, lists joined. Never secrets — a workflow survey has none.
    runVariables() {
      const env = this.details && this.details.run.environment;
      if (!env || typeof env !== 'object') return [];
      return Object.keys(env).sort().map((name) => {
        const raw = env[name];
        let value;
        if (Array.isArray(raw)) value = raw.join(', ');
        else if (raw == null) value = '';
        else value = typeof raw === 'object' ? JSON.stringify(raw) : String(raw);
        return { name, value };
      });
    },
    state() {
      if (this.details != null) return 'ready';
      return this.error != null ? 'error' : 'loading';
    },
    item() {
      return this.workflow;
    },
    canResolveApprovals() {
      return this.can(USER_PERMISSIONS.approveWorkflows);
    },
    // A run can be stopped while it is still in progress (executing tasks or
    // blocked on an approval) and the user may run the workflow.
    canStopRun() {
      if (!this.details) return false;
      const { status } = this.details.run;
      return (status === 'running' || status === 'approval')
        && this.can(USER_PERMISSIONS.runWorkflows);
    },
    // A finished run can be repeated by whoever may run the workflow.
    canRerun() {
      if (!this.details) return false;
      const { status } = this.details.run;
      return (status === 'success' || status === 'failed' || status === 'stopped')
        && this.can(USER_PERMISSIONS.runWorkflows);
    },
    // A run that failed or was stopped has nodes to run again; the server
    // decides which exactly, this only keeps a pointless menu item disabled.
    hasFailedNodes() {
      const status = this.details && this.details.run.status;
      return status === 'failed' || status === 'stopped';
    },
    // node.id -> run info for the card: status, timing, live delay countdown,
    // the task to open on click and the approval message. A node carried over
    // by a failed-only re-run shows what it came to in the run that executed
    // it, and says which run that was.
    nodeRuns() {
      const map = {};
      (this.details?.nodes || []).forEach((n) => {
        const id = n.node.id;
        const carriedFromRunId = n.carried_from_run_id || null;
        if (n.task) {
          map[id] = {
            status: n.task.status,
            start: n.task.start || n.task.created,
            end: n.task.end,
            taskId: n.task.id,
            outputs: countOutputs(n.task.artifacts),
            carriedFromRunId,
          };
        } else if (n.approval) {
          map[id] = {
            status: n.approval.status,
            start: n.approval.created,
            end: n.approval.resolved,
            message: n.node.approval_message,
            carriedFromRunId,
          };
        } else if (n.delay) {
          map[id] = {
            status: n.delay.status,
            start: n.delay.created,
            end: n.delay.resolved,
            resumeAt: n.delay.status === 'waiting' ? n.delay.resume_at : null,
            carriedFromRunId,
          };
        } else if (n.sync) {
          map[id] = {
            status: n.sync.status,
            start: n.sync.started,
            end: n.sync.resolved,
            error: n.sync.error,
            carriedFromRunId,
          };
        } else if (carriedFromRunId) {
          // The task of the carried node has been deleted since; the node
          // still counts as succeeded.
          map[id] = { status: 'success', carriedFromRunId };
        }
      });
      return map;
    },
    pendingApprovals() {
      return (this.details?.nodes || [])
        .filter((n) => n.approval && n.approval.status === 'pending')
        .map((n) => ({ nodeId: n.node.id, message: n.node.approval_message }));
    },
  },
  async created() {
    // Set when the view goes away; not reactive, nothing renders from it.
    this.closed = false;
    await this.loadData();
    // The host swapped the run or closed the view while the run was loading: a timer started
    // now would poll a run in progress with nothing left to stop it.
    if (this.closed) return;
    this.pollHandle = setInterval(() => {
      const status = this.details && this.details.run.status;
      if (status === 'running' || status === 'approval') {
        this.loadData();
      } else if (this.pollHandle) {
        clearInterval(this.pollHandle);
        this.pollHandle = null;
      }
    }, 5000);
  },
  beforeUnmount() {
    this.closed = true;
    if (this.pollHandle) clearInterval(this.pollHandle);
  },
  methods: {
    // Where another run of this workflow opens from here: the panel swaps its run and stays over
    // its page, the page moves to the address of that run. Either way the host shows that run in
    // a view of its own.
    runLocation(runId) {
      if (this.panel) {
        return workflowRunLocation(this.$route, this.workflowId, runId);
      }
      return `/project/${this.projectId}/workflows/${this.workflowId}/runs/${runId}`;
    },
    showDrawer() {
      EventBus.$emit('i-show-drawer');
    },
    // Clicking a node that has a task (running or finished) opens its task log,
    // a failed sync node opens its whole error.
    onNodeClicked(nodeId) {
      if (nodeId == null) return;
      const entry = (this.details?.nodes || []).find((n) => n.node.id === nodeId);
      if (entry && entry.task) {
        EventBus.$emit('i-show-task', { taskId: entry.task.id });
      } else if (entry && entry.sync && entry.sync.error) {
        const inventory = this.inventories.find((i) => i.id === entry.node.inventory_id);
        this.syncError = {
          title: inventory ? inventory.name : this.$t('workflowNodeKindInventorySync'),
          text: entry.sync.error,
        };
      }
    },
    onResolveApproval({ nodeId, status }) {
      this.resolveApproval(nodeId, status);
    },
    statusColor(status) {
      switch (status) {
        case 'success':
        case 'approved':
          return 'success';
        case 'failed':
        case 'error':
        case 'stopped':
        case 'rejected':
          return 'error';
        case 'running':
        case 'pending':
          return 'primary';
        case 'approval':
          return 'warning';
        default:
          return 'grey';
      }
    },
    async stopRun() {
      this.stopping = true;
      try {
        await axios.post(
          `/api/project/${this.projectId}/workflows/${this.workflowId}/runs/${this.runId}/stop`,
        );
        await this.loadData();
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      } finally {
        this.stopping = false;
      }
    },
    // Repeats this run as a new one — the whole workflow ('all') or only its
    // failed nodes ('failed') — and opens the new run.
    async rerun(mode) {
      if (this.rerunning) return;
      this.rerunning = true;
      try {
        const run = (await axios.post(
          `/api/project/${this.projectId}/workflows/${this.workflowId}/runs/${this.runId}/rerun`,
          { mode },
        )).data;
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: this.$t('workflowRerunStarted', { id: run.id }),
        });
        await this.$router.push(this.runLocation(run.id));
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      } finally {
        this.rerunning = false;
      }
    },
    async resolveApproval(nodeId, status) {
      try {
        await axios.post(
          `/api/project/${this.projectId}/workflows/${this.workflowId}/runs/${this.runId}/approvals/${nodeId}`,
          { status },
        );
        await this.loadData();
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      }
    },
    async loadData() {
      try {
        const [details, templates, inventories] = await Promise.all([
          axios.get(
            `/api/project/${this.projectId}/workflows/${this.workflowId}/runs/${this.runId}`,
          ),
          this.templates.length
            ? Promise.resolve({ data: this.templates })
            : axios.get(`/api/project/${this.projectId}/templates`),
          // A member with a grant on the workflow alone cannot read inventories
          this.inventories.length
            ? Promise.resolve({ data: this.inventories })
            : axios.get(`/api/project/${this.projectId}/inventory`).catch(() => ({ data: [] })),
        ]);
        const previousStatus = this.details ? this.details.run.status : null;
        this.details = details.data;
        this.templates = templates.data || [];
        this.inventories = inventories.data || [];
        this.error = null;
        // The graph comes from the revision the run pinned (not from the
        // template's current graph, which may have been edited since) and is
        // built once from the first payload; later polls only refresh
        // statuses, so the user's pan/zoom survives.
        if (!this.workflow) {
          // The workflow itself carries what the caller may do with it.
          const workflow = await axios.get(`/api/project/${this.projectId}/workflows/${this.workflowId}`);
          this.workflow = {
            name: this.details.workflow_name,
            nodes: (this.details.nodes || []).map((n) => n.node),
            edges: this.details.edges || [],
            permissions: workflow.data.permissions,
          };
        }
        // The lists of runs under the panel show the status too. The first load tells them as
        // well: the run may have changed since the list was read, and a finished run is not
        // polled again.
        const { status } = this.details.run;
        if (previousStatus !== status) {
          EventBus.$emit('i-workflow-run', {
            runId: this.runId, workflowId: this.workflowId, status,
          });
        }
      } catch (err) {
        // Nothing on screen yet: the view itself says what is wrong, and stays up.
        if (this.details == null) {
          this.error = err.response && err.response.status === 404
            ? this.$t('workflowRunNotFound')
            : getErrorMessage(err);
          return;
        }
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      }
    },
  },
};
</script>
