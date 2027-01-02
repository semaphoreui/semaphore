import CopyClipboardButton from './CopyClipboardButton.vue';

// The button reports the result with the `i-snackbar` event; the application shows the message,
// the catalogue does not.
export default {
  title: 'Design system/CopyClipboardButton',
  component: CopyClipboardButton,
  args: { text: 'semaphore runner start' },
};

export const Default = {};
export const Large = { args: { large: true } };
export const Coloured = { args: { color: 'primary' } };
