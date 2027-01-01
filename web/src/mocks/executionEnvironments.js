// A stand-in for the server part of execution environments, which does not exist yet: it answers
// their requests in the browser and adds their fields to the answers of the real server, which
// serves everything else. The state is kept in the localStorage of the browser.
//
// On only in a dev server or a build started with VUE_APP_MOCK_EXECUTION_ENVIRONMENTS=1 (see
// main.js); without it this file is not in the build. To connect the real server, delete this
// file, its import in main.js and the variable in vite.config.mjs: the pages need no change, they
// already send these requests.
import axios, { AxiosError } from 'axios';
import { PULL_POLICIES, isImageReference } from '@/lib/executionEnvironments';

const STORAGE_KEY = 'mock_execution_environments';

const API = /^\/?api\/(?:project\/(\d+)\/)?execution_environments(?:\/(\d+)(\/refs)?)?$/;

const TEMPLATE_KEYS = ['execution_environment_id', 'execution_environment_disabled'];

function emptyState() {
  return {
    nextId: 1, environments: [], projects: {}, templates: {}, licensed: true,
  };
}

function load() {
  try {
    return { ...emptyState(), ...JSON.parse(localStorage.getItem(STORAGE_KEY)) };
  } catch (e) {
    return emptyState();
  }
}

function save(state) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
}

function parse(data) {
  return typeof data === 'string' ? JSON.parse(data) : data;
}

function pathOf(config) {
  return new URL(config.url, 'http://mock/').pathname;
}

function reply(config, status, data = null) {
  const response = {
    data, status, statusText: String(status), headers: {}, config,
  };
  if (status >= 400) {
    throw new AxiosError(`Request failed with status code ${status}`, null, config, null, response);
  }
  return response;
}

function visibleTo(state, projectId) {
  return state.environments.filter((env) => (projectId == null
    ? env.project_id == null
    : env.project_id === projectId || env.project_id == null))
    .map((env) => (projectId == null
      ? env
      : { ...env, project_default: state.projects[projectId] === env.id }));
}

function validationError(state, env) {
  if (!env.name?.trim()) return 'Name is required';
  if (!isImageReference(env.image)) return 'Invalid image reference';
  if (env.pull_policy != null && !PULL_POLICIES.includes(env.pull_policy)) {
    return 'Invalid pull policy';
  }
  if (env.project_id == null && env.registry_key_id != null) {
    return 'A global execution environment can not have a registry credential';
  }
  if (state.environments.some((other) => other.id !== env.id
    && other.project_id === env.project_id && other.name === env.name)) {
    return 'An execution environment with this name already exists';
  }
  return null;
}

// The fields a client may set, with the place of the record taken from the address.
function fromRequest(data, projectId) {
  return {
    project_id: projectId,
    name: data.name,
    description: data.description || '',
    image: data.image,
    pull_policy: data.pull_policy || null,
    registry_key_id: data.registry_key_id || null,
    system_default: projectId == null && !!data.system_default,
  };
}

export function createMock(realAdapter) {
  async function refsOf(state, env, config, projectId) {
    const templateIds = Object.keys(state.templates)
      .filter((id) => state.templates[id].execution_environment_id === env.id).map(Number);
    const get = (url) => realAdapter({
      ...config, method: 'get', url, data: undefined,
    }).then((res) => parse(res.data));

    if (projectId == null) {
      const ids = new Set(templateIds.map((id) => state.templates[id].project_id));
      Object.keys(state.projects).filter((id) => state.projects[id] === env.id)
        .forEach((id) => ids.add(Number(id)));
      const projects = ids.size === 0 ? [] : await get('/api/projects');
      return {
        projects: projects.filter((p) => ids.has(p.id)).map(({ id, name }) => ({ id, name })),
      };
    }

    const templates = templateIds.length === 0 ? [] : await get(`/api/project/${projectId}/templates`);
    const project = state.projects[projectId] === env.id
      ? [await get(`/api/project/${projectId}`)] : [];
    return {
      templates: templates.filter((t) => templateIds.includes(t.id))
        .map(({ id, name }) => ({ id, name })),
      projects: project.map(({ id, name }) => ({ id, name })),
    };
  }

  async function serve(config, projectId, id, refs) {
    const state = load();
    const method = (config.method || 'get').toLowerCase();

    if (id == null) {
      if (method === 'get') {
        return reply(config, 200, visibleTo(state, projectId));
      }
      const env = { id: state.nextId, ...fromRequest(parse(config.data), projectId) };
      const error = validationError(state, env);
      if (error) return reply(config, 400, { error });
      state.nextId += 1;
      state.environments.push(env);
      save(state);
      return reply(config, 201, env);
    }

    const env = visibleTo(state, projectId).find((x) => x.id === id);
    if (!env) return reply(config, 404, { error: 'Execution environment not found' });
    if (refs) return reply(config, 200, await refsOf(state, env, config, projectId));
    if (method === 'get') return reply(config, 200, env);

    // A global environment is read only for a project.
    if (env.project_id !== projectId) {
      return reply(config, 403, { error: 'A global execution environment is managed by an administrator' });
    }

    if (method === 'delete') {
      if (env.system_default) {
        return reply(config, 400, { error: 'The system default can not be deleted. Choose another default first.' });
      }
      const used = Object.values(await refsOf(state, env, config, projectId));
      if (used.some((list) => list.length > 0)) {
        return reply(config, 400, { error: 'The execution environment is in use' });
      }
      state.environments = state.environments.filter((x) => x.id !== id);
      save(state);
      return reply(config, 204);
    }

    const next = { id, ...fromRequest(parse(config.data), projectId) };
    const error = validationError(state, next);
    if (error) return reply(config, 400, { error });
    state.environments = state.environments.map((x) => {
      if (x.id === id) return next;
      return next.system_default ? { ...x, system_default: false } : x;
    });
    save(state);
    return reply(config, 204);
  }

  function withTemplate(state, template) {
    const own = state.templates[template.id] || {};
    return {
      ...template,
      execution_environment_id: own.execution_environment_id ?? null,
      execution_environment_disabled: !!own.execution_environment_disabled,
    };
  }

  // What a task ran in. The real server copies it to the task when the task is created; here it is
  // worked out from the current choice of the template.
  function withTask(state, task, projectId) {
    const template = state.templates[task.template_id] || {};
    if (template.execution_environment_disabled) return task;
    const all = visibleTo(state, projectId);
    const env = all.find((x) => x.id === template.execution_environment_id)
      || all.find((x) => x.project_default)
      || all.find((x) => x.system_default);
    return env ? {
      ...task,
      execution_environment_id: env.id,
      execution_environment_name: env.name,
      execution_environment_image: env.image,
      execution_environment_pull_policy: env.pull_policy,
    } : task;
  }

  function saveTemplate(projectId, id, sent) {
    const state = load();
    state.templates[id] = {
      project_id: projectId,
      execution_environment_id: sent.execution_environment_id ?? null,
      execution_environment_disabled: !!sent.execution_environment_disabled,
    };
    save(state);
  }

  async function extend(config, path) {
    const method = (config.method || 'get').toLowerCase();
    const project = /^\/api\/project\/(\d+)$/.exec(path);
    const resource = /^\/api\/project\/(\d+)\/(templates|tasks|keys)(?:\/(\d+))?(\/refs)?$/.exec(path);
    const projectId = Number((project || resource || [])[1]);

    const write = method === 'post' || method === 'put';
    const sent = write && (project || resource?.[2] === 'templates') ? parse(config.data) : null;
    let request = config;
    if (sent) {
      const rest = { ...sent };
      [...TEMPLATE_KEYS, 'default_execution_environment_id'].forEach((key) => delete rest[key]);
      request = { ...config, data: JSON.stringify(rest) };
    }

    const response = await realAdapter(request);
    const edit = (fn) => {
      const data = parse(response.data);
      return { ...response, data: Array.isArray(data) ? data.map(fn) : fn(data) };
    };

    if (path === '/api/info' && method === 'get') {
      const { licensed } = load();
      return edit((info) => ({
        ...info, features: { ...info.features, execution_environments: licensed },
      }));
    }

    if (project) {
      if (sent && 'default_execution_environment_id' in sent) {
        const state = load();
        state.projects[projectId] = sent.default_execution_environment_id ?? null;
        save(state);
      }
      return method === 'get' ? edit((p) => ({
        ...p, default_execution_environment_id: load().projects[projectId] ?? null,
      })) : response;
    }

    if (resource) {
      const [, , kind, id, refs] = resource;
      if (kind === 'templates' && !refs) {
        if (sent && TEMPLATE_KEYS.some((key) => key in sent)) {
          saveTemplate(projectId, id || parse(response.data).id, sent);
          return id ? response : edit((t) => withTemplate(load(), t));
        }
        if (method === 'get') return edit((t) => withTemplate(load(), t));
        if (method === 'delete' && id) {
          const state = load();
          delete state.templates[id];
          save(state);
        }
      }
      if (kind === 'tasks' && id && !refs && method === 'get') {
        return edit((task) => withTask(load(), task, projectId));
      }
      if (kind === 'keys' && refs) {
        const used = load().environments.filter((env) => env.registry_key_id === Number(id))
          .map(({ id: envId, name }) => ({ id: envId, name }));
        return edit((r) => ({ ...r, execution_environments: used }));
      }
    }

    return response;
  }

  return async (config) => {
    const path = pathOf(config);
    const own = API.exec(path);
    if (own) {
      const [projectId, id] = [own[1], own[2]].map((x) => (x ? Number(x) : null));
      return serve(config, projectId, id, !!own[3]);
    }
    return extend(config, path);
  };
}

export default function installExecutionEnvironmentsMock() {
  axios.defaults.adapter = createMock(axios.getAdapter(axios.defaults.adapter));
}
