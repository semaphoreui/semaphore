<template xmlns:v-slot="http://www.w3.org/1999/XSL/Transform">
  <HelpPage help-doc="project-settings" data-testid="settings-page" v-slot="{ docs }">
    <YesNoDialog
      v-model="deleteProjectDialog"
      :title="$t('deleteProject')"
      :text="$t('askDeleteProj')"
      @yes="deleteProject()"
      test-id="settingsDeleteProjectDialog"
    />

    <v-toolbar flat >
      <v-app-bar-nav-icon
        @click="showDrawer()"
        data-testid="settings-drawerToggle"
      ></v-app-bar-nav-icon>
      <v-toolbar-title data-testid="settings-title">{{ $t('dashboard') }}</v-toolbar-title>
      <v-spacer></v-spacer>
      <HelpButton
        v-if="docs.available"
        page
        class="mr-2"
        :open="docs.open"
        data-testid="settings-docs"
        @click="docs.toggle()"
      />
    </v-toolbar>

    <DashboardMenu
      :project-id="projectId"
      :project-type="projectType"
      :can-update-project="true"
      :can-read="true"
    />

    <div
      style="margin: auto; max-width: 600px; padding: 0 16px;"
      class="CenterToScreen"
    >
      <h2 class="mt-8 mb-1" data-testid="settings-generalTitle">{{ $t('general_settings') }}</h2>

      <v-divider class="mb-8" />

      <div class="project-settings-form">
        <div>
          <ProjectForm
            :item-id="projectId"
            ref="form"
            @error="onError"
            @save="onSave"
            :features="(systemInfo || {}).features"
          />
        </div>

        <div class="d-flex justify-space-between mt-4">
          <!-- `on-surface`: a palette colour (not a theme one) kept the text colour of the theme in
               Vuetify 2; Vuetify 4 writes white text on `bg-blue-grey`. Not while disabled: then
               the button is grey with the disabled text colour. -->
          <v-btn
            color="blue-grey"
            :class="{ 'on-surface': !testNotificationProgress }"
            @click="sendTestNotification()"
            width="170"
            :disabled="testNotificationProgress"
            data-testid="settings-testAlerts"
          >Test Alerts</v-btn>
          <v-btn
            color="primary"
            @click="saveProject()"
            data-testid="settings-save"
          >{{ $t('save') }}</v-btn>
        </div>

        <v-progress-linear
          v-if="testNotificationProgress"
          color="blue-grey-darken-1"
          indeterminate
          bg-opacity="0.3"
          class="rounded"
          width="170"
          height="36"
          style="margin-top: -36px; width: 170px;"
          data-testid="settings-testAlertsProgress"
        ></v-progress-linear>
      </div>

      <h2
        class="mt-8 mb-1"
        data-testid="settings-dangerZoneTitle"
      >{{ $t('danger_zone_settings') }}</h2>

      <v-divider class="mb-8" />

      <div class="project-backup project-settings-button" v-if="projectType === ''">
        <v-row class="align-center">
          <v-col cols="auto">

            <v-btn
              color="primary"
              @click="backupProject"
              :disabled="backupProgress"
              min-width="170"
              data-testid="settings-exportProject"
            >{{ $t('backup') }}
            </v-btn>

            <v-progress-linear
              v-if="backupProgress"
              color="primary"
              indeterminate
              bg-opacity="0.3"
              class="rounded"
              height="36"
              style="margin-top: -36px"
              data-testid="settings-exportProjectProgress"
            ></v-progress-linear>

          </v-col>
          <v-col>
            <div style="font-size: 14px;" data-testid="settings-exportProjectText">
              {{ $t('downloadTheProjectBackupFile') }}
            </div>
          </v-col>
        </v-row>
      </div>

      <div class="project-backup project-settings-button" v-if="projectType === ''">
        <v-row class="align-center">
          <v-col cols="auto">

            <v-btn
              color="blue-grey"
              :class="{ 'on-surface': !clearCacheProgress }"
              @click="clearCache"
              :disabled="clearCacheProgress"
              min-width="170"
              data-testid="settings-clearCache"
            >{{ $t('clear_cache') }}</v-btn>

            <v-progress-linear
              v-if="clearCacheProgress"
              color="blue-grey-darken-1"
              indeterminate
              bg-opacity="0.3"
              class="rounded"
              height="36"
              style="margin-top: -36px"
              data-testid="settings-clearCacheProgress"
            ></v-progress-linear>

          </v-col>
          <v-col>
            <div style="font-size: 14px" data-testid="settings-clearCacheText">
              {{ $t('clear_cache_message') }}
            </div>
          </v-col>
        </v-row>
      </div>

      <div class="project-delete-form project-settings-button">
        <v-row class="align-center">
          <v-col cols="auto">
            <v-btn
              color="error"
              min-width="170"
              @click="deleteProjectDialog = true"
              data-testid="settings-deleteProject"
            >{{ $t('deleteProject2') }}
            </v-btn>
          </v-col>
          <v-col>
            <div
              class="text-error"
              style="font-size: 14px"
              data-testid="settings-deleteProjectText"
            >
              {{ $t('onceYouDeleteAProjectThereIsNoGoingBackPleaseBeCer') }}
            </div>
          </v-col>
        </v-row>
      </div>
    </div>
  </HelpPage>
</template>
<style lang="scss">
@use 'sass:map';
@use '@/scss/variables' as settings;

  .project-settings-form {
    //max-width: 600px;
    margin: 30px 0;
  }

  .project-settings-button {
    //max-width: 400px;
    margin: 30px 0;

    @media #{map.get(settings.$display-breakpoints, 'sm-and-down')} {
      padding: 0 6px;
    }

    // The row of Vuetify 2 (`.row`: margin -12px, columns padded 12px): 12 px above and under the
    // button inside the row, the negative margins collapsing with the 30 px of the block. The row
    // of Vuetify 4 spaces its columns with `gap` and has neither.
    > .v-row {
      margin-top: -12px;
      margin-bottom: -12px;
      padding: 12px 0;
    }
  }
</style>
<script>
import EventBus from '@/event-bus';
import ProjectForm from '@/components/ProjectForm.vue';
import { getErrorMessage } from '@/lib/error';
import axios from 'axios';
import YesNoDialog from '@/components/YesNoDialog.vue';
import delay from '@/lib/delay';
import DashboardMenu from '@/components/DashboardMenu.vue';
import HelpButton from '@/components/HelpButton.vue';
import HelpPage from '@/components/HelpPage.vue';

export default {
  components: {
    DashboardMenu, HelpButton, HelpPage, YesNoDialog, ProjectForm,
  },
  props: {
    projectId: Number,
    projectType: String,
    systemInfo: Object,
  },

  data() {
    return {
      deleteProjectDialog: null,
      backupProgress: false,
      clearCacheProgress: false,
      testNotificationProgress: false,
    };
  },

  methods: {
    async sendTestNotification() {
      this.testNotificationProgress = true;
      try {
        await axios({
          method: 'post',
          url: `/api/project/${this.projectId}/notifications/test`,
          responseType: 'json',
        });
        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: 'Test notification sent.',
        });
      } catch (err) {
        let msg;
        if (err.response.status === 409) {
          msg = 'Please allow alerts for the project and save it.';
        } else {
          msg = getErrorMessage(err);
        }

        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: msg,
        });
      } finally {
        this.testNotificationProgress = false;
      }
    },

    showDrawer() {
      EventBus.$emit('i-show-drawer');
    },

    onError(e) {
      EventBus.$emit('i-snackbar', {
        color: 'error',
        text: e.message,
      });
    },

    onSave(e) {
      EventBus.$emit('i-project', {
        action: 'edit',
        item: e.item,
      });
    },

    async saveProject() {
      await this.$refs.form.save();
    },

    async clearCache() {
      this.clearCacheProgress = true;
      await delay(1000);

      try {
        await axios({
          method: 'delete',
          url: `/api/project/${this.projectId}/cache`,
          transformResponse: (res) => res, // Necessary to not parse json
          responseType: 'json',
        });

        await delay(1000);

        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: 'Project cache cleaned.',
        });
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      } finally {
        this.clearCacheProgress = false;
      }
    },

    async backupProject() {
      this.backupProgress = true;
      await delay(1000);

      try {
        const backup = await axios({
          method: 'get',
          url: `/api/project/${this.projectId}/backup`,
          transformResponse: (res) => res, // Necessary to not parse json
          responseType: 'json',
        });

        const a = document.createElement('a');
        const blob = new Blob([backup.data], { type: 'application/json' });
        a.download = `backup_${this.projectId}_${Date.now()}.json`;
        a.href = URL.createObjectURL(blob);
        a.click();

        await delay(1000);

        EventBus.$emit('i-snackbar', {
          color: 'success',
          text: 'Project exported.',
        });
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      } finally {
        this.backupProgress = false;
      }
    },

    async deleteProject() {
      try {
        await axios({
          method: 'delete',
          url: `/api/project/${this.projectId}`,
          responseType: 'json',
        });
        EventBus.$emit('i-project', {
          action: 'delete',
          item: {
            id: this.projectId,
          },
        });
      } catch (err) {
        EventBus.$emit('i-snackbar', {
          color: 'error',
          text: getErrorMessage(err),
        });
      }
    },
  },
};
</script>
