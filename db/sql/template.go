package sql

import (
	"encoding/json"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	log "github.com/sirupsen/logrus"
)

// validateTemplateNameIsFree rejects a template name which is already used by
// another template of the same project, so that a template can be referred to by
// name. templateID is the template being updated, or 0 when creating one.
//
// Templates created before this check may still share a name, which is why
// GetTemplateByName rejects an ambiguous name rather than relying on this.
func (d *SqlDb) validateTemplateNameIsFree(projectID int, templateID int, name string) error {
	var count int

	err := d.selectOne(&count,
		"select count(*) from project__template where project_id=? and name=? and id<>?",
		projectID, name, templateID)

	if err != nil {
		return err
	}

	if count > 0 {
		return common_errors.NewValidationError("template with name " + name + " already exists")
	}

	return nil
}

func (d *SqlDb) CreateTemplate(tmpl db.Template) (db.Template, error) {
	if err := tmpl.Validate(); err != nil {
		return db.Template{}, err
	}

	if err := d.validateTemplateNameIsFree(tmpl.ProjectID, 0, tmpl.Name); err != nil {
		return db.Template{}, err
	}

	if err := d.verifyTemplateRepository(tmpl); err != nil {
		return db.Template{}, err
	}

	if err := d.verifyTemplateHarnessKey(tmpl); err != nil {
		return db.Template{}, err
	}

	tmpl.ApplyLegacyEnvironmentField()

	query, args, err := sq.Insert("project__template").
		SetMap(map[string]any{
			"project_id":                    tmpl.ProjectID,
			"inventory_id":                  tmpl.InventoryID,
			"repository_id":                 tmpl.RepositoryID,
			"name":                          tmpl.Name,
			"playbook":                      tmpl.Playbook,
			"working_directory":             tmpl.WorkingDirectory,
			"arguments":                     tmpl.Arguments,
			"allow_override_args_in_task":   tmpl.AllowOverrideArgsInTask,
			"description":                   tmpl.Description,
			"`type`":                        tmpl.Type,
			"start_version":                 tmpl.StartVersion,
			"build_template_id":             tmpl.BuildTemplateID,
			"view_id":                       tmpl.ViewID,
			"autorun":                       tmpl.Autorun,
			"survey_vars":                   db.ObjectToJSON(tmpl.SurveyVars),
			"suppress_success_alerts":       tmpl.SuppressSuccessAlerts,
			"suppress_error_alerts":         tmpl.SuppressErrorAlerts,
			"app":                           tmpl.App,
			"git_branch":                    tmpl.GitBranch,
			"runner_tag":                    tmpl.RunnerTag,
			"task_params":                   tmpl.TaskParams,
			"allow_override_branch_in_task": tmpl.AllowOverrideBranchInTask,
			"allow_parallel_tasks":          tmpl.AllowParallelTasks,
			"jwt_params":                    tmpl.JWTParams,
			"executor_image":                tmpl.NormalizedExecutorImage(),
			"harness_key_id":                tmpl.HarnessKeyID,
		}).
		ToSql()
	if err != nil {
		return db.Template{}, err
	}

	// One transaction: a workspace template is never stored with a default
	// workspace it is not attached to
	var tmplId int
	err = d.mcpTx(func(tx *gorp.Transaction) (e error) {
		if tmplId, e = d.connection.InsertTx(tx, "id", query, args...); e != nil {
			return
		}

		created := tmpl
		created.ID = tmplId

		return d.attachDefaultWorkspaceTx(tx, created)
	})
	if err != nil {
		return db.Template{}, err
	}

	err = d.UpdateTemplateVaults(tmpl.ProjectID, tmplId, tmpl.Vaults)
	if err != nil {
		return db.Template{}, err
	}

	err = d.UpdateTemplateEnvironments(tmpl.ProjectID, tmplId, tmpl.EnvironmentIDs)
	if err != nil {
		return db.Template{}, err
	}

	tmpl.ID = tmplId
	if err = db.FillTemplate(d, &tmpl); err != nil {
		return db.Template{}, err
	}

	return tmpl, nil
}

func (d *SqlDb) UpdateTemplate(tmpl db.Template) error {
	err := tmpl.Validate()
	if err != nil {
		return err
	}

	if err = d.validateTemplateNameIsFree(tmpl.ProjectID, tmpl.ID, tmpl.Name); err != nil {
		return err
	}

	if err := d.verifyTemplateRepository(tmpl); err != nil {
		return err
	}

	if err := d.verifyTemplateHarnessKey(tmpl); err != nil {
		return err
	}

	query, args, err := sq.Update("project__template").
		SetMap(map[string]any{
			"inventory_id":                  tmpl.InventoryID,
			"repository_id":                 tmpl.RepositoryID,
			"name":                          tmpl.Name,
			"playbook":                      tmpl.Playbook,
			"working_directory":             tmpl.WorkingDirectory,
			"arguments":                     tmpl.Arguments,
			"allow_override_args_in_task":   tmpl.AllowOverrideArgsInTask,
			"description":                   tmpl.Description,
			"`type`":                        tmpl.Type,
			"start_version":                 tmpl.StartVersion,
			"build_template_id":             tmpl.BuildTemplateID,
			"view_id":                       tmpl.ViewID,
			"autorun":                       tmpl.Autorun,
			"survey_vars":                   db.ObjectToJSON(tmpl.SurveyVars),
			"suppress_success_alerts":       tmpl.SuppressSuccessAlerts,
			"suppress_error_alerts":         tmpl.SuppressErrorAlerts,
			"app":                           tmpl.App,
			"`git_branch`":                  tmpl.GitBranch,
			"task_params":                   tmpl.TaskParams,
			"runner_tag":                    tmpl.RunnerTag,
			"allow_override_branch_in_task": tmpl.AllowOverrideBranchInTask,
			"allow_parallel_tasks":          tmpl.AllowParallelTasks,
			"jwt_params":                    tmpl.JWTParams,
			"executor_image":                tmpl.NormalizedExecutorImage(),
			"harness_key_id":                tmpl.HarnessKeyID,
		}).
		Where(sq.Eq{
			"id":         tmpl.ID,
			"project_id": tmpl.ProjectID,
		}).
		ToSql()
	if err != nil {
		return err
	}

	// The write holds the row of the template, so a detach of the workspace
	// the template is saved with comes before this save or after it
	err = d.mcpTx(func(tx *gorp.Transaction) error {
		if _, e := d.execTx(tx, query, args...); e != nil {
			return e
		}

		return d.attachDefaultWorkspaceTx(tx, tmpl)
	})
	if err != nil {
		return err
	}

	err = d.UpdateTemplateVaults(tmpl.ProjectID, tmpl.ID, tmpl.Vaults)
	if err != nil {
		return err
	}

	tmpl.ApplyLegacyEnvironmentField()
	return d.UpdateTemplateEnvironments(tmpl.ProjectID, tmpl.ID, tmpl.EnvironmentIDs)
}

func (d *SqlDb) GetTemplateEnvironments(projectID int, templateID int) (environmentIDs []int, err error) {
	environmentIDs = make([]int, 0)

	var rows []struct {
		EnvironmentID int `db:"environment_id"`
	}

	_, err = d.selectAll(
		&rows,
		"select environment_id from project__template_environment "+
			"where project_id=? and template_id=? order by environment_id",
		projectID,
		templateID,
	)

	if err != nil {
		return
	}

	for _, r := range rows {
		environmentIDs = append(environmentIDs, r.EnvironmentID)
	}

	return
}

func (d *SqlDb) UpdateTemplateEnvironments(projectID int, templateID int, environmentIDs []int) (err error) {
	_, err = d.exec(
		"delete from project__template_environment where project_id=? and template_id=?",
		projectID,
		templateID,
	)
	if err != nil {
		return
	}

	seen := make(map[int]bool)
	for _, envID := range environmentIDs {
		if seen[envID] {
			continue
		}
		seen[envID] = true

		_, err = d.exec(
			"insert into project__template_environment (project_id, template_id, environment_id) values (?, ?, ?)",
			projectID,
			templateID,
			envID,
		)
		if err != nil {
			return
		}
	}

	return
}

func (d *SqlDb) SetTemplateDescription(projectID int, templateID int, description string) (err error) {

	_, err = d.exec("update project__template set "+
		"description=? "+
		"where id=? and project_id=?",
		description,
		templateID,
		projectID,
	)

	return
}

func (d *SqlDb) getTemplates(
	projectID int,
	userID *int,
	filter db.TemplateFilter,
	params db.RetrieveQueryParams,
	loadVaults bool,
) (templates []db.TemplateWithPerms, err error) {

	pp, err := params.Validate(db.TemplateProps)
	if err != nil {
		return
	}

	templates = make([]db.TemplateWithPerms, 0)

	type templateWithLastTask struct {
		db.TemplateWithPerms
		LastTaskID *int `db:"last_task_id"`
	}

	var view db.View

	if filter.ViewID != nil {
		view, err = d.GetView(projectID, *filter.ViewID)
		if err != nil {
			return
		}
	}

	fields := []string{
		"pt.id",
		"pt.project_id",
		"pt.inventory_id",
		"pt.repository_id",
		"pt.name",
		"pt.description",
		"pt.playbook",
		"pt.working_directory",
		"pt.arguments",
		"pt.allow_override_args_in_task",
		"pt.build_template_id",
		"pt.start_version",
		"pt.view_id",
		"pt.`app`",
		"pt.`git_branch`",
		"pt.survey_vars",
		"pt.`type`",
		"pt.`tasks`",
		"pt.runner_tag",
		"pt.task_params",
		"pt.allow_override_branch_in_task",
		"pt.allow_parallel_tasks",
		"pt.jwt_params",
		"pt.executor_image",
		"pt.harness_key_id",
		"pt.suppress_success_alerts",
		"pt.suppress_error_alerts",
		"(SELECT `id` FROM `task` WHERE template_id = pt.id ORDER BY `id` DESC LIMIT 1) last_task_id",
	}

	q := sq.Select(fields...).From("project__template pt")

	if filtered(filter.Viewer) {
		where, args := visibleTemplatesWhere(projectID, filter.Viewer.UserID, "pt")
		q = q.Where(where, args...)
	}

	if filter.App != nil {
		q = q.Where("pt.app=?", *filter.App)
	}

	if filter.ViewID != nil {
		switch view.Type {
		case db.ViewTypeCustom:
			q = q.Where("pt.view_id=?", *filter.ViewID)
		case db.ViewTypeAll:
			// TODO: implement filter
		}
	}

	if filter.BuildTemplateID != nil {
		q = q.Where("pt.build_template_id=?", *filter.BuildTemplateID)
		if filter.AutorunOnly {
			q = q.Where("pt.autorun=true")
		}
	}

	order := "ASC"
	var sortBy string

	if pp.SortBy != "" { // order by query param has priority
		sortBy = pp.SortBy
		if pp.SortInverted {
			order = "DESC"
		}
	} else if filter.ViewID != nil && view.SortColumn != nil {
		sortBy = *view.SortColumn
		if view.SortReverse {
			order = "DESC"
		}
	}

	switch sortBy {
	case "name", "playbook":
		q = q.Where("pt.project_id=?", projectID).
			OrderBy("pt." + sortBy + " " + order)
	case "inventory":
		q = q.LeftJoin("project__inventory pi ON (pt.inventory_id = pi.id)").
			Where("pt.project_id=?", projectID).
			OrderBy("pi.name " + order)
	case "repository":
		q = q.LeftJoin("project__repository pr ON (pt.repository_id = pr.id)").
			Where("pt.project_id=?", projectID).
			OrderBy("pr.name " + order)
	default:
		q = q.Where("pt.project_id=?", projectID).
			OrderBy("pt.name " + order)
	}

	query, args, err := q.ToSql()

	if err != nil {
		return
	}

	var tpls []templateWithLastTask

	_, err = d.selectAll(&tpls, query, args...)

	if err != nil {
		return
	}

	// Grants are ORed in Go because SQLite has no BIT_OR.
	grants := make(map[int]db.ProjectUserPermission)

	if userID != nil {
		var rows []db.TemplateRolePerm
		_, err = d.selectAll(&rows, `
			select
			  ptr.template_id, ptr.permissions
			from project__template_role ptr
			where ptr.project_id = ?
			  and ptr.role_id in (
			    select pur.role_id from project__user_role pur where pur.project_id = ? and pur.user_id = ?
			    union
			    select m.role_id
			    from project__user_mapped_role mr
			    join group_role_mapping m on m.id = mr.mapping_id
			    where mr.project_id = ? and mr.user_id = ?
			  )
		`, projectID, projectID, *userID, projectID, *userID)
		if err != nil {
			return
		}
		for _, row := range rows {
			grants[row.TemplateID] |= row.Permissions
		}
	}

	taskIDs := make([]int, 0)

	for _, tpl := range tpls {
		if tpl.LastTaskID != nil {
			taskIDs = append(taskIDs, *tpl.LastTaskID)
		}
	}

	var tasks []db.TaskWithTpl
	// The viewer filter leaves out a build task the member may not read.
	err = d.getTasks(projectID, nil, nil, taskIDs, db.RetrieveQueryParams{TaskFilter: &db.TaskFilter{Viewer: filter.Viewer}}, &tasks)

	if err != nil {
		return
	}

	for _, tpl := range tpls {
		template := tpl.TemplateWithPerms

		if g, ok := grants[template.ID]; ok {
			template.Permissions = &g
		}

		if tpl.LastTaskID != nil {
			for _, tsk := range tasks {
				if tsk.ID == *tpl.LastTaskID {
					// err = tsk.Fill(d)
					// if err != nil {
					// 	return
					// }
					template.LastTask = &tsk
					break
				}
			}
		}

		if tpl.SurveyVarsJSON != nil {
			if err2 := json.Unmarshal([]byte(*tpl.SurveyVarsJSON), &template.SurveyVars); err2 != nil {
				log.WithFields(log.Fields{
					"context":     common_errors.GetErrorContext(),
					"project_id":  projectID,
					"template_id": template.ID,
					"hint":        "validate JSON array in project__template.survey_vars",
				}).Error("failed to unmarshal template survey vars")
			}
		}

		if loadVaults {
			template.Vaults, err = d.GetTemplateVaults(projectID, template.ID)
			if err != nil {
				return
			}
		}

		template.EnvironmentIDs, err = d.GetTemplateEnvironments(projectID, template.ID)
		if err != nil {
			return
		}

		// For backward compatibility
		if len(template.EnvironmentIDs) > 0 {
			template.EnvironmentID = template.EnvironmentIDs[0]
		}

		templates = append(templates, template)
	}

	return
}

func (d *SqlDb) GetTemplatesWithPermissions(projectID int, userID int, filter db.TemplateFilter, params db.RetrieveQueryParams) (templates []db.TemplateWithPerms, err error) {
	return d.getTemplates(projectID, &userID, filter, params, false)
}

func (d *SqlDb) GetTemplates(projectID int, filter db.TemplateFilter, params db.RetrieveQueryParams) (templates []db.Template, err error) {
	res, err := d.getTemplates(projectID, nil, filter, params, true)
	if err != nil {
		return
	}

	templates = make([]db.Template, 0, len(res))

	for _, tpl := range res {
		templates = append(templates, tpl.Template)
	}

	return
}

// GetTemplateByName returns the template of the project with the given name.
// Template names are not unique per project, so an ambiguous name is rejected
// instead of silently running one of the matching templates.
func (d *SqlDb) GetTemplateByName(projectID int, name string) (template db.Template, err error) {
	var templates []db.Template

	_, err = d.selectAll(
		&templates,
		"select * from project__template where project_id=? and name=? limit 2",
		projectID,
		name)

	if err != nil {
		return
	}

	switch len(templates) {
	case 0:
		err = db.ErrNotFound
		return
	case 1:
	default:
		err = common_errors.NewValidationError("more than one template is named " + name + ", use template_id")
		return
	}

	template = templates[0]
	err = db.FillTemplate(d, &template)
	return
}

func (d *SqlDb) GetTemplate(projectID int, templateID int) (template db.Template, err error) {
	err = d.selectOne(
		&template,
		"select * from project__template where project_id=? and id=?",
		projectID,
		templateID)

	if err != nil {
		return
	}

	err = db.FillTemplate(d, &template)
	return
}

func (d *SqlDb) DeleteTemplate(projectID int, templateID int) error {
	return requireDeletedRow(d.exec("delete from project__template where project_id=? and id=?", projectID, templateID))
}

func (d *SqlDb) GetTemplateRefs(projectID int, templateID int) (db.ObjectReferrers, error) {
	return d.getObjectRefs(projectID, db.TemplateProps, templateID)
}

func (d *SqlDb) GetTemplateRole(projectID int, templateID int, id int) (templateRole db.TemplateRolePerm, err error) {

	query, args, err := sq.Select("ptr.*", "r.slug role_slug").
		From("project__template_role ptr").
		Join("`role` r ON r.id = ptr.role_id").
		Where("ptr.project_id = ?", projectID).
		Where("ptr.template_id = ?", templateID).
		Where("ptr.id = ?", id).
		ToSql()

	if err != nil {
		return
	}

	err = d.selectOne(&templateRole, query, args...)

	return
}

// GetTemplatePermission returns the OR of the template grants of the member's roles.
func (d *SqlDb) GetTemplatePermission(projectID int, templateID int, userID int) (db.ProjectUserPermission, error) {
	var rows []db.TemplateRolePerm
	_, err := d.selectAll(&rows, `
		select
		  ptr.permissions
		from project__template_role ptr
		where ptr.project_id = ? and ptr.template_id = ?
		  and ptr.role_id in (
		    select pur.role_id from project__user_role pur where pur.project_id = ? and pur.user_id = ?
		    union
		    select m.role_id
		    from project__user_mapped_role mr
		    join group_role_mapping m on m.id = mr.mapping_id
		    where mr.project_id = ? and mr.user_id = ?
		  )
	`, projectID, templateID, projectID, userID, projectID, userID)
	if err != nil {
		return 0, err
	}

	var permissions db.ProjectUserPermission
	for _, row := range rows {
		permissions |= row.Permissions
	}
	return permissions, nil
}

func (d *SqlDb) GetTemplateRoles(projectID int, templateID int) (roles []db.TemplateRolePerm, err error) {
	query, args, err := sq.Select("ptr.*", "r.slug role_slug").
		From("project__template_role ptr").
		Join("`role` r ON r.id = ptr.role_id").
		Where("ptr.project_id = ?", projectID).
		Where("ptr.template_id = ?", templateID).
		ToSql()

	if err != nil {
		return
	}

	_, err = d.selectAll(&roles, query, args...)
	return
}
func (d *SqlDb) CreateTemplateRole(role db.TemplateRolePerm) (newRole db.TemplateRolePerm, err error) {
	available, err := d.Sql().SelectInt(d.PrepareQuery(
		"select count(*) from `role` where id=? and (project_id is null or project_id=?)"), role.RoleID, role.ProjectID)
	if err != nil {
		return
	}
	if available == 0 {
		err = &common_errors.ValidationError{Message: "Role is not available in this project"}
		return
	}
	granted, err := d.Sql().SelectInt(d.PrepareQuery(
		"select count(*) from project__template_role where template_id=? and role_id=?"), role.TemplateID, role.RoleID)
	if err != nil {
		return
	}
	if granted > 0 {
		err = &common_errors.ValidationError{Message: "Role already has permissions on this template"}
		return
	}

	insertID, err := d.insert(
		"id",
		"insert into project__template_role (project_id, template_id, role_id, permissions) values (?, ?, ?, ?)",
		role.ProjectID,
		role.TemplateID,
		role.RoleID,
		role.Permissions)

	if err != nil {
		return
	}

	newRole = role
	newRole.ID = insertID
	return
}
func (d *SqlDb) DeleteTemplateRole(projectID int, templateID int, id int) error {
	res, err := d.exec("delete from project__template_role where project_id=? and template_id=? and id=?", projectID, templateID, id)
	return requireDeletedRow(res, err)
}
func (d *SqlDb) UpdateTemplateRole(role db.TemplateRolePerm) error {
	_, err := d.exec(
		"update project__template_role set permissions=? "+
			"where project_id=? and template_id=? and id=?",
		role.Permissions,
		role.ProjectID,
		role.TemplateID,
		role.ID)

	return err
}

// verifyTemplateRepository rejects a template which would move a repository
// every template shares away from the repository's own branch: a branch of the
// template's own, or tasks checking out a branch or commit of their own. The
// checkout is serialized only for the length of one prepare step, so the next
// task would run against whatever the last one left in the working tree.
func (d *SqlDb) verifyTemplateRepository(tmpl db.Template) error {
	hasOwnBranch := tmpl.GitBranch != nil && *tmpl.GitBranch != ""

	if !tmpl.AllowOverrideBranchInTask && !hasOwnBranch {
		return nil
	}

	repo, err := d.GetRepository(tmpl.ProjectID, tmpl.RepositoryID)
	if err != nil {
		return err
	}

	if !repo.Monorepo {
		return nil
	}

	if tmpl.AllowOverrideBranchInTask {
		return common_errors.NewValidationError(
			"a template of a monorepo repository can not let its tasks override the branch or commit")
	}

	return common_errors.NewValidationError(
		"a template of a monorepo repository can not have a branch of its own")
}

// verifyTemplateHarnessKey checks that the API key of an agent template is a
// shared secret of the project of type "string". The foreign key alone would
// also accept a key of another project, or an internal one: an environment
// secret, a storage credential or the survey secrets of a task.
func (d *SqlDb) verifyTemplateHarnessKey(tmpl db.Template) error {
	if tmpl.HarnessKeyID == nil {
		return nil
	}

	key, err := d.GetAccessKey(tmpl.ProjectID, *tmpl.HarnessKeyID)
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		return err
	}

	if err != nil || key.Owner != db.AccessKeyShared {
		return common_errors.NewValidationError(
			fmt.Sprintf("template API key: secret %d not found in the project", *tmpl.HarnessKeyID))
	}

	if key.Type != db.AccessKeyString {
		return common_errors.NewValidationError(
			fmt.Sprintf("template API key must be a secret of type %s", db.AccessKeyString))
	}

	return nil
}
