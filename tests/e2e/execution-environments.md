# Execution environments

Run the cases in order, they share the fixture. Cases 1–4 change only what they say. To read the
result of a task, open it from the template page and wait for `Success` or `Failed`.

## Fixture

English UI, a Pro build with the **Execution environments** feature, one Docker host that serves as
the runner and the registry. The server runs with
`SEMAPHORE_USE_REMOTE_RUNNER=true`, so no task runs on the server itself. Sign in as an administrator who owns the project. No runner is started
yet.

1. Start a registry on the Docker host at `127.0.0.1:5000` that asks for the login `robot` with the
   password `s3cretpw` (`registry:2` with an htpasswd file). Build `127.0.0.1:5000/acme/job:1` from
   the two lines below, push it, and remove it from the Docker host with `docker rmi`.

   ```dockerfile
   FROM semaphoreui/job:latest
   USER root
   RUN echo private-registry-image > /etc/ee-marker
   USER nobody:0
   ```

   Build `acme/runner-default:1` on the Docker host in the same way, with `runner-default-image` in
   `/etc/ee-marker`, and do not push it. It is the image of the runner: `image` in the `docker`
   section of its configuration.

2. Create a Git repository that the runner can clone, with one file `deploy.sh` on the branch `main`:

   ```bash
   echo "WHERE=$(cat /etc/ee-marker 2>/dev/null || echo no-marker)"
   ```

3. Create a project and the keys **registry** (Login with password, `robot` / `s3cretpw`), **wrong**
   (Login with password, `robot` / `nope`), **none** (None) and **deleted** (None). Record the ID of
   **deleted** as `D` and delete the key. Register the repository with the key
   **none**.
4. On **Execution Environments** create:

   | Name | Image | Pull policy | Registry credential |
   | --- | --- | --- | --- |
   | `private` | `127.0.0.1:5000/acme/job:1` | As set on the runner | registry |
   | `wrong password` | `127.0.0.1:5000/acme/job:1` | Always | wrong |
   | `default` | `semaphoreui/job:latest` | As set on the runner | empty |

5. Create Bash templates with the script `deploy.sh`:

   | Template | Execution environment |
   | --- | --- |
   | `own` | private |
   | `wrong` | wrong password |
   | `inherit` | Default (not set) |
   | `none` | Do not use |

Unless a step says otherwise, a task that does not reach its status within two minutes is a failure:
record its status and the last lines of its log.

## 1. A task with an environment does not run on a host

1. Start one runner with the executor `local` and make it a default runner. Run `none`. It reaches
   `Success`.
2. Run `own`. It reaches `Failed`. The log says
   `no runner can run the task in the execution environment "private"`.
3. Open **Dashboard → Settings**. Choose `default` in **Default execution environment** and save. The
   request is refused with HTTP `400`; after a reload the field is empty.
4. Stop and delete the runner.

## 2. The environment decides the image

1. Start one runner with the executor `docker` and make it a default runner. Run `own`. It reaches
   `Success`. The log contains `docker: pulling image 127.0.0.1:5000/acme/job:1` and
   `WHERE=private-registry-image`, and does not contain `s3cretpw`.
2. Run `inherit`. The log contains `WHERE=runner-default-image`. The details of the task name no
   environment.
3. Choose `default` in **Default execution environment** of the project settings and save. The page
   **Execution Environments** marks `default` with **Default**. Run `inherit`: the task records the
   environment `default`. Run `none`: it records none.
4. Run `docker ps -a` and `docker volume ls`. No container or volume named `semaphore-*` is left.

## 3. A wrong credential fails the task and says why

1. Run `wrong`. It reaches `Failed`. The log contains
   `docker executor: pull image 127.0.0.1:5000/acme/job:1` and `401 Unauthorized`, and does not
   contain `nope`.
2. Run `own` again. It still reaches `Success`.
3. Create the environment `missing` with the image `acme/missing:1` and the pull policy **Never**, and
   a template with it. Run it. It reaches `Failed`, and the log contains `No such image`.

## 4. What is in use is not deleted

1. On **Execution Environments** press the delete button of `private`. The dialog
   **Can't delete the execution environment** lists the template `own`.
2. `DELETE /api/project/<project ID>/execution_environments/<ID of private>` answers `400` with
   `the execution environment is in use`. The same request for `default` answers the same.
3. Delete the key **registry**. It is refused and remains in the Key Store.

## 5. The API refuses wrong values

Send `POST /api/project/<project ID>/execution_environments` with the name `x1` and the image
`a/b:1`, changed as the table says. Every answer is `400` and no record appears in the list.

| Change | `error` |
| --- | --- |
| name `private` | `execution environment with name private already exists` |
| empty name | `execution environment name can not be empty` |
| empty image | `execution environment image can not be empty` |
| image `a b`, and image `-v/x` | `image must be a container image reference, for example registry.example.com/team/image:tag` |
| `pull_policy` is `sometimes` | `pull policy must be always, if-not-present or never` |
| `registry_key_id` is the key **none** | `the registry credential must be a login with password` |
| `registry_key_id` is `D` | `the registry credential is not found in the project` |

Then send `PUT .../<ID of private>` with the name `private`, the image `localhost:5001/acme/job:1` and
the `registry_key_id` of **registry**. The answer is `400`, the error names `registry_key_confirmed`,
and the environment keeps its image.

## 6. A role that only runs tasks can not change environments

1. Add a user with the role **Task Runner** and sign in as that user.
2. `GET` of the list answers `200`. `POST` to the list, and `PUT` and `DELETE` of `private`, answer
   `403`.
3. `PUT /api/project/<project ID>` with `default_execution_environment_id` answers `403`. The
   default is unchanged.

## 7. Cleanup

1. Sign in as the administrator again. Stop the runner and delete it on **Runners**.
2. Stop and remove the registry container, and remove the images `127.0.0.1:5000/acme/job:1` and
   `acme/runner-default:1`.
3. Delete the project and the user of case 6. The project is no longer in the list.
