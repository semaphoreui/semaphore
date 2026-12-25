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
        <!-- The slides stand in a row inside a box the browser scrolls sideways, and the browser
             brings a slide into place when the scrolling ends (CSS scroll snap). So a finger on
             a touch screen and two fingers on a trackpad move the slides the way they scroll
             any page, under the fingers; nothing here moves the row for them.
             One swipe turns one slide at most: only the slide the row rests on and its two
             neighbours stand in the row (`range`), so there is nowhere further to scroll. When
             the row comes to rest on a neighbour, the row is laid out around that one.
             Ours are the mouse that drags the row, the dots and the keys.
             The row starts where a line of text does: in a right-to-left interface the first
             slide is the rightmost one, and the next one comes from the left. -->
        <div
          ref="track"
          class="WhatsNewTrack"
          :class="{
            'WhatsNewTrack--free': free,
            'WhatsNewTrack--dragging': dragging,
            'WhatsNewTrack--single': items.length < 2,
          }"
          data-testid="whatsNew-track"
          @scroll.passive="onScroll"
          @scrollend.passive="onRest"
          @wheel.passive="onWheel"
          @touchstart.passive="onTouch(true)"
          @touchend.passive="onTouch(false)"
          @touchcancel.passive="onTouch(false)"
          @pointerdown="onDragStart"
          @pointermove="onDragMove"
          @pointerup="onDragEnd"
          @pointercancel="onDragCancel"
          @dragstart.prevent
        >
          <!-- A slide beside the one shown is on the page but out of sight: `inert` keeps the
               keyboard and a screen reader out of it. -->
          <section
            v-for="(item, i) in items"
            :key="item.id"
            class="WhatsNewSlide"
            :class="{ 'WhatsNewSlide--away': i < range.lo || i > range.hi }"
            :inert="i !== index || null"
            role="group"
            aria-roledescription="slide"
            :aria-label="position(i)"
            :data-testid="`whatsNew-item-${item.id}`"
            :data-edition="item.edition || 'community'"
            :data-action="item.action"
          >
            <!-- The text beside it says what the picture shows: it has no text of its own. -->
            <div class="WhatsNewSlide__shot">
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
                  variant="tonal"
                  size="small"
                  label
                  :data-testid="`whatsNew-badge-${item.id}`"
                >{{ EDITION_TITLES[item.edition] }}</v-chip>
              </div>

              <!-- The link to the documentation ends the text, as its last words: it goes
                   to the next line with them, and never alone without its icon. -->
              <div class="WhatsNewSlide__text text-body-medium">
                <span :data-testid="`whatsNew-itemText-${item.id}`">{{ item.text }}</span>
                <template v-if="item.docs">{{ ' ' }}</template>
                <a
                  v-if="item.docs"
                  class="WhatsNewSlide__link"
                  :href="item.docs"
                  target="_blank"
                  rel="noopener noreferrer"
                  :aria-label="externalLabel('whatsNewLearnMore', item)"
                  :data-testid="`whatsNew-learnMore-${item.id}`"
                >{{ $t('whatsNewLearnMore') }}<v-icon
                  size="x-small"
                  class="ms-1"
                  aria-hidden="true"
                >mdi-open-in-new</v-icon></a>
              </div>

              <!-- The offer of a feature the license does not include. -->
              <div
                v-if="item.action !== ACTIONS.none"
                class="WhatsNewSlide__actions"
              >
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
        </div>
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
  margin-inline-end: -10px;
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

.WhatsNewSlide__body {
  padding: 16px 24px 8px;
}

.WhatsNewSlide__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 8px;
  justify-content: space-between;
}

.WhatsNewSlide__title {
  margin: 0;
  overflow-wrap: anywhere;
}

.WhatsNewSlide__badge {
  flex: none;
}

// Room for three lines, the longest text with its link at the full width: every slide is as
// high as the next.
.WhatsNewSlide__text {
  margin-top: 6px;
  min-height: 4.5em;
  overflow-wrap: anywhere;
}

// A slide with no offer has none; it is as high as the others all the same, as the slides
// stand in one row.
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
  white-space: nowrap;
}

.WhatsNewSlide__contact {
  font-weight: bold;
}

// The row of slides: a box the browser scrolls sideways, one slide wide, that stops on a slide.
.WhatsNewTrack {
  display: flex;
  overflow-x: auto;
  overflow-y: hidden;
  scroll-snap-type: x mandatory;
  // A swipe that reaches the first or the last slide is not "back" or "forward" of the browser.
  overscroll-behavior-x: contain;
  // No scroll bar: the dots say where the slides are.
  scrollbar-width: none;
  // The mouse drags the row, so it does not select the text of a slide.
  cursor: grab;
  user-select: none;

  &::-webkit-scrollbar {
    display: none;
  }

  > .WhatsNewSlide {
    flex: 0 0 100%;
    min-width: 0;
    scroll-snap-align: start;
    // A browser that keeps to it does not run past a slide; Chrome does on a hard flick, and
    // is held by the row being three slides long at most.
    scroll-snap-stop: always;
  }

  // A slide further than a neighbour of the one the row rests on takes no room in the row, so
  // it cannot be scrolled to: it lies unseen over the slide before it. It still counts for
  // the height, so that the dialog is as high for every slide.
  > .WhatsNewSlide--away {
    margin-inline-start: -100%;
    visibility: hidden;
    scroll-snap-align: none;
  }
}

// A single feature: nothing to drag.
.WhatsNewTrack--single {
  cursor: auto;
  user-select: auto;
}

// While the mouse holds the row, and while the row slides to the slide of a dot or a key, the
// browser does not pull it to a slide of its own choice.
.WhatsNewTrack--free {
  scroll-snap-type: none;
}

.WhatsNewTrack--dragging {
  cursor: grabbing;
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

// The mouse moved this far with its button down, in px, drags the slides: a press is not a drag.
const DRAG_START = 5;
// Slides dragged further than this part of a slide are turned when the mouse lets go.
const DRAG_TURN = 0.3;
// So are slides let go at more than this speed, in px per ms: a flick.
const FLICK_SPEED = 0.3;
// The speed is taken over the last moves of the mouse within this time, in ms.
const FLICK_WINDOW = 100;
// How hard the row is pulled to the slide it slides to, in 1/ms: it moves as a weight on a
// spring that does not swing. From rest a whole slide takes about 0.4 s, most of it in 0.2 s.
const SPRING = 0.025;
// Closer to its place than this, in px, the row is there.
const NEAR = 0.5;
// A browser that does not say when the scrolling has ended (`scrollend`): the row is taken to
// be at rest when it has not moved, and no wheel event has come, for this long, in ms. While
// the scrolling of a trackpad slows down the wheel events come every frame.
const REST = 150;

const clamp = (value, least, most) => Math.min(Math.max(value, least), most);

// The side the row goes on to: 1 when the next slide is to the right, -1 in a right-to-left
// interface, where the row starts at its right edge and the next slide is to the left. There
// the browser counts the scrolling from the right edge and below zero.
const onward = (track) => (track && getComputedStyle(track).direction === 'rtl' ? -1 : 1);

// How far from its place the row is, in px, `time` ms after it was `from` px from it and moved
// at `speed` px per ms: the spring above, which goes on at that speed and slows down smoothly.
const sprung = (from, speed, time) => (from + (speed + SPRING * from) * time)
  * Math.exp(-SPRING * time);
// And how fast it moves then, in px per ms.
const paced = (from, speed, time) => (speed + SPRING * from) * Math.exp(-SPRING * time)
  - SPRING * sprung(from, speed, time);

/**
 * The "What's new" dialog: the features of a release as slides, one feature at a time with its
 * screenshot, the edition of a paid feature and a way to upgrade when the license does not
 * include it.
 *
 * The slides are a row the browser itself scrolls and stops on a slide (CSS scroll snap), so a
 * finger and a trackpad move them as they move any page; no library moves them. The mouse drags
 * the row; the dots under the slides and the ← and → keys turn them too, and then the row is
 * moved from here, frame by frame (`slide`): let go by the mouse it goes on at the speed it
 * had. They never turn on their own, and one swipe
 * turns one slide at most.
 *
 * In a right-to-left interface the row is mirrored: it starts at its right edge, the mouse
 * drags it the other way and ← turns to the next slide (`onward`).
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
    // `features` of GET /api/info: a feature switched on there is not offered for upgrade.
    features: { type: Object, default: () => ({}) },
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
      // The slide the row rests on. It and its neighbours stand in the row; a swipe cannot
      // leave them.
      home: 0,
      // The slide the row is sliding to by a dot or a key, or null. The slides on the way to
      // it stand in the row too.
      heading: null,
      // The mouse is dragging the row of slides.
      dragging: false,
      // The row is not pulled to a slide by the browser: the mouse holds it, or it is on its
      // way to the slide of a dot or a key.
      free: false,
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

    // The slides that stand in the row, from `lo` to `hi`: the one the row rests on, its
    // neighbours, and on the way to the slide of a dot or a key the slides up to that one.
    range() {
      const last = Math.max(this.items.length - 1, 0);
      const to = this.heading === null ? this.home : this.heading;
      return {
        lo: Math.max(Math.min(this.home, to) - 1, 0),
        hi: Math.min(Math.max(this.home, to) + 1, last),
      };
    },

    items() {
      if (!this.loaded) {
        return [];
      }
      return visibleItems(this.loaded, this.tier, this.mode, this.features).map((item) => ({
        ...item,
        action: upgradeAction({
          edition: item.edition,
          tier: this.tier,
          enabled: this.features[item.feature],
          canUpgrade: this.canUpgrade,
        }),
      }));
    },
  },

  watch: {
    dialog(val) {
      this.$emit('update:modelValue', val);
      this.listen(val);
    },

    // The row of slides is put on the page when the texts have arrived, at its start: it is
    // moved to the slide shown (another language loaded, the dialog opened again).
    state(state) {
      if (state === 'ready') {
        this.$nextTick(() => this.show(this.index, false));
      }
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
      if (this.home > items.length - 1) {
        this.home = this.index;
      }
    },

    '$i18n.locale': function onLocale() {
      if (this.dialog) {
        this.loadTexts();
      }
    },
  },

  created() {
    // Nothing on the page depends on these.
    // The mouse with its button down over the slides, from the press to the release.
    this.drag = null;
    // The row on its way to a slide: how far from it and how fast it set off, when, and the
    // frame asked for to move it on.
    this.motion = null;
    // A finger is on the row. The timer that takes the row to be at rest.
    this.touching = false;
    this.rest = null;
    // A frame is asked for to read where the row stands.
    this.frame = null;
    if (this.modelValue) {
      this.open();
    }
  },

  beforeUnmount() {
    this.listen(false);
    this.stop();
    clearTimeout(this.rest);
    if (this.frame !== null) {
      cancelAnimationFrame(this.frame);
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
      this.index = 0;
      // At once, not by sliding: the dialog opens, or shows another release, on its first slide.
      this.show(0, false);
      this.loadTexts();
    },

    // Turns to a slide: by a dot, a key, or by the mouse that lets the row go at `speed` px
    // per ms.
    go(index, speed = 0) {
      if (index < 0 || index >= this.items.length) {
        return Promise.resolve();
      }
      this.index = index;
      return this.show(index, true, speed);
    },

    // Where a slide stands in the row, in px from its start.
    place(index, track) {
      return (index - this.range.lo) * track.clientWidth;
    },

    // Where the row stands: how far it is scrolled from its start, in px. The row is put
    // somewhere the same way: `scrollLeft` is that distance on the side the row goes on to.
    stands(track) {
      return track.scrollLeft * onward(track);
    },

    // The slide nearest to where the row stands.
    nearest(track) {
      const across = track.clientWidth > 0 ? Math.round(this.stands(track) / track.clientWidth) : 0;
      return clamp(this.range.lo + across, 0, Math.max(this.items.length - 1, 0));
    },

    // Lays the row out around a slide (and up to another one it is to slide to). What is on
    // the screen stays where it is: when slides before it enter or leave the row, the row is
    // moved by their width, in the same turn of the page, before it is drawn.
    async layOut(home, heading) {
      const track = this.$refs.track;
      const before = this.range.lo;
      const left = track ? this.stands(track) : 0;
      this.home = home;
      this.heading = heading;
      const entered = before - this.range.lo;
      await this.$nextTick();
      if (track && entered !== 0) {
        track.scrollLeft = (left + entered * track.clientWidth) * onward(track);
      }
    },

    // Moves the row so that a slide is in place: by sliding, or at once.
    async show(index, sliding, speed = 0) {
      const track = this.$refs.track;
      // The slide starts now, not a frame later: the row let go by the mouse does not stand.
      // Nor does a row on its way to another slide: it goes on at the speed it has.
      const since = performance.now();
      const { motion } = this;
      const pace = motion ? paced(motion.from, motion.speed, since - motion.since) : speed;
      this.stop();
      const still = typeof window !== 'undefined' && window.matchMedia
        && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      if (!track || !sliding || still) {
        this.free = false;
        await this.layOut(index, null);
        if (track) {
          track.scrollLeft = this.place(index, track) * onward(track);
        }
        return;
      }
      // The slides between where the row stands and the slide asked for enter the row.
      await this.layOut(this.nearest(track), index);
      if (this.heading !== index) {
        return;
      }
      const left = this.place(index, track);
      if (Math.abs(this.stands(track) - left) < NEAR) {
        await this.arrive();
        return;
      }
      // On its way the row passes other slides; the browser must not stop it on one.
      this.free = true;
      this.slide(left, pace, since);
    },

    // Moves the row to a place frame by frame, from where it stands and at the speed it has.
    // Not the smooth scrolling of the browser: that one starts from rest, so a row let go by
    // the mouse stood for a moment and then set off again, and every browser has a pace of
    // its own.
    slide(left, speed, since) {
      const track = this.$refs.track;
      const side = onward(track);
      const from = this.stands(track) - left;
      // Towards its place no faster than the spring alone brings it: the row does not run
      // past the slide.
      const most = SPRING * Math.abs(from);
      const motion = {
        from, since, speed: from * speed < 0 ? clamp(speed, -most, most) : speed, frame: null,
      };
      const step = (now) => {
        const away = sprung(from, motion.speed, Math.max(now - since, 0));
        if (Math.abs(away) < NEAR) {
          this.motion = null;
          this.arrive();
          return;
        }
        track.scrollLeft = (left + away) * side;
        motion.frame = requestAnimationFrame(step);
      };
      motion.frame = requestAnimationFrame(step);
      this.motion = motion;
    },

    // Stops the row where it is on its way to a slide.
    stop() {
      if (this.motion !== null) {
        cancelAnimationFrame(this.motion.frame);
        this.motion = null;
      }
    },

    // The row has come to the slide it was sliding to: the row is laid out around that slide
    // and put on it to the pixel, so that the browser, which holds the row to a slide again
    // from now on, has nothing to pull.
    async arrive() {
      const { heading } = this;
      const track = this.$refs.track;
      if (heading === null || !track) {
        return;
      }
      await this.layOut(heading, null);
      track.scrollLeft = this.place(heading, track) * onward(track);
      this.free = false;
    },

    // The row has moved: by a finger, a trackpad or the mouse. The slide nearest to its place
    // is the one shown; read once per frame. Not on its way to a slide: the dot of the slide
    // asked for stays lit on the way.
    onScroll() {
      this.rests();
      if (this.heading !== null || this.frame !== null) {
        return;
      }
      this.frame = requestAnimationFrame(() => {
        this.frame = null;
        const track = this.$refs.track;
        if (!track || track.clientWidth === 0 || this.heading !== null) {
          return;
        }
        this.index = this.nearest(track);
      });
    },

    // Without `scrollend`: the row is at rest when nothing has moved it for a while.
    rests() {
      if (typeof window !== 'undefined' && 'onscrollend' in window) {
        return;
      }
      clearTimeout(this.rest);
      this.rest = setTimeout(() => this.onRest(), REST);
    },

    // The scrolling has ended. Scrolled by a finger or a trackpad onto a neighbour, the row is
    // laid out around that neighbour: its own neighbours enter the row, and the next swipe can
    // reach them. Only now, so that what is left of this swipe has had nowhere further to go.
    // Not on its way to a slide: the browser says so after every step of it.
    async onRest() {
      const track = this.$refs.track;
      if (!track || track.clientWidth === 0 || this.heading !== null
        || this.touching || (this.drag && this.drag.moved)) {
        return;
      }
      const here = this.nearest(track);
      if (here !== this.home && Math.abs(this.stands(track) - this.place(here, track)) < 1) {
        this.index = here;
        await this.layOut(here, null);
      }
    },

    // A finger, a trackpad or the mouse takes the row while it slides to a slide: it is
    // theirs. The row stops and is laid out around the slide it stands nearest to. In the
    // hand of the mouse (`held`) the browser still does not pull it to a slide.
    async taken(held) {
      const track = this.$refs.track;
      if (this.heading === null || !track) {
        return;
      }
      this.stop();
      this.free = held;
      this.index = this.nearest(track);
      await this.layOut(this.index, null);
    },

    onWheel() {
      this.taken(false);
      this.rests();
    },

    onTouch(down) {
      this.touching = down;
      if (down) {
        this.taken(false);
      } else {
        this.rests();
      }
    },

    // The mouse. A finger and a trackpad scroll the row themselves; the mouse has to be told
    // to. It drags the row by any place of a slide but a link and a button, also while the
    // row slides to a slide: the mouse catches it on its way.
    onDragStart(event) {
      if (event.pointerType !== 'mouse' || event.button !== 0 || this.items.length < 2) {
        return;
      }
      if (!this.$refs.track || (event.target.closest && event.target.closest('a, button'))) {
        return;
      }
      this.drag = {
        id: event.pointerId,
        x: event.clientX,
        moved: false,
        // Set when the mouse takes the row: where the row stood, the slide nearest to it, and
        // how far the row can go.
        left: 0,
        from: 0,
        most: 0,
        // Where the mouse was and when, for its speed when it lets go.
        trail: [],
      };
    },

    async onDragMove(event) {
      const { drag } = this;
      const track = this.$refs.track;
      if (!drag || !track || event.pointerId !== drag.id) {
        return;
      }
      if (!drag.moved) {
        if (Math.abs(event.clientX - drag.x) < DRAG_START) {
          return;
        }
        drag.moved = true;
        this.dragging = true;
        // The drag goes on, and ends, outside the slides too.
        if (track.setPointerCapture) {
          track.setPointerCapture(drag.id);
        }
        if (this.heading !== null) {
          await this.taken(true);
        }
        this.free = true;
        // The row moves from here on, by what the mouse moves from here on: it does not jump
        // by the way the mouse made before it took the row.
        drag.x = event.clientX;
        drag.left = this.stands(track);
        drag.from = this.nearest(track);
        // Not past the ends of the row, which are the neighbours: one drag, one slide.
        drag.most = (this.range.hi - this.range.lo) * track.clientWidth;
      } else {
        // The row follows the mouse: on to the next slide is the way the row goes on.
        const side = onward(track);
        const pulled = (drag.x - event.clientX) * side;
        track.scrollLeft = clamp(drag.left + pulled, 0, drag.most) * side;
      }
      // Only the last moves count for the speed.
      while (drag.trail.length > 0 && event.timeStamp - drag.trail[0].at > FLICK_WINDOW) {
        drag.trail.shift();
      }
      drag.trail.push({ x: event.clientX, at: event.timeStamp });
    },

    // The mouse lets go. Thrown, the row goes the way it was thrown: on to the neighbour, or
    // back to the slide the drag started from. Let go at rest, the neighbour is shown when the
    // row was dragged far enough towards it. The row goes on from the speed it has.
    onDragEnd(event) {
      const { drag } = this;
      const track = this.$refs.track;
      if (!drag || event.pointerId !== drag.id) {
        return;
      }
      this.drag = null;
      if (!drag.moved || !track) {
        return;
      }
      this.dragging = false;
      const pulled = this.stands(track) - this.place(drag.from, track);
      // The speed of the row over the last moves, in px per ms; on to the next slide is
      // above zero. A mouse at rest before it let go has made no move in that time and has
      // no speed.
      const recent = drag.trail.filter((move) => event.timeStamp - move.at <= FLICK_WINDOW);
      const time = recent.length > 0 ? event.timeStamp - recent[0].at : 0;
      const speed = time > 0 ? ((recent[0].x - event.clientX) / time) * onward(track) : 0;
      let step = 0;
      if (Math.abs(speed) > FLICK_SPEED) {
        step = Math.sign(speed) === Math.sign(pulled) ? Math.sign(speed) : 0;
      } else if (Math.abs(pulled) > track.clientWidth * DRAG_TURN) {
        step = Math.sign(pulled);
      }
      this.go(clamp(drag.from + step, this.range.lo, this.range.hi), speed);
    },

    // The browser takes the mouse away: the slide the drag started from comes back.
    onDragCancel(event) {
      const { drag } = this;
      if (!drag || event.pointerId !== drag.id) {
        return;
      }
      this.drag = null;
      if (drag.moved) {
        this.dragging = false;
        this.go(drag.from);
      }
    },

    // The window changed its size, and the slides with it: the one shown stays in place.
    onResize() {
      if (!this.drag || !this.drag.moved) {
        this.show(this.index, false);
      }
    },

    // The arrow keys are heard on the whole page while the dialog is open, not on the dialog:
    // a click on the picture or on the text of a slide takes the keyboard focus out of the
    // card, and the keys have to turn the slides after it too.
    listen(on) {
      if (typeof document === 'undefined') {
        return;
      }
      document.removeEventListener('keydown', this.onKey);
      window.removeEventListener('resize', this.onResize);
      if (on) {
        document.addEventListener('keydown', this.onKey);
        window.addEventListener('resize', this.onResize);
      }
    },

    // ← and → turn the slides, each to the slide on its side: → to the next one, and ← to the
    // next one in a right-to-left interface. Not with a modifier (Alt+← is "back" of the
    // browser), not in a field, where they move the caret or pick a value, and not while
    // something is open over the dialog: the menu of the release selector, the subscription
    // dialog.
    onKey(event) {
      const side = { ArrowLeft: -1, ArrowRight: 1 }[event.key];
      if (!side || event.defaultPrevented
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
      // Handled here: the browser does not scroll the row by the key as well.
      event.preventDefault();
      this.go(this.index + side * onward(this.$refs.track));
    },

    // "2 of 5": what a screen reader says for a slide and for its dot.
    position(i) {
      return this.$t('whatsNewSlide', { n: i + 1, total: this.items.length });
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
