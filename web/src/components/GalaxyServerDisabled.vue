<template>
  <!-- What the Galaxy server page shows while the server is turned off in the configuration. -->
  <div data-testid="galaxyServer-disabled">
    <v-alert
      type="info"
      variant="tonal"
      class="PageAlert"
      data-testid="galaxyServer-disabledAlert"
    >{{ $t('galaxyServerDisabled') }}</v-alert>

    <div style="margin: auto; max-width: 680px; padding: 40px 16px;">
      <div class="text-headline-small">{{ $t('galaxyTurnOn') }}</div>
      <div class="mt-2">{{ $t('galaxy_server_pro_text') }}</div>

      <ol class="GalaxyServerDisabled__steps mt-8">
        <li>
          <div class="GalaxyServerDisabled__step">{{ $t('galaxyTurnOnSetting') }}</div>

          <v-tabs
            v-model="tab"
            color="primary"
            density="compact"
            :show-arrows="false"
            class="mt-2"
            data-testid="galaxyServer-tabs"
          >
            <v-tab
              v-for="s in snippets"
              :key="s.id"
              :value="s.id"
              :data-testid="`galaxyServer-tab-${s.id}`"
            >{{ s.title }}</v-tab>
          </v-tabs>
          <v-divider />

          <div class="GalaxyServerDisabled__code">
            <pre data-testid="galaxyServer-snippet">{{ snippet }}</pre>
            <CopyClipboardButton :text="snippet" test-id="galaxyServer-snippetCopy" />
          </div>
        </li>
        <li>
          <div class="GalaxyServerDisabled__step">{{ $t('galaxyTurnOnRestart') }}</div>
        </li>
        <li>
          <div class="GalaxyServerDisabled__step">
            {{ $t('galaxyTurnOnTemplate', { option: $t('useGalaxyServer') }) }}
          </div>
        </li>
      </ol>

      <v-btn
        class="ml-7"
        variant="text"
        color="primary"
        append-icon="mdi-open-in-new"
        href="https://semaphoreui.com/docs/admin-guide/galaxy-server#turn-on"
        target="_blank"
        rel="noopener"
        data-testid="galaxyServer-docs"
      >{{ $t('whatsNewLearnMore') }}</v-btn>
    </div>
  </div>
</template>
<style lang="scss">
.GalaxyServerDisabled__steps {
  list-style: none;
  padding: 0;
  counter-reset: step;

  > li {
    position: relative;
    padding: 0 0 28px 44px;
    counter-increment: step;

    &::before {
      content: counter(step);
      position: absolute;
      left: 0;
      width: 28px;
      line-height: 28px;
      border-radius: 50%;
      text-align: center;
      background: rgb(var(--v-theme-primary));
      color: rgb(var(--v-theme-on-primary));
    }
  }
}

.GalaxyServerDisabled__step {
  font-weight: bold;
  line-height: 28px;
}

.GalaxyServerDisabled__code {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  background: rgba(128, 128, 128, 0.12);
  border-radius: 0 0 6px 6px;

  > pre {
    flex: 1;
    min-width: 0;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    padding: 16px;
  }
}
</style>
<script>
import CopyClipboardButton from '@/design-system/components/CopyClipboardButton.vue';

export default {
  components: { CopyClipboardButton },

  data() {
    return { tab: 'env' };
  },

  computed: {
    snippets() {
      return [
        {
          id: 'env',
          title: this.$t('galaxyTurnOnEnv'),
          text: 'SEMAPHORE_GALAXY_ENABLED=true',
        },
        {
          id: 'config',
          title: this.$t('galaxyTurnOnConfig'),
          text: JSON.stringify({ galaxy: { enabled: true } }, null, 2),
        },
        {
          id: 'docker',
          title: 'Docker',
          text: `services:
  semaphore:
    environment:
      SEMAPHORE_GALAXY_ENABLED: "true"`,
        },
      ];
    },

    snippet() {
      return this.snippets.find((s) => s.id === this.tab).text;
    },
  },
};
</script>
