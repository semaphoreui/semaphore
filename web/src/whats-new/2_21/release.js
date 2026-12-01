// What is new in Semaphore 2.21. The texts are in en.js and the files of the other languages.
//
// `edition` is the edition a feature requires; a feature without it is in every build.
// `feature` is the key the Upgrade control passes on: to the subscription dialog in a Pro
// build, to the address of the site in a community build.
export default {
  version: '2.21',
  items: [
    {
      id: 'ai-agents',
      icon: 'mdi-robot-outline',
      docs: 'https://semaphoreui.com/docs/user-guide/apps/ai-agents',
    },
    {
      id: 'managed-inventory',
      icon: 'mdi-format-list-bulleted-square',
      docs: 'https://semaphoreui.com/docs/user-guide/inventory#managed-inventory',
    },
    {
      id: 'built-in-help',
      icon: 'mdi-help-circle-outline',
    },
    {
      id: 'hosts',
      edition: 'pro',
      feature: 'hosts',
      icon: 'mdi-server-network',
      docs: 'https://semaphoreui.com/docs/user-guide/hosts',
    },
    {
      id: 'workflow-schedules',
      edition: 'pro',
      feature: 'workflow_schedules_management',
      icon: 'mdi-calendar-clock',
    },
  ],
};
