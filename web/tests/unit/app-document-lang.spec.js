import './setup';
import { expect } from 'chai';
import App from '@/App.vue';
import dayjs from 'dayjs';
import { formatDate2, formatMilliseconds } from '@/plugins/filters';

// The language of the document follows the language of the interface: the browser upper-cases
// labels by it (Turkish needs the dotted İ) and screen readers read the page in it.
describe('App.vue document language', () => {
  const watcher = App.watch['$i18n.locale'];
  const app = {
    $i18n: { availableLocales: ['en', 'fa', 'pt_br', 'tr'], fallbackLocale: 'en' },
    $vuetify: { locale: { current: 'en' } },
  };

  afterEach(() => {
    dayjs.locale('en');
    document.documentElement.lang = 'en';
    document.documentElement.removeAttribute('dir');
  });

  it('follows the interface language from the start, as a language tag', () => {
    expect(watcher.immediate).to.equal(true);

    watcher.handler.call(app, 'tr');
    expect(document.documentElement.lang).to.equal('tr');

    watcher.handler.call(app, 'pt_br');
    expect(document.documentElement.lang).to.equal('pt-br');
  });

  it('switches document and widget direction when entering and leaving Persian', () => {
    watcher.handler.call(app, 'fa');
    expect(document.documentElement.lang).to.equal('fa');
    expect(document.documentElement.dir).to.equal('rtl');
    expect(app.$vuetify.locale.current).to.equal('fa');

    watcher.handler.call(app, 'tr');
    expect(document.documentElement.dir).to.equal('ltr');
    expect(app.$vuetify.locale.current).to.equal('en');
  });

  it('uses Persian dates and durations and restores the default when leaving Persian', () => {
    watcher.handler.call(app, 'fa');
    expect(formatMilliseconds(60000)).to.equal('یک دقیقه');
    expect(formatDate2('2026-01-15')).to.contain('ژانویه');
    watcher.handler.call(app, 'en');
    expect(formatMilliseconds(60000)).to.equal('a minute');
    expect(formatDate2('2026-01-15')).to.contain('January');
  });

  it('names the fallback language for a locale that has no messages', () => {
    document.documentElement.lang = 'tr';

    watcher.handler.call(app, 'tr_tr');
    expect(document.documentElement.lang).to.equal('en');
  });
});
