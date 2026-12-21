-- An inventory belongs to its project and to no template: the templates attached to it are the
-- rows of this table, any number of them.
create table `project__template_inventory` (
    `project_id` int not null,
    `template_id` int not null,
    `inventory_id` int not null,
    primary key (`template_id`, `inventory_id`),
    foreign key (`project_id`) references `project`(`id`) on delete cascade,
    foreign key (`template_id`) references `project__template`(`id`) on delete cascade,
    foreign key (`inventory_id`) references `project__inventory`(`id`) on delete cascade
);

create index `project__template_inventory__inventory_id` on `project__template_inventory`(`inventory_id`);

-- A template owned its inventories through project__inventory.template_id: each stays attached to
-- that template. A workspace template runs its tasks in its default workspace, which it did not
-- have to own: that one is attached too, so the template keeps its default among its workspaces.
insert into `project__template_inventory` (`project_id`, `template_id`, `inventory_id`)
select t.`project_id`, t.`id`, i.`id`
from `project__inventory` i
join `project__template` t on t.`id` = i.`template_id` and t.`project_id` = i.`project_id`
union
select t.`project_id`, t.`id`, i.`id`
from `project__template` t
join `project__inventory` i on i.`id` = t.`inventory_id` and i.`project_id` = t.`project_id`
where t.`app` in ('terraform', 'tofu', 'terragrunt')
  and i.`type` in ('terraform-workspace', 'tofu-workspace', 'terragrunt-workspace');

{{if .Sqlite}}
drop index if exists `project__inventory__holder_id`;
{{end}}

alter table `project__inventory` drop column `template_id`;
