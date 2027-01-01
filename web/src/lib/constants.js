// Output names: letters, digits, _ and -, not starting with a digit — the same
// pattern the server validates (db.IsValidWorkflowOutputName).
export const OUTPUT_KEY_PATTERN = /^[A-Za-z_][A-Za-z0-9_-]*$/;

export const TEMPLATE_TYPE_ICONS = {
  '': 'mdi-cog',
  build: 'mdi-wrench',
  deploy: 'mdi-arrow-up-bold-box',
};

export const TEMPLATE_TYPE_TITLES = {
  undefined: 'Task',
  '': 'Task',
  build: 'Build',
  deploy: 'Deploy',
};

export const TEMPLATE_TYPE_ACTION_TITLES = {
  undefined: 'Run',
  '': 'Run',
  build: 'Build',
  deploy: 'Deploy',
};

export const USER_PERMISSIONS = {
  readProject: 128,
  runProjectTasks: 1,
  updateProject: 2,
  manageProjectResources: 4,
  manageProjectUsers: 8,
  runWorkflows: 16,
  editWorkflows: 32,
  approveWorkflows: 64,
};

// Instance-wide permissions of a global role, as db.GlobalPermission. An admin holds all of them.
export const GLOBAL_PERMISSIONS = {
  manageUsers: 1,
  manageRoles: 2,
  manageSystem: 4,
  readAudit: 8,
  manageSubscription: 16,
};

export const USER_ROLES = [{
  slug: 'owner',
  builtin: true,
  name: 'Owner',
}, {
  slug: 'manager',
  builtin: true,
  name: 'Manager',
}, {
  slug: 'task_runner',
  builtin: true,
  name: 'Task Runner',
}, {
  slug: 'guest',
  builtin: true,
  name: 'Guest',
}];

export const MATCHER_TYPE_TITLES = {
  '': 'Matcher',
  body: 'Body',
  header: 'Header',
  always: 'Always',
};

export const MATCHER_TYPE_ICONS = {
  '': 'Matcher',
  body: 'mdi-page-layout-body',
  header: 'mdi-web',
  always: 'mdi-asterisk',
};

export const EXTRACT_VALUE_TYPE_TITLES = {
  '': 'ExtractValue',
  body: 'Body',
  header: 'Header',
};

export const EXTRACT_VALUE_TYPE_ICONS = {
  '': 'ExtractValue',
  body: 'mdi-page-layout-body',
  header: 'mdi-web',
};

export const EXTRACT_VALUE_BODY_DATA_TYPE_TITLES = {
  '': 'BodyDataType',
  json: 'JSON',
  str: 'String',
};

export const EXTRACT_VALUE_BODY_DATA_TYPE_ICONS = {
  '': 'BodyDataType',
  json: 'mdi-code-json',
  str: 'mdi-text',
};

export const APP_ICONS = {
  ansible: {
    icon: 'mdi-ansible',
    color: 'black',
    darkColor: 'white',
  },
  terraform: {
    icon: 'mdi-terraform',
    color: '#7b42bc',
    darkColor: '#7b42bc',
  },
  tofu: {
    icon: '$tofu',
    color: 'black',
    darkColor: 'white',
  },
  terragrunt: {
    icon: '$terragrunt',
    color: '#4b3b7a',
    darkColor: '#4b3b7a',
  },
  pulumi: {
    icon: '$pulumi',
    color: 'black',
    darkColor: 'white',
  },
  bash: {
    icon: 'mdi-bash',
    color: 'black',
    darkColor: 'white',
  },
  python: {
    icon: 'mdi-language-python',
  },
  powershell: {
    icon: 'mdi-powershell',
  },
  // AI agents: icons of the Material set, not the vendors' logos.
  claude: {
    icon: 'mdi-asterisk',
    color: '#D97757',
    darkColor: '#D97757',
  },
  codex: {
    icon: 'mdi-creation',
    color: 'black',
    darkColor: 'white',
  },
};

export const APP_SHORT_TITLE = {
  ansible: 'Ansible',
  terraform: 'Terraform',
  tofu: 'OpenTofu',
  terragrunt: 'Terragrunt',
  bash: 'Bash',
  pulumi: 'Pulumi',
  python: 'Python',
  powershell: 'PowerShell',
  claude: 'Claude Code',
  codex: 'Codex',
};

export const APP_TITLE = {
  ansible: 'Ansible Playbook',
  terraform: 'Terraform Code',
  tofu: 'OpenTofu Code',
  terragrunt: 'Terragrunt Code',
  bash: 'Bash Script',
  pulumi: 'Pulumi Code',
  python: 'Python Script',
  powershell: 'PowerShell Script',
  claude: 'Claude Code Agent',
  codex: 'Codex Agent',
};

// The apps which run an AI agent CLI (db.TemplateApp.IsAgent).
export const AGENT_APPS = ['claude', 'codex'];

// The apps whose inventory is a workspace the Inventory page creates and edits. Terragrunt is not
// among them: the server takes no `terragrunt-workspace` from the inventory API.
export const WORKSPACE_APPS = ['terraform', 'tofu'];

// The inventory types that are a workspace with a state in the HTTP backend of Semaphore; a
// Terragrunt one is made with its template and is listed with the others.
export const WORKSPACE_INVENTORY_TYPES = [
  'terraform-workspace', 'tofu-workspace', 'terragrunt-workspace',
];

// The apps whose template form has a column of their own options next to the common and the
// advanced ones; their template editor is the wide one. '' is an old Ansible template.
export const APPS_WITH_OPTIONS_COLUMN = ['', 'ansible', 'terraform', 'tofu', ...AGENT_APPS];

// The variable an agent CLI reads its API key from; the user adds it to a Variable Group of the
// template as a secret.
export const AGENT_API_KEY_VARS = {
  claude: 'ANTHROPIC_API_KEY',
  codex: 'OPENAI_API_KEY',
};

// What the prompt of an agent template can name in ${{ … }} (pkg/agentprompt): the variables
// and the secrets of the template's Variable Groups. Only the prompt kept in the template has
// them replaced; a prompt given by a task goes to the agent as it is written.
const promptExpression = (name) => `\${{ ${name} }}`;

export const AGENT_PROMPT_EXPRESSION = promptExpression('…');

export const AGENT_PROMPT_EXPRESSIONS = [
  promptExpression('vars.extra.NAME'),
  promptExpression('vars.env.NAME'),
  promptExpression('secrets.extra.NAME'),
  promptExpression('secrets.env.NAME'),
];

// The inventory of the agents: a list of MCP servers, one kind for every agent app.
export const MCP_INVENTORY = {
  type: 'mcp',
  title: 'MCP Inventory',
  icon: 'mdi-server-network',
};

export const APP_INVENTORY_TITLE = {
  ansible: 'Ansible Inventory',
  terraform: 'Terraform Workspace',
  tofu: 'OpenTofu Workspace',
  terragrunt: 'Terragrunt Workspace',
  claude: MCP_INVENTORY.title,
  codex: MCP_INVENTORY.title,
};

export const APP_INVENTORY_TYPES = {
  ansible: ['static', 'file', 'static-yaml', 'managed'],
  terraform: ['terraform-workspace'],
  tofu: ['tofu-workspace'],
  terragrunt: ['terragrunt-workspace'],
  claude: [MCP_INVENTORY.type],
  codex: [MCP_INVENTORY.type],
};

export const DEFAULT_APPS = Object.keys(APP_ICONS);

const BASE_FIELDS = {
  playbook: {
    label: 'playbookFilename',
  },
  inventory: {
    label: 'inventory2',
  },
  repository: {
    label: 'repository',
  },
  environment: {
    label: 'environment',
    optional: true,
  },
  git_branch: {
    label: 'branch',
  },
  allow_override_branch: {
    label: 'allow_override_branch',
  },
};

export const ANSIBLE_FIELDS = {
  ...BASE_FIELDS,
  vault: {
    label: 'vaultPassword2',
  },
  limit: {
    label: 'limit',
  },
  allow_override_limit: {
    label: 'allowLimitInTask',
  },
  allow_debug: {
    label: 'allowDebug',
  },
  tags: {
    label: 'tags',
  },
  skip_tags: {
    label: 'skipTags',
  },
  allow_override_tags: {
    label: 'tags',
  },
  allow_override_skip_tags: {
    label: 'skipTags',
  },
  skip_galaxy_install: {
    label: 'skipGalaxyInstall',
  },
  galaxy_role_args: {
    label: 'galaxyRoleArgs',
  },
  galaxy_collection_args: {
    label: 'galaxyCollectionArgs',
  },
  allow_override_skip_galaxy_install: {
    label: 'skipGalaxyInstall',
  },
  allow_override_inventory: {
    label: 'allowInventoryInTask',
  },
  hide_dry_run: {
    label: 'dryRun',
  },
  hide_diff: {
    label: 'diff',
  },
};

export const TERRAFORM_FIELDS = {
  ...BASE_FIELDS,
  playbook: {
    label: 'Subdirectory path (Optional)',
    optional: true,
    // The field names a directory, so the picker lists one level at a time.
    directories: true,
  },
  inventory: {
    label: 'Workspace (Optional)',
  },
  auto_approve: {
    label: 'auto_approve',
  },
  allow_auto_approve: {
    label: 'auto_approve',
  },
  allow_destroy: {
    label: 'auto_destroy',
  },
  allow_override_inventory: {
    label: 'allowInventoryInTask',
  },
  override_backend: {
    label: 'terraform_override_backend',
  },
  backend_filename: {
    label: 'terraform_backend_filename',
  },
};

export const UNKNOWN_APP_FIELDS = {
  ...BASE_FIELDS,
  playbook: {
    label: 'Script Filename *',
  },
  inventory: undefined,
};

// Pulumi runs a directory like the terraform family, but shares none of their
// other options, so only the path field is taken from them.
export const PULUMI_FIELDS = {
  ...UNKNOWN_APP_FIELDS,
  playbook: TERRAFORM_FIELDS.playbook,
};

// An AI agent works in a directory of the repository, like the terraform family, with the MCP
// servers of an mcp inventory; its prompt may be replaced by a task when the template allows it.
export const AGENT_FIELDS = {
  ...BASE_FIELDS,
  playbook: TERRAFORM_FIELDS.playbook,
  inventory: {
    label: 'mcpServersOptional',
    optional: true,
  },
  prompt: {
    label: 'agentPrompt',
  },
  allow_override_prompt: {
    label: 'agentPrompt',
  },
};

export const APP_FIELDS = {
  '': ANSIBLE_FIELDS,
  ansible: ANSIBLE_FIELDS,
  terraform: TERRAFORM_FIELDS,
  tofu: TERRAFORM_FIELDS,
  terragrunt: TERRAFORM_FIELDS,
  pulumi: PULUMI_FIELDS,
  claude: AGENT_FIELDS,
  codex: AGENT_FIELDS,
};

export const ROLE_PERMISSIONS = {
  default: [{
    permission: 128,
    label: 'canReadProject',
    color: 'grey',
    textColor: 'white',
  }, {
    permission: 1,
    label: 'canRunProjectTasks',
    color: 'blue',
    textColor: 'white',
  }, {
    permission: 2,
    label: 'canUpdateProject',
    color: 'green',
    textColor: 'white',
  }, {
    permission: 4,
    label: 'canManageProjectResources',
    color: 'orange',
    textColor: 'white',
  }, {
    permission: 8,
    label: 'canManageProjectUsers',
    color: 'red',
    textColor: 'white',
  }, {
    permission: 16,
    label: 'canRunWorkflows',
    color: 'teal',
    textColor: 'white',
  }, {
    permission: 32,
    label: 'canEditWorkflows',
    color: 'indigo',
    textColor: 'white',
  }, {
    permission: 64,
    label: 'canApproveWorkflows',
    color: 'deep-purple',
    textColor: 'white',
  }],
  template: [{
    permission: 128,
    label: 'canSeeTemplate',
    color: 'grey',
    textColor: 'white',
  }, {
    permission: 1,
    label: 'canRunTemplate',
    color: 'blue',
    textColor: 'white',
  }, {
    permission: 4,
    label: 'canEditTemplate',
    color: 'orange',
    textColor: 'white',
  }],
  workflow: [{
    permission: 128,
    label: 'canSeeWorkflow',
    color: 'grey',
    textColor: 'white',
  }, {
    permission: 16,
    label: 'canRunWorkflow',
    color: 'teal',
    textColor: 'white',
  }, {
    permission: 32,
    label: 'canEditWorkflow',
    color: 'indigo',
    textColor: 'white',
  }, {
    permission: 64,
    label: 'canApproveWorkflow',
    color: 'deep-purple',
    textColor: 'white',
  }],
  global: [{
    permission: GLOBAL_PERMISSIONS.manageUsers,
    label: 'canManageGlobalUsers',
    color: 'blue',
    textColor: 'white',
  }, {
    permission: GLOBAL_PERMISSIONS.manageRoles,
    label: 'canManageGlobalRoles',
    color: 'purple',
    textColor: 'white',
  }, {
    permission: GLOBAL_PERMISSIONS.manageSystem,
    label: 'canManageGlobalSystem',
    color: 'orange',
    textColor: 'white',
  }, {
    permission: GLOBAL_PERMISSIONS.readAudit,
    label: 'canReadGlobalAudit',
    color: 'green',
    textColor: 'white',
  }, {
    permission: GLOBAL_PERMISSIONS.manageSubscription,
    label: 'canManageGlobalSubscription',
    color: 'pink',
    textColor: 'white',
  }],
};
