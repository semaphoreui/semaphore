alter table `runner` drop column `executor`;

alter table `task` drop column `execution_environment_pull_policy`;

alter table `task` drop column `execution_environment_image`;

alter table `task` drop column `execution_environment_name`;

alter table `task` drop column `execution_environment_id`;

alter table `project__template` drop column `execution_environment_disabled`;

{{if .Sqlite}}
drop index if exists `project__template__execution_environment_id`;
{{else}}
alter table `project__template` drop foreign key `project__template__execution_environment_fk`;

alter table `project` drop foreign key `project__default_execution_environment_fk`;
{{end}}

alter table `project__template` drop column `execution_environment_id`;

alter table `project` drop column `default_execution_environment_id`;

drop table `project__execution_environment`;
