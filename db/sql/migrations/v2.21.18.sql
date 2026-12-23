{{if not .Mysql}}
-- The host results are read and replaced by task. MySQL has an index on `task_id` for the foreign key.
create index `task__ansible_host__task_id` on `task__ansible_host` (`task_id`);
{{end}}
