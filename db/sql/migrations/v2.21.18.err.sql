{{if .Sqlite}}
drop index if exists task__output__stage_id;
{{else if .Postgresql}}
drop index if exists task__output__stage_id;
{{end}}
