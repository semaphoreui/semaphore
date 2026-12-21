package server

import (
	"errors"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretStorageDelete_RemovesOwnedKeysWithoutCascade(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	// MySQL 8 has no access_key.storage_id foreign key, the service must delete the keys itself.
	_, err := store.Sql().Exec("PRAGMA foreign_keys = OFF")
	require.NoError(t, err)
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	storage, err := store.CreateSecretStorage(db.SecretStorage{ProjectID: project.ID, Name: "vault", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)
	_, err = store.CreateAccessKey(db.AccessKey{Name: "token", Type: db.AccessKeyString, ProjectID: &project.ID, Owner: db.AccessKeySecretStorage, StorageID: &storage.ID})
	require.NoError(t, err)
	keyService := NewAccessKeyService(store, NewAccessKeyEncryptionService(store, nil, nil, nil), store, store)
	service := &SecretStorageServiceImpl{secretStorageRepo: store, accessKeyRepo: store, accessKeyService: keyService}

	require.NoError(t, service.Delete(project.ID, storage.ID))

	keys, err := store.GetAccessKeys(project.ID, db.GetAccessKeyOptions{Owner: db.AccessKeySecretStorage, StorageID: &storage.ID}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Empty(t, keys)
	_, err = store.GetSecretStorage(project.ID, storage.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

type deleteTrackingStorageRepo struct {
	mockSecretStorageRepository
	mockAccessKeyRepo
	deleted   bool
	deleteErr map[int]error
}

func (f *deleteTrackingStorageRepo) WithSecretStorageLock(_, _ int, fn func(db.SecretStorageTx) error) error {
	return fn(f)
}

func (f *deleteTrackingStorageRepo) GetAccessKeys(int, db.GetAccessKeyOptions, db.RetrieveQueryParams) ([]db.AccessKey, error) {
	return f.keys, nil
}

func (f *deleteTrackingStorageRepo) DeleteAccessKey(_ int, keyID int) error {
	return f.deleteErr[keyID]
}

func (r *deleteTrackingStorageRepo) DeleteSecretStorage(int, int) error {
	r.deleted = true
	return nil
}

func TestSecretStorageDelete_KeyFailureKeepsStorage(t *testing.T) {
	repo := &deleteTrackingStorageRepo{
		mockAccessKeyRepo: mockAccessKeyRepo{keys: []db.AccessKey{{ID: 1}, {ID: 2}}},
		deleteErr:         map[int]error{1: db.ErrNotFound, 2: errors.New("boom")},
	}
	service := &SecretStorageServiceImpl{secretStorageRepo: repo}

	err := service.Delete(1, 5)

	require.ErrorContains(t, err, "boom")
	assert.False(t, repo.deleted, "the storage row is kept")
}

// storedSecretStorage creates a vault storage with its token in a store which
// enforces foreign keys, the way SQLite and PostgreSQL do.
func storedSecretStorage(t *testing.T, syncEnabled bool) (*sql.SqlDb, *SecretStorageServiceImpl, db.SecretStorage, db.AccessKey) {
	t.Helper()
	store := sql.InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	storage, err := store.CreateSecretStorage(db.SecretStorage{
		ProjectID:    project.ID,
		Name:         "vault",
		Type:         db.SecretStorageTypeVault,
		SyncEnabled:  syncEnabled,
		SyncInterval: 1,
	})
	require.NoError(t, err)
	require.Equal(t, syncEnabled, storage.SyncEnabled)
	token, err := store.CreateAccessKey(db.AccessKey{Name: "token", Type: db.AccessKeyString, ProjectID: &project.ID, Owner: db.AccessKeySecretStorage, StorageID: &storage.ID})
	require.NoError(t, err)
	keyService := NewAccessKeyService(store, NewAccessKeyEncryptionService(store, nil, nil, nil), store, store)
	service := &SecretStorageServiceImpl{secretStorageRepo: store, accessKeyRepo: store, accessKeyService: keyService}
	return store, service, storage, token
}

// storeKeyIn creates a project key whose secret is kept in the storage.
func storeKeyIn(t *testing.T, store *sql.SqlDb, storage db.SecretStorage) db.AccessKey {
	t.Helper()
	path := "team/stored"
	source := db.AccessKeySourceStorageVault
	key, err := store.CreateAccessKey(db.AccessKey{
		Name:              "stored",
		Type:              db.AccessKeyString,
		ProjectID:         &storage.ProjectID,
		SourceStorageID:   &storage.ID,
		SourceStorageKey:  &path,
		SourceStorageType: &source,
	})
	require.NoError(t, err)
	return key
}

func TestSecretStorageDelete_RefusedWhileInUseKeepsEverything(t *testing.T) {
	tests := []struct {
		name        string
		syncEnabled bool
		group       bool
		key         bool
		want        string
	}{
		{name: "variable group bound to the storage", group: true, want: `variable group "bound"`},
		{name: "key kept in the storage", key: true, want: `key "stored"`},
		{name: "variable group bound to a synced storage", syncEnabled: true, group: true, key: true, want: `variable group "bound"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, service, storage, token := storedSecretStorage(t, tt.syncEnabled)
			kept := []db.AccessKey{token}
			if tt.group {
				_, err := store.CreateEnvironment(db.Environment{ProjectID: storage.ProjectID, Name: "bound", JSON: "{}", SecretStorageID: &storage.ID})
				require.NoError(t, err)
			}
			if tt.key {
				kept = append(kept, storeKeyIn(t, store, storage))
			}

			err := service.Delete(storage.ProjectID, storage.ID)

			require.ErrorIs(t, err, db.ErrInvalidOperation)
			assert.ErrorContains(t, err, tt.want)
			for _, key := range kept {
				_, err = store.GetAccessKey(storage.ProjectID, key.ID)
				assert.NoError(t, err, "key %q is kept", key.Name)
			}
			_, err = store.GetSecretStorage(storage.ProjectID, storage.ID)
			assert.NoError(t, err, "the storage row is kept")
		})
	}
}

func TestSecretStorageDelete_SyncedStorageGoesWithTheKeysKeptInIt(t *testing.T) {
	store, service, storage, token := storedSecretStorage(t, true)
	stored := storeKeyIn(t, store, storage)

	require.NoError(t, service.Delete(storage.ProjectID, storage.ID))

	for _, key := range []db.AccessKey{token, stored} {
		_, err := store.GetAccessKey(storage.ProjectID, key.ID)
		assert.ErrorIs(t, err, db.ErrNotFound, "key %q", key.Name)
	}
	_, err := store.GetSecretStorage(storage.ProjectID, storage.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

func TestSecretStorageDelete_LateFailureRollsBackKeys(t *testing.T) {
	store, service, storage, token := storedSecretStorage(t, true)
	stored := storeKeyIn(t, store, storage)
	// Introduce a reference after the preflight check, just before the final
	// delete. The foreign key must reject the delete and restore both keys.
	_, err := store.Sql().Exec(`create trigger bind_group before delete on project__secret_storage
		begin
			insert into project__environment (project_id, name, json, secret_storage_id)
			values (old.project_id, 'late', '{}', old.id);
		end`)
	require.NoError(t, err)

	err = service.Delete(storage.ProjectID, storage.ID)

	require.ErrorIs(t, err, db.ErrInvalidOperation)
	for _, key := range []db.AccessKey{token, stored} {
		_, err = store.GetAccessKey(storage.ProjectID, key.ID)
		assert.NoError(t, err, "key %q is kept", key.Name)
	}
	_, err = store.GetSecretStorage(storage.ProjectID, storage.ID)
	assert.NoError(t, err)
}

type updateTrackingStorageRepo struct {
	db.SecretStorageManager
	updated bool
}

func (r *updateTrackingStorageRepo) UpdateSecretStorage(db.SecretStorage) error {
	r.updated = true
	return nil
}

func TestSecretStorageUpdate_UnsupportedSourceIsRefusedBeforeSaving(t *testing.T) {
	for _, secret := range []string{"token", ""} {
		repo := &updateTrackingStorageRepo{}
		sourceType := db.AccessKeySourceStorageType("unknown")
		service := &SecretStorageServiceImpl{secretStorageRepo: repo}

		err := service.Update(db.SecretStorage{ID: 5, ProjectID: 1, Type: db.SecretStorageTypeVault, Secret: secret, SourceStorageType: &sourceType})

		require.ErrorContains(t, err, "unsupported source storage type", "secret %q", secret)
		assert.False(t, repo.updated, "the storage row is not written, secret %q", secret)
	}
}
