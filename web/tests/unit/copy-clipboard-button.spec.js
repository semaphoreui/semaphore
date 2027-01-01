import './setup';
import { expect } from 'chai';
import { mount } from '@vue/test-utils';
import {
  afterEach, beforeEach, describe, it, vi,
} from 'vitest';
import EventBus from '@/event-bus';
import i18n from '@/plugins/i18';
import CopyClipboardButton from '@/design-system/components/CopyClipboardButton.vue';

describe('CopyClipboardButton', () => {
  let messages;
  const onSnackbar = (e) => messages.push(e);

  beforeEach(() => {
    messages = [];
    EventBus.$on('i-snackbar', onSnackbar);
  });

  afterEach(() => {
    EventBus.$off('i-snackbar', onSnackbar);
    delete document.execCommand;
  });

  const button = (props) => mount(CopyClipboardButton, {
    props: { text: 'token', ...props }, global: { plugins: [i18n] },
  });

  it('copies the text and reports it', async () => {
    const wrapper = button({ successMessage: 'Copied' });
    let copied;
    document.execCommand = vi.fn(() => {
      copied = wrapper.get('[data-testid="copyButton-buffer"]').element.value;
      return true;
    });
    await wrapper.get('[data-testid="copyButton"]').trigger('click');
    expect(copied).to.equal('token');
    expect(messages).to.deep.equal([{ color: 'success', text: 'Copied' }]);
  });

  it('reports a browser that refuses to copy', async () => {
    document.execCommand = () => false;
    await button().get('[data-testid="copyButton"]').trigger('click');
    expect(messages).to.have.length(1);
    expect(messages[0].color).to.equal('error');
  });
});
