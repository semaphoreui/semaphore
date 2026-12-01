<template>
  <v-dialog
    ref="overlay"
    v-model="dialog"
    max-width="720"
    scrollable
    aria-labelledby="whatsNewDialogTitle"
    @after-enter="focusTitle"
  >
    <v-card
      class="WhatsNewDialog"
      data-testid="whatsNewDialog"
      :data-state="state"
      :data-release="shownVersion"
      :data-count="items.length"
      :data-index="index"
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

      <!-- One feature at a time. Titles and texts are plain text put on the page by
           interpolation: never v-html. -->
      <v-card-text v-else class="pa-0" data-testid="whatsNew-content" style="overflow: hidden;">
        <!-- The slides are a Swiper: it drags them with a finger, with the mouse and with a
             sideways swipe of a trackpad over them (the Mousewheel module; `forceToAxis` leaves
             up and down to the scrolling of the dialog). In the free mode the slides move with
             the fingers on the trackpad, and `sticky` brings the nearest slide into place when
             they are let go. The dots, the keys and the click on the screenshot are ours and
             only tell it which slide to show. -->
        <swiper
          class="WhatsNewDialog__slides"
          :modules="SWIPER_MODULES"
          :initial-slide="index"
          :speed="speed"
          :grab-cursor="items.length > 1"
          :free-mode="FREE_MODE"
          :mousewheel="{ forceToAxis: true }"
          @swiper="onSwiper"
          @slide-change="onSlideChange"
          @before-destroy="onSwiperDestroy"
        >
          <swiper-slide v-for="(item, i) in items" :key="item.id">
            <!-- A slide beside the one shown is on the page but out of sight: `inert` keeps the
                 keyboard and a screen reader out of it. -->
            <section
              class="WhatsNewSlide"
              :inert="i !== index || null"
              role="group"
              aria-roledescription="slide"
              :aria-label="position(i)"
              :data-testid="`whatsNew-item-${item.id}`"
              :data-edition="item.edition || 'community'"
              :data-action="item.action"
            >
              <!-- The text beside it says what the picture shows: it has no text of its own.
                   A click on it turns to the next slide: a shortcut for the mouse, beside the
                   dots and the keys, so it is not a control of its own for the keyboard. -->
              <div
                class="WhatsNewSlide__shot"
                :class="{ 'WhatsNewSlide__shot--next': i < items.length - 1 }"
                @click="go(i + 1)"
              >
                <img
                  v-if="item.image"
                  :src="item.image"
                  alt=""
                  width="1440"
                  height="810"
                  draggable="false"
                  :data-testid="`whatsNew-image-${item.id}`"
                >
              </div>

              <div class="WhatsNewSlide__body">
                <div class="WhatsNewSlide__head">
                  <h3
                    class="WhatsNewSlide__title text-title-large font-weight-medium"
                    :data-testid="`whatsNew-itemTitle-${item.id}`"
                  >{{ item.title }}</h3>
                  <v-chip
                    v-if="item.edition"
                    class="WhatsNewSlide__badge text-white"
                    :color="ACCENT"
                    variant="flat"
                    size="x-small"
                    label
                    :data-testid="`whatsNew-badge-${item.id}`"
                  >{{ EDITION_TITLES[item.edition] }}</v-chip>
                </div>

                <div
                  class="WhatsNewSlide__text text-body-medium"
                  :data-testid="`whatsNew-itemText-${item.id}`"
                >{{ item.text }}</div>

                <div class="WhatsNewSlide__actions">
                  <a
                    v-if="item.docs"
                    class="WhatsNewSlide__link"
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
                    class="WhatsNewSlide__upgrade text-white"
                    variant="flat"
                    size="small"
                    :color="ACCENT"
                    @click="upgrade(item)"
                    :data-testid="`whatsNew-upgrade-${item.id}`"
                  >{{ $t('whatsNewUpgrade', { edition: EDITION_TITLES[item.edition] }) }}</v-btn>

                  <span
                    v-else-if="item.action === ACTIONS.contact"
                    class="WhatsNewSlide__contact text-body-small"
                    :data-testid="`whatsNew-contactAdmin-${item.id}`"
                  >{{
                    $t(item.edition === 'enterprise'
                      ? 'contact_admin_to_upgrade_enterprise'
                      : 'contact_admin_to_upgrade')
                  }}</span>
                </div>
              </div>
            </section>
          </swiper-slide>
        </swiper>
      </v-card-text>

      <!-- No button to confirm: the cross, Esc and a click outside close the dialog. -->
      <v-card-actions
        v-if="versions.length > 1 || items.length > 1"
        class="WhatsNewDialog__foot px-4 pb-3"
      >
        <v-select
          v-if="versions.length > 1"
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

        <!-- Dots only, one per feature: the owner took the arrows away (2026-12-01). -->
        <nav v-if="items.length > 1" class="WhatsNewDialog__nav" data-testid="whatsNew-nav">
          <button
            v-for="(item, i) in items"
            :key="item.id"
            type="button"
            class="WhatsNewDialog__dot"
            :class="{ 'WhatsNewDialog__dot--active': i === index }"
            :aria-label="`${position(i)}: ${item.title}`"
            :aria-current="i === index ? 'true' : undefined"
            @click="go(i)"
            :data-testid="`whatsNew-dot-${item.id}`"
          ></button>
        </nav>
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
  padding-top: 16px;
}

.WhatsNewDialog__title {
  flex: 1 1 auto;
  min-width: 0;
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
  margin-right: -10px;
}

.WhatsNewDialog__release {
  max-width: 150px;
}

.WhatsNewDialog__foot {
  position: relative;
  min-height: 52px;
}

// The dots stay in the middle of the dialog, with or without the release selector beside them.
.WhatsNewDialog__nav {
  display: flex;
  align-items: center;
  gap: 4px;
  margin: 0 auto;
}

.WhatsNewDialog__release + .WhatsNewDialog__nav {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
}

// A dot is 8 px wide to the eye and 24 px to the finger.
.WhatsNewDialog__dot {
  width: 24px;
  height: 24px;
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;

  &::before {
    content: '';
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: rgba(var(--v-theme-on-surface), 0.26);
    transition: background-color 0.2s, transform 0.2s;
  }

  &:hover::before {
    background: rgba(var(--v-theme-on-surface), 0.5);
  }

  &:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: -2px;
    border-radius: 50%;
  }
}

.WhatsNewDialog__dot--active::before,
.WhatsNewDialog__dot--active:hover::before {
  background: rgb(var(--v-theme-primary));
  transform: scale(1.25);
}

// The picture of a feature: a 16:9 screenshot of the light theme, in a frame of its own in
// both themes. Its place is kept before the file arrives, so the slide does not jump.
//
// In a low window the picture gives way, so that the text under it is not scrolled out of
// sight: 340 px is what the title, the text and the dots of the dialog take.
.WhatsNewSlide__shot {
  // The width is given, so the limit of the height does not narrow the frame: the picture is
  // then centred in it.
  width: 100%;
  aspect-ratio: 16 / 9;
  max-height: max(120px, calc(100vh - 340px));
  background: #eceff1;
  border-top: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-bottom: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  overflow: hidden;

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: contain;
    user-select: none;
  }
}

// The picture of every slide but the last one leads to the next one.
.WhatsNewSlide__shot--next {
  cursor: pointer;
}

.WhatsNewSlide__body {
  padding: 16px 24px 8px;
}

.WhatsNewSlide__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
}

.WhatsNewSlide__title {
  margin: 0;
  overflow-wrap: anywhere;
}

.WhatsNewSlide__badge {
  flex: none;
}

// Room for three lines, the longest text at the full width: every slide is as high as the next.
.WhatsNewSlide__text {
  margin-top: 6px;
  min-height: 4.5em;
  overflow-wrap: anywhere;
}

// Kept also when a feature has neither a link nor an offer, for the same reason.
.WhatsNewSlide__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 16px;
  margin-top: 8px;
  min-height: 32px;
  justify-content: center;
}

.WhatsNewSlide__link {
  display: inline-flex;
  align-items: center;
}

.WhatsNewSlide__contact {
  font-weight: bold;
}

@media (prefers-reduced-motion: reduce) {
  .WhatsNewDialog__slides .swiper-wrapper {
    transition-duration: 0s !important;
  }
}
</style>

<script>
import { Swiper, SwiperSlide } from 'swiper/vue';
import { FreeMode, Mousewheel } from 'swiper/modules';
import 'swiper/swiper.css';
import EventBus from '@/event-bus';
import { loadRelease } from '@/whats-new';
import {
  EDITION_TITLES, UPGRADE_ACTIONS, upgradeAction, visibleItems,
} from '@/lib/whatsNew';

// The colour every Pro and Enterprise marker of the interface uses.
const ACCENT = 'hsl(348deg, 86%, 61%)';

// What Swiper is built with. A trackpad swiped sideways is wheel events (Mousewheel), and only
// in the free mode does Swiper move the slides with them, under the fingers, instead of
// turning a slide at the first event.
const SWIPER_MODULES = Object.freeze([FreeMode, Mousewheel]);
// `sticky`: let go, the slides do not stop between two of them, the nearest one comes into
// place. `momentumRatio`: how far a flick of a finger or the mouse carries; Swiper's own is 1.
// Measured on the stand at a slide of 720 px: at 1 a flick of 300 px in 120 ms runs through two
// slides; at 0.5 it turns one, and only a harder one (500 px in 150 ms) turns two; at 0.2 every
// flick turns one.
const FREE_MODE = Object.freeze({ enabled: true, sticky: true, momentumRatio: 0.4 });
// How long a turn takes, in ms.
const SPEED = 300;

/**
 * The "What's new" dialog: the features of a release as slides, one feature at a time with its
 * screenshot, the edition of a paid feature and a way to upgrade when the license does not
 * include it. The slides are a Swiper (swiper/vue): they are dragged with a finger or the mouse
 * and swiped on a trackpad. The dots under them, the ← and → keys and a click on the screenshot
 * (to the next one) turn them too. They never turn on their own.
 *
 * The dialog only shows. Whether it opens on its own, and remembering that the user has closed
 * it, is the job of App.vue; every way of closing it (the cross, Esc, a click outside) ends in
 * `update:modelValue` with false.
 */
export default {
  components: { Swiper, SwiperSlide },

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
      // The slide shown: the position of a feature in `items`.
      index: 0,
      // No sliding for who asked the system for less motion.
      speed: typeof window !== 'undefined' && window.matchMedia
        && window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : SPEED,
      loaded: null,
      loading: false,
      error: false,
      ACCENT,
      SWIPER_MODULES,
      FREE_MODE,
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
      this.listenToKeys(val);
    },

    modelValue(val) {
      if (val) {
        this.open();
      } else {
        this.dialog = false;
      }
    },

    // The features can become fewer (another release, another mode): the slide stays in range.
    items(items) {
      if (this.index > items.length - 1) {
        this.index = Math.max(0, items.length - 1);
      }
    },

    // Whatever changed the slide (a dot, a key, a click, another release), Swiper shows it; the
    // picture of the next slide is fetched while this one is read.
    index(index) {
      if (this.swiper && this.swiper.activeIndex !== index) {
        this.swiper.slideTo(index);
      }
      this.preloadNext();
    },

    '$i18n.locale': function onLocale() {
      if (this.dialog) {
        this.loadTexts();
      }
    },
  },

  created() {
    // The Swiper of the slides while they are on the page. Not in `data`: Vue must not wrap it.
    this.swiper = null;
    if (this.modelValue) {
      this.open();
    }
  },

  beforeUnmount() {
    this.listenToKeys(false);
  },

  methods: {
    open() {
      this.dialog = true;
      this.showRelease(this.versions.includes(this.version) ? this.version : this.versions[0]);
    },

    // Shows a release: the one the dialog opens on, or one picked in the selector.
    showRelease(version) {
      this.shownVersion = version || '';
      this.index = 0;
      // At once, not by sliding: the dialog opens, or shows another release, on its first slide.
      if (this.swiper) {
        this.swiper.slideTo(0, 0);
      }
      this.loadTexts();
    },

    go(index) {
      if (index >= 0 && index < this.items.length) {
        this.index = index;
      }
    },

    onSwiper(swiper) {
      this.swiper = swiper;
    },

    // The slides leave the page while the texts of another language are loaded.
    onSwiperDestroy() {
      this.swiper = null;
    },

    // A slide dragged or swiped to.
    onSlideChange(swiper) {
      this.index = swiper.activeIndex;
    },

    // The arrow keys are heard on the whole page while the dialog is open, not on the dialog:
    // a click on the picture or on the text of a slide takes the keyboard focus out of the
    // card, and the keys have to turn the slides after it too.
    listenToKeys(on) {
      if (typeof document === 'undefined') {
        return;
      }
      document.removeEventListener('keydown', this.onKey);
      if (on) {
        document.addEventListener('keydown', this.onKey);
      }
    },

    // ← and → turn the slides. Not with a modifier (Alt+← is "back" of the browser), not in a
    // field, where they move the caret or pick a value, and not while something is open over
    // the dialog: the menu of the release selector, the subscription dialog.
    onKey(event) {
      const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
      if (!step || event.defaultPrevented
        || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) {
        return;
      }
      const overlay = this.$refs.overlay;
      if (overlay && overlay.globalTop === false) {
        return;
      }
      const { target } = event;
      if (target && target.closest && target.closest(
        'input, textarea, select, [contenteditable]:not([contenteditable="false"]), .WhatsNewDialog__release',
      )) {
        return;
      }
      this.go(this.index + step);
    },

    // "2 of 5": what a screen reader says for a slide and for its dot.
    position(i) {
      return this.$t('whatsNewSlide', { n: i + 1, total: this.items.length });
    },

    preloadNext() {
      const next = this.items[this.index + 1];
      if (next && next.image && typeof Image !== 'undefined') {
        new Image().src = next.image;
      }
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
        this.preloadNext();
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
