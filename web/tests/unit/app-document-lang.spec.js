import './setup';
import { expect } from 'chai';
import App from '@/App.vue';

// The language of the document follows the language of the interface: the browser upper-cases
// labels by it (Turkish needs the dotted İ) and screen readers read the page in it.
describe('App.vue document language', () => {
  afterEach(() => {
    document.documentElement.lang = 'en';
  });

  it('follows the interface language from the start, as a language tag', () => {
    const watcher = App.watch['$i18n.locale'];
    expect(watcher.immediate).to.equal(true);

    watcher.handler('tr');
    expect(document.documentElement.lang).to.equal('tr');

    watcher.handler('pt_br');
    expect(document.documentElement.lang).to.equal('pt-br');
  });
});
