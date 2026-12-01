<template>
  <v-dialog
    v-model="dialog"
    max-width="640"
    scrollable
    aria-labelledby="whatsNewDialogTitle"
    @after-enter="focusTitle"
  >
    <v-card
      class="WhatsNewDialog"
      data-testid="whatsNewDialog"
      :data-state="state"
      :data-release="shownVersion"
    >
      <v-card-title class="WhatsNewDialog__head text-headline-medium font-weight-medium">
        <span
          id="whatsNewDialogTitle"
          ref="title"
          tabindex="-1"
          class="WhatsNewDialog__title"
          data-testid="whatsNew-title"
        >{{ $t('whatsNewTitle', { version: shownVersion }) }}</span>
        <v-btn
          class="WhatsNewDialog__close"
          icon
          variant="text"
          :aria-label="$t('close')"
          @click="dialog = false"
          data-testid="whatsNew-close"
        >
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-card-title>

      <v-card-text
        v-if="state === 'loading'"
        class="text-center py-8"
        data-testid="whatsNew-loading"
      >
        <v-progress-circular indeterminate color="primary" bg-color="transparent" />
      </v-card-text>

      <v-card-text v-else-if="state === 'error'" class="py-4">
        <v-alert type="error" density="compact" variant="outlined" data-testid="whatsNew-error">
          {{ $t('whatsNewLoadError') }}
        </v-alert>
      </v-card-text>

      <v-card-text v-else class="pt-2 pb-4" data-testid="whatsNew-content">
        <!-- Titles and texts are plain text put on the page by interpolation: never v-html. -->
        <ul class="WhatsNewDialog__items">
          <li
            v-for="item in items"
            :key="item.id"
            class="WhatsNewItem"
            :data-testid="`whatsNew-item-${item.id}`"
            :data-edition="item.edition || 'community'"
            :data-action="item.action"
          >
            <v-icon v-if="item.icon" class="WhatsNewItem__icon" aria-hidden="true">
              {{ item.icon }}
            </v-icon>

            <div class="WhatsNewItem__body">
              <div class="WhatsNewItem__head">
                <span
                  class="WhatsNewItem__title text-title-medium font-weight-medium"
                  :data-testid="`whatsNew-itemTitle-${item.id}`"
                >{{ item.title }}</span>
                <v-chip
                  v-if="item.edition"
                  class="WhatsNewItem__badge text-white"
                  :color="ACCENT"
                  variant="flat"
                  size="x-small"
                  label
                  :data-testid="`whatsNew-badge-${item.id}`"
                >{{ EDITION_TITLES[item.edition] }}</v-chip>
              </div>

              <div
                class="WhatsNewItem__text text-body-medium"
                :data-testid="`whatsNew-itemText-${item.id}`"
              >{{ item.text }}</div>

              <div v-if="item.docs || item.action !== ACTIONS.none" class="WhatsNewItem__actions">
                <a
                  v-if="item.docs"
                  class="WhatsNewItem__link"
                  :href="item.docs"
                  target="_blank"
                  rel="noopener noreferrer"
                  :aria-label="externalLabel('whatsNewLearnMore', item)"
                  :data-testid="`whatsNew-learnMore-${item.id}`"
                >
                  {{ $t('whatsNewLearnMore') }}
                  <v-icon size="x-small" class="ml-1" aria-hidden="true">mdi-open-in-new</v-icon>
                </a>

                <v-btn
                  v-if="item.action === ACTIONS.dialog"
                  class="WhatsNewItem__upgrade text-white"
                  variant="flat"
                  size="small"
                  :color="ACCENT"
                  @click="upgrade(item)"
                  :data-testid="`whatsNew-upgrade-${item.id}`"
                >{{ $t('whatsNewUpgrade', { edition: EDITION_TITLES[item.edition] }) }}</v-btn>

                <span
                  v-else-if="item.action === ACTIONS.contact"
                  class="WhatsNewItem__contact text-body-small"
                  :data-testid="`whatsNew-contactAdmin-${item.id}`"
                >{{
                  $t(item.edition === 'enterprise'
                    ? 'contact_admin_to_upgrade_enterprise'
                    : 'contact_admin_to_upgrade')
                }}</span>
              </div>
            </div>
          </li>
        </ul>
      </v-card-text>

      <!-- No button to confirm: the cross, Esc and a click outside close the dialog. -->
      <v-card-actions v-if="versions.length > 1" class="px-6 pb-4">
        <v-select
          :model-value="shownVersion"
          @update:model-value="showRelease"
          :items="versions"
          :label="$t('whatsNewRelease')"
          class="WhatsNewDialog__release"
          variant="outlined"
          density="compact"
          hide-details
          data-testid="whatsNew-releaseSelect"
        />
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<style lang="scss">
// A long title (a translation, a narrow phone) wraps instead of pushing the close button out
// of the card: the title of a Vuetify card does not wrap on its own.
.WhatsNewDialog__head {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  white-space: normal;
}

.WhatsNewDialog__title {
  flex: 1 1 auto;
  min-width: 0;
  padding-top: 4px;
  outline: none;
  overflow-wrap: anywhere;
  // "Semaphore" is not split in two.
  hyphens: none;
}

// App.vue keeps everything in the title of a dialog on one line; this selector outweighs it.
.v-dialog > .v-overlay__content > .v-card.WhatsNewDialog > .v-card-title .WhatsNewDialog__title {
  white-space: normal;
}

.WhatsNewDialog__close {
  flex: none;
}

.WhatsNewDialog__items {
  list-style: none;
  margin: 0;
  padding: 0;
}

.WhatsNewDialog__release {
  max-width: 150px;
}

.WhatsNewItem {
  display: flex;
  gap: 16px;
  padding: 12px 0;

  & + & {
    border-top: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  }
}

.WhatsNewItem__icon {
  flex: none;
  margin-top: 2px;
  opacity: 0.7;
}

.WhatsNewItem__body {
  min-width: 0;
  flex: 1;
}

.WhatsNewItem__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
}

.WhatsNewItem__title {
  overflow-wrap: anywhere;
}

.WhatsNewItem__badge {
  flex: none;
}

.WhatsNewItem__text {
  margin-top: 4px;
  overflow-wrap: anywhere;
}

.WhatsNewItem__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 16px;
  margin-top: 8px;
  min-height: 28px;
}

.WhatsNewItem__link {
  display: inline-flex;
  align-items: center;
}

.WhatsNewItem__contact {
  font-weight: bold;
}

// On a phone the icons give way to the text.
@media (max-width: 420px) {
  .WhatsNewItem__icon {
    display: none;
  }
}
</style>

<script>
import EventBus from '@/event-bus';
import { loadRelease } from '@/whats-new';
import {
  EDITION_TITLES, UPGRADE_ACTIONS, upgradeAction, visibleItems,
} from '@/lib/whatsNew';

// The colour every Pro and Enterprise marker of the interface uses.
const ACCENT = 'hsl(348deg, 86%, 61%)';

/**
 * The "What's new" dialog: the features of a release, with the edition of the paid ones and a
 * way to upgrade next to those the license does not include.
 *
 * The dialog only shows. Whether it opens on its own, and remembering that the user has closed
 * it, is the job of App.vue; every way of closing it (the cross, Esc, a click outside) ends in
 * `update:modelValue` with false.
 */
export default {
  props: {
    modelValue: Boolean,
    // The releases the user can look through, newest first (shownReleases of lib/whatsNew).
    releases: { type: Array, default: () => [] },
    // The release to show when the dialog opens; the newest one when not given.
    version: { type: String, default: '' },
    // The edition the license unlocks: `plan_tier` of GET /api/info.
    tier: { type: String, default: '' },
    // `whats_new_mode` of GET /api/info.
    mode: { type: String, default: 'all' },
    // Whether the user manages the license of the instance and so can act on an offer.
    canUpgrade: Boolean,
    // Loads the texts of a release in a language; replaced in tests.
    load: { type: Function, default: loadRelease },
  },

  emits: ['update:modelValue'],

  data() {
    return {
      dialog: false,
      shownVersion: '',
      loaded: null,
      loading: false,
      error: false,
      ACCENT,
      EDITION_TITLES,
      ACTIONS: UPGRADE_ACTIONS,
    };
  },

  computed: {
    versions() {
      return this.releases.map((release) => release.version);
    },

    state() {
      if (this.loading) return 'loading';
      if (this.error) return 'error';
      return this.loaded ? 'ready' : 'loading';
    },

    items() {
      if (!this.loaded) {
        return [];
      }
      return visibleItems(this.loaded, this.tier, this.mode).map((item) => ({
        ...item,
        action: upgradeAction({
          edition: item.edition,
          tier: this.tier,
          canUpgrade: this.canUpgrade,
        }),
      }));
    },
  },

  watch: {
    dialog(val) {
      this.$emit('update:modelValue', val);
    },

    modelValue(val) {
      if (val) {
        this.open();
      } else {
        this.dialog = false;
      }
    },

    '$i18n.locale': function onLocale() {
      if (this.dialog) {
        this.loadTexts();
      }
    },
  },

  created() {
    if (this.modelValue) {
      this.open();
    }
  },

  methods: {
    open() {
      this.dialog = true;
      this.showRelease(this.versions.includes(this.version) ? this.version : this.versions[0]);
    },

    // Shows a release: the one the dialog opens on, or one picked in the selector.
    showRelease(version) {
      this.shownVersion = version || '';
      this.loadTexts();
    },

    async loadTexts() {
      const version = this.shownVersion;
      if (!version) {
        this.loaded = null;
        return;
      }
      const locale = this.$i18n.locale;
      this.loading = true;
      this.error = false;
      try {
        const loaded = await this.load(version, locale);
        // A release or a language picked while this one was loading wins.
        if (version !== this.shownVersion || locale !== this.$i18n.locale) {
          return;
        }
        this.loaded = loaded;
      } catch {
        if (version !== this.shownVersion || locale !== this.$i18n.locale) {
          return;
        }
        this.loaded = null;
        this.error = true;
      } finally {
        if (version === this.shownVersion && locale === this.$i18n.locale) {
          this.loading = false;
        }
      }
    },

    // What a screen reader says for the link that leaves the application: the visible label
    // alone ("Learn more") names neither the feature nor the new tab.
    externalLabel(key, item) {
      return `${this.$t(key)}: ${item.title} (${this.$t('whatsNewOpensInNewTab')})`;
    },

    // The subscription dialog opens over this one, which stays open underneath.
    upgrade(item) {
      EventBus.$emit('i-subscription', { feature: item.feature });
    },

    // A screen reader starts with the title, not with the close button.
    focusTitle() {
      const title = this.$refs.title;
      if (title && typeof title.focus === 'function') {
        title.focus({ preventScroll: true });
      }
    },
  },
};
</script>
