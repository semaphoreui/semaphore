import { createI18n } from 'vue-i18n';
import { messages, languages } from '../lang';
import resolveLocale from '../lib/locale';

let locale = localStorage.getItem('lang');

if (!locale) {
  locale = resolveLocale(navigator.language.replace('-', '_').toLocaleLowerCase(), languages);
}

// Composition mode: `$t`, `$te` and `$i18n.locale` are injected into every component.
export default createI18n({
  legacy: false,
  globalInjection: true,
  fallbackLocale: 'en',
  locale,
  messages,
  fallbackWarn: false,
  warnHtmlMessage: false,
});
