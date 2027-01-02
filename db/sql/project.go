package sql

import (
	"github.com/Masterminds/squirrel"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
)

func (d *SqlDb) CreateProject(project db.Project) (newProject db.Project, err error) {
	project.Created = tz.Now()

	insertId, err := d.insert(
		"id",
		"insert into project(name, created, type, alert, alert_chat, max_parallel_tasks) values (?, ?, ?, ?, ?, ?)",
		project.Name, project.Created, project.Type, project.Alert, project.AlertChat, project.MaxParallelTasks)

	if err != nil {
		return
	}

	newProject = project
	newProject.ID = insertId
	// An environment belongs to its project, so a new project has none.
	newProject.DefaultExecutionEnvironmentID = nil
	return
}

func (d *SqlDb) GetAllProjects() (projects []db.Project, err error) {
	query, args, err := squirrel.Select("p.*").
		From("project as p").
		OrderBy("p.name").
		Limit(200).
		ToSql()

	if err != nil {
		return
	}

	_, err = d.selectAll(&projects, query, args...)

	return
}

func (d *SqlDb) GetProjects(userID int) (projects []db.Project, err error) {
	query, args, err := squirrel.Select("p.*").
		From("project as p").
		Where(`(
			exists (select 1 from project__user_role pur where pur.project_id = p.id and pur.user_id = ?)
			or exists (select 1 from project__user_mapped_role mr where mr.project_id = p.id and mr.user_id = ?)
		)`, userID, userID).
		OrderBy("p.name").
		Limit(200).
		ToSql()

	if err != nil {
		return
	}

	_, err = d.selectAll(&projects, query, args...)

	return
}

func (d *SqlDb) GetProject(projectID int) (project db.Project, err error) {
	query, args, err := squirrel.Select("p.*").
		From("project as p").
		Where("p.id=?", projectID).
		ToSql()

	if err != nil {
		return
	}

	err = d.selectOne(&project, query, args...)

	return
}

func (d *SqlDb) DeleteProject(projectID int) error {
	// Project runners are removed by the cascade.
	defer d.runnerCache.Invalidate()

	//tpls, err := d.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	//
	//if err != nil {
	//	return err
	//}
	// TODO: sort projects

	tx, err := d.Sql().Begin()

	if err != nil {
		return err
	}

	statements := []string{
		// The templates before the inventories: a write that needs the rows of
		// a template and of its workspace takes the template first, and the
		// delete goes in the same order. Taking the inventories first, it would
		// wait for the template of a save that waits for the workspace. The
		// write is the one the templates need before they are deleted, a
		// template that is built from another keeps that one from going.
		"update project__template set build_template_id = null where project_id=?",
		// A sync takes the lock of an inventory and then writes its source, the delete goes in the same order
		"update project__inventory set name=name where project_id=?",
		// Integrations before their groups, groups before their endpoints: a
		// group keeps its endpoint from being deleted, and the cascade from
		// the project row would reach the endpoint first on some engines.
		"delete from project__integration where project_id=?",
		"delete from project__integration_group where project_id=?",
		"delete from project__endpoint where project_id=?",
		"delete from project__workflow_run where project_id=?",
		"delete from project__template where project_id=?",
		// Next to the templates, the default of the project holds an environment.
		"update project set default_execution_environment_id=null where id=?",
		"delete from project__template_role where project_id=?",
		"delete from project__workflow_role where project_id=?",
		"delete from project__invite where project_id=?",
		"delete from project__user_role where project_id=?",
		// Before the roles: a mapping keeps its role from being deleted.
		"delete from group_role_mapping where project_id=?",
		"delete from `role` where project_id=?",
		// Before the repositories: a source references one without an ON DELETE action.
		"delete from project__inventory_source where project_id=?",
		"delete from project__repository where project_id=?",
		"delete from project__inventory where project_id=?",
		// Before the keys: a mapping references access_key without an ON DELETE
		// action, so the key deletion below is rejected while one still exists.
		// The restriction stays, so deleting a key on its own still reports the
		// mappings using it.
		"delete from project__host_config where project_id=?",
		"delete from project__execution_environment where project_id=?",
		"delete from access_key where project_id=?",
	}

	for _, statement := range statements {
		_, err = tx.Exec(d.PrepareQuery(statement), projectID)

		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	// The project row decides: a project with no children is still a real delete.
	err = requireDeletedRow(tx.Exec(d.PrepareQuery("delete from project where id=?"), projectID))
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (d *SqlDb) UpdateProject(project db.Project) error {
	if err := d.verifyExecutionEnvironmentScope(project.ID, project.DefaultExecutionEnvironmentID); err != nil {
		return err
	}

	_, err := d.exec(
		"update project set name=?, alert=?, alert_chat=?, max_parallel_tasks=?, default_execution_environment_id=? where id=?",
		project.Name,
		project.Alert,
		project.AlertChat,
		project.MaxParallelTasks,
		project.DefaultExecutionEnvironmentID,
		project.ID)
	return err
}
