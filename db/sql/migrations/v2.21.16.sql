-- A shared workspace: owned by no template, several templates can be attached to it.
alter table `project__inventory` add column `shared` boolean not null default false;

-- The templates attached to a shared workspace.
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
