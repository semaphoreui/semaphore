package runners

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveExecutorType_Default(t *testing.T) {
	tests := []struct {
		name string
		cfg  *util.ExecutorConfig
		want util.ExecutorType
	}{
		{"nil config falls back to local", nil, util.ExecutorTypeLocal},
		{"empty type falls back to local", &util.ExecutorConfig{Type: ""}, util.ExecutorTypeLocal},
		{"explicit local is honored", &util.ExecutorConfig{Type: util.ExecutorTypeLocal}, util.ExecutorTypeLocal},
		{"kubernetes is honored", &util.ExecutorConfig{Type: util.ExecutorTypeKubernetes}, util.ExecutorTypeKubernetes},
		{"docker is honored", &util.ExecutorConfig{Type: util.ExecutorTypeDocker}, util.ExecutorTypeDocker},
		{"unknown values pass through (factory rejects them)", &util.ExecutorConfig{Type: util.ExecutorType("nomad")}, util.ExecutorType("nomad")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, resolveExecutorType(tt.cfg))
		})
	}
}

func TestNewExecutorProvider_Local(t *testing.T) {
	provider, err := newExecutorProvider(&util.ExecutorConfig{Type: util.ExecutorTypeLocal}, nil)
	require.NoError(t, err)
	_, ok := provider.(*tasks.LocalExecutorProvider)
	assert.True(t, ok, "local executor type must yield a LocalExecutorProvider")
}

func TestNewExecutorProvider_NilConfigDefaultsToLocal(t *testing.T) {
	// Old runner deployments may have no Executor block at all; we must not refuse
	// to start them — that would be a silent regression.
	provider, err := newExecutorProvider(nil, nil)
	require.NoError(t, err)
	_, ok := provider.(*tasks.LocalExecutorProvider)
	assert.True(t, ok)
}

func TestNewExecutorProvider_UnknownType(t *testing.T) {
	provider, err := newExecutorProvider(&util.ExecutorConfig{Type: util.ExecutorType("nomad")}, nil)
	assert.Nil(t, provider)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nomad", "error must name the offending type")
}

func TestNewExecutor_DispatchesToProvider(t *testing.T) {
	provider, err := newExecutorProvider(&util.ExecutorConfig{Type: util.ExecutorTypeLocal}, nil)
	require.NoError(t, err)

	jobData := JobData{
		Task:       db.Task{ID: 42, Secret: `{"passwd":"123456"}`},
		Template:   db.Template{ID: 7, App: db.AppAnsible},
		Inventory:  db.Inventory{ID: 3},
		Repository: db.Repository{ID: 5},
	}

	exec, err := newExecutor(jobData, nil, provider)
	require.NoError(t, err)
	require.NotNil(t, exec)

	local, ok := exec.(*tasks.LocalExecutor)
	require.True(t, ok, "local provider must return a *LocalExecutor")
	assert.Equal(t, 42, local.Task.ID)
	assert.Equal(t, 7, local.Template.ID)
	assert.Equal(t, 3, local.Inventory.ID)
	assert.Equal(t, 5, local.Repository.ID)
	assert.NotNil(t, local.App, "provider must populate App so Prepare has somewhere to install requirements")
	assert.Equal(t, `{"passwd":"123456"}`, local.Secret,
		"survey secrets delivered in the job payload must reach the executor")
}

func TestNewExecutor_RejectsNilProvider(t *testing.T) {
	// JobPool may end up with a nil provider when the runner config is malformed at
	// startup. Dispatch must refuse cleanly with a useful message instead of
	// panicking on a nil-interface call.
	exec, err := newExecutor(JobData{}, nil, nil)
	assert.Nil(t, exec)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider")
}

func TestHydrateJobAccessKeys_WiresKeysIntoJobData(t *testing.T) {
	sshKeyID := 11
	becomeKeyID := 22
	vaultKeyID := 33
	inventoryRepoID := 44
	inventoryRepoSSHKeyID := 55

	accessKeys := map[int]db.AccessKey{
		7:                     {ID: 7, Type: db.AccessKeySSH}, // template repo
		sshKeyID:              {ID: sshKeyID, Type: db.AccessKeySSH},
		becomeKeyID:           {ID: becomeKeyID, Type: db.AccessKeyLoginPassword},
		vaultKeyID:            {ID: vaultKeyID, Type: db.AccessKeyLoginPassword},
		inventoryRepoSSHKeyID: {ID: inventoryRepoSSHKeyID, Type: db.AccessKeySSH},
	}

	jobData := JobData{
		Repository: db.Repository{SSHKeyID: 7},
		Inventory: db.Inventory{
			SSHKeyID:     &sshKeyID,
			BecomeKeyID:  &becomeKeyID,
			RepositoryID: &inventoryRepoID,
			Repository: &db.Repository{
				ID:       inventoryRepoID,
				SSHKeyID: inventoryRepoSSHKeyID,
			},
		},
		Template: db.Template{
			Vaults: []db.TemplateVault{{VaultKeyID: &vaultKeyID}},
		},
	}

	hydrateJobAccessKeys(&jobData, accessKeys)

	assert.Equal(t, 7, jobData.Repository.SSHKey.ID, "template repo SSH key wired")
	assert.Equal(t, sshKeyID, jobData.Inventory.SSHKey.ID, "inventory SSH key wired")
	assert.Equal(t, becomeKeyID, jobData.Inventory.BecomeKey.ID, "inventory become key wired")
	require.Len(t, jobData.Template.Vaults, 1)
	require.NotNil(t, jobData.Template.Vaults[0].Vault)
	assert.Equal(t, vaultKeyID, jobData.Template.Vaults[0].Vault.ID, "vault key wired")
	assert.Equal(t, inventoryRepoSSHKeyID, jobData.Inventory.Repository.SSHKey.ID, "inventory repo SSH key wired")
}

// The runner gets the MCP server tokens back from the job's own access keys:
// the inventory itself went over the wire without them.
func TestHydrateJobAccessKeys_McpTokensAfterJSON(t *testing.T) {
	keyID := 41
	sent := JobData{
		Inventory: db.Inventory{Type: db.InventoryMcp, McpServers: []db.McpServer{
			{ID: 1, Name: "github", Enabled: true, Token: "mcp-tok-8d2e41", TokenKeyID: &keyID},
			{ID: 2, Name: "docs", Enabled: true},
		}},
		AccessKeys: map[int]db.AccessKey{keyID: {ID: keyID, Type: db.AccessKeyString, String: "mcp-tok-8d2e41"}},
	}

	body, err := json.Marshal(sent)
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(body), "mcp-tok-8d2e41"), "the token travels once, as the job's key")

	var jobData JobData
	require.NoError(t, json.Unmarshal(body, &jobData))
	assert.Empty(t, jobData.Inventory.McpServers[0].Token)

	hydrateJobAccessKeys(&jobData, map[int]db.AccessKey{})

	assert.Equal(t, "mcp-tok-8d2e41", jobData.Inventory.McpServers[0].Token)
	assert.Empty(t, jobData.Inventory.McpServers[1].Token)
}

// Two jobs of one response hold different tokens under the same key ID (the
// server and the secret were edited between the two tasks). Each job gets its
// own token.
func TestHydrateJobAccessKeys_McpTokensOfTwoJobsStayApart(t *testing.T) {
	keyID := 41
	newJob := func(url, token string) JobData {
		return JobData{
			Inventory: db.Inventory{Type: db.InventoryMcp, McpServers: []db.McpServer{
				{ID: 1, Name: "github", URL: url, Enabled: true, TokenKeyID: &keyID},
			}},
			AccessKeys: map[int]db.AccessKey{keyID: {ID: keyID, Type: db.AccessKeyString, String: token}},
		}
	}

	jobs := []JobData{
		newJob("https://old.example.com/mcp", "mcp-tok-old-51c7"),
		newJob("https://new.example.com/mcp", "mcp-tok-new-a94f"),
	}
	shared := map[int]db.AccessKey{}

	for i := range jobs {
		hydrateJobAccessKeys(&jobs[i], shared)
	}

	assert.Equal(t, "mcp-tok-old-51c7", jobs[0].Inventory.McpServers[0].Token)
	assert.Equal(t, "mcp-tok-new-a94f", jobs[1].Inventory.McpServers[0].Token)
}

// A key of the shared runner state is never taken for an MCP token, even
// under the right ID: it is not the snapshot of this job.
func TestHydrateJobAccessKeys_McpTokenNotTakenFromSharedKeys(t *testing.T) {
	keyID := 41
	jobData := JobData{Inventory: db.Inventory{Type: db.InventoryMcp, McpServers: []db.McpServer{
		{ID: 1, Name: "github", URL: "https://old.example.com/mcp", Enabled: true, TokenKeyID: &keyID},
	}}}

	hydrateJobAccessKeys(&jobData, map[int]db.AccessKey{keyID: {ID: keyID, Type: db.AccessKeyString, String: "mcp-tok-new-a94f"}})

	assert.Empty(t, jobData.Inventory.McpServers[0].Token)
}

// Without the key in the runner state the token stays empty, so AgentApp
// refuses to start the agent rather than run it unauthenticated.
func TestHydrateJobAccessKeys_McpTokenNotSent(t *testing.T) {
	keyID := 41
	jobData := JobData{Inventory: db.Inventory{Type: db.InventoryMcp, McpServers: []db.McpServer{
		{ID: 1, Name: "github", Enabled: true, TokenKeyID: &keyID},
	}}}

	hydrateJobAccessKeys(&jobData, map[int]db.AccessKey{})

	assert.Empty(t, jobData.Inventory.McpServers[0].Token)
}

type containerExecutorFake struct {
	tasks.Executor
	credential *db.LoginPassword
}

func (e *containerExecutorFake) SetRegistryCredential(credential *db.LoginPassword) {
	e.credential = credential
}

func TestSetExecutionEnvironment(t *testing.T) {
	inside := db.Task{}
	inside.SetExecutionEnvironment(&db.ExecutionEnvironment{ID: 1, Name: "ansible", Image: "alpine"})
	keys := map[int]db.AccessKey{4: {ID: 4, LoginPassword: db.LoginPassword{Login: "robot", Password: "secret"}}}

	tests := []struct {
		name     string
		executor tasks.Executor
		job      JobData
		login    string
		wantErr  string
	}{
		{"no environment on the host", &tasks.LocalExecutor{}, JobData{}, "", ""},
		{"an environment on the host", &tasks.LocalExecutor{}, JobData{Task: inside}, "", "can not run tasks in containers"},
		{"an anonymous pull", &containerExecutorFake{}, JobData{Task: inside}, "", ""},
		{"a pull with a credential", &containerExecutorFake{}, JobData{Task: inside, AccessKeys: keys, RegistryKeyID: new(4)}, "robot", ""},
		{"a credential that was not sent", &containerExecutorFake{}, JobData{Task: inside, RegistryKeyID: new(4)}, "", "did not send the registry credential"},
		{"an image that was not sent", &containerExecutorFake{}, JobData{Task: db.Task{ExecutionEnvironmentID: new(1)}}, "", "did not send the image"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := setExecutionEnvironment(tt.executor, tt.job)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			if fake, ok := tt.executor.(*containerExecutorFake); ok && tt.login != "" {
				require.NotNil(t, fake.credential)
				assert.Equal(t, tt.login, fake.credential.Login)
			}
		})
	}
}

func TestSetCommonHeaders_ReportsTheExecutor(t *testing.T) {
	initConfig(t)
	util.Config.Runner.Executor = &util.ExecutorConfig{Type: util.ExecutorTypeDocker}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	(&JobPool{}).setCommonHeaders(req)
	assert.Equal(t, "docker", req.Header.Get("X-Runner-Executor"))
}
