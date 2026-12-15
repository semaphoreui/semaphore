package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInventoryType_IsWorkspace(t *testing.T) {
	tests := []struct {
		inventoryType InventoryType
		expected      bool
	}{
		{InventoryTerraformWorkspace, true},
		{InventoryTofuWorkspace, true},
		{InventoryTerragruntWorkspace, true},
		{InventoryStatic, false},
		{InventoryStaticYaml, false},
		{InventoryFile, false},
		{InventoryManaged, false},
		{InventoryMcp, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.inventoryType), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.inventoryType.IsWorkspace())
		})
	}
}

func TestInventory_ValidateSharing(t *testing.T) {
	templateID := 7

	tests := []struct {
		name      string
		old       *Inventory
		inventory Inventory
		err       string
	}{
		{
			name:      "a new workspace of a template",
			inventory: Inventory{Type: InventoryTofuWorkspace, TemplateID: &templateID},
		},
		{
			name:      "a new free workspace",
			inventory: Inventory{Type: InventoryTofuWorkspace},
		},
		{
			name:      "a new shared workspace",
			inventory: Inventory{Type: InventoryTofuWorkspace, Shared: true},
		},
		{
			name:      "a workspace of a template becomes shared",
			old:       &Inventory{Type: InventoryTerraformWorkspace, TemplateID: &templateID},
			inventory: Inventory{Type: InventoryTerraformWorkspace, Shared: true},
		},
		{
			name:      "a workspace of a template becomes free",
			old:       &Inventory{Type: InventoryTerraformWorkspace, TemplateID: &templateID},
			inventory: Inventory{Type: InventoryTerraformWorkspace},
		},
		{
			name:      "a free workspace gets an owner",
			old:       &Inventory{Type: InventoryTerraformWorkspace},
			inventory: Inventory{Type: InventoryTerraformWorkspace, TemplateID: &templateID},
		},
		{
			name:      "a free workspace becomes shared",
			old:       &Inventory{Type: InventoryTerraformWorkspace},
			inventory: Inventory{Type: InventoryTerraformWorkspace, Shared: true},
		},
		{
			name:      "a shared workspace stays shared",
			old:       &Inventory{Type: InventoryTerraformWorkspace, Shared: true},
			inventory: Inventory{Type: InventoryTerraformWorkspace, Shared: true},
		},
		{
			name:      "a shared workspace is taken back",
			old:       &Inventory{Type: InventoryTerraformWorkspace, Shared: true},
			inventory: Inventory{Type: InventoryTerraformWorkspace},
			err:       "a shared workspace can not be made not shared",
		},
		{
			name:      "a shared workspace is taken back for a template",
			old:       &Inventory{Type: InventoryTerraformWorkspace, Shared: true},
			inventory: Inventory{Type: InventoryTerraformWorkspace, TemplateID: &templateID},
			err:       "a shared workspace can not be made not shared",
		},
		{
			name:      "a shared workspace gets an owner",
			old:       &Inventory{Type: InventoryTofuWorkspace, Shared: true},
			inventory: Inventory{Type: InventoryTofuWorkspace, Shared: true, TemplateID: &templateID},
			err:       "a shared workspace can not be owned by a template",
		},
		{
			name:      "a new shared workspace with an owner",
			inventory: Inventory{Type: InventoryTofuWorkspace, Shared: true, TemplateID: &templateID},
			err:       "a shared workspace can not be owned by a template",
		},
		{
			name:      "a shared Ansible inventory",
			inventory: Inventory{Type: InventoryStatic, Shared: true},
			err:       "only a workspace can be shared",
		},
		{
			name:      "a shared mcp inventory",
			inventory: Inventory{Type: InventoryMcp, Shared: true},
			err:       "only a workspace can be shared",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.inventory.ValidateSharing(tt.old)
			if tt.err == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.err)
		})
	}
}
