package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateInventoryPath(t *testing.T) {
	tests := []struct {
		name  string
		file  string
		valid bool
	}{
		{"file in a directory", "inventories/prod/hosts", true},
		{"dot-dot staying inside", "inventories/test/../prod", true},

		{"absolute path", "/etc/semaphore/hosts", false},
		{"parent escape", "../../../../etc/semaphore/hosts", false},
		{"hidden parent escape", "inventories/../../hosts", false},
		{"windows absolute path", "c:\\ansible\\hosts", false},
		{"windows parent escape", "..\\hosts", false},
		{"backslash kept by the server", "dir\\sub/../../hosts", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInventoryPath(tt.file)
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestValidateInventoryPath_ErrorTellsTheRemedy(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		expected string
	}{
		{
			"absolute path",
			"/etc/ansible/hosts",
			"inventory file must be a relative path inside the repository",
		},
		{
			"parent escape",
			"../hosts",
			"inventory file must not point outside the repository",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInventoryPath(tt.file)
			assert.EqualError(t, err, tt.expected+
				"; to use a file outside a Git repository, create a local repository"+
				" for its folder and select it in the inventory")
		})
	}
}
