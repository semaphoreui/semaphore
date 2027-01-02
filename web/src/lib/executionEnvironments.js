// Execution environments: a container image the tasks run in, with its pull policy and the
// credential of its registry. What the interface expects of the server is written down in
// AGENTS/work/runners-and-execution/execution-environments.md.

// An empty policy (null) leaves the choice to the configuration of the runner.
export const PULL_POLICIES = Object.freeze(['always', 'if-not-present', 'never']);

// What a template runs in, as one value of a select: these two, or the id of an environment.
export const TEMPLATE_DEFAULT = 'default';
export const TEMPLATE_NONE = 'none';

/**
 * @param {string|null|undefined} policy
 * @returns {string} the key of its name in src/lang
 */
export function pullPolicyKey(policy) {
  return {
    always: 'executionEnvironment_pullAlways',
    'if-not-present': 'executionEnvironment_pullIfNotPresent',
    never: 'executionEnvironment_pullNever',
  }[policy] || 'executionEnvironment_pullRunner';
}

const DEFAULT_REGISTRY = 'docker.io';
const DEFAULT_REGISTRY_ALIASES = Object.freeze(['index.docker.io', 'registry-1.docker.io']);

// The grammar of github.com/distribution/reference, with the repository in lower case.
const LABEL = '[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?';
const HOST = `(?:${LABEL}(?:\\.${LABEL})*|\\[[a-fA-F0-9:]+\\])(?::[0-9]+)?`;
const COMPONENT = '[a-z0-9]+(?:(?:\\.|_|__|-+)[a-z0-9]+)*';
const IMAGE = new RegExp(
  `^(?:${HOST}/)?${COMPONENT}(?:/${COMPONENT})*(?::[\\w][\\w.-]{0,127})?(?:@[a-z0-9]+:[a-f0-9]{32,})?$`,
);

/**
 * Whether the server knows execution environments at all. The key is absent in the features of a
 * server without them, and false where the plan does not include them.
 *
 * @param {object|null|undefined} features `features` of GET /api/info
 * @returns {boolean}
 */
export function hasExecutionEnvironments(features) {
  return features?.execution_environments !== undefined;
}

/**
 * @param {string|null|undefined} image
 * @returns {boolean} whether the text is a reference to a container image
 */
export function isImageReference(image) {
  return IMAGE.test(image || '');
}

/**
 * The registry an image is pulled from, by the rule of Docker: the part before the first slash is
 * a host only when it has a dot, a port or an upper case letter, or is `localhost`.
 *
 * @param {string|null|undefined} image
 * @returns {string}
 */
export function imageRegistry(image) {
  const [host, ...rest] = (image || '').trim().split('/');
  if (rest.length > 0 && (/[.:A-Z]/.test(host) || host === 'localhost')) {
    const registry = host.toLowerCase();
    return DEFAULT_REGISTRY_ALIASES.includes(registry) ? DEFAULT_REGISTRY : registry;
  }
  return DEFAULT_REGISTRY;
}

/**
 * @param {string|null|undefined} image
 * @returns {boolean} whether neither a tag nor a digest is given, so that the tag is `latest`
 */
export function isImageTagMissing(image) {
  const name = (image || '').split('/').pop();
  return name !== '' && !/[:@]/.test(name);
}

/**
 * @param {object} template
 * @returns {number|string} the id of its environment, TEMPLATE_NONE or TEMPLATE_DEFAULT
 */
export function templateChoice(template) {
  if (template.execution_environment_disabled) {
    return TEMPLATE_NONE;
  }
  return template.execution_environment_id ?? TEMPLATE_DEFAULT;
}

/**
 * The fields of a template for a choice made in its form.
 *
 * @param {number|string} choice
 * @returns {{ execution_environment_id: number|null, execution_environment_disabled: boolean }}
 */
export function templateFields(choice) {
  return {
    execution_environment_id: typeof choice === 'number' ? choice : null,
    execution_environment_disabled: choice === TEMPLATE_NONE,
  };
}

/**
 * The environment of the templates that choose none: the default of the project.
 *
 * @param {object[]} environments the environments of the project
 * @returns {object|null}
 */
export function inheritedEnvironment(environments) {
  return environments.find((env) => env.project_default) || null;
}
