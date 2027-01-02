package factory

import (
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro/db/sql"
)

func NewTerraformStore(store db.Store) db.TerraformStore {
	return &sql.TerraformStoreImpl{}
}

func NewAnsibleTaskRepository(store db.Store) db.AnsibleTaskRepository {
	return &sql.AnsibleTaskStoreImpl{}
}

func NewWorkflowStore(store db.Store) db.WorkflowManager {
	return &sql.WorkflowStoreImpl{}
}

func NewGlobalRoleStore(store db.Store) db.GlobalRoleStore {
	return &sql.GlobalRoleStoreImpl{}
}

func NewRoleMappingStore(store db.Store) db.RoleMappingStore {
	return &sql.RoleMappingStoreImpl{}
}

func NewHostRepository(store db.Store) db.HostRepository {
	return &sql.HostStoreImpl{}
}

func NewGalaxyStore(store db.Store) db.GalaxyStore {
	return &sql.GalaxyStoreImpl{}
}
