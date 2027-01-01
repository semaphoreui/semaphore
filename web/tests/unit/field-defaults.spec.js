import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { expect } from 'chai';
import vuetify from '@/plugins/vuetify';

const FIELDS = ['VTextField', 'VTextarea', 'VSelect', 'VAutocomplete', 'VCombobox', 'VFileInput'];
const TAGS = /<v-(?:text-field|textarea|select|autocomplete|combobox|file-input)(?:\s+[^\s=>/]+(?:="[^"]*")?)*\s*\/?>/g;

describe('field defaults', () => {
  FIELDS.forEach((name) => {
    it(`${name} is outlined and compact`, () => {
      expect(vuetify.defaults.value[name]).to.include({ variant: 'outlined', density: 'compact' });
    });
  });

  it('are not repeated on the fields', () => {
    const src = path.resolve(__dirname, '../../src');
    const repeats = readdirSync(src, { recursive: true })
      .filter((file) => file.endsWith('.vue'))
      .filter((file) => (readFileSync(path.join(src, file), 'utf8').match(TAGS) || [])
        .some((tag) => /\s(variant="outlined"|density="compact")/.test(tag)));
    expect(repeats).to.deep.equal([]);
  });
});
