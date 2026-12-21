// The entries of the "What's new" dialog: every release of the build is well-formed, and is
// written in every language of the interface.
//
// A translator checks one language with
//   npx vitest run tests/unit/whats-new-content.spec.js -t "locale=de "
import fs from 'node:fs';
import path from 'node:path';
import { expect } from 'chai';
import { languages, messages } from '@/lang';
import {
  hasRelease, loadRelease, releaseLocale, releaseLocales, releases,
} from '@/whats-new';
import { EDITIONS, parseRelease } from '@/lib/whatsNew';

const ROOT = path.resolve(__dirname, '../../src/whats-new');

// The releases kept in the build. Older ones are deleted when a new one is added: each release
// costs a translation into every language and stays in the bundle.
const MAX_RELEASES = 3;
// A release is a short list: the dialog is read in half a minute.
const MAX_ITEMS = 5;
const MAX_TITLE = 60;
const MAX_TEXT = 240;
// German, French and the like run longer than English; the limit is the same for all.
const DOCS = /^https:\/\/semaphoreui\.com\/docs\/[a-z0-9/_-]+(#[a-z0-9_-]+)?$/;
const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const FEATURE = /^[a-z0-9_]+$/;
const ITEM_FIELDS = ['id', 'image', 'edition', 'feature', 'docs'];
// A screenshot: 16:9, twice the width it is shown at, and small enough to stay in the binary.
const IMAGE_WIDTH = 1440;
const IMAGE_HEIGHT = 810;
const MAX_IMAGE_BYTES = 120 * 1024;

function folders() {
  return fs.readdirSync(ROOT, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name);
}

// The width and the height a WebP file declares, for the two layouts cwebp writes: plain lossy
// (`VP8 `) and extended (`VP8X`).
function webpSize(bytes) {
  if (bytes.toString('ascii', 0, 4) !== 'RIFF' || bytes.toString('ascii', 8, 12) !== 'WEBP') {
    return null;
  }
  const chunk = bytes.toString('ascii', 12, 16);
  if (chunk === 'VP8 ') {
    return { width: bytes.readUInt16LE(26) & 0x3fff, height: bytes.readUInt16LE(28) & 0x3fff };
  }
  if (chunk === 'VP8X') {
    return { width: bytes.readUIntLE(24, 3) + 1, height: bytes.readUIntLE(27, 3) + 1 };
  }
  return null;
}

async function texts(version, locale) {
  const file = path.join(ROOT, version.replace('.', '_'), `${locale}.js`);
  return (await import(/* @vite-ignore */ file)).default;
}

// The labels of the dialog itself live with the rest of the interface, in src/lang. A key the
// language lacks is shown in English, which no other test notices.
describe('whats-new dialog labels', () => {
  const keys = Object.keys(messages.en).filter((key) => key.startsWith('whatsNew'));

  it('has the labels of the dialog in English', () => {
    expect(keys).to.include.members([
      'whatsNew', 'whatsNewTitle', 'whatsNewLearnMore', 'whatsNewUpgrade',
      'whatsNewSlide',
      'whatsNewRelease', 'whatsNewLoadError', 'whatsNewOpensInNewTab',
    ]);
  });

  languages.forEach((locale) => {
    it(`locale=${locale} has every label of the dialog`, () => {
      const missing = keys.filter((key) => typeof messages[locale][key] !== 'string'
        || messages[locale][key].trim() === '');
      expect(missing, `src/lang/${locale}.js lacks`).to.deep.equal([]);
      expect(messages[locale].whatsNewTitle, 'the title names the release')
        .to.include('{version}');
      expect(messages[locale].whatsNewUpgrade, 'the button names the edition')
        .to.include('{edition}');
      expect(messages[locale].whatsNewSlide, 'the position of a slide')
        .to.include('{n}').and.include('{total}');
      expect(messages[locale].whatsNewGotIt, 'the dialog has no button to confirm')
        .to.equal(undefined);
      expect(messages[locale].whatsNewPrev, 'the slider has no arrows').to.equal(undefined);
      expect(messages[locale].whatsNewNext, 'the slider has no arrows').to.equal(undefined);
    });
  });
});

describe('whats-new content', () => {
  const all = releases();

  it('has at least one release and keeps no more than the last three', () => {
    expect(all.length).to.be.within(1, MAX_RELEASES);
  });

  it('registers every folder of src/whats-new as a release', () => {
    expect(all.map((r) => r.version.replace('.', '_')).sort()).to.deep.equal(folders().sort());
  });

  it('answers for a release the build does not have', async () => {
    expect(hasRelease('0.1')).to.equal(false);
    expect(hasRelease(undefined)).to.equal(false);
    expect(releaseLocale('0.1', 'en')).to.equal(null);
    expect(releaseLocales('0.1')).to.deep.equal([]);
    let error = null;
    await loadRelease('0.1', 'en').catch((e) => { error = e; });
    expect(error).to.be.an('error');
  });

  all.forEach((release) => {
    describe(`release ${release.version}`, () => {
      it('is named by a release, major.minor', () => {
        expect(parseRelease(release.version)).to.not.equal(null);
      });

      it(`lists one to ${MAX_ITEMS} features with unique ids`, () => {
        expect(release.items.length).to.be.within(1, MAX_ITEMS);
        const ids = release.items.map((item) => item.id);
        expect(new Set(ids).size).to.equal(ids.length);
      });

      release.items.forEach((item) => {
        it(`feature ${item.id} is well-formed`, () => {
          expect(item.id).to.match(ID);
          const unknown = Object.keys(item).filter((key) => !ITEM_FIELDS.includes(key));
          expect(unknown, 'unknown fields').to.deep.equal([]);
          if (item.edition !== undefined) {
            expect(EDITIONS).to.include(item.edition);
            expect(item.feature, 'a paid feature names its key for the Upgrade control')
              .to.match(FEATURE);
          }
          if (item.feature !== undefined) {
            expect(item.feature).to.match(FEATURE);
          }
          if (item.docs !== undefined) {
            expect(item.docs, 'docs is a page of the documentation site, over https')
              .to.match(DOCS);
          }
          expect(item.image, `images/${item.id}.webp is missing`).to.be.a('string');
          expect(item.image).to.match(new RegExp(`/images/${item.id}[^/]*\\.webp$`));
        });
      });

      it('has one screenshot per feature, and no other file in images/', () => {
        const dir = path.join(ROOT, release.version.replace('.', '_'), 'images');
        expect(fs.readdirSync(dir).sort())
          .to.deep.equal(release.items.map((item) => `${item.id}.webp`).sort());
      });

      release.items.forEach((item) => {
        it(`the screenshot of ${item.id} is a ${IMAGE_WIDTH}x${IMAGE_HEIGHT} WebP file`, () => {
          const file = path.join(ROOT, release.version.replace('.', '_'), 'images', `${item.id}.webp`);
          const bytes = fs.readFileSync(file);
          expect(bytes.length, 'size in bytes').to.be.below(MAX_IMAGE_BYTES);
          expect(webpSize(bytes)).to.deep.equal({ width: IMAGE_WIDTH, height: IMAGE_HEIGHT });
        });
      });

      it('is frozen: a component cannot change what another one reads', () => {
        expect(Object.isFrozen(release)).to.equal(true);
        expect(Object.isFrozen(release.items)).to.equal(true);
        expect(Object.isFrozen(release.items[0])).to.equal(true);
      });

      it('falls back to the language without its region, then to English', () => {
        expect(releaseLocale(release.version, 'en')).to.equal('en');
        expect(releaseLocale(release.version, 'xx')).to.equal('en');
        expect(releaseLocale(release.version, 'xx_yy')).to.equal('en');
        expect(releaseLocale(release.version, '')).to.equal('en');
        expect(releaseLocale(release.version, null)).to.equal('en');
        if (releaseLocales(release.version).includes('pt')) {
          expect(releaseLocale(release.version, 'pt_zz')).to.equal('pt');
          expect(releaseLocale(release.version, 'pt-ZZ')).to.equal('pt');
        }
      });

      it('has a file for every language of the interface, and for no other', () => {
        expect(releaseLocales(release.version)).to.deep.equal([...languages].sort());
      });

      languages.forEach((locale) => {
        // The trailing space of the name lets `-t "locale=pt "` pick pt without pt_br.
        describe(`locale=${locale} `, () => {
          it('has a title and a text for every feature, and nothing else', async () => {
            const { items, ...rest } = await texts(release.version, locale);
            expect(Object.keys(rest), `${locale}.js: only "items" is allowed`).to.deep.equal([]);
            expect(Object.keys(items).sort(), `${locale}.js: ids differ from release.js`)
              .to.deep.equal(release.items.map((item) => item.id).sort());

            release.items.forEach(({ id }) => {
              const where = `${release.version}/${locale}.js, ${id}`;
              expect(Object.keys(items[id]).sort(), where).to.deep.equal(['text', 'title']);
              expect(items[id].title, `${where}: title`).to.be.a('string');
              expect(items[id].text, `${where}: text`).to.be.a('string');
              expect(items[id].title.trim(), `${where}: title`).to.equal(items[id].title);
              expect(items[id].text.trim(), `${where}: text`).to.equal(items[id].text);
              expect(items[id].title.length, `${where}: title length`)
                .to.be.within(1, MAX_TITLE);
              expect(items[id].text.length, `${where}: text length`).to.be.within(1, MAX_TEXT);
            });
          });

          it('is plain text: no markup and no links', async () => {
            const { items } = await texts(release.version, locale);
            Object.entries(items).forEach(([id, item]) => {
              [item.title, item.text].forEach((value) => {
                expect(value, `${release.version}/${locale}.js, ${id}`)
                  .to.not.match(/[<>]|https?:|\]\(|`|\*\*|\n/);
              });
            });
          });

          it('is loaded by the registry with the structure of the release', async () => {
            const loaded = await loadRelease(release.version, locale);
            expect(loaded.version).to.equal(release.version);
            expect(loaded.locale).to.equal(locale);
            expect(loaded.items.map((item) => item.id))
              .to.deep.equal(release.items.map((item) => item.id));
            const source = (await texts(release.version, locale)).items;
            loaded.items.forEach((item, i) => {
              expect(item.title).to.equal(source[item.id].title);
              expect(item.text).to.equal(source[item.id].text);
              expect(item.edition).to.equal(release.items[i].edition);
              expect(item.docs).to.equal(release.items[i].docs);
            });
          });

          if (locale !== 'en') {
            it('is translated: no text is left as the English one', async () => {
              const english = (await texts(release.version, 'en')).items;
              const { items } = await texts(release.version, locale);
              release.items.forEach(({ id }) => {
                expect(items[id].text, `${release.version}/${locale}.js, ${id}: text`)
                  .to.not.equal(english[id].text);
                expect(items[id].title, `${release.version}/${locale}.js, ${id}: title`)
                  .to.not.equal(english[id].title);
              });
            });
          }
        });
      });
    });
  });
});
