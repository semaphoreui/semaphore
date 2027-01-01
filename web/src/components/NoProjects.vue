<template>
  <div data-testid="noProjects-page">
    <PageHeader test-id="noProjects" :title="$t('noProjectsTitle')" />

    <v-divider/>

    <div
      class="text-center"
      style="margin: auto; max-width: 600px; padding: 64px 16px;"
      data-testid="noProjects-empty"
    >
      <v-icon size="64" color="grey" data-testid="noProjects-icon">mdi-folder-outline</v-icon>
      <div
        class="text-headline-small mt-4"
        data-testid="noProjects-heading"
      >{{ $t('noProjectsTitle') }}</div>
      <div class="mt-2" data-testid="noProjects-text">{{ $t('noProjectsText') }}</div>
      <i18n-t
        v-if="user"
        data-testid="noProjects-signedInAs"
        :keypath="user.email ? 'signedInAs' : 'signedInAsNoEmail'"
        tag="div"
        class="mt-6 text-grey"
      >
        <template #username><b>{{ user.username }}</b></template>
        <template #email>{{ user.email }}</template>
      </i18n-t>
    </div>
  </div>
</template>
<script>
import PageHeader from '@/design-system/components/PageHeader.vue';

export default {
  components: { PageHeader },

  props: {
    user: Object,
  },
};
</script>
