-- The lock of a Terraform state in the built-in HTTP backend. The primary key allows one lock per
-- state across all nodes of a cluster.
create table `project__terraform_inventory_lock`
(
    `inventory_id` int          primary key,
    `project_id`   int          not null,
    `lock_id`      varchar(255) not null,
    `info`         longtext     not null,
    `task_id`      int          null,
    `alias_hash`   varchar(64)  null,
    `created`      datetime     not null,

    foreign key (`inventory_id`) references project__inventory (`id`) on delete cascade,
    foreign key (`project_id`) references project (`id`) on delete cascade,
    foreign key (`task_id`) references task (`id`) on delete set null
);
