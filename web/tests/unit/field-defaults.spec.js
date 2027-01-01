import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { expect } from 'chai';
import { createApp, h } from 'vue';
import * as components from 'vuetify/components';
import vuetify from '@/plugins/vuetify';

const FIELDS = ['VTextField', 'VTextarea', 'VSelect', 'VAutocomplete', 'VCombobox', 'VFileInput'];
const TAGS = /<v-(?:text-field|textarea|select|autocomplete|combobox|file-input)(?:\s+[^\s=>/]+(?:="[^"]*")?)*\s*\/?>/g;

// The classes of a field drawn with the Vuetify of the application (the shared test instance of
// setup.js has no defaults).
function drawnClasses(name, props) {
  const root = document.createElement('div');
  const app = createApp({
    render: () => h(components.VApp, () => h(components[name], props)),
  });
  app.use(vuetify);
  app.mount(root);
  const classes = [...root.querySelectorAll('.v-input, .v-field')]
    .flatMap((el) => [...el.classList]);
  app.unmount();
  return classes;
}

describe('field defaults', () => {
  FIELDS.forEach((name) => {
    it(`${name} is outlined and compact`, () => {
      expect(vuetify.defaults.value[name]).to.include({ variant: 'outlined', density: 'compact' });
      expect(drawnClasses(name, {}))
        .to.include.members(['v-field--variant-outlined', 'v-input--density-compact']);
    });

    it(`${name} can look otherwise`, () => {
      expect(drawnClasses(name, { variant: 'underlined', density: 'default' }))
        .to.include.members(['v-field--variant-underlined', 'v-input--density-default'])
        .and.not.include('v-field--variant-outlined');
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
