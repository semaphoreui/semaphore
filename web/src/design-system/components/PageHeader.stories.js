import PageHeader from './PageHeader.vue';

export default {
  title: 'Design system/PageHeader',
  component: PageHeader,
  args: { testId: 'keys', title: 'Key Store' },
};

const withActions = (args) => ({
  components: { PageHeader },
  setup: () => ({ args }),
  template: `
    <PageHeader v-bind="args">
      <v-btn color="primary" variant="elevated">New Key</v-btn>
    </PageHeader>
  `,
});

// The menu button shows on a screen narrower than 960 px.
export const Default = { render: withActions };
export const TitleOnly = {};
// A page outside a project.
export const Back = { args: { back: true, title: 'Users' }, render: withActions };
export const Breadcrumbs = {
  args: { title: undefined, titleClass: 'breadcrumbs' },
  render: (args) => ({
    components: { PageHeader },
    setup: () => ({ args }),
    template: `
      <PageHeader v-bind="args">
        <template v-slot:title>
          <a class="breadcrumbs__item breadcrumbs__item--link" href="#">Task Templates</a>
          <v-icon>mdi-chevron-right</v-icon>
          <span class="breadcrumbs__item">Deploy</span>
        </template>
      </PageHeader>
    `,
  }),
};
