{{if .Sqlite}}
alter table `access_key` add `mcp_id` int null references project__inventory_mcp (`id`) on delete cascade;
{{else}}
alter table `access_key` add `mcp_id` int null;

alter table `access_key` add constraint `access_key__mcp_fk` foreign key (`mcp_id`) references `project__inventory_mcp`(`id`) on delete cascade;
{{end}}

create unique index `access_key__mcp_id` on `access_key` (`mcp_id`);

-- A secret may be shared by several servers or used elsewhere, so each server gets its own copy and
-- the secret stays in the Key Store.
insert into `access_key` (`name`, `type`, `project_id`, `secret`, `source_storage_id`, `source_storage_key`, `source_storage_type`, `owner`, `mcp_id`)
select m.`name`, k.`type`, k.`project_id`, k.`secret`, k.`source_storage_id`, k.`source_storage_key`, k.`source_storage_type`, 'mcp', m.`id`
from `project__inventory_mcp` m
join `access_key` k on k.`id` = m.`token_key_id`;

{{if .Mysql}}
alter table `project__inventory_mcp` drop foreign key `project__inventory_mcp__token_key_fk`;

drop index `project__inventory_mcp__token_key_id` on `project__inventory_mcp`;
{{else if .Postgresql}}
alter table `project__inventory_mcp` drop foreign key `project__inventory_mcp__token_key_fk`;

drop index if exists `project__inventory_mcp__token_key_id`;
{{else}}
drop index if exists `project__inventory_mcp__token_key_id`;
{{end}}

alter table `project__inventory_mcp` drop column `token_key_id`;
