package db

type TerraformStore interface {
	CreateTerraformInventoryAlias(alias TerraformInventoryAlias) (TerraformInventoryAlias, error)
	GetTerraformInventoryAliasByAlias(alias string) (TerraformInventoryAlias, error)
	GetTerraformInventoryAlias(projectID int, inventoryID int, aliasID string) (TerraformInventoryAlias, error)
	GetTerraformInventoryAliases(projectID, inventoryID int) ([]TerraformInventoryAlias, error)
	UpdateTerraformInventoryAlias(alias TerraformInventoryAlias) error
	DeleteTerraformInventoryAlias(projectID int, inventoryID int, aliasID string) error

	CreateTerraformInventoryState(State TerraformInventoryState) (TerraformInventoryState, error)
	GetTerraformInventoryState(projectID int, inventoryId int, stateID int) (TerraformInventoryState, error)
	GetTerraformInventoryStates(projectID, inventoryID int, params RetrieveQueryParams) ([]TerraformInventoryState, error)
	DeleteTerraformInventoryState(projectID int, inventoryId int, stateID int) error

	// LockTerraformInventoryState takes the lock of the inventory's state. When it is
	// already held, acquired is false and holder is the lock that is in the way. A lock is
	// never taken over: only UnlockTerraformInventoryState releases it.
	LockTerraformInventoryState(lock TerraformInventoryLock) (holder TerraformInventoryLock, acquired bool, err error)
	// GetTerraformInventoryLock returns ErrNotFound when the state is not locked.
	GetTerraformInventoryLock(projectID, inventoryID int) (TerraformInventoryLock, error)
	// GetTerraformInventoryLockByAliasHash returns ErrNotFound when no lock was taken with
	// the alias.
	GetTerraformInventoryLockByAliasHash(aliasHash string) (TerraformInventoryLock, error)
	// UnlockTerraformInventoryState releases the lock with the given ID and does nothing
	// when the state is locked with another one.
	UnlockTerraformInventoryState(projectID, inventoryID int, lockID string) error

	GetTerraformStateCount() (int, error)
}
