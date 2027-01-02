package server

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
)

// The database refuses both too, but only after the secret is changed in its storage.
func TestAccessKeyService_KeepsARegistryCredentialInUse(t *testing.T) {
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{}
	projectID := 1
	storageID := 5
	key := db.AccessKey{ID: 10, ProjectID: &projectID, Name: "registry", Type: db.AccessKeyLoginPassword, SourceStorageID: &storageID}
	repo := &mockAccessKeyRepo{
		keys: []db.AccessKey{key},
		refs: db.ObjectReferrers{ExecutionEnvironments: []db.ObjectReferrer{{ID: 3, Name: "ansible"}}},
	}

	t.Run("delete", func(t *testing.T) {
		spy := &spyEncryption{}
		err := NewAccessKeyService(repo, spy, &mockSecretStorageRepository{}, repo).Delete(projectID, key.ID)
		assert.ErrorContains(t, err, "ansible")
		assert.False(t, spy.deleted)
	})
	t.Run("another type", func(t *testing.T) {
		spy := &spyEncryption{}
		changed := key
		changed.Type = db.AccessKeySSH
		changed.OverrideSecret = true
		err := NewAccessKeyService(repo, spy, nil, repo).Update(changed)
		assert.ErrorContains(t, err, "ansible")
		assert.False(t, spy.serialized)
	})
}
