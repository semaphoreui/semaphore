<template>
  <PageTabs class="pl-4" :tabs="tabs" data-testid="team-menu" />
</template>

<script>
import PageTabs from '@/design-system/components/PageTabs.vue';

export default {
  components: { PageTabs },

  props: {
    projectId: Number,
    systemInfo: Object,
  },

  computed: {
    tabs() {
      const path = `/project/${this.projectId}`;
      return [
        { to: `${path}/team`, title: 'Members', testId: 'team-members' },
        this.systemInfo.teams.invites_enabled && {
          to: `${path}/invites`, title: 'Invites', testId: 'team-invites',
        },
        { to: `${path}/roles`, title: 'Roles', testId: 'team-roles' },
      ].filter(Boolean);
    },
  },

};
</script>
