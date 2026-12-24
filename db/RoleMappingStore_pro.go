package db

// RoleMappingStore keeps the IdP group mappings and the roles members hold through them.
type RoleMappingStore interface {
	GetRoleMappings() ([]RoleMapping, error)
	GetRoleMapping(mappingID int) (RoleMapping, error)
	// CreateRoleMapping adds a mapping and gives its role to the users whose last sign-in reported the group.
	CreateRoleMapping(mapping RoleMapping) (RoleMapping, []MappedRole, error)
	// UpdateRoleMappingRole changes the role of a mapping. The members keep the mapping and hold the new role.
	UpdateRoleMappingRole(mappingID int, roleID int) (old RoleMapping, updated RoleMapping, err error)
	// DeleteRoleMapping removes a mapping and returns it with the assignments that went with it.
	DeleteRoleMapping(mappingID int) (RoleMapping, []MappedRole, error)
	// GetProviderGroups lists the group names the provider reported at the last sign-ins of the users.
	GetProviderGroups(provider string) ([]string, error)
	// SyncMappedRoles makes the user's mapped roles equal to the provider's mappings for these groups.
	SyncMappedRoles(userID int, provider string, groups []string) (added []MappedRole, removed []MappedRole, err error)
}
