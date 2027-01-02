-- A container image the tasks of a project run in. The name and the image are compared exactly on
-- every engine: MySQL would take two images that differ in the case of a tag for one.
create table `project__execution_environment` (
    `id` integer primary key autoincrement,
    `project_id` int not null,
    `name` varchar(255) {{if .Mysql}}character set utf8mb4 collate utf8mb4_bin {{end}}not null,
    `description` {{if .Mysql}}longtext{{else}}text{{end}} not null,
    `image` varchar(255) {{if .Mysql}}character set utf8mb4 collate utf8mb4_bin {{end}}not null,
    `pull_policy` varchar(20) null,
    `registry_key_id` int null,
    foreign key (`project_id`) references `project`(`id`) on delete cascade,
    foreign key (`registry_key_id`) references `access_key`(`id`)
);

create unique index `project__execution_environment__name` on `project__execution_environment` (`project_id`, `name`);

create index `project__execution_environment__registry_key_id` on `project__execution_environment` (`registry_key_id`);

-- No "on delete" action: an environment in use can not be deleted, or the tasks that named it
-- would silently run somewhere else.
{{if .Sqlite}}
alter table `project__template` add `execution_environment_id` int null references `project__execution_environment`(`id`);

alter table `project` add `default_execution_environment_id` int null references `project__execution_environment`(`id`);
{{else}}
alter table `project__template` add `execution_environment_id` int null;

alter table `project__template` add constraint `project__template__execution_environment_fk` foreign key (`execution_environment_id`) references `project__execution_environment`(`id`);

alter table `project` add `default_execution_environment_id` int null;

alter table `project` add constraint `project__default_execution_environment_fk` foreign key (`default_execution_environment_id`) references `project__execution_environment`(`id`);
{{end}}

create index `project__template__execution_environment_id` on `project__template` (`execution_environment_id`);

alter table `project__template` add `execution_environment_disabled` boolean not null default false;

-- What the task was created with. No foreign key: the history outlives the environment.
alter table `task` add `execution_environment_id` int null;

alter table `task` add `execution_environment_name` varchar(255) null;

alter table `task` add `execution_environment_image` varchar(255) null;

alter table `task` add `execution_environment_pull_policy` varchar(20) null;

-- Where the runner runs its tasks (local, docker, k8s), as it reported. NULL when it did not.
alter table `runner` add `executor` varchar(20) null;
