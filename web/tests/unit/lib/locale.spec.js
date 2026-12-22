import { expect } from 'chai';
import resolveLocale from '@/lib/locale';

describe('resolveLocale', () => {
  const available = ['en', 'pt', 'pt_br', 'uk', 'zh_cn'];

  [
    { name: 'keeps a locale that has messages', locale: 'uk', expected: 'uk' },
    { name: 'keeps a regional locale that has messages', locale: 'pt_br', expected: 'pt_br' },
    { name: 'drops the region when only the language has messages', locale: 'uk_ua', expected: 'uk' },
    { name: 'drops the region of another country', locale: 'pt_pt', expected: 'pt' },
    { name: 'keeps a locale whose language has no messages', locale: 'fi_fi', expected: 'fi_fi' },
    { name: 'keeps a language that has no messages', locale: 'fi', expected: 'fi' },
  ].forEach(({ name, locale, expected }) => {
    it(name, () => {
      expect(resolveLocale(locale, available)).to.equal(expected);
    });
  });
});
