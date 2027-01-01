<template>
  <v-app v-if="state === 'success'" class="app" data-testid="app-page" data-state="ready">
    <YesNoDialog
      test-id="appRestoreResultDialog"
      :title="$t('projectRestoreResult')"
      v-model="restoreProjectResultDialog"
      hide-no-button
      :yes-button-title="$t('close')"
      :max-width="640"
    >
      <RestoreProjectResult
        v-if="restoreProjectResult"
        :key="restoreProjectResult.project.id"
        :project="restoreProjectResult.project"
        :empty-keys="restoreProjectResult.emptyKeys"
      />
    </YesNoDialog>

    <EditDialog
      v-model="userDialog"
      test-id="appEditAccountDialog"
      help-doc="user"
      save-button-text="Save"
      :title="$t('editUser')"
      v-if="user"
      event-name="i-user"
      :hide-buttons="hideUserDialogButtons"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <UserForm
          :project-id="projectId"
          :item-id="user.id"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
          :is-admin="user.admin"
          :has-active-subscription="user.has_active_subscription"
          :plan-tier="(systemInfo || {}).plan_tier"
          :is-self="true"
          :auth-methods="(systemInfo || { auth_methods: {} }).auth_methods"
          :login-with-password="(systemInfo || {}).login_with_password"
          @hide-action-buttons="hideUserDialogButtons = true"
          @show-action-buttons="hideUserDialogButtons = false"
        />
      </template>
    </EditDialog>

    <TaskLogDialog
      v-model="taskLogDialog"
      @close="onTaskLogDialogClosed()"
      :project-id="projectId"
      :item-id="taskId"
      :system-info="systemInfo"
      :can-read="canReadProject"
    />

    <WorkflowRunPanel
      v-model="workflowRunPanel"
      @close="onWorkflowRunPanelClosed()"
      :project-id="projectId"
      :workflow-id="(workflowRun || {}).workflowId"
      :run-id="(workflowRun || {}).runId"
      :user-permissions="(userRole || {}).permissions"
      :is-admin="(user || {}).admin"
    />

    <EditDialog
      v-model="newProjectDialog"
      test-id="appNewProjectDialog"
      help-doc="project-new"
      save-button-text="Create"
      :title="$t('newProject')"
      event-name="i-project"
      @close="onNewProjectDialogueClosed()"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <ProjectForm
          v-if="newProjectType === ''"
          item-id="new"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <EditDialog
      v-model="subscriptionDialog"
      test-id="appSubscriptionDialog"
      help-doc="subscription"
      hide-buttons
      v-if="user && canManageSubscription"
      event-name="i-user"
      dont-close-on-save
    >
      <template v-slot:title="{}">
        {{
          user.has_active_subscription ? 'Subscription & Billing' : 'Upgrade to Semaphore PRO'
        }}
      </template>

      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <SubscriptionForm
          item-id="new"
          @save="
            onSave();
            onSubscriptionKeyUpdates();
          "
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
          :feature="subscriptionDialog_feature"
        />
      </template>
    </EditDialog>

    <EditDialog
      v-model="restoreProjectDialog"
      test-id="appRestoreProjectDialog"
      help-doc="project-restore"
      save-button-text="Restore"
      :title="$t('restoreProject')"
      event-name="i-project"
    >
      <template v-slot:form="{ onSave, onError, needSave, needReset }">
        <RestoreProjectForm
          item-id="new"
          @save="onSave"
          @error="onError"
          :need-save="needSave"
          :need-reset="needReset"
        />
      </template>
    </EditDialog>

    <SystemInfoDialog
      v-model="systemInfoDialog"
      v-if="user && canManageSystem"
      :whats-new="whatsNewReleases.length > 0"
    />

    <WhatsNewDialog
      v-if="user && systemInfo && whatsNewReleases.length > 0"
      v-model="whatsNewDialog"
      :releases="whatsNewReleases"
      :version="whatsNewVersion"
      :tier="systemInfo.plan_tier || ''"
      :features="systemInfo.features || {}"
      :mode="systemInfo.whats_new_mode || 'all'"
      :can-upgrade="canManageSubscription"
      @update:model-value="onWhatsNewToggle"
    />

    <v-snackbar
      v-model="snackbar"
      :color="snackbarColor"
      :timeout="3000"
      location="top"
      class="AppSnackbar"
      data-testid="app-snackbar"
      :data-state="snackbarColor === 'error' ? 'error' : 'ready'"
    >
      {{ snackbarText }}
      <v-btn variant="text" @click="snackbar = false" data-testid="app-snackbarClose">
        {{ $t('close') }}
      </v-btn>
    </v-snackbar>

    <v-navigation-drawer
      theme="dark"
      :color="(darkMode ? themeColors.dark : themeColors.light).brand"
      width="260"
      v-model="drawer"
      :mobile-breakpoint="960"
      :rail="navMini && $vuetify.display.mdAndUp"
      rail-width="60"
      v-if="$route.path.startsWith('/project/')"
      class="NavDrawer"
      data-testid="sidebar"
    >
      <!-- 12 px in from the window edge, where Vuetify 2 shifted the menu; Vuetify 4 would flip it
           to the end of the drawer. -->
      <v-menu
        location="top start"
        origin="overlap"
        transition="fade-transition"
        :offset="[0, -12]"
        min-width="235"
        max-width="235"
        v-if="project"
      >
        <template v-slot:activator="{ props }">
          <v-list class="pa-0 overflow-y-auto">
            <v-list-item
              key="project"
              class="app__project-selector"
              v-bind="props"
              data-testid="sidebar-currentProject"
            >
              <template v-slot:prepend>
                <v-avatar
                  :color="getProjectColor(project)"
                  size="24"
                  style="font-size: 13px; font-weight: bold"
                >
                  <span class="text-white">{{ getProjectInitials(project) }}</span>
                </v-avatar>
              </template>

              <v-list-item-title
                class="app__project-selector-title"
                data-testid="sidebar-currentProjectName"
              >
                {{ project.name }}
              </v-list-item-title>
              <v-list-item-subtitle data-testid="sidebar-currentProjectRoles">
                {{ (userRole.roles || []).join(', ') }}
              </v-list-item-subtitle>

              <template v-slot:append>
                <v-icon>mdi-chevron-down</v-icon>
              </template>
            </v-list-item>
          </v-list>
        </template>
        <v-theme-provider :theme="menuTheme">
          <v-list>
            <v-list-item
              v-for="(item, i) in projects"
              :key="i"
              :to="`/project/${item.id}`"
              :active="isRouteActive(`/project/${item.id}`)"
              @click="selectProject(item.id)"
              data-testid="sidebar-projectMenu-item"
            >
              <template v-slot:prepend>
                <v-avatar
                  :color="getProjectColor(item)"
                  size="24"
                  style="font-size: 13px; font-weight: bold"
                >
                  <span class="text-white">{{ getProjectInitials(item) }}</span>
                </v-avatar>
              </template>
              {{ item.name }}
            </v-list-item>

            <v-divider v-if="user.can_create_project" />

            <v-list-item
              @click="showNewProjectDialogue()"
              v-if="user.can_create_project"
              data-testid="sidebar-newProject"
            >
              <template v-slot:prepend>
                <v-icon>mdi-plus</v-icon>
              </template>

              {{ $t('newProject2') }}
            </v-list-item>

            <v-list-item
              @click="restoreProjectDialog = true"
              v-if="user.can_create_project"
              data-testid="sidebar-restoreProject"
            >
              <template v-slot:prepend>
                <v-icon>mdi-backup-restore</v-icon>
              </template>

              {{ $t('restoreProject') }}
            </v-list-item>
          </v-list>
        </v-theme-provider>
      </v-menu>

      <v-list class="pt-0" v-if="!project">
        <v-list-item
          v-if="user.can_create_project"
          key="new_project"
          :to="`/project/new`"
          :active="isRouteActive(`/project/new`)"
          data-testid="sidebar-newProjectLink"
        >
          <template v-slot:prepend>
            <v-icon>mdi-plus</v-icon>
          </template>

          <v-list-item-title>{{ $t('newProject2') }}</v-list-item-title>
        </v-list-item>

        <v-list-item
          v-if="user.can_create_project"
          key="restore_project"
          :to="`/project/restore`"
          :active="isRouteActive(`/project/restore`)"
          data-testid="sidebar-restoreProjectLink"
        >
          <template v-slot:prepend>
            <v-icon>mdi-restore</v-icon>
          </template>

          <v-list-item-title>{{ $t('restoreProject') }}</v-list-item-title>
        </v-list-item>
      </v-list>

      <v-list class="pt-0" v-if="project">
        <v-list-item
          key="dashboard"
          :to="`/project/${projectId}/history`"
          :active="isRouteActive(`/project/${projectId}/history`)"
          data-testid="sidebar-dashboard"
        >
          <template v-slot:prepend>
            <v-icon>mdi-view-dashboard</v-icon>
          </template>

          <v-list-item-title>{{ $t('dashboard') }}</v-list-item-title>
        </v-list-item>

        <v-list-item
          v-for="item in pinnedNavItemsList"
          :key="item.key"
          :to="item.to"
          :active="isRouteActive(item.to)"
          :data-testid="item.testId"
          class="nav-item--pinnable"
        >
          <template v-slot:prepend>
            <v-icon>{{ item.icon }}</v-icon>
          </template>

          <v-list-item-title>{{ item.title }}</v-list-item-title>

          <template v-slot:append>
            <div class="nav-pin-wrap" v-if="navEditMode && navItems.length > 1">
              <v-btn
                icon
                variant="text"
                @click.stop.prevent="togglePin(item.key)"
                :title="$t('unpin')"
                data-testid="sidebar-unpin"
              >
                <v-icon size="small">mdi-pin-off-outline</v-icon>
              </v-btn>
            </div>
          </template>
        </v-list-item>

        <template v-if="unpinnedNavItems.length > 0">
          <v-list-item
            @click="showMoreToggle = !showMoreToggle"
            class="nav-more-toggle"
            data-testid="sidebar-more"
          >
            <template v-slot:prepend>
              <v-icon>{{ showMoreToggle ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
            </template>

            <v-list-item-title class="nav-more-title">
              {{ $t('more') }}
            </v-list-item-title>
          </v-list-item>

          <template v-if="showMoreToggle">
            <v-list-item
              v-for="item in unpinnedNavItems"
              :key="'unpinned-' + item.key"
              :to="item.to"
              :active="isRouteActive(item.to)"
              :data-testid="item.testId"
              class="nav-item--pinnable"
            >
              <template v-slot:prepend>
                <v-icon>{{ item.icon }}</v-icon>
              </template>

              <v-list-item-title>{{ item.title }}</v-list-item-title>

              <v-list-item-action>
                <v-chip v-if="item.isBeta" small color="warning">Beta</v-chip>
              </v-list-item-action>

              <template v-slot:append>
                <div class="nav-pin-wrap" v-if="navEditMode">
                  <v-btn
                    icon
                    variant="text"
                    @click.stop.prevent="togglePin(item.key)"
                    :title="$t('pin')"
                    data-testid="sidebar-pin"
                  >
                    <v-icon size="small">mdi-pin-outline</v-icon>
                  </v-btn>
                </div>
              </template>
            </v-list-item>
          </template>
        </template>
      </v-list>

      <template v-slot:append>
        <v-list class="pa-0">
          <v-list-item class="NavDrawer__toolsRow">
            <div class="DarkModeSwitchWrap" :class="{ 'DarkModeSwitchWrap--dark': darkMode }">
              <v-switch
                class="DarkModeSwitch"
                v-model="darkMode"
                inset
                flat
                hide-details
                density="compact"
                data-testid="sidebar-darkMode"
              ></v-switch>
              <v-icon class="DarkModeSwitchWrap__icon" size="small">
                {{ darkMode ? 'mdi-weather-night' : 'mdi-white-balance-sunny' }}
              </v-icon>
            </div>

            <v-spacer />

            <v-btn
              icon
              variant="text"
              style="margin-left: -15px"
              class="mr-1"
              :color="navEditMode ? 'primary' : undefined"
              :title="navEditMode ? $t('finishEditingMenu') : $t('editMenu')"
              @click="navEditMode = !navEditMode"
              data-testid="sidebar-editMenu"
            >
              <v-icon style="transform: scale(1.3)">
                {{ navEditMode ? 'mdi-check' : 'mdi-playlist-edit' }}
              </v-icon>
            </v-btn>

            <v-spacer />

            <!-- At the point (50, 0) of the window, as `absolute :position-x="50"` of Vuetify 2:
                 the menu opens at the top of the window, 50 px from its left edge. -->
            <v-menu
              :target="[50, 0]"
              location="bottom start"
              min-width="150"
              max-width="235"
            >
              <template v-slot:activator="{ props }">
                <v-btn icon variant="text" v-bind="props" data-testid="sidebar-langMenu">
                  <img
                    style="border-radius: 30px; max-width: 100%"
                    :src="`flags/${lang.flag}.svg`"
                    alt=""
                  />
                </v-btn>
              </template>

              <v-theme-provider :theme="menuTheme">
                <v-list density="compact">
                  <v-list-item
                    v-for="lang in languages"
                    :key="lang.id"
                    @click="selectLanguage(lang.id)"
                    :data-testid="`sidebar-langMenu-${lang.id || 'system'}`"
                  >
                    <template v-slot:prepend>
                      <v-img
                        style="border-radius: 20px; width: 24px; max-width: 24px"
                        :src="`flags/${lang.flag}.svg`"
                        alt=""
                      />
                    </template>

                    <v-list-item-title>{{ lang.title }}</v-list-item-title>
                  </v-list-item>
                </v-list>
              </v-theme-provider>
            </v-menu>
          </v-list-item>

          <!-- Over the item, 12 px up and 12 px in from the window edge, as in Vuetify 2. -->
          <v-menu
            location="bottom start"
            origin="overlap"
            transition="fade-transition"
            :offset="[-12, -12]"
            min-width="235"
            max-width="235"
          >
            <template v-slot:activator="{ props }">
              <v-list-item key="project" v-bind="props" data-testid="sidebar-userMenu">
                <template v-slot:prepend>
                  <v-icon
                    color="pro"
                    v-if="user.pro"
                    data-testid="sidebar-userPro"
                  > mdi-professional-hexagon</v-icon>
                  <v-icon v-else>mdi-account</v-icon>
                </template>

                <v-list-item-title data-testid="sidebar-userName">
                  {{ user.name }}
                </v-list-item-title>

                <template v-slot:append>
                  <v-chip
                    color="red"
                    variant="flat"
                    v-if="user.admin"
                    size="small"
                    class="NavDrawer__adminChip"
                    data-testid="sidebar-userAdmin"
                  >{{ $t('admin') }}</v-chip>
                </template>
              </v-list-item>
            </template>

            <v-theme-provider :theme="menuTheme">
              <v-list>
                <v-list-item
                  key="system-info"
                  v-if="canManageSystem"
                  @click="systemInfoDialog = true"
                  data-testid="sidebar-userMenu-systemInfo"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-server</v-icon>
                  </template>

                  {{ $t('systemInfo') }}
                </v-list-item>

                <!-- Without System Information, the version is the way back to "What's new". -->
                <v-list-item
                  v-else-if="whatsNewReleases.length > 0"
                  key="version-whats-new"
                  @click="openWhatsNew()"
                  data-testid="sidebar-userMenu-version"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-information-variant</v-icon>
                  </template>

                  <div>{{ systemInfo.version }}</div>
                  <div
                    class="text-body-small text-medium-emphasis"
                    data-testid="sidebar-userMenu-whatsNew"
                  >{{ $t('whatsNew') }}</div>
                </v-list-item>

                <v-list-item v-else key="version" data-testid="sidebar-userMenu-version">
                  <template v-slot:prepend>
                    <v-icon>mdi-information-variant</v-icon>
                  </template>

                  {{ systemInfo.version }}
                </v-list-item>

                <v-list-item
                  key="subscription"
                  v-if="isPro && canManageSubscription"
                  @click="subscriptionDialog = true"
                  data-testid="sidebar-userMenu-subscription"
                >
                  <template v-slot:prepend>
                    <v-icon color="pro" class="opacity-100" style="transform: scale(1.4)">
                      mdi-professional-hexagon
                    </v-icon>
                  </template>

                  {{
                    user.has_active_subscription ? 'Subscription & Billing' : 'Upgrade to PRO or EE'
                  }}
                </v-list-item>

                <v-divider />

                <v-list-item
                  key="runners"
                  to="/runners"
                  :active="isRouteActive('/runners')"
                  v-if="canManageSystem"
                  data-testid="sidebar-userMenu-runners"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-cogs</v-icon>
                  </template>

                  {{ $t('runners') }}
                </v-list-item>

                <v-list-item
                  key="execution-environments"
                  to="/execution_environments"
                  :active="isRouteActive('/execution_environments')"
                  v-if="hasExecutionEnvironments && canManageSystem"
                  data-testid="sidebar-userMenu-executionEnvironments"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-package-variant-closed</v-icon>
                  </template>

                  {{ $t('executionEnvironments') }}
                </v-list-item>

                <v-list-item
                  key="hosts"
                  to="/hosts"
                  :active="isRouteActive('/hosts')"
                  v-if="isPro && canManageSystem"
                  data-testid="sidebar-userMenu-hosts"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-server</v-icon>
                  </template>

                  {{ $t('hosts') }}
                </v-list-item>

                <v-list-item
                  key="cluster"
                  to="/cluster"
                  :active="isRouteActive('/cluster')"
                  v-if="isPro && canManageSystem"
                  data-testid="sidebar-userMenu-cluster"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-server-network</v-icon>
                  </template>

                  {{ $t('cluster') }}
                </v-list-item>

                <v-list-item
                  key="tasks"
                  to="/tasks"
                  :active="isRouteActive('/tasks')"
                  v-if="canManageSystem"
                  data-testid="sidebar-userMenu-tasks"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-check-all</v-icon>
                  </template>

                  {{ $t('activeTasks') }}
                </v-list-item>

                <v-list-item
                  key="users"
                  to="/users"
                  :active="isRouteActive('/users')"
                  v-if="canManageUsers || canManageRoles"
                  data-testid="sidebar-userMenu-users"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-account-multiple</v-icon>
                  </template>

                  {{ $t('users') }}
                </v-list-item>

                <v-list-item
                  key="audit-log"
                  to="/audit-log"
                  :active="isRouteActive('/audit-log')"
                  v-if="isPro && user.can_read_audit_log"
                  data-testid="sidebar-userMenu-auditLog"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-shield-search</v-icon>
                  </template>

                  {{ $t('audit_log') }}
                </v-list-item>

                <v-list-item
                  key="roles"
                  to="/roles"
                  :active="isRouteActive('/roles')"
                  v-if="isPro && canManageRoles"
                  data-testid="sidebar-userMenu-roles"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-account-cog</v-icon>
                  </template>

                  {{ $t('Roles') }}
                </v-list-item>

                <v-list-item
                  key="role-mappings"
                  to="/role-mappings"
                  :active="isRouteActive('/role-mappings')"
                  v-if="isPro && user.admin"
                  data-testid="sidebar-userMenu-roleMappings"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-account-group</v-icon>
                  </template>

                  {{ $t('roleMappings') }}
                </v-list-item>

                <v-divider />

                <v-list-item
                  key="tokens"
                  data-testid="sidebar-tokens"
                  to="/tokens"
                  :active="isRouteActive('/tokens')"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-api</v-icon>
                  </template>

                  {{ $t('api_and_mcp') }}
                </v-list-item>

                <v-list-item
                  key="edit"
                  @click="userDialog = true"
                  data-testid="sidebar-userMenu-editAccount"
                >
                  <template v-slot:prepend>
                    <v-icon>mdi-pencil</v-icon>
                  </template>

                  {{ $t('editAccount') }}
                </v-list-item>

                <v-divider />

                <v-list-item key="sign_out" @click="signOut()" data-testid="sidebar-signout">
                  <template v-slot:prepend>
                    <v-icon>mdi-exit-to-app</v-icon>
                  </template>

                  {{ $t('signOut') }}
                </v-list-item>
              </v-list>
            </v-theme-provider>
          </v-menu>
        </v-list>
      </template>
    </v-navigation-drawer>

    <v-main data-testid="app-main">
      <router-view
        :projectId="projectId"
        :projectType="(project || {}).type || ''"
        :userPermissions="(userRole || {}).permissions"
        :userId="(user || {}).id"
        :isAdmin="(user || {}).admin"
        :user="user"
        :features="(systemInfo || { features: {} }).features"
        :jwt="(systemInfo || {}).jwt"
        :authMethods="(systemInfo || { auth_methods: {} }).auth_methods"
        :systemInfo="systemInfo"
      ></router-view>
    </v-main>
  </v-app>
  <v-app v-else-if="state === 'loading'" data-testid="app-page" data-state="loading">
    <v-main>
      <v-container fluid class="pa-0 fill-height d-flex align-center justify-center">
        <v-progress-circular
          :size="70"
          color="primary"
          bg-color="transparent"
          indeterminate
          data-testid="app-loading"
        ></v-progress-circular>
      </v-container>
    </v-main>
  </v-app>
  <v-app v-else-if="state === 'error'" data-testid="app-page" data-state="error">
    <v-main>
      <v-container
        fluid
        class="pa-0 text-center fill-height d-flex flex-column align-center justify-center"
      >
        <v-alert
          variant="tonal"
          color="error"
          class="d-inline-block flex-0-0"
          data-testid="app-error"
        >
          <h3 class="text-headline-medium">
            {{ $t('error') }}
          </h3>
          {{ snackbarText }}
        </v-alert>
        <div class="mb-6">
          <v-btn
            variant="text"
            color="blue-darken-1"
            @click="refreshPage()"
            data-testid="app-refresh"
          >
            <v-icon start>mdi-refresh</v-icon>
            {{ $t('refreshPage') }}
          </v-btn>
          <v-btn variant="text" color="blue-darken-1" @click="signOut()" data-testid="app-relogin">
            <v-icon start>mdi-exit-to-app</v-icon>
            {{ $t('relogin') }}
          </v-btn>
        </div>
      </v-container>
    </v-main>
  </v-app>
  <v-app v-else></v-app>
</template>
<style lang="scss">
// Vuetify's reset forces `overflow-y: scroll` on <html>, so every page draws
// an empty scrollbar track on the right. Show the page scrollbar only when
// the content actually overflows. `:root` outranks Vuetify's `html` selector,
// whose stylesheet is injected after this one.
html:root {
  overflow-y: auto;
}

// Set by WorkflowEditor while mounted: the editor is exactly viewport-high,
// so the page scrollbar Vuetify forces on <html> would only draw an empty track.
html.WorkflowEditor-html {
  overflow-y: hidden;
}

// The page itself never scrolls in the editor, so any trackpad gesture the
// canvas or a side panel does not take ends up as viewport overscroll, which
// Chrome on macOS turns into Back / Forward navigation. Chrome only does that
// when the viewport's overscroll-behavior propagates; it reads the value from
// <html> (older versions: from the viewport-defining element, which can be
// <body>), so set both.
html.WorkflowEditor-html,
html.WorkflowEditor-html body {
  overscroll-behavior: none;
}

// Visually hidden, but kept in the accessibility tree (Vuetify 2's mini variant did the same).
@mixin nav-rail-hidden {
  position: absolute !important;
  height: 1px;
  width: 1px;
  overflow: hidden;
  clip: rect(1px, 1px, 1px, 1px);
  white-space: nowrap;
}

.NavDrawer {
  height: 100dvh !important;
  // No width animation: the drawer switches between full and icon-only
  // together with a route change and must take its final width at once.
  transition-property: transform, visibility;
  // The border of Vuetify 2 lies over the content (`.v-navigation-drawer__border`), which keeps
  // the full width of the drawer; Vuetify 4 draws it beside the content, 1 px narrower.
  border-right-width: 0;

  &::after {
    content: '';
    position: absolute;
    top: 0;
    right: 0;
    width: 1px;
    height: 100%;
    background-color: rgba(var(--v-border-color), var(--v-border-opacity));
    pointer-events: none;
  }

  // The tools row lays its children out in one line (a flex row in Vuetify 2).
  .NavDrawer__toolsRow > .v-list-item__content {
    display: flex;
    align-items: center;
  }

  // The flag fills its button (`max-width: 100%`): in Vuetify 2 the button content took the
  // button's width; in Vuetify 4 the content is a flex item as wide as its content, so the image,
  // an SVG without its own size, collapsed to 0.
  .NavDrawer__toolsRow .v-btn--icon > .v-btn__content {
    width: 100%;
  }

  // Icon-only strip while the workflow editor has its palette collapsed.
  // Vuetify 2 showed only the first child of every list item (the icon) and
  // hid the rest; Vuetify 3's rail hides nothing, so do it here.
  &.v-navigation-drawer--rail {
    // The icons in the middle of the strip (18 px from the edge), as in Vuetify 2.
    .v-list-item {
      padding-inline: 18px;
    }

    .v-list-item__prepend > .v-list-item__spacer {
      width: 0 !important;
    }

    .v-list-item > .v-list-item__content,
    .v-list-item > .v-list-item__append {
      @include nav-rail-hidden;
    }

    // Only the dark-mode switch survives; its track at 7 px from the edge of the strip, as in
    // Vuetify 2.
    .NavDrawer__toolsRow {
      padding: 0;

      & > .v-list-item__content {
        position: static !important;
        height: auto;
        width: auto;
        overflow: visible;
        clip: auto;

        & > *:not(:first-child) {
          @include nav-rail-hidden;
        }
      }

      .DarkModeSwitchWrap {
        margin-left: 10px;
      }
    }
  }
}

// The snackbar in the middle of the window, over the drawer, as in Vuetify 2 (without `app`);
// Vuetify 4 pads it by the layout, into the middle of the main area. The snackbar box covers the
// whole window with the 8 px inside it (`.v-snack`: padding 8px), not 8 px in from the window
// (Vuetify 4: margin 8px): the bar stays where it is, the box of `app-snackbar` is the window.
.AppSnackbar {
  margin: 0;
  padding: 8px;
  padding-inline-end: calc(8px + var(--v-scrollbar-offset));

  // The bar is positioned absolutely, so the 8 px above do not hold a long message: it would grow
  // to the whole window width on a phone. Vuetify 2 kept 8 px on both sides (`.v-snack__wrapper`
  // margin 8px inside the window).
  > .v-snackbar__wrapper {
    max-width: min(672px, calc(100% - 16px - var(--v-scrollbar-offset)));
  }

  // Vuetify 2 always rendered the (here empty) `.v-snack__action` with margin-right 8px after the
  // content; Vuetify 4 renders no actions without the slot: the bar is 8 px narrower.
  .v-snackbar__content {
    padding-inline-end: 24px;
  }
}

// Vuetify animates the main area's padding when the drawer width changes;
// the drawer width itself is not animated (see .NavDrawer), so neither is this.
.v-main {
  transition: none;
}

.nav-item--pinnable {
  .nav-pin-wrap {
    //opacity: 0;
    //transition: opacity 0.15s;
    margin-left: auto;
    display: flex;
    align-items: center;
  }

  //&:hover .nav-pin-wrap {
  //  opacity: 0.7;
  //}
  //
  //.nav-pin-wrap:hover {
  //  opacity: 1 !important;
  //}
}

// The minimum height of the list item (48 px in Vuetify 3, 56 px in Vuetify 2) always won over
// this rule by specificity; in the layer under the Vuetify components it still does (in the layer
// `semaphore` it would win and make the row 36 px high).
@layer semaphore-base {
  .nav-more-toggle {
    min-height: 36px;
  }
}

.nav-more-toggle {
  .nav-more-title {
    opacity: 0.6;
  }
}

.NewProSubscriptionMenuItem {
  transition: 0.2s transform;

  .v-list-item__content,
  .v-list-item__icon {
    transition: 0.5s transform;
  }

  &:hover {
    transform: scale(1.05) translateY(-1px);

    // .v-list-item__content {
    //   transform: scale(1.05) translateX(2px);
    // }
    .v-list-item__icon {
      // transform: rotate(-360deg);
    }
  }
}

.ActivatePremiumSubscriptionButton {
  background: rgb(var(--v-theme-pro));
  //transform: scale(0.9);
  //border-radius: 6px;
  //transition: 0.2s transform;
  //margin-bottom: 10px;
}

// The window of a nested dialog draws the dialog shadow (24) and clips its card to the 12 px
// corners, as `.v-dialog` of Vuetify 2 did; Vuetify 4 puts the shadow on the card and lets its
// 4 px corners stick out of the rounded border.
.NestedDialog {
  border: 1px solid rgb(200, 200, 200);
  border-radius: 12px;
  overflow: hidden;
  box-shadow:
    0 11px 15px -7px rgba(0, 0, 0, .2),
    0 24px 38px 3px rgba(0, 0, 0, .14),
    0 9px 46px 8px rgba(0, 0, 0, .12);
}

.v-theme--dark {
  --highlighted-card-bg-color: rgb(var(--v-theme-surface-raised));

  // Dialogs opened above another dialog have no overlay; the default Vuetify
  // shadow is too faint on a dark background, so use a wider, denser one.
  .NestedDialog {
    border: 1px solid rgb(80, 80, 80);
    box-shadow: 0 30px 80px 16px rgb(10, 10, 10);
  }
}

.v-theme--light {
  --highlighted-card-bg-color: rgb(var(--v-theme-surface-raised));
}

.DarkModeSwitchWrap {
  position: relative;
  display: inline-flex;
  align-items: center;

  .DarkModeSwitch {
    margin: 0;
    padding: 0;

    // The dense inset switch of Vuetify 2: the control 48 × 24 px and 8 px after it; the track
    // (44 × 22) 3 px out to the left, at .32; the thumb (18 px) 3 px into the track when off,
    // 23 px when on. Vuetify 4 centres the track in a control as wide as the track and moves the
    // thumb 9 px either side of the middle.
    .v-selection-control__wrapper {
      position: relative;
      width: 48px;
      height: 24px;
      margin-inline-end: 8px;
    }

    .v-switch__track {
      position: absolute;
      top: 0;
      left: -3px;
      opacity: 0.32;
    }

    // The input is 30 px round the 18 px thumb.
    .v-selection-control__input {
      top: -4px;
      left: -6px;
      transform: none;
    }

    .v-selection-control--dirty .v-selection-control__input {
      transform: translateX(20px);
    }
  }

  &__icon {
    position: absolute !important;
    top: calc(50% - 1px);
    transform: translateY(-50%);
    pointer-events: none;
    color: #fff !important;
    transition: left 0.2s ease;
    // On the thumb, as in Vuetify 2 (off: at 0 px, on: at 20 px).
    left: 1px;
  }

  &--dark .DarkModeSwitchWrap__icon {
    left: 22px;
  }
}

.v-dialog > .v-overlay__content > .v-card > .v-card-title {
  flex-wrap: nowrap;
  overflow: hidden;

  & * {
    white-space: nowrap;
  }
}

.v-data-table a {
  text-decoration-line: none;

  &:hover {
    text-decoration-line: underline;
  }
}

.breadcrumbs__item--link {
  text-decoration-line: none;

  &:hover {
    text-decoration-line: underline;
  }
}

.breadcrumbs__separator {
  padding: 0 10px;
}

// Vuetify 3 centres the prepend and append slots of a list item itself
// (Vuetify 2 needed `margin-top: 20px` on the icons).
.app__project-selector {
  height: 64px;

  & > .v-list-item__content {
    padding: 0;
  }
}

.app__project-selector-title {
  font-size: 1.25rem !important;
  font-weight: bold;
  // 2 px between the name and the roles (`.v-list-item__content > *:not(:last-child)` of
  // Vuetify 2).
  margin-bottom: 2px;
}

// The small chip of Vuetify 2 is 24 px high (Vuetify 4: 26).
.NavDrawer__adminChip {
  --v-chip-height: 24px;
}

// Gap between the icon (or action) in front of a list item and its text; a list or item with
// its own `prepend-gap` keeps it.
.v-list-item__prepend > * ~ .v-list-item__spacer {
  width: var(--v-list-prepend-gap, 16px) !important;
}

.v-toolbar__content {
  height: 64px !important;
}

// Tables: `.v-table` is the root of both v-data-table and v-table (v-simple-table in Vuetify 2,
// which drew `.v-data-table` too).
.v-data-table .v-data-table-footer {
  margin-left: 16px !important;
  margin-right: 16px !important;
}

.v-table__wrapper {
  padding-left: 16px !important;
  padding-right: 16px !important;
}

.v-table {
  td:first-child,
  th:first-child {
    padding-left: 2px !important;
  }

  td:last-child,
  th:last-child {
    padding-right: 2px !important;
  }

  // The header row is the last one of the head; while the table loads Vuetify 4 adds its progress
  // row after it in the same head (Vuetify 2 — in a head of its own).
  .v-table__wrapper > table > thead > tr:last-child > th,
  .v-table__wrapper > table > thead > tr:has(+ tr.v-data-table-progress:last-child) > th {
    text-transform: uppercase;
    white-space: nowrap;
  }

  .v-table__wrapper > table > tbody > tr {
    background: transparent !important;

    &:hover {
      background-color: rgba(143, 143, 143, 0.04) !important;
    }

    & > td {
      white-space: nowrap;
    }
  }
}

.v-table > .v-table__wrapper > table > tbody > tr > th,
.v-table > .v-table__wrapper > table > thead > tr > th,
.v-table > .v-table__wrapper > table > tfoot > tr > th,
.v-table > .v-table__wrapper > table > tbody > tr > td {
  font-size: 1rem !important;
}

.v-data-table-footer {
  font-size: 1rem !important;
}

.v-toolbar-title {
  font-weight: bold !important;
}

.v-toolbar-title:not(:first-child) {
  margin-left: 10px !important;
}

.v-slide-group__prev--disabled {
  display: none !important;
}

@media (min-width: 960px) {
  .v-app-bar-nav-icon {
    display: none !important;
  }

  // With the nav icon hidden the title starts the toolbar, at the content padding
  // (assets/scss/vuetify2.scss).
  .v-toolbar-title:not(:first-child) {
    padding-left: 0 !important;
    margin-left: 0 !important;
  }
}

// Outlined fields (the `fieldset` of Vuetify 2): the box, then focused and error states.
.v-field--variant-outlined {
  border-radius: 8px;
  background-color: rgba(133, 133, 133, 0.1);

  .v-field__outline {
    --v-field-border-width: 1px !important;
    --v-field-border-opacity: 1 !important;
    color: rgba(133, 133, 133, 0.4);
  }

  // The gap for the floating label opens 8 px from the left edge (the `fieldset` padding of
  // Vuetify 2), not 12: the label stands 4 px further left, where it was.
  .v-field__outline__start {
    flex-basis: 8px;
  }

  // The focused outline carries the `text-primary` class of the field colour (utility layer, above
  // this one): the colour goes on its parts, which draw their borders in the current colour.
  &.v-field--focused .v-field__outline {
    --v-field-border-width: 2px !important;
    color: rgb(var(--v-theme-primary));

    > * {
      color: rgb(var(--v-theme-primary));
    }
  }

  // An error outline stays red when focused, as in Vuetify 2: its parts too, over the rule above.
  // A disabled field has no error state in Vuetify 2 (`validationState` is empty): its outline
  // stays grey, as the outline of Vuetify 4 itself (`.v-field--error:not(.v-field--disabled)`).
  &.v-field--error:not(.v-field--disabled) .v-field__outline {
    --v-field-border-width: 2px !important;
    color: rgb(var(--v-theme-error));

    > * {
      color: rgb(var(--v-theme-error));
    }
  }
}

.v-field-label--floating {
  text-shadow: 0 0 2px black;
  font-weight: 500;
}

.v-input--disabled {
  opacity: 0.5;
}

.v-theme--light {
  .v-field-label--floating {
    text-shadow: 0 0 2px white;
  }
}

.v-list--density-compact .v-list-item .v-list-item-title {
  font-weight: normal;
  font-size: 1rem;
}

// xl of Vuetify 2 and up.
@media (min-width: 1904px) {
  .CenterToScreen {
    transform: translateX(-130px);
  }
}
</style>

<script>
import axios from 'axios';
import { parseQuery } from 'vue-router';
import { getErrorMessage } from '@/lib/error';
import { GLOBAL_PERMISSIONS, USER_PERMISSIONS } from '@/lib/constants';
import { hasExecutionEnvironments } from '@/lib/executionEnvironments';
import { hasGlobalPermission } from '@/lib/role-permissions';
import EditDialog from '@/components/EditDialog.vue';
import ProjectForm from '@/components/ProjectForm.vue';
import UserForm from '@/components/UserForm.vue';
import EventBus from '@/event-bus';
import { navMiniForPath } from '@/lib/workflowEditorPrefs';
import { workflowRunFromQuery, queryWithoutWorkflowRun } from '@/lib/workflowRunQuery';
import socket from '@/socket';

import SubscriptionForm from '@/components/SubscriptionForm.vue';
import RestoreProjectForm from '@/components/RestoreProjectForm.vue';
import RestoreProjectResult from '@/components/RestoreProjectResult.vue';
import YesNoDialog from '@/components/YesNoDialog.vue';
import TaskLogDialog from '@/components/TaskLogDialog.vue';
import WorkflowRunPanel from '@/components/WorkflowRunPanel.vue';
import SystemInfoDialog from '@/components/SystemInfoDialog.vue';
import WhatsNewDialog from '@/components/WhatsNewDialog.vue';
import { releases as whatsNewReleasesOfBuild } from '@/whats-new';
import {
  SEEN_OPTION_KEY,
  WHATS_NEW_MODES,
  isNeutralRoute,
  parseSeenRelease,
  pickRelease,
  shownReleases,
} from '@/lib/whatsNew';
import delay from '@/lib/delay';
import themeColors from '@/design-system/tokens/colors';

const PROJECT_COLORS = ['red', 'blue', 'orange', 'green'];

const LANGUAGES = {
  en: {
    title: 'English',
  },
  es: {
    title: 'Español',
  },
  ru: {
    title: 'Russian',
  },
  de: {
    title: 'German',
  },
  nl: {
    title: 'Dutch (Netherlands)',
  },
  zh_cn: {
    title: '中文(大陆)',
  },
  zh_tw: {
    title: '中文(台灣)',
  },
  fr: {
    title: 'French',
  },
  it: {
    title: 'Italian',
  },
  pl: {
    title: 'Polish',
  },
  pt: {
    title: 'Portuguese',
  },
  pt_br: {
    title: 'Português do Brasil',
  },
  cs: {
    title: 'Czech',
  },
  tr: {
    title: 'Türkçe',
  },
  sv: {
    title: 'Svenska',
  },
};

function getLangInfo(locale) {
  let lang = locale;
  let res = LANGUAGES[lang];

  // failback short i18n
  if (!res) {
    lang = lang.split('_')[0];
    res = LANGUAGES[lang];
  }

  if (!res) {
    lang = 'en';
    res = LANGUAGES[lang];
  }

  res.flag = lang;

  return res;
}

function getSystemLang() {
  const locale = navigator.language.replace('-', '_').toLocaleLowerCase();

  return getLangInfo(locale || 'en');
}

export default {
  name: 'App',
  components: {
    SubscriptionForm,
    TaskLogDialog,
    WorkflowRunPanel,
    YesNoDialog,
    RestoreProjectForm,
    RestoreProjectResult,
    UserForm,
    EditDialog,
    ProjectForm,
    SystemInfoDialog,
    WhatsNewDialog,
  },
  data() {
    return {
      drawer: null,
      // Icon-only navigation while the workflow editor has its palette
      // collapsed. Derived from the route up front so the drawer renders in
      // its final width; the editor then keeps it in sync via i-nav-mini.
      navMini: navMiniForPath(this.$route.path),
      user: null,
      userRole: null,
      systemInfo: null,
      state: 'loading',
      snackbar: false,
      snackbarText: '',
      snackbarColor: '',
      projects: null,
      newProjectDialog: null,
      newProjectType: '',
      userDialog: null,
      hideUserDialogButtons: false,

      subscriptionDialog: null,
      subscriptionDialog_feature: null,
      systemInfoDialog: null,

      // "What's new": the dialog, the release it opens on, the release the user has seen
      // (the per-user option whatsNew.seenVersion), and whether the dialog was already
      // offered since the page was loaded, so that it opens on its own once at most.
      whatsNewDialog: false,
      whatsNewVersion: '',
      whatsNewSeen: '',
      whatsNewOffered: false,

      restoreProjectDialog: null,
      restoreProjectResult: null,
      restoreProjectResultDialog: null,

      taskLogDialog: null,
      // The run panel follows `?w=<workflow>/<run>` of the route, as the task dialog follows
      // `?t=<task>`.
      workflowRunPanel: false,
      workflowRun: null,
      taskId: null,
      template: null,
      darkMode: false,
      themeColors,
      unpinnedNavKeys: [],
      showMoreToggle: false,
      navEditMode: false,
      languages: [
        {
          id: '',
          flag: getSystemLang().flag,
          title: 'System',
        },
        ...Object.keys(LANGUAGES).map((lang) => ({
          id: lang,
          flag: lang,
          ...LANGUAGES[lang],
        })),
      ],
    };
  },

  watch: {
    async projects(val) {
      if (
        val.length === 0
        && this.$route.path.startsWith('/project/')
        && this.$route.path !== '/project/new'
        && this.$route.path !== '/project/premium'
      ) {
        if (this.$route.query.new_project === 'premium' && this.user.can_create_project) {
          await this.$router.push({ path: '/project/premium' });
        } else {
          await this.$router.push({ path: '/project/new' });
        }
      }
    },

    async $route(val) {
      this.navMini = navMiniForPath(val.path);

      if (val.query.t == null) {
        this.taskLogDialog = false;
      } else {
        const taskId = parseInt(this.$route.query.t || '', 10);
        if (taskId) {
          EventBus.$emit('i-show-task', { taskId });
        }
      }

      this.showWorkflowRunOfRoute();

      if ((this.projects || []).length > 0 && this.$route.query.new_project) {
        EventBus.$emit('i-new-project', { projectType: this.$route.query.new_project });
      }

      if (this.unpinnedNavItems.some((item) => val.path.includes(`/${item.key}`))) {
        this.showMoreToggle = true;
      }

      // An offer put off on the page the user arrived at (a task opened by a link) is made on
      // the next page.
      this.offerWhatsNew();
    },

    darkMode(val) {
      this.$vuetify.theme.change(val ? 'dark' : 'light');
      // Native scrollbars (and other browser-drawn chrome) follow the theme;
      // otherwise a light scrollbar track shows up on dark pages.
      document.documentElement.style.colorScheme = val ? 'dark' : 'light';
      if (val) {
        localStorage.setItem('darkMode', '1');
      } else {
        localStorage.removeItem('darkMode');
      }
    },

    // The browser upper-cases labels by the language of the document (Turkish needs the dotted
    // İ there), and screen readers read the page in it. A locale without messages of its own,
    // such as tr_tr from the browser, shows the fallback language, so the document names that.
    '$i18n.locale': {
      handler(locale) {
        const { availableLocales, fallbackLocale } = this.$i18n;
        const shown = availableLocales.includes(locale) ? locale : fallbackLocale;
        document.documentElement.lang = String(shown).replace('_', '-');
      },
      immediate: true,
    },
  },

  computed: {
    isPro() {
      return (process.env.VUE_APP_BUILD_TYPE || '').startsWith('pro_');
    },

    hasExecutionEnvironments() {
      return this.isPro && hasExecutionEnvironments(this.systemInfo?.features);
    },

    // The releases the "What's new" dialog can show to this user, newest first.
    whatsNewReleases() {
      const info = this.systemInfo || {};
      return shownReleases(
        whatsNewReleasesOfBuild(),
        info.release,
        info.plan_tier,
        info.whats_new_mode,
        info.features,
      );
    },

    // The release the user has not seen yet, or null. A patch of the release already seen and
    // a development build give null.
    whatsNewPending() {
      const info = this.systemInfo || {};
      return pickRelease(
        whatsNewReleasesOfBuild(),
        info.release,
        this.whatsNewSeen,
        info.plan_tier,
        info.whats_new_mode,
        info.features,
      );
    },

    // Instance-wide rights of the signed-in user: the admin flag or an assigned global role.
    canManageSystem() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageSystem);
    },

    canManageUsers() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageUsers);
    },

    canManageRoles() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageRoles);
    },

    canManageSubscription() {
      return hasGlobalPermission(this.user, GLOBAL_PERMISSIONS.manageSubscription);
    },

    lang() {
      return getLangInfo(this.$i18n.locale);
    },

    // Menus of the drawer take the theme of the application, as detached menus did in
    // Vuetify 2; in Vuetify 3 they would inherit the dark theme of the drawer.
    menuTheme() {
      return this.darkMode ? 'dark' : 'light';
    },

    projectId() {
      return parseInt(this.$route.params.projectId, 10) || null;
    },

    project() {
      if (this.projects == null) {
        return null;
      }
      return this.projects.find((x) => x.id === this.projectId);
    },

    templatesUrl() {
      let viewId = localStorage.getItem(`project${this.projectId}__lastVisitedViewId`);
      if (viewId) {
        viewId = parseInt(viewId, 10);
        if (!Number.isNaN(viewId)) {
          return `/project/${this.projectId}/views/${viewId}/templates`;
        }
      }
      return `/project/${this.projectId}/templates`;
    },

    canReadProject() {
      return (this.user && this.user.admin)
        || (((this.userRole || {}).permissions || 0) & USER_PERMISSIONS.readProject) !== 0;
    },

    navItems() {
      if (!this.project) return [];
      const base = `/project/${this.projectId}`;
      const items = [];
      // Without read_project only the templates and workflows granted to the member are there.
      const canRead = this.canReadProject;

      if (this.project.type === '') {
        items.push(
          {
            key: 'templates',
            icon: 'mdi-check-all',
            title: this.$t('taskTemplates'),
            to: this.templatesUrl,
            testId: 'sidebar-templates',
          },
          {
            key: 'workflows',
            icon: 'mdi-graph-outline',
            title: this.$t('workflows'),
            to: `${base}/workflows`,
            testId: 'sidebar-workflows',
          },
        );
      }

      if (this.project.type === '' && canRead) {
        items.push(
          {
            key: 'schedule',
            icon: 'mdi-clock-outline',
            title: this.$t('schedule'),
            to: `${base}/schedule`,
            testId: 'sidebar-schedule',
          },
          {
            key: 'inventory',
            icon: 'mdi-monitor-multiple',
            title: this.$t('inventory'),
            to: `${base}/inventory`,
            testId: 'sidebar-inventory',
          },
          {
            key: 'environment',
            icon: 'mdi-code-braces',
            title: this.$t('environment'),
            to: `${base}/environment`,
            testId: 'sidebar-environment',
          },
          {
            key: 'keys',
            icon: 'mdi-key-change',
            title: this.$t('keyStore'),
            to: `${base}/keys`,
            testId: 'sidebar-keys',
          },
          {
            key: 'repositories',
            icon: 'mdi-git',
            title: this.$t('repositories'),
            to: `${base}/repositories`,
            testId: 'sidebar-repositories',
          },
          ...(this.hasExecutionEnvironments ? [{
            key: 'execution_environments',
            icon: 'mdi-package-variant-closed',
            title: this.$t('executionEnvironments'),
            to: `${base}/execution_environments`,
            testId: 'sidebar-executionEnvironments',
          }] : []),
          {
            key: 'host_config',
            icon: 'mdi-server-network',
            title: this.$t('hostConfig'),
            to: `${base}/host_config`,
            testId: 'sidebar-hostConfig',
            isBeta: true,
          },
          {
            key: 'integrations',
            icon: 'mdi-connection',
            title: this.$t('integrations'),
            to: `${base}/integrations`,
            testId: 'sidebar-integrations',
          },
        );
      }

      if (canRead) {
        items.push({
          key: 'team',
          icon: 'mdi-account-multiple',
          title: this.$t('team'),
          to: `${base}/team`,
          testId: 'sidebar-team',
        });
      }

      if (this.isPro && this.project.type === '' && canRead) {
        items.push({
          key: 'hosts',
          icon: 'mdi-server',
          title: this.$t('hosts'),
          to: `${base}/hosts`,
          testId: 'sidebar-hosts',
        });
        items.push({
          key: 'runners',
          icon: 'mdi-cogs',
          title: this.$t('runners'),
          to: `${base}/runners`,
          testId: 'sidebar-runners',
        });
      }

      // Workflows is a Pro feature; hide the nav item unless it is licensed.
      const features = (this.systemInfo || {}).features || {};
      return items.filter((it) => it.key !== 'workflows' || features.workflows);
    },

    pinnedNavItemsList() {
      return this.navItems.filter((item) => !this.unpinnedNavKeys.includes(item.key));
    },

    unpinnedNavItems() {
      return this.navItems.filter((item) => this.unpinnedNavKeys.includes(item.key));
    },
  },

  async created() {
    if (localStorage.getItem('darkMode') === '1') {
      this.darkMode = true;
    }

    try {
      await this.loadData();
      this.state = 'success';
    } catch (err) {
      if (err.response && err.response.status === 401) {
        if (this.$route.path !== '/auth/login') {
          await this.$router.replace({
            path: '/auth/login',
            query: { return: this.$route.fullPath },
          });
        }
        this.state = 'success';
        return;
      }

      EventBus.$emit('i-snackbar', {
        color: 'error',
        text: getErrorMessage(err),
      });
      this.state = 'error';
      socket.stop();
    }
  },

  mounted() {
    document.addEventListener('click', this.onDocumentClick, true);

    EventBus.$on('i-subscription', (e) => {
      this.openSubscriptionDialog(e.feature);
    });

    EventBus.$on('i-whats-new', () => {
      this.openWhatsNew();
    });

    EventBus.$on('i-snackbar', (e) => {
      this.snackbar = true;
      this.snackbarColor = e.color;
      this.snackbarText = e.text;
    });

    EventBus.$on('i-account-change', async () => {
      await this.loadUserInfo();
    });

    EventBus.$on('i-show-drawer', async () => {
      this.drawer = true;
    });

    EventBus.$on('i-nav-mini', (e) => {
      this.navMini = !!(e && e.mini);
    });

    EventBus.$on('i-new-project', (e) => {
      setTimeout(() => {
        this.showNewProjectDialogue(e.projectType);
      }, 500);
    });

    EventBus.$on('i-show-task', async (e) => {
      if (parseInt(this.$route.query.t || '', 10) !== e.taskId) {
        const query = { ...this.$route.query, t: e.taskId };
        await this.$router.replace({ query });
        return;
      }

      this.taskId = e.taskId;
      await delay(1);
      this.taskLogDialog = true;
    });

    EventBus.$on('i-open-last-project', async () => {
      await this.trySelectMostSuitableProject();
    });

    EventBus.$on('i-user', async (e) => {
      let text;

      switch (e.action) {
        case 'new':
          text = `User ${e.item.name} created`;
          break;
        case 'edit':
          text = `User ${e.item.name} saved`;
          break;
        case 'delete':
          text = `User ${e.item.name} deleted`;
          break;
        default:
          throw new Error('Unknown project action');
      }

      EventBus.$emit('i-snackbar', {
        color: 'success',
        text,
      });

      if (this.user && e.item.id === this.user.id) {
        await this.loadUserInfo();
      }
    });

    EventBus.$on('i-project', async (e) => {
      let text;

      const project = this.projects.find((p) => p.id === e.item.id) || e.item;
      const projectName = project.name || `#${project.id}`;

      switch (e.action) {
        case 'new':
          text = `Project ${projectName} created`;
          break;
        case 'edit':
          text = `Project ${projectName} saved`;
          break;
        case 'delete':
          text = `Project ${projectName} deleted`;
          break;
        case 'restore':
          break;
        default:
          throw new Error('Unknown project action');
      }

      if (e.action === 'restore') {
        const emptyKeys = (
          await axios({
            method: 'get',
            url: `/api/project/${project.id}/keys`,
            responseType: 'json',
          })
        ).data.filter((k) => k.empty);

        this.restoreProjectResult = {
          project: e.item,
          emptyKeys: emptyKeys.length,
        };
        this.restoreProjectResultDialog = true;
      } else {
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text,
        });
      }

      await this.loadProjects();

      switch (e.action) {
        case 'new':
        case 'restore':
          await this.selectProject(e.item.id, { new_project: undefined });
          break;
        case 'delete':
          if (this.projectId === e.item.id && this.projects.length > 0) {
            await this.selectProject(this.projects[0].id);
          }
          break;
        default:
          break;
      }
    });
  },

  beforeUnmount() {
    document.removeEventListener('click', this.onDocumentClick, true);
  },

  methods: {
    /**
     * Closes the temporary (mobile) drawer on a click outside it and its menus, as the
     * click-outside of `v-navigation-drawer` did in Vuetify 2 (its menus were dependents);
     * Vuetify 3 closes it only by its scrim, so a dialog opened from the drawer left it open.
     */
    onDocumentClick(e) {
      if (!this.drawer || !e.isTrusted) {
        return;
      }
      const nav = document.querySelector('.NavDrawer');
      if (!nav || !nav.classList.contains('v-navigation-drawer--temporary')) {
        return;
      }
      if (nav.contains(e.target) || (e.target.closest && e.target.closest('.v-menu'))) {
        return;
      }
      setTimeout(() => {
        this.drawer = false;
      }, 0);
    },

    // An Upgrade button of any page ends here. The dialog reads and changes the subscription, which
    // the server allows only to who manages it; anyone else is told whom to ask.
    openSubscriptionDialog(feature) {
      if (!this.canManageSubscription) {
        EventBus.$emit('i-snackbar', {
          color: 'info',
          text: this.$t('contact_admin_to_upgrade'),
        });
        return;
      }
      this.subscriptionDialog_feature = feature;
      this.subscriptionDialog = true;
    },

    async onSubscriptionKeyUpdates() {
      EventBus.$emit('i-snackbar', {
        color: 'success',
        text: 'Subscription activated',
      });

      await this.loadUserInfo();
    },

    showNewProjectDialogue(projectType = '') {
      if (!this.user.can_create_project) {
        return;
      }
      this.newProjectDialog = true;
      this.newProjectType = projectType;
    },

    async togglePin(key) {
      if (this.unpinnedNavKeys.includes(key)) {
        this.unpinnedNavKeys = this.unpinnedNavKeys.filter((k) => k !== key);
      } else {
        this.unpinnedNavKeys = [...this.unpinnedNavKeys, key];
      }
      await this.saveUnpinnedNavKeys();
    },

    async saveUnpinnedNavKeys() {
      try {
        await axios({
          method: 'post',
          url: '/api/user/options',
          responseType: 'json',
          data: { key: 'nav.unpinnedItems', value: JSON.stringify(this.unpinnedNavKeys) },
        });
      } catch (err) {
        EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
      }
    },

    applyLanguage(lang) {
      if (typeof lang !== 'string' || lang === '') {
        localStorage.removeItem('lang');
        this.$i18n.locale = getSystemLang().flag;
        return;
      }

      const locale = getLangInfo(lang).flag;
      localStorage.setItem('lang', locale);
      this.$i18n.locale = locale;
    },

    async selectLanguage(lang) {
      const previousLang = localStorage.getItem('lang');
      this.applyLanguage(lang);

      if (this.user) {
        try {
          await axios({
            method: 'post',
            url: '/api/user/options',
            responseType: 'json',
            data: { key: 'lang', value: JSON.stringify(lang) },
          });
        } catch (err) {
          this.applyLanguage(previousLang);
          EventBus.$emit('i-snackbar', { color: 'error', text: getErrorMessage(err) });
          return;
        }
      }

      window.location.reload();
    },

    async onNewProjectDialogueClosed() {
      const query = { ...this.$route.query, new_project: undefined };
      await this.$router.replace({ query });
    },

    async onTaskLogDialogClosed() {
      await this.editQuery((query) => ({ ...query, t: undefined }));
    },

    // Replaces the query of the route with what `edit` makes of it. The edits wait for one
    // another, so each starts from the query the one before it left: the task dialog and the run
    // panel closed in a row (Escape twice) would otherwise both start from the same query, and
    // the second would bring back what the first had removed.
    editQuery(edit) {
      const previous = this.queryEdit || Promise.resolve();
      this.queryEdit = previous
        .catch(() => {})
        .then(() => this.$router.replace({ query: edit(this.$route.query) }));
      return this.queryEdit;
    },

    // Opens the run panel on the run the route names with `?w=`, closes it when it names none.
    // The panel keeps its run while it slides away.
    showWorkflowRunOfRoute() {
      const run = this.projectId ? workflowRunFromQuery(this.$route.query) : null;
      if (run != null) {
        this.workflowRun = run;
      }
      this.workflowRunPanel = run != null;
    },

    async onWorkflowRunPanelClosed() {
      await this.editQuery(queryWithoutWorkflowRun);
    },

    async loadData() {
      await this.loadUserInfo();

      // Activate session and start socket only after confirming user is authenticated
      socket.setSessionActive(true);
      if (!socket.isRunning()) {
        socket.start();
      }

      await this.loadProjects();

      // try to find project and switch to it if URL not pointing to any project
      if (
        this.$route.path === '/'
        || this.$route.path === '/project'
        || this.$route.path.startsWith('/project/')
      ) {
        await this.trySelectMostSuitableProject();
      }

      // display task dialog if query param t specified
      if (this.$route.query.t) {
        const taskId = parseInt(this.$route.query.t || '', 10);
        if (taskId) {
          EventBus.$emit('i-show-task', { taskId });
        }
      }

      // display workflow run panel if query param w specified
      this.showWorkflowRunOfRoute();

      if ((this.projects || []).length > 0 && this.$route.query.new_project != null) {
        EventBus.$emit('i-new-project', { projectType: this.$route.query.new_project });
      }

      this.offerWhatsNew();
    },

    // Whether a dialog or a panel of the application is open: "What's new" never opens on its
    // own over another one.
    isAppDialogOpen() {
      return [
        this.newProjectDialog,
        this.userDialog,
        this.subscriptionDialog,
        this.systemInfoDialog,
        this.restoreProjectDialog,
        this.restoreProjectResultDialog,
        this.taskLogDialog,
        this.workflowRunPanel,
        this.whatsNewDialog,
      ].some(Boolean);
    },

    // Opens "What's new" on its own when the server runs a release the user has not seen. It
    // is called after the data is loaded and on every change of the route, and opens the
    // dialog once per page load at most: an offer that cannot be made now (a sign-in page, a
    // task opened by a link, another dialog) waits for the next page.
    offerWhatsNew() {
      if (this.whatsNewOffered || !this.user || !this.systemInfo) {
        return;
      }
      if (this.systemInfo.whats_new_mode === WHATS_NEW_MODES.off) {
        return;
      }
      const release = this.whatsNewPending;
      if (!release) {
        return;
      }
      if (!isNeutralRoute(this.$route) || this.isAppDialogOpen()) {
        return;
      }
      this.whatsNewOffered = true;
      this.openWhatsNew(release.version);
    },

    // Opens "What's new" by hand: from System Information or from the version in the user
    // menu. Without a version it shows the newest release.
    openWhatsNew(version) {
      if (this.whatsNewReleases.length === 0) {
        return;
      }
      this.whatsNewVersion = version || this.whatsNewReleases[0].version;
      this.whatsNewDialog = true;
    },

    async onWhatsNewToggle(open) {
      if (!open) {
        await this.markWhatsNewSeen();
      }
    },

    // Remembers on the server that the user has closed the dialog of the release they had not
    // seen, however it was opened and closed. Closing the dialog of a release already seen
    // writes nothing, and the stored release never goes down.
    //
    // The release counts as seen at once, whatever the server answers: during a rolling
    // upgrade of a cluster the request can reach a node of the old version, which refuses the
    // key. The user is not told (there is nothing they can do), and the dialog may open once
    // more after the page is loaded again.
    async markWhatsNewSeen() {
      const release = this.whatsNewPending;
      if (!release) {
        return;
      }
      this.whatsNewSeen = release.version;
      try {
        await axios({
          method: 'post',
          url: '/api/user/options',
          responseType: 'json',
          data: { key: SEEN_OPTION_KEY, value: JSON.stringify(release.version) },
        });
      } catch {
        // see above
      }
    },

    async trySelectMostSuitableProject() {
      if (this.projects.length === 0) {
        if (this.$route.path !== '/project/new') {
          await this.$router.push({ path: '/project/new' });
        }
        return;
      }

      let projectId;

      if (this.projectId) {
        projectId = this.projectId;
      }

      if (
        (projectId == null || !this.projects.some((p) => p.id === projectId))
        && localStorage.getItem('projectId')
      ) {
        projectId = parseInt(localStorage.getItem('projectId'), 10);
      }

      if (projectId == null || !this.projects.some((p) => p.id === projectId)) {
        projectId = this.projects[0].id;
      }

      if (projectId != null) {
        await this.selectProject(projectId);
      }
    },

    async selectProject(projectId, overriderQuery = {}) {
      this.userRole = (
        await axios({
          method: 'get',
          url: `/api/project/${projectId}/role`,
          responseType: 'json',
        })
      ).data;

      localStorage.setItem('projectId', projectId);
      if (this.projectId === projectId) {
        return;
      }

      // A run of the panel belongs to the project it was opened in: another project closes it.
      let query = queryWithoutWorkflowRun({});

      switch (this.$route.path) {
        case '/project/new':
          query.new_project = '';
          break;
        default:
          break;
      }

      query = {
        ...query,
        ...overriderQuery,
      };

      // Vue Router 3 merged the query string of `path` with `query`; Vue Router 4 drops it.
      await this.$router.push({
        path: `/project/${projectId}`,
        query: {
          ...parseQuery(window.location.search),
          ...query,
        },
      });
    },

    async loadProjects() {
      this.projects = (
        await axios({
          method: 'get',
          url: '/api/projects',
          responseType: 'json',
        })
      ).data;
    },

    async loadUserInfo() {
      const [user, systemInfo, optionsResponse] = await Promise.all([
        axios({
          method: 'get',
          url: '/api/user',
          responseType: 'json',
        }),
        axios({
          method: 'get',
          url: '/api/info',
          responseType: 'json',
        }),
        axios({
          method: 'get',
          url: '/api/user/options',
          responseType: 'json',
        }),
      ]);

      this.user = user.data;
      this.systemInfo = systemInfo.data;

      const options = optionsResponse.data || {};

      if (options['nav.unpinnedItems'] != null) {
        try {
          this.unpinnedNavKeys = JSON.parse(options['nav.unpinnedItems']);
        } catch {
          // do nothing
        }
      }

      this.whatsNewSeen = parseSeenRelease(options[SEEN_OPTION_KEY]);

      if (options.lang != null) {
        const currentLang = localStorage.getItem('lang');
        try {
          this.applyLanguage(JSON.parse(options.lang));
        } catch {
          this.applyLanguage(currentLang);
        }
      }
    },

    getProjectColor(projectData) {
      const i = this.projects.length - this.projects.findIndex((p) => p.id === projectData.id);
      return PROJECT_COLORS[i % PROJECT_COLORS.length];
    },

    getProjectInitials(projectData) {
      const parts = projectData.name.split(/\s/);
      if (parts.length >= 2) {
        return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
      }
      return parts[0].substr(0, 2).toUpperCase();
    },

    async restoreProject() {
      const f = document.createElement('input');
      f.setAttribute('type', 'file');
      f.addEventListener('change', (e) => {
        const file = e.target.files[0];
        if (file) {
          const reader = new FileReader();
          reader.onload = async (ev) => {
            const fileContent = ev.target.result;
            try {
              await axios.post('/api/projects/restore', fileContent).then(async (payload) => {
                this.$router.push({ path: `/project/${payload.data.id}/history` });
                this.state = 'success';
                await this.loadProjects();
              });
            } catch (err) {
              EventBus.$emit('i-snackbar', {
                color: 'error',
                text: getErrorMessage(err),
              });
            }
          };
          reader.readAsText(file);
        }
      });
      f.click();
    },

    async signOut() {
      this.snackbar = false;
      this.snackbarColor = '';
      this.snackbarText = '';

      try {
        await axios({
          method: 'post',
          url: '/api/auth/logout',
          responseType: 'json',
        });

        socket.setSessionActive(false);
        socket.stop();

        if (this.$route.path !== '/auth/login') {
          await this.$router.push({ path: '/auth/login' });
          this.state = 'success';
        }
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      }
    },

    // Whether a drawer link is active, as in Vuetify 2 on Vue Router 3 (`isIncludedRoute`): the
    // link is resolved through its redirects and is active while the current path starts with its
    // path. Vuetify 3 asks Vue Router 4, which matches route records only
    // (`/project/1/templates/5` would not be under `/project/1/templates`).
    isRouteActive(to) {
      let target = this.$router.resolve(to);
      for (let i = 0; i < 10; i += 1) {
        const record = target.matched[target.matched.length - 1];
        if (!record || !record.redirect) {
          break;
        }
        const { redirect } = record;
        target = this.$router.resolve(typeof redirect === 'function' ? redirect(target) : redirect);
      }
      const trailingSlash = /\/?$/;
      const current = this.$route.path.replace(trailingSlash, '/');
      return current.indexOf(target.path.replace(trailingSlash, '/')) === 0;
    },

    refreshPage() {
      const { location } = document;
      document.location = location;
    },
  },
};
</script>
