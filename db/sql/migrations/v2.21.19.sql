-- The groups the provider reported at the last sign-in through this identity. NULL when they are not known.
alter table `user__external_identity` add `login_groups` {{if .Mysql}}longtext{{else}}text{{end}} null;
