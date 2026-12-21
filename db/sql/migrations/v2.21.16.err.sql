alter table `project__inventory` add `template_id` int references `project__template`(`id`) on delete set null;

{{if .Sqlite}}
create index `project__inventory__holder_id` on `project__inventory`(`template_id`);
{{end}}

-- The column holds one template. An inventory attached to one template goes back to it, an
-- inventory attached to several is left with none: which of them owned it is not known.
update `project__inventory`
set `template_id` = (
    select min(ti.`template_id`) from `project__template_inventory` ti
    where ti.`inventory_id` = `project__inventory`.`id`
)
where (
    select count(*) from `project__template_inventory` ti
    where ti.`inventory_id` = `project__inventory`.`id`
) = 1;

drop table `project__template_inventory`;
