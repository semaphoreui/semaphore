import { h } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';
import RestoreProject from '@/views/project/RestoreProject.vue';
import Tasks from '@/views/Tasks.vue';
import TaskList from '@/components/TaskList.vue';
import TemplateDetails from '@/views/project/template/TemplateDetails.vue';
import TemplateTerraformState from '@/views/project/template/TemplateTerraformState.vue';
import Invites from '@/views/project/Invites.vue';
import ObjectPerms from '@/views/project/ObjectPerms.vue';
import Roles from '@/views/Roles.vue';
import RoleMappings from '@/views/RoleMappings.vue';
import AuditLog from '@/views/AuditLog.vue';
import Hosts from '@/views/Hosts.vue';
import HostView from '@/views/HostView.vue';
import HostTaskList from '@/components/HostTaskList.vue';
import Schedule from '../views/project/Schedule.vue';
import History from '../views/project/History.vue';
import Activity from '../views/project/Activity.vue';
import Settings from '../views/project/Settings.vue';
import Templates from '../views/project/Templates.vue';
import TemplateView from '../views/project/TemplateView.vue';
import Environment from '../views/project/Environment.vue';
import Inventory from '../views/project/Inventory.vue';
import InventoryView from '../views/project/InventoryView.vue';
import InventoryHosts from '../views/project/InventoryHosts.vue';
import InventoryGroups from '../views/project/InventoryGroups.vue';
import InventorySources from '../views/project/InventorySources.vue';
import InventoryVariables from '../views/project/InventoryVariables.vue';
import InventoryState from '../views/project/InventoryState.vue';
import Keys from '../views/project/Keys.vue';
import Repositories from '../views/project/Repositories.vue';
import HostConfig from '../views/project/HostConfig.vue';
import Team from '../views/project/Team.vue';
import Users from '../views/Users.vue';
import Auth from '../views/Auth.vue';
import New from '../views/project/New.vue';
import Integrations from '../views/project/Integrations.vue';
import IntegrationCalls from '../views/project/IntegrationCalls.vue';
import IntegrationExtractor from '../views/project/IntegrationExtractor.vue';
import Apps from '../views/Apps.vue';
import Runners from '../views/Runners.vue';
import Cluster from '../views/Cluster.vue';
import Stats from '../views/project/Stats.vue';
import ApiAndMcp from '../views/ApiAndMcp.vue';
import AcceptInvite from '../views/AcceptInvite.vue';
import SecretStorage from '../views/project/SecretStorages.vue';
import ExecutionEnvironments from '../views/ExecutionEnvironments.vue';
import Workflows from '../views/project/Workflows.vue';
import WorkflowView from '../views/project/WorkflowView.vue';
import WorkflowRuns from '../views/project/workflow/WorkflowRuns.vue';
import WorkflowStats from '../views/project/workflow/WorkflowStats.vue';
import WorkflowRun from '../views/project/WorkflowRun.vue';
import WorkflowEditor from '../views/project/WorkflowEditor.vue';
import trackPreviousPath from './previousPath';

// Redirect to a path built from the route params, keeping the query and the hash
// (`?t=<task>` must reach the history page).
function redirectTo(build) {
  return (to) => ({ path: build(to.params), query: to.query, hash: to.hash });
}

// The router keeps one page for both addresses. Each project, and the system, gets a page of its
// own, so that the rows and the dialogs of one never meet the URL of another.
const ExecutionEnvironmentsOfScope = {
  inheritAttrs: false,
  render() {
    return h(ExecutionEnvironments, { ...this.$attrs, key: this.$attrs.projectId ?? 'global' });
  },
};

const routes = [
  {
    path: '/project/new',
    component: New,
  },
  {
    path: '/project/restore',
    component: RestoreProject,
  },
  {
    path: '/project/:projectId',
    redirect: redirectTo((p) => `/project/${p.projectId}/history`),
  },
  {
    path: '/project/:projectId/secret_storages',
    component: SecretStorage,
  },
  {
    path: '/project/:projectId/history',
    component: History,
  },
  {
    path: '/project/:projectId/stats',
    component: Stats,
  },
  {
    path: '/project/:projectId/activity',
    component: Activity,
  },
  {
    path: '/project/:projectId/hosts',
    component: Hosts,
  },
  {
    path: '/project/:projectId/hosts/:hostId',
    redirect: redirectTo((p) => `/project/${p.projectId}/hosts/${p.hostId}/tasks`),
    component: HostView,
    children: [{
      path: 'tasks',
      component: HostTaskList,
    }],
  },
  {
    path: '/hosts',
    component: Hosts,
  },
  {
    path: '/hosts/:hostId',
    redirect: redirectTo((p) => `/hosts/${p.hostId}/tasks`),
    component: HostView,
    children: [{
      path: 'tasks',
      component: HostTaskList,
    }],
  },
  {
    path: '/project/:projectId/runners',
    component: Runners,
  },
  {
    path: '/project/:projectId/schedule',
    component: Schedule,
  },
  {
    path: '/project/:projectId/settings',
    component: Settings,
  },
  {
    path: '/project/:projectId/templates',
    component: Templates,
  },
  {
    path: '/project/:projectId/workflows',
    component: Workflows,
  },
  {
    path: '/project/:projectId/workflows/new',
    component: WorkflowEditor,
  },
  {
    path: '/project/:projectId/workflows/:workflowId/edit',
    component: WorkflowEditor,
  },
  {
    path: '/project/:projectId/workflows/:workflowId/runs/:runId',
    component: WorkflowRun,
  },
  {
    path: '/project/:projectId/workflows/:workflowId',
    redirect: redirectTo((p) => `/project/${p.projectId}/workflows/${p.workflowId}/runs`),
    component: WorkflowView,
    children: [{
      path: 'runs',
      component: WorkflowRuns,
    }, {
      path: 'stats',
      component: WorkflowStats,
    }, {
      path: 'perms',
      component: ObjectPerms,
    }],
  },
  {
    path: '/project/:projectId/views/:viewId/templates',
    component: Templates,
  },
  {
    path: '/project/:projectId/templates/:templateId',
    redirect: redirectTo((p) => `/project/${p.projectId}/templates/${p.templateId}/tasks`),
    component: TemplateView,
    children: [{
      path: 'tasks',
      component: TaskList,
    }, {
      path: 'details',
      component: TemplateDetails,
    }, {
      path: 'perms',
      component: ObjectPerms,
    }, {
      path: 'state',
      component: TemplateTerraformState,
    }],
  },
  {
    path: '/project/:projectId/views/:viewId/templates/:templateId',
    redirect: redirectTo((p) => `/project/${p.projectId}/views/${p.viewId}/templates/${p.templateId}/tasks`),
    component: TemplateView,
    children: [{
      path: 'tasks',
      component: TaskList,
    }, {
      path: 'details',
      component: TemplateDetails,
    }, {
      path: 'perms',
      component: ObjectPerms,
    }, {
      path: 'state',
      component: TemplateTerraformState,
    }],
  },
  {
    path: '/project/:projectId/environment',
    component: Environment,
  },
  {
    path: '/project/:projectId/inventory',
    component: Inventory,
  },
  {
    path: '/project/:projectId/inventory/:inventoryId',
    redirect: redirectTo((p) => `/project/${p.projectId}/inventory/${p.inventoryId}/hosts`),
    component: InventoryView,
    children: [{
      path: 'hosts',
      component: InventoryHosts,
    }, {
      path: 'groups',
      component: InventoryGroups,
    }, {
      path: 'variables',
      component: InventoryVariables,
    }, {
      path: 'sources',
      component: InventorySources,
    }, {
      // The page of a Terraform or OpenTofu workspace; InventoryView sends a workspace here.
      path: 'state',
      component: InventoryState,
    }],
  },
  {
    path: '/project/:projectId/integrations',
    component: Integrations,
  },
  // Before the :integrationId route, or "endpoints" would be read as an id.
  {
    path: '/project/:projectId/integrations/endpoints',
    component: Integrations,
    props: { tab: 'endpoints' },
  },
  {
    // Must stay above :integrationId, which would match "history" first.
    path: '/project/:projectId/integrations/history',
    component: IntegrationCalls,
  },
  {
    path: '/project/:projectId/integrations/:integrationId',
    component: IntegrationExtractor,
  },
  {
    path: '/project/:projectId/endpoints',
    redirect: redirectTo((p) => `/project/${p.projectId}/integrations/endpoints`),
  },
  {
    path: '/project/:projectId/repositories',
    component: Repositories,
  },
  {
    path: '/project/:projectId/execution_environments',
    component: ExecutionEnvironmentsOfScope,
  },
  {
    path: '/execution_environments',
    component: ExecutionEnvironmentsOfScope,
  },
  {
    path: '/project/:projectId/host_config',
    component: HostConfig,
  },
  {
    path: '/project/:projectId/keys',
    component: Keys,
  },
  {
    path: '/project/:projectId/team',
    component: Team,
  },
  {
    path: '/project/:projectId/invites',
    component: Invites,
  },
  {
    path: '/project/:projectId/roles',
    component: Roles,
  },
  {
    path: '/auth/login',
    component: Auth,
  },
  {
    path: '/users',
    component: Users,
  },
  {
    // The Global roles tab of the Users page, with its own address.
    path: '/users/roles',
    component: Users,
  },
  {
    path: '/roles',
    component: Roles,
  },
  {
    path: '/role-mappings',
    component: RoleMappings,
  },
  {
    path: '/runners',
    component: Runners,
  },
  {
    path: '/cluster',
    component: Cluster,
  },
  {
    path: '/tasks',
    component: Tasks,
  },
  {
    path: '/apps',
    component: Apps,
  },
  {
    path: '/tokens/mcp/project',
    component: ApiAndMcp,
  },
  {
    path: '/tokens/mcp/admin',
    component: ApiAndMcp,
  },
  {
    path: '/tokens',
    component: ApiAndMcp,
  },
  {
    path: '/audit-log',
    component: AuditLog,
  },
  {
    path: '/accept-invite/:token',
    component: AcceptInvite,
    props: true,
  },
];

// The base of the history is the `<base href>` of index.html (the path of `web_host`).
const router = createRouter({
  history: createWebHistory(),
  routes,
});

trackPreviousPath(router);

export default router;
