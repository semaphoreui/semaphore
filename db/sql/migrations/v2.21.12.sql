create table `project__workflow_sync` (
  `id` integer primary key autoincrement,
  `project_id` int not null,
  `workflow_run_id` int not null,
  `workflow_node_id` int not null,
  `status` varchar(30) not null,
  `started` datetime not null,
  `error` text not null,
  `resolved` datetime null,

  foreign key (`project_id`) references `project`(`id`) on delete cascade,
  foreign key (`workflow_run_id`) references `project__workflow_run`(`id`) on delete cascade,
  foreign key (`workflow_node_id`) references `project__workflow_node`(`id`) on delete cascade,
  unique (`workflow_run_id`, `workflow_node_id`)
);

create index `project__workflow_sync__status` on `project__workflow_sync`(`status`);
