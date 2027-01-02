# Execution environments

Status 2027-01-02: server, API, web interface and both container executors are written. An
environment is a named container image of a project with a pull policy and a registry credential.

Decided by the owner on 2027-01-01: environments belong to a project, there are no global ones; the
default of a project is chosen in the project settings; `template.executor_image` is gone, and a
migration makes one environment per unique image of a project.
⚠️ Chosen without the owner's explicit approval: the routes, the editions (Pro for Docker,
Enterprise for Kubernetes) and the refusal to run on a host.

## How the environment of a task is chosen

`TaskPool.applyExecutionEnvironment` runs for every new task, whatever started it, and overwrites
what the caller put into the fields: the environment of the template, else the default of the
project, else none. `execution_environment_disabled` on the template refuses the default. Agent
templates do not take the default: an agent needs its own command in the image.

The task keeps the name, the image and the pull policy of that moment. The credential is not
copied: it is read and decrypted when the task is sent to a runner, and the task fails if the
environment has moved to another registry since, so a password never goes to a foreign registry. For
the same reason a `PUT` that moves the image to another registry with the same `registry_key_id` is
refused without `registry_key_confirmed`, which the web form sends when the key is chosen again.

## Where such a task may run

- Never on the server and never on a local executor. Three places refuse: the choice of the runner
  (`services/tasks/execution_environment.go`), the server when it sends the job, and the runner
  itself (`services/runners/executor_factory.go`), which also refuses a job without the image.
- A runner reports its executor (`runner.executor`). A runner too old to report it is not chosen.
- A community build refuses such a task too (`containerExecutors` of the pool is false), so a move
  from Pro does not take tasks out of their containers. The way out is **Do not use**: the template
  form shows the field, and the project settings show the default, while the project still has them.
- A webhook runner that has not reported its executor is called: it polls only when called.
- The executors do not check the license: with an expired one existing environments keep working and
  can be read and deleted, not created or changed.

## Executors (`pro_impl/services/tasks/{docker,k8s}`)

- Docker: `always` and `never` of the runner win over the environment; the credential goes only
  with the pull of the environment image, never with the image of the runner or the helper.
- Kubernetes: the credential becomes a temporary `<pod>-registry` Secret, deleted with the pod.
  `ErrImagePull` gets one minute, an invalid name fails at once.
- ⚠️ With `if-not-present` an image already on the Docker host is used without checking the
  credential, and the policy is of one environment: another project can choose it for the same image.
  Only `always` in the configuration of a shared Docker runner closes this.
- ⚠️ 2027-01-02: Kubernetes was checked with the fake client only, not on a cluster.

## Data

- Migration 2.21.23 adds the tables and columns, 2.21.24 converts `executor_image` and drops it. It
  writes a warning for each converted template, because one that ran on a host ignored the image
  before and fails now.
- An environment in use by a template or as the default, and a key in use by an environment, can not
  be deleted; `/refs` names the users.
- `project.default_execution_environment_id`: a `PUT` without the field keeps the value, `null`
  clears it. A template `PUT` without `execution_environment_id` clears it, like its other fields.
- `ValidateImage` (the grammar of the image) is called by the API only. The store and the restore take
  any text: the migration keeps what `executor_image` had, and such a project must stay restorable.
- Names are compared exactly, as the unique index does.
- Backup format version 9 holds the environments and refers to keys by name. In a Pro build a file
  with environments, or with an `executor_image` of an older version, is restored only with the feature.

## Web interface

`features.execution_environments` of `GET /api/info`: absent hides everything, `false` shows the Pro
offer and the existing environments, `true` is on. The menu item also needs a Pro build
(`VUE_APP_BUILD_TYPE=pro_*`). The routes are described in `api-docs.yml`.
