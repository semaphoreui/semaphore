package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSecretStorageRefs_ReportsBoundVariableGroups(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	storage, err := store.CreateSecretStorage(db.SecretStorage{ProjectID: project.ID, Name: "used", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)
	free, err := store.CreateSecretStorage(db.SecretStorage{ProjectID: project.ID, Name: "free", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)
	bound, err := store.CreateEnvironment(db.Environment{ProjectID: project.ID, Name: "bound", JSON: "{}", SecretStorageID: &storage.ID})
	require.NoError(t, err)
	_, err = store.CreateEnvironment(db.Environment{ProjectID: project.ID, Name: "plain", JSON: "{}"})
	require.NoError(t, err)

	refs, err := store.GetSecretStorageRefs(project.ID, storage.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: bound.ID, Name: "bound"}}, refs.Environments)

	refs, err = store.GetSecretStorageRefs(project.ID, free.ID)
	require.NoError(t, err)
	assert.NotNil(t, refs.Environments, "an empty list, not null, reaches the client")
	assert.Empty(t, refs.Environments)
}

func TestGetSecretStorageRefs_IgnoresVariableGroupsOfOtherProjects(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	storage, err := store.CreateSecretStorage(db.SecretStorage{ProjectID: project.ID, Name: "vault", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)
	_, err = store.CreateEnvironment(db.Environment{ProjectID: other.ID, Name: "foreign", JSON: "{}", SecretStorageID: &storage.ID})
	require.NoError(t, err)

	refs, err := store.GetSecretStorageRefs(project.ID, storage.ID)

	require.NoError(t, err)
	assert.Empty(t, refs.Environments)
}

func TestGetAccessKeyRefs_HasNoVariableGroups(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{Name: "none", Type: db.AccessKeyNone, ProjectID: &project.ID})
	require.NoError(t, err)

	refs, err := store.GetAccessKeyRefs(project.ID, key.ID)

	require.NoError(t, err)
	assert.NotNil(t, refs.Environments)
	assert.Empty(t, refs.Environments)
}
