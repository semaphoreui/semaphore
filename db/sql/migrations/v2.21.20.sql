-- The secret with the LLM API key of an AI agent template. No "on delete" action: a secret in use can
-- not be deleted.
{{if .Sqlite}}
alter table `project__template` add `harness_key_id` int null references access_key (`id`);

create index `project__template__harness_key_id` on `project__template` (`harness_key_id`);
{{else}}
alter table `project__template` add `harness_key_id` int null;

create index `project__template__harness_key_id` on `project__template` (`harness_key_id`);

alter table `project__template` add constraint `project__template__harness_key_fk` foreign key (`harness_key_id`) references `access_key`(`id`);
{{end}}
