// What is new in Semaphore 2.21. The texts are in en.js and the files of the other languages,
// the screenshot of a feature is images/<id>.webp.
//
// `edition` is the edition a feature requires; a feature without it is in every build.
// `feature` is the key the Upgrade button passes on to the subscription dialog, and the key in
// `features` of GET /api/info: a feature switched on there is not offered for upgrade.
export default {
  version: '2.21',
  items: [
    {
      id: 'ai-agents',
      docs: 'https://semaphoreui.com/docs/user-guide/apps/ai-agents',
    },
    {
      id: 'managed-inventory',
      docs: 'https://semaphoreui.com/docs/user-guide/inventory#managed-inventory',
    },
    {
      id: 'built-in-help',
    },
    {
      id: 'hosts',
      edition: 'pro',
      feature: 'hosts',
      docs: 'https://semaphoreui.com/docs/user-guide/hosts',
    },
    {
      id: 'workflow-schedules',
      edition: 'pro',
      feature: 'workflow_schedules_management',
    },
  ],
};
