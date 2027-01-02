<template>
  <NoProjects v-if="user && !user.can_create_project" :user="user"/>
  <div v-else data-testid="restoreProject-page">
    <PageHeader test-id="restoreProject" :title="$t('restoreProject')" />

    <v-divider />

    <div
      style="margin: auto; max-width: 600px; padding: 0 16px;"
      class="CenterToScreen"
    >
        <div class="project-settings-form">
        <div style="height: 300px;">
            <RestoreProjectForm item-id="new" ref="editForm" @save="onSave" />
        </div>

        <div class="text-right">
            <v-btn
              color="primary"
              @click="restoreProject()"
              data-testid="restoreProject-restore"
            >{{ $t('restore') }}</v-btn>
        </div>
        </div>
    </div>

  </div>
</template>
<style lang="scss">

</style>
<script>
import EventBus from '@/event-bus';
import RestoreProjectForm from '@/components/RestoreProjectForm.vue';
import NoProjects from '@/components/NoProjects.vue';
import PageHeader from '@/design-system/components/PageHeader.vue';

export default {
  components: { RestoreProjectForm, NoProjects, PageHeader },
  props: {
    user: Object,
  },
  data() {
    return {
    };
  },

  methods: {
    onSave(e) {
      EventBus.$emit('i-project', {
        action: 'restore',
        item: e.item,
      });
    },

    async restoreProject() {
      await this.$refs.editForm.save();
    },
  },
};
</script>
