import './setup';
import { expect } from 'chai';
import App from '@/App.vue';

// The language of the document follows the language of the interface: the browser upper-cases
// labels by it (Turkish needs the dotted İ) and screen readers read the page in it.
describe('App.vue document language', () => {
  const watcher = App.watch['$i18n.locale'];
  const app = { $i18n: { availableLocales: ['en', 'pt_br', 'tr'], fallbackLocale: 'en' } };

  afterEach(() => {
    document.documentElement.lang = 'en';
  });

  it('follows the interface language from the start, as a language tag', () => {
    expect(watcher.immediate).to.equal(true);

    watcher.handler.call(app, 'tr');
    expect(document.documentElement.lang).to.equal('tr');

    watcher.handler.call(app, 'pt_br');
    expect(document.documentElement.lang).to.equal('pt-br');
  });

  it('names the fallback language for a locale that has no messages', () => {
    document.documentElement.lang = 'tr';

    watcher.handler.call(app, 'tr_tr');
    expect(document.documentElement.lang).to.equal('en');
  });
});
