package sql

import (
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// validateRunTarget checks that the template or the workflow an object runs
// exists in the object's own project. The foreign keys only guarantee the row
// exists somewhere; without this a project could start another project's
// template through a webhook or a schedule. owner names the object in the
// validation error.
func (d *SqlDb) validateRunTarget(projectID int, templateID *int, workflowID *int, owner string) error {
	var table string
	var targetID int
	var what string

	switch {
	case templateID != nil:
		table, targetID, what = "project__template", *templateID, "Template"
	case workflowID != nil:
		table, targetID, what = "project__workflow_template", *workflowID, "Workflow"
	default:
		return common_errors.NewValidationError(owner + " must run a template or a workflow")
	}

	count, err := d.Sql().SelectInt(
		d.PrepareQuery("select count(1) from "+table+" where id=? and project_id=?"),
		targetID,
		projectID)
	if err != nil {
		return err
	}

	if count == 0 {
		return common_errors.NewValidationError(what + " does not exist in the project")
	}

	return nil
}

// validateIntegrationGroup checks that the group the integration belongs to
// is in the integration's own project.
func (d *SqlDb) validateIntegrationGroup(integration db.Integration) error {
	var group db.IntegrationGroup
	err := d.getObject(integration.ProjectID, db.IntegrationGroupProps, integration.GroupID, &group)
	if err == db.ErrNotFound {
		return common_errors.NewValidationError("Integration group does not exist in the project")
	}

	return err
}

func (d *SqlDb) validateIntegrationTarget(integration db.Integration) error {
	return d.validateRunTarget(integration.ProjectID, integration.TemplateID, integration.WorkflowID, "Integration")
}

func (d *SqlDb) CreateIntegration(integration db.Integration) (newIntegration db.Integration, err error) {
	err = integration.Validate()

	if err != nil {
		return
	}

	if err = d.validateIntegrationGroup(integration); err != nil {
		return
	}

	if err = d.validateIntegrationTarget(integration); err != nil {
		return
	}

	if integration.RunsWorkflow() {
		// A workflow's root node carries its own task params.
		integration.TaskParams = nil
	}

	if integration.TaskParams != nil {
		params := *integration.TaskParams
		params.ProjectID = integration.ProjectID
		err = d.Sql().Insert(&params)
		if err != nil {
			return
		}
		integration.TaskParamsID = &params.ID
	}

	insertID, err := d.insert(
		"id",
		"insert into project__integration "+
			"(project_id, group_id, name, template_id, workflow_id, task_params_id) values "+
			"(?, ?, ?, ?, ?, ?)",
		integration.ProjectID,
		integration.GroupID,
		integration.Name,
		integration.TemplateID,
		integration.WorkflowID,
		integration.TaskParamsID)

	if err != nil {
		return
	}

	newIntegration = integration
	newIntegration.ID = insertID

	return
}

func (d *SqlDb) GetIntegrations(projectID int, params db.RetrieveQueryParams, includeTaskParams bool) (integrations []db.Integration, err error) {
	err = d.getObjects(projectID, db.IntegrationProps, params, nil, &integrations)
	if err != nil {
		return
	}

	if includeTaskParams {
		err = d.fillIntegrationTaskParams(projectID, integrations)
	}

	return
}

func (d *SqlDb) GetIntegrationsByGroup(projectID int, groupID int, includeTaskParams bool) (integrations []db.Integration, err error) {
	err = d.getObjects(projectID, db.IntegrationProps, db.RetrieveQueryParams{},
		func(q squirrel.SelectBuilder) squirrel.SelectBuilder {
			return q.Where("group_id=?", groupID)
		},
		&integrations)
	if err != nil {
		return
	}

	if includeTaskParams {
		err = d.fillIntegrationTaskParams(projectID, integrations)
	}

	return
}

func (d *SqlDb) fillIntegrationTaskParams(projectID int, integrations []db.Integration) error {
	for i := range integrations {
		if integrations[i].TaskParamsID == nil {
			continue
		}

		var taskParams db.TaskParams
		err := d.getObject(projectID, db.TaskParamsProps, *integrations[i].TaskParamsID, &taskParams)
		if err != nil {
			return err
		}
		integrations[i].TaskParams = &taskParams
	}

	return nil
}

func (d *SqlDb) GetIntegration(projectID int, integrationID int) (integration db.Integration, err error) {
	err = d.getObject(projectID, db.IntegrationProps, integrationID, &integration)
	if err != nil {
		return
	}

	if integration.TaskParamsID != nil {
		var taskParams db.TaskParams
		err = d.getObject(projectID, db.TaskParamsProps, *integration.TaskParamsID, &taskParams)
		if err != nil {
			return
		}

		integration.TaskParams = &taskParams
	}

	return
}

func (d *SqlDb) GetIntegrationRefs(projectID int, integrationID int) (referrers db.IntegrationReferrers, err error) {
	referrers.IntegrationMatchers = make([]db.ObjectReferrer, 0)
	referrers.IntegrationExtractValues = make([]db.ObjectReferrer, 0)

	var matchers []db.IntegrationMatcher
	_, err = d.selectAll(&matchers,
		"select id, name from project__integration_matcher "+
			"where integration_id=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		integrationID,
		projectID)
	if err != nil {
		return
	}

	for _, m := range matchers {
		referrers.IntegrationMatchers = append(referrers.IntegrationMatchers, db.ObjectReferrer{ID: m.ID, Name: m.Name})
	}

	var values []db.IntegrationExtractValue
	_, err = d.selectAll(&values,
		"select id, name from project__integration_extract_value "+
			"where integration_id=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		integrationID,
		projectID)
	if err != nil {
		return
	}

	for _, v := range values {
		referrers.IntegrationExtractValues = append(referrers.IntegrationExtractValues, db.ObjectReferrer{ID: v.ID, Name: v.Name})
	}

	return
}

func (d *SqlDb) DeleteIntegration(projectID int, integrationID int) (err error) {
	var integration db.Integration
	err = d.getObject(projectID, db.IntegrationProps, integrationID, &integration)
	if err != nil {
		return
	}

	err = d.deleteObject(projectID, db.IntegrationProps, integrationID)
	if err != nil {
		return
	}

	if integration.TaskParamsID != nil {
		err = d.deleteObject(projectID, db.TaskParamsProps, *integration.TaskParamsID)
		if errors.Is(err, db.ErrNotFound) {
			err = nil
		}
	}
	return
}

func (d *SqlDb) UpdateIntegration(integration db.Integration) (err error) {

	if err = integration.Validate(); err != nil {
		return
	}

	if err = d.validateIntegrationGroup(integration); err != nil {
		return
	}

	if err = d.validateIntegrationTarget(integration); err != nil {
		return
	}

	var curr db.Integration
	err = d.getObject(integration.ProjectID, db.IntegrationProps, integration.ID, &curr)
	if err != nil {
		return
	}

	if integration.RunsWorkflow() {
		// Switching to a workflow leaves the old task params behind: the row
		// is unlinked below and removed after the update succeeds.
		integration.TaskParams = nil
		integration.TaskParamsID = nil
	} else if integration.TaskParams == nil {
		integration.TaskParamsID = curr.TaskParamsID
	}

	if integration.TaskParams != nil {
		params := *integration.TaskParams
		params.ProjectID = integration.ProjectID

		if curr.TaskParamsID == nil {
			err = d.Sql().Insert(&params)
		} else {
			params.ID = *curr.TaskParamsID
			_, err = d.Sql().Update(&params)
		}

		if err != nil {
			return
		}

		integration.TaskParamsID = &params.ID
	}

	_, err = d.exec(
		"update project__integration set "+
			"`name`=?, "+
			"group_id=?, "+
			"template_id=?, "+
			"workflow_id=?, "+
			"task_params_id=? "+
			"where project_id=? AND `id`=?",
		integration.Name,
		integration.GroupID,
		integration.TemplateID,
		integration.WorkflowID,
		integration.TaskParamsID,
		integration.ProjectID,
		integration.ID)

	if err != nil {
		return
	}

	if integration.RunsWorkflow() && curr.TaskParamsID != nil {
		err = d.deleteObject(integration.ProjectID, db.TaskParamsProps, *curr.TaskParamsID)
		if errors.Is(err, db.ErrNotFound) {
			err = nil
		}
	}

	return err
}

// validateIntegrationOwnership returns db.ErrNotFound if the integration
// does not belong to the project.
func (d *SqlDb) validateIntegrationOwnership(projectID int, integrationID int) error {
	var integration db.Integration
	return d.getObject(projectID, db.IntegrationProps, integrationID, &integration)
}

func (d *SqlDb) CreateIntegrationExtractValue(projectId int, value db.IntegrationExtractValue) (newValue db.IntegrationExtractValue, err error) {
	err = value.Validate()

	if err != nil {
		return
	}

	if err = d.validateIntegrationOwnership(projectId, value.IntegrationID); err != nil {
		return
	}

	insertID, err := d.insert("id",
		"insert into project__integration_extract_value "+
			"(value_source, body_data_type, `key`, `variable`, `name`, integration_id, variable_type) values "+
			"(?, ?, ?, ?, ?, ?, ?)",
		value.ValueSource,
		value.BodyDataType,
		value.Key,
		value.Variable,
		value.Name,
		value.IntegrationID,
		value.VariableType)

	if err != nil {
		return
	}

	newValue = value
	newValue.ID = insertID

	return
}

func (d *SqlDb) GetIntegrationExtractValues(projectID int, params db.RetrieveQueryParams, integrationID int) ([]db.IntegrationExtractValue, error) {
	var values []db.IntegrationExtractValue

	q := squirrel.Select("pe.*").
		From("project__integration_extract_value as pe").
		Where("pe.integration_id=?", integrationID).
		Where("pe.integration_id in (select id from project__integration where project_id=?)", projectID)

	q, err := getQueryForParams(q, "pe.", db.IntegrationExtractValueProps, params)
	if err != nil {
		return nil, err
	}

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	_, err = d.selectAll(&values, query, args...)

	return values, err
}

func (d *SqlDb) GetIntegrationExtractValue(projectID int, valueID int, integrationID int) (value db.IntegrationExtractValue, err error) {
	query, args, err := squirrel.Select("v.*").
		From("project__integration_extract_value as v").
		Where(squirrel.Eq{"id": valueID, "integration_id": integrationID}).
		Where("v.integration_id in (select id from project__integration where project_id=?)", projectID).
		OrderBy("v.id").
		ToSql()

	if err != nil {
		return
	}

	err = d.selectOne(&value, query, args...)

	return value, err
}

func (d *SqlDb) GetIntegrationExtractValueRefs(projectID int, valueID int, integrationID int) (refs db.IntegrationExtractorChildReferrers, err error) {
	if err = d.validateIntegrationOwnership(projectID, integrationID); err != nil {
		return
	}

	refs.Integrations, err = d.GetObjectReferences(db.IntegrationProps, db.IntegrationExtractValueProps, integrationID)
	return
}

func (d *SqlDb) DeleteIntegrationExtractValue(projectID int, valueID int, integrationID int) error {
	res, err := d.exec(
		"delete from project__integration_extract_value "+
			"where `id`=? and integration_id=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		valueID,
		integrationID,
		projectID)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return db.ErrNotFound
	}

	return nil
}

func (d *SqlDb) UpdateIntegrationExtractValue(projectID int, integrationExtractValue db.IntegrationExtractValue) error {
	err := integrationExtractValue.Validate()

	if err != nil {
		return err
	}

	return d.updateIntegrationPart("project__integration_extract_value", projectID, integrationExtractValue.IntegrationID, integrationExtractValue.ID,
		"update project__integration_extract_value set value_source=?, body_data_type=?, `key`=?, `variable`=?, `name`=?, `variable_type`=? "+
			"where integration_id=? and `id`=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		integrationExtractValue.ValueSource,
		integrationExtractValue.BodyDataType,
		integrationExtractValue.Key,
		integrationExtractValue.Variable,
		integrationExtractValue.Name,
		integrationExtractValue.VariableType,
		integrationExtractValue.IntegrationID,
		integrationExtractValue.ID,
		projectID)
}

func (d *SqlDb) CreateIntegrationMatcher(projectID int, matcher db.IntegrationMatcher) (newMatcher db.IntegrationMatcher, err error) {
	err = matcher.Validate()

	if err != nil {
		return
	}

	matcher.Normalize()

	if err = d.validateIntegrationOwnership(projectID, matcher.IntegrationID); err != nil {
		return
	}

	insertID, err := d.insert(
		"id",
		"insert into project__integration_matcher "+
			"(match_type, `method`, body_data_type, `key`, `value`, integration_id, `name`) values "+
			"(?, ?, ?, ?, ?, ?, ?)",
		matcher.MatchType,
		matcher.Method,
		matcher.BodyDataType,
		matcher.Key,
		matcher.Value,
		matcher.IntegrationID,
		matcher.Name)

	if err != nil {
		return
	}

	newMatcher = matcher
	newMatcher.ID = insertID

	return
}

func (d *SqlDb) GetIntegrationMatchers(projectID int, params db.RetrieveQueryParams, integrationID int) (matchers []db.IntegrationMatcher, err error) {
	query, args, err := squirrel.Select("m.*").
		From("project__integration_matcher as m").
		Where(squirrel.Eq{"integration_id": integrationID}).
		Where("m.integration_id in (select id from project__integration where project_id=?)", projectID).
		OrderBy("m.id").
		ToSql()

	if err != nil {
		return
	}

	_, err = d.selectAll(&matchers, query, args...)

	return
}

func (d *SqlDb) GetIntegrationMatcher(projectID int, matcherID int, integrationID int) (matcher db.IntegrationMatcher, err error) {
	query, args, err := squirrel.Select("m.*").
		From("project__integration_matcher as m").
		Where(squirrel.Eq{"id": matcherID, "integration_id": integrationID}).
		Where("m.integration_id in (select id from project__integration where project_id=?)", projectID).
		OrderBy("m.id").
		ToSql()

	if err != nil {
		return
	}

	err = d.selectOne(&matcher, query, args...)

	return matcher, err
}

func (d *SqlDb) GetIntegrationMatcherRefs(projectID int, matcherID int, integrationID int) (refs db.IntegrationExtractorChildReferrers, err error) {
	if err = d.validateIntegrationOwnership(projectID, integrationID); err != nil {
		return
	}

	refs.Integrations, err = d.GetObjectReferences(db.IntegrationProps, db.IntegrationMatcherProps, matcherID)

	return
}

func (d *SqlDb) DeleteIntegrationMatcher(projectID int, matcherID int, integrationID int) error {
	res, err := d.exec(
		"delete from project__integration_matcher "+
			"where `id`=? and integration_id=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		matcherID,
		integrationID,
		projectID)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return db.ErrNotFound
	}

	return nil
}

func (d *SqlDb) UpdateIntegrationMatcher(projectID int, integrationMatcher db.IntegrationMatcher) error {
	err := integrationMatcher.Validate()

	if err != nil {
		return err
	}

	integrationMatcher.Normalize()

	return d.updateIntegrationPart("project__integration_matcher", projectID, integrationMatcher.IntegrationID, integrationMatcher.ID,
		"update project__integration_matcher set match_type=?, `method`=?, body_data_type=?, `key`=?, `value`=?, `name`=? "+
			"where integration_id=? and `id`=? "+
			"and integration_id in (select id from project__integration where project_id=?)",
		integrationMatcher.MatchType,
		integrationMatcher.Method,
		integrationMatcher.BodyDataType,
		integrationMatcher.Key,
		integrationMatcher.Value,
		integrationMatcher.Name,
		integrationMatcher.IntegrationID,
		integrationMatcher.ID,
		projectID)
}

// updateIntegrationPart runs the UPDATE of a matcher or an extract value and
// returns db.ErrNotFound when the integration of the project has no such row.
// As in updateProjectObject, the row count cannot tell: MySQL counts changed
// rows, so an unchanged save reports 0. When nothing changed, the row is
// looked up in the same transaction. table is a constant of the caller.
func (d *SqlDb) updateIntegrationPart(table string, projectID int, integrationID int, id int, query string, args ...any) error {
	tx, err := d.Sql().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	res, err := d.execTx(tx, query, args...)
	if err = validateMutationResult(res, err); err != nil {
		return err
	}

	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if changed == 0 {
		count, err := tx.SelectInt(
			d.PrepareQuery("select count(1) from "+table+" where integration_id=? and `id`=? "+
				"and integration_id in (select id from project__integration where project_id=?)"),
			integrationID,
			id,
			projectID)
		if err != nil {
			return err
		}

		if count == 0 {
			return db.ErrNotFound
		}
	}

	return tx.Commit()
}
