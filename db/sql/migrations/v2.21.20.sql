-- The built-in Galaxy server: collections uploaded by an administrator and copies of upstream ones.
create table `galaxy_collection`
(
    `id`               integer primary key autoincrement,
    `namespace`        varchar(64)  not null,
    `name`             varchar(64)  not null,
    `version`          varchar(128) not null,
    `source`           varchar(10)  not null,
    `sha256`           varchar(64)  not null,
    `size`             bigint       not null,
    `dependencies`     {{if .Mysql}}longtext{{else}}text{{end}} not null,
    `requires_ansible` varchar(255) null,
    `created`          datetime     not null,

    unique (`namespace`, `name`, `version`, `source`)
);

-- The archives are in the database so that every node of a cluster serves them. They are split, because
-- a database limits the size of one value or packet.
create table `galaxy_collection_chunk`
(
    `collection_id` int not null,
    `idx`           int not null,
    `data`          {{if .Mysql}}mediumblob{{else if .Postgresql}}bytea{{else}}blob{{end}} not null,

    primary key (`collection_id`, `idx`),
    foreign key (`collection_id`) references `galaxy_collection` (`id`) on delete cascade
);

-- Only the hash of a token is stored.
create table `galaxy_task_token`
(
    `token_hash` varchar(64) not null primary key,
    `task_id`    int         not null,
    `expires`    datetime    not null,

    foreign key (`task_id`) references `task` (`id`) on delete cascade
);

create index `galaxy_task_token__task_id` on `galaxy_task_token` (`task_id`);
