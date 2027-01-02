package project

import (
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func environmentBackupStore(t *testing.T) (*sql.SqlDb, db.User) {
	t.Helper()
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	store := sql.InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{
		Username: "test", Name: "Test", Email: "test@example.com", Admin: true,
	}})
	require.NoError(t, err)
	return store, user
}

func TestBackup_ExecutionEnvironments(t *testing.T) {
	store, user := environmentBackupStore(t)
	proj, tpl := createBackupFixture(t, store)
	key, err := store.CreateAccessKey(db.AccessKey{Name: "registry", ProjectID: &proj.ID, Type: db.AccessKeyLoginPassword})
	require.NoError(t, err)
	always := db.PullPolicyAlways
	private, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{
		ProjectID: proj.ID, Name: "private", Description: "d", Image: "ghcr.io/acme/ansible:1", PullPolicy: &always, RegistryKeyID: &key.ID,
	})
	require.NoError(t, err)
	common, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: proj.ID, Name: "common", Image: "alpine"})
	require.NoError(t, err)
	tpl.ExecutionEnvironmentID = &private.ID
	require.NoError(t, store.UpdateTemplate(tpl))
	require.NoError(t, store.SetDefaultExecutionEnvironment(proj.ID, &common.ID))

	backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)
	body, err := backup.Marshal()
	require.NoError(t, err)
	assert.NotContains(t, body, "executor_image")

	var read BackupFormat
	require.NoError(t, read.Unmarshal(body))
	read.Meta.Name = "restored"
	require.NoError(t, read.Verify())
	restored, err := read.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	envs, err := store.GetExecutionEnvironments(restored.ID)
	require.NoError(t, err)
	require.Len(t, envs, 2)
	assert.Equal(t, "common", envs[0].Name)
	assert.True(t, envs[0].ProjectDefault)
	assert.Equal(t, "ghcr.io/acme/ansible:1", envs[1].Image)
	assert.Equal(t, db.PullPolicyAlways, *envs[1].PullPolicy)
	require.NotNil(t, envs[1].RegistryKeyID)
	assert.NotEqual(t, key.ID, *envs[1].RegistryKeyID)
	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, envs[1].ID, *templates[0].ExecutionEnvironmentID)
}

func TestRestore_ImagesOfAnOlderBackupBecomeEnvironments(t *testing.T) {
	// The field took any text, so the second one must not make the file useless.
	for _, image := range []string{"my-registry/job:1", "My Registry/Job"} {
		t.Run(image, func(t *testing.T) {
			store, user := environmentBackupStore(t)
			proj, tpl := createBackupFixture(t, store)
			tpl.ID = 0
			tpl.Name = "second"
			_, err := store.CreateTemplate(tpl)
			require.NoError(t, err)
			backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
			require.NoError(t, err)
			body, err := backup.Marshal()
			require.NoError(t, err)

			// The file as version 8 wrote it.
			body = strings.Replace(body, `"version":9`, `"version":8`, 1)
			body = strings.Replace(body, `"version": 9`, `"version": 8`, 1)
			var old BackupFormat
			require.NoError(t, old.Unmarshal(body))
			for i := range old.Templates {
				old.Templates[i].LegacyExecutorImage = new(" " + image + " ")
			}
			old.ExecutionEnvironments = nil
			old.Meta.Name = "restored"

			require.NoError(t, old.Verify())
			restored, err := old.Restore(user, store, proFactory.NewWorkflowStore(store))
			require.NoError(t, err)

			envs, err := store.GetExecutionEnvironments(restored.ID)
			require.NoError(t, err)
			require.Len(t, envs, 1)
			assert.Equal(t, image, envs[0].Image)
			templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
			require.NoError(t, err)
			require.Len(t, templates, 2)
			for _, restoredTemplate := range templates {
				assert.Equal(t, envs[0].ID, *restoredTemplate.ExecutionEnvironmentID)
			}
		})
	}
}

func TestBackupUnmarshal_ReadsTheLegacyImage(t *testing.T) {
	var old BackupFormat
	require.NoError(t, old.Unmarshal(`{"version":8,"meta":{"name":"p"},"templates":[{"name":"t","executor_image":"alpine:3"}]}`))
	require.Len(t, old.Templates, 1)
	require.NotNil(t, old.Templates[0].LegacyExecutorImage)
	assert.Equal(t, "alpine:3", *old.Templates[0].LegacyExecutorImage)
}

func TestVerify_ExecutionEnvironments(t *testing.T) {
	environment := func(name, image string, key *string) BackupExecutionEnvironment {
		return BackupExecutionEnvironment{ExecutionEnvironment: db.ExecutionEnvironment{Name: name, Image: image}, RegistryKey: key}
	}
	keys := []BackupAccessKey{{AccessKey: db.AccessKey{Name: "ssh", Type: db.AccessKeySSH}}}

	tests := []struct {
		name string
		file BackupFormat
		want string
	}{
		{"no image", BackupFormat{ExecutionEnvironments: []BackupExecutionEnvironment{environment("a", "", nil)}}, "image can not be empty"},
		{"a duplicate name", BackupFormat{ExecutionEnvironments: []BackupExecutionEnvironment{environment("a", "alpine", nil), environment("a ", "alpine", nil)}}, "duplicate"},
		{"an unknown key", BackupFormat{Keys: keys, ExecutionEnvironments: []BackupExecutionEnvironment{environment("a", "alpine", new("none"))}}, "registry_key does not exist"},
		{"a key of another type", BackupFormat{Keys: keys, ExecutionEnvironments: []BackupExecutionEnvironment{environment("a", "alpine", new("ssh"))}}, "login with password"},
		{"an unknown default", BackupFormat{Meta: BackupMeta{DefaultExecutionEnvironment: new("none")}}, "default_execution_environment does not exist"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorContains(t, tt.file.Verify(), tt.want)
		})
	}
}

// The store trims the name, so a reference to the untrimmed one must still find it.
func TestRestore_ExecutionEnvironmentNameWithSpaces(t *testing.T) {
	store, user := environmentBackupStore(t)
	proj, _ := createBackupFixture(t, store)
	file, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)
	file.ExecutionEnvironments = []BackupExecutionEnvironment{{ExecutionEnvironment: db.ExecutionEnvironment{Name: " env ", Image: "alpine"}}}
	file.Meta.DefaultExecutionEnvironment = new(" env ")
	file.Templates[0].ExecutionEnvironment = new("env ")
	file.Meta.Name = "restored"

	require.NoError(t, file.Verify())
	restored, err := file.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	envs, err := store.GetExecutionEnvironments(restored.ID)
	require.NoError(t, err)
	require.Len(t, envs, 1)
	assert.True(t, envs[0].ProjectDefault)
	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, envs[0].ID, *templates[0].ExecutionEnvironmentID)
}
