-- The token of an MCP server becomes an ordinary secret of the project the server refers to, instead
-- of an access key with owner "mcp" that refers to the server. No "on delete" action: a secret in use
-- can not be deleted, and deleting a server leaves its secret alone.
{{if .Sqlite}}
alter table `project__inventory_mcp` add `token_key_id` int null references access_key (`id`);

create index `project__inventory_mcp__token_key_id` on `project__inventory_mcp` (`token_key_id`);
{{else}}
alter table `project__inventory_mcp` add `token_key_id` int null;

create index `project__inventory_mcp__token_key_id` on `project__inventory_mcp` (`token_key_id`);

alter table `project__inventory_mcp` add constraint `project__inventory_mcp__token_key_fk` foreign key (`token_key_id`) references `access_key`(`id`);
{{end}}

update `project__inventory_mcp`
set `token_key_id` = (select k.`id` from `access_key` k where k.`mcp_id` = `project__inventory_mcp`.`id` and k.`owner` = 'mcp');

-- The tokens show up in the Key Store now. They carried the name of their server, which is unique
-- only within its inventory, so the ID of the server is added.
update `access_key`
set `name` = {{if .Mysql}}concat(`name`, ' (MCP token ', `mcp_id`, ')'){{else}}`name` || ' (MCP token ' || `mcp_id` || ')'{{end}},
    `owner` = ''
where `owner` = 'mcp' and `mcp_id` is not null;

{{if .Mysql}}
alter table `access_key` drop foreign key `access_key__mcp_fk`;

drop index `access_key__mcp_id` on `access_key`;
{{else if .Postgresql}}
alter table `access_key` drop foreign key `access_key__mcp_fk`;

drop index if exists `access_key__mcp_id`;
{{else}}
drop index if exists `access_key__mcp_id`;
{{end}}

alter table `access_key` drop column `mcp_id`;
