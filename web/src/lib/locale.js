/**
 * The locale to show for one the browser asks for. A browser names a language with its region
 * (`uk-UA` becomes `uk_ua`), and vue-i18n looks for a shorter locale only after a hyphen, so
 * `uk_ua` would show English although Ukrainian is there. The language without the region is
 * taken when the locale itself has no messages and that language has.
 *
 * @param {string} locale locale in the form of the message files, such as `uk_ua`
 * @param {string[]} available locales that have messages
 * @returns {string} the locale, or its language when only that has messages
 */
export default function resolveLocale(locale, available) {
  if (available.includes(locale)) {
    return locale;
  }
  const language = locale.split('_')[0];
  return available.includes(language) ? language : locale;
}
