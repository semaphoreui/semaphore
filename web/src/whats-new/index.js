// "What's new": the features of each release the dialog shows after an upgrade, by release and
// language. Everything is part of the build and served by the Semaphore server: the dialog
// works without the internet and nothing is fetched from elsewhere.
//
// A release is a folder named after it (`2_21` for 2.21):
//   release.js   its features: `{ version, items: [{ id, edition?, feature?, docs? }] }`
//   en.js        their texts in English: `{ items: { <id>: { title, text } } }`
//   <locale>.js  the same texts in a language of the interface (src/lang)
//   images/<id>.webp   the screenshot of a feature, 1440x810; every feature has one
//
// The structures are small and loaded with the application, because they decide whether the
// dialog opens. The texts are a chunk per release and language, loaded when the dialog opens.
// Of a screenshot only the address is known here; the browser fetches the file when its slide
// is shown.
// A text is plain: it is put on the page as text, never as HTML.
//
// How to add a release: AGENTS/work/ui-features/whats-new-dialog.md.
const STRUCTURE_FILE = /^\.\/(\d+)_(\d+)\/release\.js$/;
const TEXT_FILE = /^\.\/(\d+)_(\d+)\/([a-z_]+)\.js$/;
const IMAGE_FILE = /^\.\/(\d+)_(\d+)\/images\/([a-z0-9-]+)\.webp$/;

const has = (object, key) => Object.prototype.hasOwnProperty.call(object, key);

// The address of the screenshot of a feature, by release and id of the feature.
const images = (() => {
  const byVersion = {};
  Object.entries(import.meta.glob('./*/images/*.webp', { eager: true, query: '?url', import: 'default' }))
    .forEach(([file, url]) => {
      const [, major, minor, id] = IMAGE_FILE.exec(file);
      const version = `${major}.${minor}`;
      byVersion[version] = { ...byVersion[version], [id]: url };
    });
  return byVersion;
})();

const structures = (() => {
  const byVersion = {};
  Object.entries(import.meta.glob('./*/release.js', { eager: true, import: 'default' }))
    .forEach(([file, release]) => {
      const [, major, minor] = STRUCTURE_FILE.exec(file);
      const version = `${major}.${minor}`;
      if (release.version !== version) {
        throw new Error(`${file}: version "${release.version}" does not match the folder`);
      }
      byVersion[version] = Object.freeze({
        version,
        items: Object.freeze(release.items.map((item) => Object.freeze({
          ...item,
          image: (images[version] || {})[item.id],
        }))),
      });
    });
  return Object.freeze(byVersion);
})();

const texts = (() => {
  const byVersion = {};
  Object.entries(import.meta.glob(['./*/*.js', '!./*/release.js'], { import: 'default' }))
    .forEach(([file, load]) => {
      const [, major, minor, locale] = TEXT_FILE.exec(file);
      const version = `${major}.${minor}`;
      byVersion[version] = { ...byVersion[version], [locale]: load };
    });
  Object.values(byVersion).forEach(Object.freeze);
  return Object.freeze(byVersion);
})();

/**
 * @param {string|null|undefined} version
 * @returns {boolean} whether the build has that release, with its English texts
 */
export function hasRelease(version) {
  return typeof version === 'string' && has(structures, version)
    && has(texts, version) && has(texts[version], 'en');
}

/**
 * @returns {{ version: string, items: { id: string, image?: string, edition?: string,
 *   feature?: string, docs?: string }[] }[]} the releases of the build, in no particular order;
 *   `image` is the address of the screenshot of the feature
 */
export function releases() {
  return Object.keys(structures).filter(hasRelease).map((version) => structures[version]);
}

/**
 * The language a release is shown in for a language of the interface: the same one, else the
 * language without its region (`pt` for `pt_br`), else English.
 *
 * @param {string} version
 * @param {string|null|undefined} locale the language of the interface (`$i18n.locale`)
 * @returns {string|null} null when the build has no such release
 */
export function releaseLocale(version, locale) {
  if (!hasRelease(version)) {
    return null;
  }
  const wanted = String(locale || '').replace('-', '_').toLowerCase();
  return [wanted, wanted.split('_')[0]]
    .find((l) => l !== '' && has(texts[version], l)) || 'en';
}

/**
 * @param {string} version
 * @returns {string[]} the languages a release is written in, English included
 */
export function releaseLocales(version) {
  return hasRelease(version) ? Object.keys(texts[version]).sort() : [];
}

function usable(text) {
  return !!text && typeof text.title === 'string' && text.title !== ''
    && typeof text.text === 'string' && text.text !== '';
}

/**
 * The features of a release with their texts. A feature the translation misses is shown in
 * English, so that an incomplete translation never hides a feature.
 *
 * @param {string} version
 * @param {string} [locale] the language of the interface
 * @returns {Promise<{ version: string, locale: string, items: { id: string, title: string,
 *   text: string, image?: string, edition?: string, feature?: string, docs?: string }[] }>}
 */
export async function loadRelease(version, locale = 'en') {
  if (!hasRelease(version)) {
    throw new Error(`No release "${version}"`);
  }
  const shown = releaseLocale(version, locale);
  const translated = ((await texts[version][shown]()) || {}).items || {};
  const { items } = structures[version];

  let english = translated;
  if (shown !== 'en' && items.some((item) => !usable(translated[item.id]))) {
    english = ((await texts[version].en()) || {}).items || {};
  }

  return {
    version,
    locale: shown,
    items: items.map((item) => {
      const text = usable(translated[item.id]) ? translated[item.id] : english[item.id];
      return { ...item, title: text.title, text: text.text };
    }),
  };
}
