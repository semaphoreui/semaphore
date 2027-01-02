import fs from 'node:fs';
import path from 'node:path';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import IconButton from '@/design-system/components/IconButton.vue';

const SRC = path.resolve(__dirname, '../../src');

function vueFiles(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const file = path.join(dir, entry.name);
    if (entry.isDirectory()) return vueFiles(file);
    return entry.name.endsWith('.vue') ? [file] : [];
  });
}

describe('IconButton', () => {
  const button = (props, options) => mount(IconButton, {
    props: { icon: 'mdi-pencil', label: 'Edit', ...props }, ...options,
  });

  it('names itself for a screen reader and on hover', () => {
    const wrapper = button();
    expect(wrapper.attributes('aria-label')).to.equal('Edit');
    expect(wrapper.attributes('title')).to.equal('Edit');
    expect(wrapper.get('.v-icon').classes()).to.contain('mdi-pencil');
    expect(wrapper.classes()).to.contain('v-btn--variant-text');
  });

  it('leaves the hover text to a tooltip', () => {
    const wrapper = button({ noTitle: true });
    expect(wrapper.attributes('aria-label')).to.equal('Edit');
    expect(wrapper.attributes('title')).to.equal(undefined);
  });

  it('passes the rest to the button', async () => {
    let clicks = 0;
    const wrapper = button({}, {
      attrs: { variant: 'flat', onClick: () => { clicks += 1; } },
      slots: { default: '<i class="own-icon" />' },
    });
    await wrapper.trigger('click');
    expect(clicks).to.equal(1);
    expect(wrapper.classes()).to.contain('v-btn--variant-flat');
    expect(wrapper.find('.own-icon').exists()).to.equal(true);
    expect(wrapper.find('.v-icon').exists()).to.equal(false);
  });

  // A `v-btn` with an icon and no text has no name unless someone remembers it.
  it('is the only icon button of the interface', () => {
    const own = vueFiles(SRC).filter((file) => {
      const tags = fs.readFileSync(file, 'utf8').match(/<v-btn\b(?:"[^"]*"|[^">])*>/g) || [];
      return tags.some((tag) => /\s:?icon(?=[\s=/>])/.test(tag.replace(/"[^"]*"/g, '""')));
    }).map((file) => path.relative(SRC, file));
    expect(own).to.deep.equal([path.join('design-system', 'components', 'IconButton.vue')]);
  });
});
