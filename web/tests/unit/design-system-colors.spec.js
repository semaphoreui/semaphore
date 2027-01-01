import { readdirSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { expect } from 'chai';
import themeColors from '@/design-system/tokens/colors';
import vuetify from '@/plugins/vuetify';

const TEXT_COLORS = ['primary', 'error', 'info', 'success', 'warning', 'pro'];

function luminance(color) {
  const hex = color.length === 4 ? color.replace(/[^#]/g, '$&$&') : color;
  const [r, g, b] = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a, b) {
  const [dark, light] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (light + 0.05) / (dark + 0.05);
}

describe('design system colours', () => {
  it('are named the same in both themes', () => {
    const names = ({ background, ...colors }) => Object.keys(colors).sort();
    expect(names(themeColors.light)).to.deep.equal(names(themeColors.dark));
  });

  TEXT_COLORS.forEach((name) => {
    it(`${name} is readable as text on the page in both themes`, () => {
      expect(contrast(themeColors.light[name], '#FFFFFF')).to.be.at.least(4.5);
      expect(contrast(themeColors.dark[name], themeColors.dark.background)).to.be.at.least(4.5);
    });
  });

  TEXT_COLORS.forEach((name) => {
    it(`${name} carries readable text when filled in the light theme`, () => {
      const { colors } = vuetify.theme.computedThemes.value.light;
      expect(contrast(colors[`on-${name}`], colors[name])).to.be.at.least(4.5);
    });
  });

  it('the Pro colour is written only in the tokens', () => {
    const src = path.resolve(__dirname, '../../src');
    const copies = readdirSync(src, { recursive: true })
      .filter((file) => /\.(vue|scss|js)$/.test(file))
      .filter((file) => !file.startsWith(path.join('design-system', 'tokens')))
      .filter((file) => /#f14668|#d6294f|348deg/i.test(readFileSync(path.join(src, file), 'utf8')));
    expect(copies).to.deep.equal([]);
  });
});
