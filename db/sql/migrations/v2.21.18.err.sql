{{if not .Mysql}}
drop index if exists `task__ansible_host__task_id`;
{{end}}
