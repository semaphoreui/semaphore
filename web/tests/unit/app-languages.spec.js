import './setup';
import { expect } from 'chai';
import { vi } from 'vitest';
import App from '@/App.vue';
import { languages as catalogs } from '@/lang';

// The first visit takes the language from the message files, the "System" item of the menu takes
// it from the list of the menu. The two agree only while the menu offers every message file.
describe('App.vue languages', () => {
  function setBrowserLanguage(value) {
    Object.defineProperty(navigator, 'language', { value, configurable: true });
  }

  // The plugin chooses the language once, when it is loaded.
  async function firstVisit() {
    localStorage.removeItem('lang');
    vi.resetModules();
    const { default: i18n } = await import('@/plugins/i18');
    return i18n.global.locale.value;
  }

  function selectSystem() {
    const app = { $i18n: { locale: 'en' } };
    App.methods.applyLanguage.call(app, '');
    return app.$i18n.locale;
  }

  afterEach(() => {
    // Uncovers the getter of the prototype again.
    delete navigator.language;
  });

  it('offers every language that has messages', () => {
    const { languages } = App.data.call({ $route: { path: '/', query: {} } });
    const offered = languages.map((lang) => lang.id).filter((id) => id !== '');

    expect(offered).to.have.members(catalogs);
  });

  [
    { browser: 'ja-JP', expected: 'ja' },
    { browser: 'ko-KR', expected: 'ko' },
    { browser: 'uk-UA', expected: 'uk' },
    { browser: 'de-DE', expected: 'de' },
    { browser: 'pt-BR', expected: 'pt_br' },
    { browser: 'pt-PT', expected: 'pt' },
    { browser: 'zh-CN', expected: 'zh_cn' },
    { browser: 'en-US', expected: 'en' },
  ].forEach(({ browser, expected }) => {
    it(`shows ${expected} for ${browser} on the first visit and for "System"`, async () => {
      setBrowserLanguage(browser);

      expect(await firstVisit()).to.equal(expected);
      expect(selectSystem()).to.equal(expected);
    });
  });

  it('shows the fallback language for "System" when the browser language has no messages', () => {
    setBrowserLanguage('fi-FI');

    expect(selectSystem()).to.equal('en');
  });
});
