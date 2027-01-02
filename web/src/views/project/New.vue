<template>
  <NoProjects v-if="user && !user.can_create_project" :user="user"/>
  <div v-else data-testid="newProject-page">
    <PageHeader test-id="newProject" :title="$t('newProject')" />

    <v-divider/>

    <div
      style="margin: auto; max-width: 600px; padding: 0 16px;"
      class="CenterToScreen"
    >
      <div class="project-settings-form">
        <div style="height: 300px;">
          <ProjectForm
            item-id="new"
            ref="editForm"
            @save="onSave"
            :system-info="systemInfo"
            hide-demo-switch
          />
        </div>

        <div class="text-right">
          <v-btn
            data-testid="newProject-currentDemoProject"
            color="success"
            class="mr-3"
            @click="createDemoProject()"
          >
            {{ $t('CreateDemoProject') }}
          </v-btn>

          <v-btn
            data-testid="newProject-create"
            color="primary"
            @click="createProject()"
          >
            {{ $t('create') }}
          </v-btn>
        </div>
      </div>
    </div>

  </div>
</template>
<style lang="scss">

</style>
<script>
import EventBus from '@/event-bus';
import ProjectForm from '@/components/ProjectForm.vue';
import NoProjects from '@/components/NoProjects.vue';
import PageHeader from '@/design-system/components/PageHeader.vue';

export default {
  components: { ProjectForm, NoProjects, PageHeader },
  data() {
    return {};
  },
  props: {
    systemInfo: Object,
    user: Object,
  },
  methods: {
    onSave(e) {
      EventBus.$emit('i-project', {
        action: 'new',
        item: e.item,
      });
    },

    async createProject() {
      await this.$refs.editForm.save();
    },

    async createDemoProject() {
      await this.$refs.editForm.save({
        demo: true,
      });
    },
  },
};
</script>
