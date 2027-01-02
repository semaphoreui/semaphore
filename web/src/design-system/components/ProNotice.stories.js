import ProNotice from './ProNotice.vue';

export default {
  title: 'Design system/ProNotice',
  component: ProNotice,
  args: { feature: 'audit_log_filters' },
  render: (args) => ({
    components: { ProNotice },
    setup: () => ({ args }),
    template: `
      <ProNotice v-bind="args">
        Filters of the audit log are only available for <b>PRO</b> users.
      </ProNotice>
    `,
  }),
};

export const CanUpgrade = { args: { canUpgrade: true } };
export const ContactAdmin = { args: { canUpgrade: false } };
