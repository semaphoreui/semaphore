// Logic of the "What's new" dialog: which release to show, which of its features the license
// does not include, and what the Upgrade control of such a feature does. Pure functions, no
// Vue: App.vue and WhatsNewDialog.vue call them.
//
// A release is "major.minor" (`2.21`). The server gives its own release in `release` of
// GET /api/info, so that every patch of one release compares equal; the interface never parses
// the full version. The release a user has seen is the per-user option `whatsNew.seenVersion`.

/** The key of the per-user option (POST /api/user/options) that holds the release seen. */
export const SEEN_OPTION_KEY = 'whatsNew.seenVersion';

/** Values of `whats_new_mode` of GET /api/info (the `whats_new.mode` setting). */
export const WHATS_NEW_MODES = Object.freeze({
  all: 'all',
  currentPlan: 'current_plan',
  off: 'off',
});

/** Editions a feature may require, lowest first. A feature without one is in every build. */
export const EDITIONS = Object.freeze(['pro', 'enterprise']);

/** How an edition is written in the interface. Product names: not translated. */
export const EDITION_TITLES = Object.freeze({ pro: 'Pro', enterprise: 'Enterprise' });

const RELEASE = /^(\d{1,4})\.(\d{1,4})$/;

/**
 * @param {*} release
 * @returns {number[]|null} `[major, minor]`, or null when the value is not a release
 */
export function parseRelease(release) {
  const m = typeof release === 'string' ? RELEASE.exec(release) : null;
  return m ? [Number(m[1]), Number(m[2])] : null;
}

/**
 * Compares two releases by number, so that `2.9` is older than `2.10`. A value that is not a
 * release (empty, `undefined` of a development build) is older than any release.
 *
 * @returns {number} negative when `a` is older than `b`, zero when they are the same release
 */
export function compareRelease(a, b) {
  const [aMajor, aMinor] = parseRelease(a) || [-1, -1];
  const [bMajor, bMinor] = parseRelease(b) || [-1, -1];
  return aMajor - bMajor || aMinor - bMinor;
}

/**
 * @param {*} value the option as the server returns it: JSON text of a string (`"2.21"`)
 * @returns {string} the release, or '' when the option is missing or is not a release
 */
export function parseSeenRelease(value) {
  if (typeof value !== 'string') {
    return '';
  }
  try {
    const release = JSON.parse(value);
    return parseRelease(release) ? release : '';
  } catch {
    return '';
  }
}

/**
 * @param {string|null|undefined} tier `plan_tier` of GET /api/info, or an edition of a feature
 * @returns {number} 0 for no license (or a feature of every build), 1 for Pro, 2 for Enterprise
 */
export function tierRank(tier) {
  return EDITIONS.indexOf(tier) + 1;
}

/**
 * @param {string|null|undefined} edition the edition a feature requires
 * @param {string|null|undefined} tier the edition the license unlocks
 * @param {boolean} [enabled] whether the server has the feature switched on
 * @returns {boolean} whether the license does not include the feature and the server has it off
 */
export function isLocked(edition, tier, enabled) {
  return !enabled && tierRank(edition) > tierRank(tier);
}

/**
 * The features of a release to list. In the `current_plan` mode the administrator asked for no
 * upgrade offers, so locked features are left out.
 *
 * @param {{ items: { edition?: string, feature?: string }[] }} release
 * @param {string} tier
 * @param {string} mode
 * @param {object} [features] `features` of GET /api/info
 */
export function visibleItems(release, tier, mode, features = {}) {
  const items = (release && release.items) || [];
  return mode === WHATS_NEW_MODES.currentPlan
    ? items.filter((item) => !isLocked(item.edition, tier, features[item.feature]))
    : items;
}

/**
 * The releases a user can look through, newest first: the ones not newer than the server (when
 * the server has a release at all) that have something to list.
 *
 * @param {{ version: string, items: object[] }[]} list every release of the build
 * @param {string} current `release` of GET /api/info; '' for a development build
 */
export function shownReleases(list, current, tier, mode, features) {
  return (list || [])
    .filter((release) => !parseRelease(current) || compareRelease(release.version, current) <= 0)
    .filter((release) => visibleItems(release, tier, mode, features).length > 0)
    .sort((a, b) => compareRelease(b.version, a.version));
}

/**
 * The release the user has not seen yet: the newest one newer than `seen` and not newer than
 * the server. Null when there is none, and always null for a development build, which has no
 * release to compare with. A patch changes neither `current` nor `seen`, so it picks nothing.
 *
 * @returns {{ version: string, items: object[] }|null}
 */
export function pickRelease(list, current, seen, tier, mode, features) {
  if (!parseRelease(current)) {
    return null;
  }
  return shownReleases(list, current, tier, mode, features)
    .find((release) => compareRelease(release.version, seen) > 0) || null;
}

/**
 * Whether the dialog may open on its own over this page. It must not: on the sign-in pages, over
 * a task or a workflow run opened by a direct link (`?t=`, `?w=`), where the user came to read
 * a log, and over the new project dialog a link asked for (`?new_project=`).
 *
 * @param {{ path?: string, query?: object }|null|undefined} route
 */
export function isNeutralRoute(route) {
  if (!route || typeof route.path !== 'string' || route.path.startsWith('/auth')) {
    return false;
  }
  const query = route.query || {};
  return query.t == null && query.w == null && query.new_project == null;
}

/** What the control next to a feature the license does not include does. */
export const UPGRADE_ACTIONS = Object.freeze({
  // The feature is included, or belongs to every build: no control.
  none: 'none',
  // The user manages the license: a button that opens the subscription dialog.
  dialog: 'dialog',
  // Anyone else cannot buy or activate a license: tell them whom to ask.
  contact: 'contact',
});

/**
 * @param {object} options
 * @param {string} [options.edition] the edition the feature requires
 * @param {string} [options.tier] the edition the license unlocks
 * @param {boolean} [options.enabled] whether the server has the feature switched on
 * @param {boolean} options.canUpgrade whether the user manages the license of the instance
 * @returns {string} one of UPGRADE_ACTIONS
 */
export function upgradeAction({
  edition, tier, enabled, canUpgrade,
}) {
  if (!isLocked(edition, tier, enabled)) {
    return UPGRADE_ACTIONS.none;
  }
  return canUpgrade ? UPGRADE_ACTIONS.dialog : UPGRADE_ACTIONS.contact;
}
