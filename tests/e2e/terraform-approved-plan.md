# Applying the approved Terraform plan

Cases stand alone: give each one its own copy of the fixture directory and its own template. Send
requests with the login cookie of the project owner. `<task ID>` is the `id` returned by
`POST /api/project/<project ID>/tasks`. Read the status from `GET /api/project/<project ID>/tasks/<task ID>`
and the log from `/raw_output` of the same path.

## Fixture

Community build, local runner, `terraform` 1.5 or later in `PATH` of the server, an empty project,
role Owner.

1. In a new directory `<repo>` readable by the server create `main.tf`:

   ```hcl
   variable "color" {}
   resource "terraform_data" "r" { input = "${var.color}-planned" }
   ```

2. Create a key `none` of type `none`, a local repository `<repo>`, a `terraform-workspace` inventory
   `default`, and a variable group with extra variables `{"color": "blue"}`.
3. Create a Terraform template with these resources, no CLI args, and auto approve off.

Poll the status until the expected one, for at most 40 seconds. A timeout or another final status is a
failure; record the status and the log. "The applied value" is `input` of `terraform_data.r` in
`<repo>/terraform.tfstate`. `<plans>` is `<tmp_path>/project_<project ID>/terraform_plan_*`.

## 1. The confirmed plan is applied even if the code changes

1. Run the template. The status becomes `waiting_confirmation`, and `<plans>` matches one directory with mode `0700`.
2. In `<repo>/main.tf` replace `planned` with `changed`.
3. `POST /api/project/<project ID>/tasks/<task ID>/confirm`. The status becomes `success`.
4. The applied value is `blue-planned`. `<plans>` matches nothing.

## 2. A plan is refused if the state has changed

1. Run the template and wait for `waiting_confirmation`.
2. In `<repo>` run `terraform apply -auto-approve -var color=other`. It succeeds.
3. Confirm the task. The status becomes `error`, and the log contains `Saved plan is stale`.
4. The applied value is still `other-planned`. `<plans>` matches nothing.

## 3. A rejected plan is not applied

1. Run the template and wait for `waiting_confirmation`.
2. `POST /api/project/<project ID>/tasks/<task ID>/reject`. The status becomes `error`.
3. `<repo>/terraform.tfstate` does not exist. `<plans>` matches nothing.

## 4. Arguments per stage keep working

Repeat case 1 with each value of the template's `arguments`. The result is the same.

| `arguments` |
| --- |
| `{"plan":["-out=tfplan"],"apply":["tfplan"]}` (the file `<repo>/tfplan` is used, `<plans>` matches nothing) |
| `{"apply":["-parallelism=1"]}` |

## 5. Auto approve applies without a confirmation

1. Set auto approve on in the template and run it. The status becomes `success` without `waiting_confirmation`.
2. The applied value is `blue-planned`. `<plans>` matches nothing.
