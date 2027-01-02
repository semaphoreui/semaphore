---
form: src/components/ExecutionEnvironmentForm.vue
---

# Execution environment

A container image with the tools the tasks need, under a name. A template chooses an environment, or
takes the default of the project. Claude and Codex templates do not take the default. Tasks run in
containers only on runners with the Docker or Kubernetes executor.

## Name {#executionEnvironment-name}

The name the environment is listed under, unique in the project. The field is required.

## Description {#executionEnvironment-description}

What the environment is for, shown in the list under its name.

## Image {#executionEnvironment-image}

The image the task container is started from, for example `quay.io/ansible/awx-ee:24.6.1`. The field
is required.

Without a tag or a digest the image is `latest`, which can change between two tasks, so give a
version. A change applies to new tasks only: a task keeps the image it was created with.

## Pull policy {#executionEnvironment-pullPolicy}

When the runner pulls the image: **Always** before every task, **If not present** on the runner, or
**Never**. **As set on the runner** leaves the choice to the configuration of the runner. With
Docker, `always` or `never` in that configuration wins over this field.

A copy of a private image that is already on a shared runner can be used by other projects whatever
is chosen here. To prevent that on Docker, set the policy `always` in the configuration of the
runner.

## Registry credential {#executionEnvironment-registryKeyId}

A **Login with password** key of this project the runner logs in to the registry with. Leave the
field empty for a public image.

When the image moves to another registry, the key is cleared, so that the password does not go to a
different host.
