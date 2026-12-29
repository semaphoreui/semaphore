alter table `project__template` add `outputs` {{if .Mysql}}longtext{{else}}text{{end}} null;
