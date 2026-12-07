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

// DeleteIntegrationGroup removes the group with its integrations and their
// task params, which no foreign key covers, in one transaction.
//
// The group row is locked first. A request that adds an integration to the
// group, or moves one into it, checks the foreign key against that row: it
// waits until the group is gone and then fails, rather than add an
// integration the foreign key would delete without its task params. The
// integrations are read with a lock too, so none leaves the group or gets
// its first task params between the read and the delete. SQLite runs on a
// single connection, so nothing interleaves with the transaction there.
func (d *SqlDb) DeleteIntegrationGroup(projectID int, groupID int) error {
	tx, err := d.Sql().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	locked, err := tx.SelectNullInt(
		d.PrepareQuery("select id from project__integration_group where project_id=? and `id`=?"+d.forUpdate()),
		projectID,
		groupID)
	if err != nil {
		return err
	}
	if !locked.Valid {
		return db.ErrNotFound
	}

	var taskParamsIDs []int64
	_, err = tx.Select(&taskParamsIDs,
		d.PrepareQuery("select task_params_id from project__integration "+
			"where project_id=? and group_id=? and task_params_id is not null"+d.forUpdate()),
		projectID,
		groupID)
	if err != nil {
		return err
	}

	_, err = d.execTx(tx, "delete from project__integration where project_id=? and group_id=?", projectID, groupID)
	if err != nil {
		return err
	}

	for _, id := range taskParamsIDs {
		_, err = d.execTx(tx, "delete from project__task_params where project_id=? and `id`=?", projectID, id)
		if err != nil {
			return err
		}
	}

	_, err = d.execTx(tx, "delete from project__integration_group where project_id=? and `id`=?", projectID, groupID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (d *SqlDb) GetIntegrationGroupRefs(projectID int, groupID int) (refs db.IntegrationGroupReferrers, err error) {
	refs.Integrations, err = d.getObjectRefsFrom(projectID, db.IntegrationGroupProps, groupID, db.IntegrationProps)
	return
}
