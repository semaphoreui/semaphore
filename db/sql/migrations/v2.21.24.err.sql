alter table `project__template` add `executor_image` varchar(255) null;

-- The environments stay until 2.21.23 is rolled back: only the image fits into the old column.
update `project__template`
set `executor_image` = (
    select e.`image` from `project__execution_environment` e
    where e.`id` = `project__template`.`execution_environment_id`
)
where `execution_environment_id` is not null;
