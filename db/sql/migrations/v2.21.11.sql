alter table `project__inventory_source` add column `sync_enabled` boolean not null default false;
alter table `project__inventory_source` add column `sync_interval` int not null default 0;
