{{if .Mysql}}
alter table `project__template` drop foreign key `project__template__harness_key_fk`;

drop index `project__template__harness_key_id` on `project__template`;
{{else if .Postgresql}}
alter table `project__template` drop foreign key `project__template__harness_key_fk`;

drop index if exists `project__template__harness_key_id`;
{{else}}
drop index if exists `project__template__harness_key_id`;
{{end}}

alter table `project__template` drop column `harness_key_id`;
