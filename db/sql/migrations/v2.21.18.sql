{{if .Sqlite}}
create index if not exists task__output__stage_id on task__output (stage_id);
{{end}}
