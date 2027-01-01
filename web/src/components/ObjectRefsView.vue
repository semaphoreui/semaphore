<template>
  <div class="object-refs-view">
    <v-alert
      type="warning"
      data-testid="objectRefs-warning"
    >
      {{ $t('theCantBeDeletedBecauseItUsedByTheResourcesBelow', {objectTitle: objectTitle}) }}
    </v-alert>
    <div
      v-for="s in sections"
      class="object-refs-view__section"
      :key="s.slug"
      :data-testid="`objectRefs-section-${s.slug}`"
    >
      <div
        class="object-refs-view__section-title"
        :data-testid="`objectRefs-sectionTitle-${s.slug}`"
      >
        <v-icon size="small" class="mr-2">mdi-{{ s.icon }}</v-icon>{{ s.title }}:
      </div>

      <div class="ml-6">
        <span
            v-for="t in (objectRefs[s.slug] || [])"
            class="object-refs-view__link-wrap"
            :key="t.id"
        >
          <router-link
            :to="s.to
              ? s.to(t)
              : `/project/${projectId}/${s.path || s.slug}/${s.pageless ? '' : t.id}`"
            class="object-refs-view__link"
            :data-testid="`objectRefs-link-${s.slug}`"
          >{{ t.name }}</router-link>
        </span>
      </div>
    </div>
  </div>
</template>
<style lang="scss">
.object-refs-view__section {
  margin-bottom: 10px;
}

.object-refs-view__link-wrap + .object-refs-view__link-wrap {
  &:before {
    content: ", ";
  }
}
</style>
<script>
export default {
  props: {
    objectRefs: Object,
    projectId: Number,
    objectTitle: String,
  },
  computed: {
    sections() {
      return [{
        slug: 'templates',
        title: 'Templates',
        icon: 'check-all',
      }, {
        slug: 'inventories',
        title: 'Inventories',
        icon: 'monitor-multiple',
      }, {
        slug: 'repositories',
        title: 'Repositories',
        icon: 'git',
      }, {
        slug: 'integrations',
        title: this.$t('integrationRuns'),
        icon: 'connection',
      }, {
        slug: 'integration_groups',
        path: 'integrations',
        pageless: true,
        title: this.$t('integrationGroups'),
        icon: 'folder-outline',
      }, {
        slug: 'endpoints',
        path: 'integrations/endpoints',
        pageless: true,
        title: this.$t('endpoints'),
        icon: 'webhook',
      }, {
        slug: 'access_keys',
        pageless: true,
        path: 'keys',
        title: 'Access Keys',
        icon: 'key-change',
      }, {
        slug: 'schedules',
        title: 'Schedules',
        icon: 'clock-outline',
      }, {
        slug: 'host_configs',
        path: 'host_config',
        pageless: true,
        title: 'Host config',
        icon: 'server-network',
      }, {
        slug: 'inventory_sources',
        path: 'inventory',
        pageless: true,
        title: 'Inventory sources',
        icon: 'source-branch',
      }, {
        slug: 'environments',
        path: 'environment',
        pageless: true,
        title: this.$t('environment'),
        icon: 'code-braces',
      }, {
        slug: 'execution_environments',
        pageless: true,
        title: this.$t('executionEnvironments'),
        icon: 'package-variant-closed',
      }, {
        // The projects an execution environment is the default of, or whose templates use it.
        slug: 'projects',
        to: (project) => `/project/${project.id}/execution_environments`,
        title: this.$t('executionEnvironment_projects'),
        icon: 'folder-outline',
      }].filter((s) => (this.objectRefs[s.slug] || []).length > 0);
    },
  },
};
</script>
