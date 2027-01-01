<template>
  <div v-if="integration != null" data-testid="integration-header">
    <PageHeader test-id="integration" title-class="breadcrumbs">
      <template v-slot:title>
        <router-link
          class="breadcrumbs__item breadcrumbs__item--link"
          :to="`/project/${projectId}/integrations/`"
          data-testid="integration-backToList"
        >
          {{ $t('integrations') }}
        </router-link>
        <template v-if="group != null">
          <v-icon>mdi-chevron-right</v-icon>
          <router-link
            class="breadcrumbs__item breadcrumbs__item--link"
            :to="`/project/${projectId}/integrations/`"
          >
            {{ group.name }}
          </router-link>
        </template>
        <v-icon>mdi-chevron-right</v-icon>
        <span
          class="breadcrumbs__item"
          data-testid="integration-name"
        >{{ integration.name }}</span>
      </template>
    </PageHeader>
  </div>
</template>
<script>
import PageHeader from '@/design-system/components/PageHeader.vue';

export default {
  components: { PageHeader },

  props: {
    integration: Object,
    /** The integration's group; null while it loads. */
    group: Object,
    projectId: Number,
  },
};
</script>
