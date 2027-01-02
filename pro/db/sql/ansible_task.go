package sql

import (
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
)

type AnsibleTaskStoreImpl struct {
}

func NewAnsibleTask(connection *sql.SqlDbConnection) db.AnsibleTaskRepository {
	return &AnsibleTaskStoreImpl{}
}

func (d *AnsibleTaskStoreImpl) CreateAnsibleTaskError(error db.AnsibleTaskError) error {
	return nil
}

func (d *AnsibleTaskStoreImpl) GetAnsibleTaskErrors(projectID int, taskID int) (res []db.AnsibleTaskError, err error) {
	return
}

func (d *AnsibleTaskStoreImpl) RecordTaskHosts(projectID int, taskID int, hosts []db.AnsibleTaskHost) (map[string]int, error) {
	return nil, nil
}

func (d *AnsibleTaskStoreImpl) LinkInventoryHosts(projectID int, taskID int, inventoryID int, hosts []db.AnsibleTaskHost, hostIDs map[string]int) error {
	return nil
}
