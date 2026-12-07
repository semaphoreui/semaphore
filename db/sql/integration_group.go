package sql

import (
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// validateIntegrationGroupEndpoint checks that the endpoint the group runs
// from belongs to the group's own project, and that the group's own key, if
// it overrides the authorization, does too.
func (d *SqlDb) validateIntegrationGroupEndpoint(group db.IntegrationGroup) error {
	var endpoint db.Endpoint
	err := d.getObject(group.ProjectID, db.EndpointProps, group.EndpointID, &endpoint)
	if errors.Is(err, db.ErrNotFound) {
		return common_errors.NewValidationError("Endpoint does not exist in the project")
	}
	if err != nil {
		return err
	}

	if group.AuthOverride {
		return d.validateAuthSecret(group.ProjectID, group.IntegrationAuth)
	}

	return nil
}

func (d *SqlDb) CreateIntegrationGroup(group db.IntegrationGroup) (newGroup db.IntegrationGroup, err error) {
	if err = group.Validate(); err != nil {
		return
	}

	group.NormalizeAuth()

	if err = d.validateIntegrationGroupEndpoint(group); err != nil {
		return
	}

	insertID, err := d.insert(
		"id",
		"insert into project__integration_group "+
			"(project_id, `name`, endpoint_id, auth_override, auth_method, auth_secret_id, auth_header) values "+
			"(?, ?, ?, ?, ?, ?, ?)",
		group.ProjectID,
		group.Name,
		group.EndpointID,
		group.AuthOverride,
		group.AuthMethod,
		group.AuthSecretID,
		group.AuthHeader)
	if err != nil {
		return
	}

	newGroup = group
	newGroup.ID = insertID

	return
}

func (d *SqlDb) GetIntegrationGroups(projectID int, params db.RetrieveQueryParams) (groups []db.IntegrationGroup, err error) {
	err = d.getObjects(projectID, db.IntegrationGroupProps, params, nil, &groups)
	return
}

func (d *SqlDb) GetIntegrationGroup(projectID int, groupID int) (group db.IntegrationGroup, err error) {
	err = d.getObject(projectID, db.IntegrationGroupProps, groupID, &group)
	return
}

func (d *SqlDb) GetIntegrationGroupsByEndpoint(projectID int, endpointID int) (groups []db.IntegrationGroup, err error) {
	err = d.getObjects(projectID, db.IntegrationGroupProps, db.RetrieveQueryParams{},
		func(q squirrel.SelectBuilder) squirrel.SelectBuilder {
			return q.Where("endpoint_id=?", endpointID)
		},
		&groups)
	return
}

func (d *SqlDb) UpdateIntegrationGroup(group db.IntegrationGroup) error {
	if err := group.Validate(); err != nil {
		return err
	}

	group.NormalizeAuth()

	if err := d.validateIntegrationGroupEndpoint(group); err != nil {
		return err
	}

	return d.updateProjectObject(db.IntegrationGroupProps, group.ProjectID, group.ID,
		"update project__integration_group set "+
			"`name`=?, "+
			"endpoint_id=?, "+
			"auth_override=?, "+
			"auth_method=?, "+
			"auth_secret_id=?, "+
			"auth_header=? "+
			"where project_id=? and `id`=?",
		group.Name,
		group.EndpointID,
		group.AuthOverride,
		group.AuthMethod,
		group.AuthSecretID,
		group.AuthHeader,
		group.ProjectID,
		group.ID)
}

// DeleteIntegrationGroup removes the group with its integrations. Each
// integration is deleted here and not left to the foreign key, so its task
// params row, which no foreign key covers, goes with it.
func (d *SqlDb) DeleteIntegrationGroup(projectID int, groupID int) error {
	var group db.IntegrationGroup
	if err := d.getObject(projectID, db.IntegrationGroupProps, groupID, &group); err != nil {
		return err
	}

	integrations, err := d.GetIntegrationsByGroup(projectID, groupID, false)
	if err != nil {
		return err
	}

	for _, integration := range integrations {
		if err = d.deleteIntegrationOfGroup(integration); err != nil {
			return err
		}
	}

	return d.deleteObject(projectID, db.IntegrationGroupProps, groupID)
}

// deleteIntegrationOfGroup deletes an integration read from its group's list,
// together with its task params. The list only says which integrations to
// look at: another request may have changed one since it was read, so what
// decides is the row as it is now, read and deleted in one transaction.
//
//   - It may have been moved to a different group, and then it is not this
//     group's to delete. The group is part of both statements.
//   - Its task params may have been saved for the first time. The list has
//     none for it, and the new row would stay behind for good.
//
// The read locks the row, so it cannot change before the delete.
func (d *SqlDb) deleteIntegrationOfGroup(integration db.Integration) error {
	tx, err := d.Sql().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	taskParamsID, err := tx.SelectNullInt(
		d.PrepareQuery(
			"select task_params_id from project__integration "+
				"where project_id=? and `id`=? and group_id=?"+d.forUpdate()),
		integration.ProjectID,
		integration.ID,
		integration.GroupID)
	if err != nil {
		return err
	}

	res, err := d.execTx(tx,
		"delete from project__integration where project_id=? and `id`=? and group_id=?",
		integration.ProjectID,
		integration.ID,
		integration.GroupID)
	if err = validateMutationResult(res, err); err != nil {
		return err
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return err
	}

	// Moved or deleted meanwhile: it and its task params are not touched.
	if deleted == 0 {
		return nil
	}

	if taskParamsID.Valid {
		_, err = d.execTx(tx,
			"delete from project__task_params where project_id=? and `id`=?",
			integration.ProjectID,
			taskParamsID.Int64)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (d *SqlDb) GetIntegrationGroupRefs(projectID int, groupID int) (refs db.IntegrationGroupReferrers, err error) {
	refs.Integrations, err = d.getObjectRefsFrom(projectID, db.IntegrationGroupProps, groupID, db.IntegrationProps)
	return
}
