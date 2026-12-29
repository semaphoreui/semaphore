package db_lib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCollectionsEnv(t *testing.T) {
	vars := []string{"A=1", "ANSIBLE_GALAXY_SERVER_LIST=other"}

	assert.Equal(t, vars, collectionsEnv(LocalAppInstallingArgs{EnvironmentVars: vars}), "off by default")

	env := collectionsEnv(LocalAppInstallingArgs{
		EnvironmentVars: vars,
		GalaxyServer:    &GalaxyServer{URL: "https://semaphore.example.com/api/galaxy/", Token: "secret"},
	})
	assert.Equal(t, []string{
		"A=1", "ANSIBLE_GALAXY_SERVER_LIST=other",
		"ANSIBLE_GALAXY_SERVER_LIST=semaphore",
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_URL=https://semaphore.example.com/api/galaxy/",
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_TOKEN=secret",
	}, env, "the last value of a variable wins")
	assert.Len(t, vars, 2, "roles get the untouched variables")
}

func TestRequirementsChange_WhenTheServerChanges(t *testing.T) {
	dir := t.TempDir()
	file, hash := filepath.Join(dir, "requirements.yml"), filepath.Join(dir, "hash")
	require.NoError(t, os.WriteFile(file, []byte("collections: []"), 0o600))

	assert.True(t, hasRequirementsChanges(file, hash, ""))
	require.NoError(t, writeMD5Hash(file, hash, ""))
	assert.False(t, hasRequirementsChanges(file, hash, ""))
	assert.True(t, hasRequirementsChanges(file, hash, " semaphore"), "switched on")
	require.NoError(t, writeMD5Hash(file, hash, " semaphore"))
	assert.False(t, hasRequirementsChanges(file, hash, " semaphore"))
	assert.True(t, hasRequirementsChanges(file, hash, ""), "switched off")
}

func TestCABundle(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	util.Config = &util.ConfigType{}
	dir := t.TempDir()
	write := func(name string) string {
		file := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(file, []byte(name), 0o600))
		return file
	}
	own, system, task := write("own"), write("system"), write("task")
	content := func(env []string, systemBundles ...string) string {
		file, err := caBundle(own, env, systemBundles)
		require.NoError(t, err)
		defer os.Remove(file) //nolint:errcheck
		got, err := os.ReadFile(file)
		require.NoError(t, err)
		return string(got)
	}

	assert.Equal(t, "system\nown", content(nil, filepath.Join(dir, "missing"), system))
	assert.Equal(t, "task\nown", content([]string{"SSL_CERT_FILE=" + task}, system))
	assert.Equal(t, "\nown", content(nil))
	util.Config.EnvVars = map[string]string{"SSL_CERT_FILE": write("configured")}
	assert.Equal(t, "configured\nown", content(nil, system))

	_, err := caBundle(filepath.Join(dir, "missing"), nil, nil)
	assert.ErrorContains(t, err, "CA certificate of the server")
}

func TestInstallRequirements_RefusesAnotherServer(t *testing.T) {
	tests := map[string][]string{
		"long flag":  {"--server=https://galaxy.ansible.com"},
		"short flag": {"--pre", "-s", "https://galaxy.ansible.com"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			err := (&AnsibleApp{}).InstallRequirements(LocalAppInstallingArgs{
				TplParams:    &db.AnsibleTemplateParams{GalaxyCollectionArgs: args},
				GalaxyServer: &GalaxyServer{URL: "https://semaphore.example.com/api/galaxy/", Token: "secret"},
			})
			assert.ErrorContains(t, err, "--server")
		})
	}
}

func TestSentInClear(t *testing.T) {
	tests := map[string]bool{
		"http://semaphore.example.com/api/galaxy/":  true,
		"http://10.0.0.5:3000/api/galaxy/":          true,
		"https://semaphore.example.com/api/galaxy/": false,
		"http://127.0.0.1:3000/api/galaxy/":         false,
		"http://[::1]:3000/api/galaxy/":             false,
		"http://localhost:3000/api/galaxy/":         false,
	}
	for serverURL, expected := range tests {
		t.Run(serverURL, func(t *testing.T) {
			assert.Equal(t, expected, sentInClear(serverURL))
		})
	}
}
