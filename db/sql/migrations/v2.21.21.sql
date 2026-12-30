-- The least recently used cached collections are removed first.
alter table `galaxy_collection` add column `last_accessed` datetime null;

update `galaxy_collection` set `last_accessed` = `created`;

-- One row. Its lock makes the nodes of a cluster fill the cache one after another.
create table `galaxy_cache_state`
(
    `id`       int    not null primary key,
    `revision` bigint not null
);

insert into `galaxy_cache_state` (`id`, `revision`) values (1, 1);
