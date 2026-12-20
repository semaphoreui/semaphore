package tasks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func newExtraVarsExecutor(t *testing.T) *LocalExecutor {
	t.Helper()
	setupExecutorConfig(t)
	util.Config = &util.ConfigType{
		TmpPath: t.TempDir(),
		Process: &util.ConfigProcess{},
	}
	executor := &LocalExecutor{
		Task:      db.Task{ID: 42, CommitMessage: "{{ 1 + 1 }}"},
		Template:  db.Template{ProjectID: 3, Playbook: "test.yml"},
		Inventory: db.Inventory{Type: db.InventoryFile, Inventory: "localhost,"},
	}
	t.Cleanup(executor.Cleanup)
	return executor
}

func TestAnsibleExtraVarsLiteral(t *testing.T) {
	executor := newExtraVarsExecutor(t)
	// Task API inputs and integration-extracted values both arrive through
	// Task.Environment, overriding the template's variable group.
	runner := TaskRunner{
		Task:        db.Task{Environment: `{"release":"2026.08","ref":"{{ 6 * 7 }}","nested":[{"key":"{% if true %}ok{% endif %}"}]}`},
		Environment: db.Environment{JSON: `{"ref":"old","note":"{# comment #}","value":"#jinja2: variable_start_string:'[['\n[[ 1 ]]","flag":true,"number":7,"empty":null}`},
	}
	require.NoError(t, runner.populateTaskEnvironment())
	executor.Environment = runner.Environment
	executor.Secret = "{}"
	args, inputs, err := executor.getPlaybookArgs("admin", nil)
	require.NoError(t, err)
	assert.Empty(t, inputs)
	file := executor.extraVarsFile
	assert.Equal(t, []string{"-i", "localhost,", "--extra-vars", "@" + file, "test.yml"}, args)
	assert.Equal(t, util.Config.GetProjectTmpDir(3), filepath.Dir(file))
	info, err := os.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	for _, value := range []string{"{{ 6 * 7 }}", "{% if true %}ok{% endif %}", "{# comment #}", "#jinja2:", "{{ 1 + 1 }}"} {
		assert.Contains(t, string(content), `!unsafe "`+value)
	}
	var vars map[string]any
	require.NoError(t, yaml.Unmarshal(content, &vars))
	assert.Equal(t, "2026.08", vars["release"])
	assert.Equal(t, true, vars["flag"])
	assert.Equal(t, 7, vars["number"])
	assert.Contains(t, vars, "empty")
	assert.Nil(t, vars["empty"])
	executor.Cleanup()
	assert.NoFileExists(t, file)
}

func TestAnsibleExtraVarsVault(t *testing.T) {
	for _, source := range []string{"survey", "group"} {
		t.Run(source, func(t *testing.T) {
			executor := newExtraVarsExecutor(t)
			executor.vaultFileInstallations = map[string]ssh.AccessKeyInstallation{"existing": {Password: "original"}}
			const value = "secret {{ 1 + 1 }}"
			if source == "survey" {
				executor.Secret = `{"token":"secret {{ 1 + 1 }}"}`
			} else {
				executor.Environment.Secrets = []db.EnvironmentSecret{{Name: "token", Type: db.EnvironmentSecretVar, Secret: value}}
			}
			args, inputs, err := executor.getPlaybookArgs("admin", nil)
			require.NoError(t, err)
			content, err := os.ReadFile(executor.extraVarsFile)
			require.NoError(t, err)
			header, _, ok := strings.Cut(string(content), "\n")
			require.True(t, ok)
			require.True(t, strings.HasPrefix(header, "$ANSIBLE_VAULT;1.2;AES256;"))
			id := strings.TrimPrefix(header, "$ANSIBLE_VAULT;1.2;AES256;")
			require.NotEmpty(t, id)
			assert.Contains(t, args, "--vault-id="+id+"@prompt")
			assert.Contains(t, args, "--vault-id=existing@prompt")
			assert.Equal(t, "original", inputs["Vault password (existing):"])
			password := inputs["Vault password ("+id+"):"]
			require.NotEmpty(t, password)
			for _, secret := range []string{value, password} {
				assert.NotContains(t, strings.Join(args, " "), secret)
				assert.NotContains(t, string(content), secret)
			}
			file := executor.extraVarsFile
			executor.Cleanup()
			assert.NoFileExists(t, file)
		})
	}
}

func TestAnsibleExtraVarsRejectInvalidInput(t *testing.T) {
	for _, tc := range []struct{ name, env, secret string }{
		{"bad environment", "{", ""},
		{"null environment", "null", ""},
		{"bad secret", "{}", "{"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			executor := newExtraVarsExecutor(t)
			executor.Environment.JSON, executor.Secret = tc.env, tc.secret
			args, inputs, err := executor.getPlaybookArgs("admin", nil)
			require.ErrorContains(t, err, "prepare Ansible extra vars")
			assert.Empty(t, args)
			assert.Empty(t, inputs)
			assert.Empty(t, executor.extraVarsFile)
		})
	}
}

func TestAnsibleExtraVarsFileError(t *testing.T) {
	executor := newExtraVarsExecutor(t)
	executor.Secret = `{"token":"private"}`
	// A regular file in place of the project directory fails even as root.
	require.NoError(t, os.WriteFile(util.Config.GetProjectTmpDir(3), nil, 0o600))
	args, inputs, err := executor.getPlaybookArgs("admin", nil)
	require.ErrorContains(t, err, "prepare Ansible extra vars")
	assert.NotContains(t, err.Error(), "private")
	assert.Empty(t, args)
	assert.Empty(t, inputs)
	assert.Empty(t, executor.extraVarsFile)
}
