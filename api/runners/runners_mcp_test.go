package runners

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/runners"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const runnerMcpToken = "mcp-tok-8d2e41"

func mcpTaskRunner(servers []db.McpServer) *tasks.TaskRunner {
	tr := tasks.NewTaskRunner(db.Task{ID: 5, ProjectID: 3}, nil, "", nil)
	tr.Inventory = db.Inventory{ID: 9, ProjectID: 3, Type: db.InventoryMcp, McpServers: servers}
	return tr
}

// The token of an MCP server goes to the runner as a decrypted access key of
// the task's own job, keyed by its ID, and never inside the serialized
// inventory or among the keys the jobs of a response share.
func TestCollectMcpTokenKeys(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	c := &RunnerController{encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}

	keyID := 41
	tr := mcpTaskRunner([]db.McpServer{
		{ID: 1, Name: "github", URL: "https://mcp.example.com/github", Enabled: true, Token: runnerMcpToken, TokenKeyID: &keyID},
		{ID: 2, Name: "docs", URL: "https://mcp.example.com/docs", Enabled: true},
	})

	keys, err := c.collectMcpTokenKeys(tr, 1)
	require.NoError(t, err)

	require.Len(t, keys, 1)
	require.Contains(t, keys, keyID)
	assert.Equal(t, runnerMcpToken, keys[keyID].String)
	assert.Equal(t, db.AccessKeyString, keys[keyID].Type)
	assert.Equal(t, db.AccessKeyShared, keys[keyID].Owner)

	inventory, err := json.Marshal(tr.Inventory)
	require.NoError(t, err)
	assert.NotContains(t, string(inventory), runnerMcpToken)
	assert.Contains(t, string(inventory), `"token_key_id":41`)

	shared := map[int]db.AccessKey{}
	require.NoError(t, c.collectTaskAccessKeys(tr, 1, shared))
	assert.NotContains(t, shared, keyID)
}

// agentTaskRunner returns a task of a Claude Code template that was queued with
// this version of the secret 61.
func agentTaskRunner(t *testing.T, pool *tasks.TaskPool, encryption server.AccessKeyEncryptionService, task db.Task, key db.AccessKey) *tasks.TaskRunner {
	t.Helper()
	key.ID = 61
	key.Name = "llm key"
	require.NoError(t, encryption.SerializeSecret(&key))
	key.String, key.LoginPassword, key.SshKey = "", db.LoginPassword{}, db.SshKey{}

	tr := tasks.NewTaskRunner(task, pool, "", nil)
	tr.Template = db.Template{ID: task.TemplateID, ProjectID: task.ProjectID, App: db.AppClaude, HarnessKeyID: &key.ID, HarnessKey: &key}
	return tr
}

// Two agent tasks of one runner were queued before and after an edit of their
// secret. Each job carries its own version of the key, outside the template and
// outside the keys the jobs share: there it could also replace the key of a
// task of another kind.
func TestPrepareRemoteJob_AgentAPIKeysOfTwoJobsStayApart(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	encryption := server.NewAccessKeyEncryptionService(store, store, store, store)
	c := &RunnerController{encryptionService: encryption}
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)
	state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}
	values := []string{"llm-key-old-91be44", "llm-key-new-07d3aa"}

	for i, value := range values {
		tr := agentTaskRunner(t, &pool, encryption, db.Task{ID: 5 + i, ProjectID: 3, TemplateID: 7},
			db.AccessKey{Type: db.AccessKeyString, String: value})
		c.prepareRemoteJob(tr, &db.Runner{ID: 1}, &state)
	}

	body, err := json.Marshal(state)
	require.NoError(t, err)
	var received runners.RunnerState
	require.NoError(t, json.Unmarshal(body, &received))
	require.Len(t, received.NewJobs, len(values))

	for i, value := range values {
		job := received.NewJobs[i]
		require.NotNil(t, job.Template.HarnessKeyID)
		assert.Equal(t, value, job.AccessKeys[*job.Template.HarnessKeyID].String)
		assert.Equal(t, 1, strings.Count(string(body), value), "the key travels once, as the job's key")
	}
	assert.NotContains(t, received.AccessKeys, 61)
}

// The secret of a template became a password or an SSH key. The agent can not
// use it, so the task fails on the server and the runner gets nothing of it.
func TestPrepareRemoteJob_AgentKeyOfAnotherTypeIsNotSent(t *testing.T) {
	const secret = "not-for-the-runner-5f1c"

	for _, key := range []db.AccessKey{
		{Type: db.AccessKeyLoginPassword, LoginPassword: db.LoginPassword{Login: "root", Password: secret}},
		{Type: db.AccessKeySSH, SshKey: db.SshKey{Login: "root", PrivateKey: secret}},
	} {
		t.Run(string(key.Type), func(t *testing.T) {
			store := sql.InitConfigCreateTestStore()
			util.Config.Apps = map[string]util.App{string(db.AppClaude): {Active: true}}
			encryption := server.NewAccessKeyEncryptionService(store, store, store, store)
			pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)
			c := &RunnerController{taskPool: &pool, encryptionService: encryption}

			project, err := store.CreateProject(db.Project{Name: "agents"})
			require.NoError(t, err)
			none, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Type: db.AccessKeyNone})
			require.NoError(t, err)
			llm, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Name: "llm key", Type: db.AccessKeyString})
			require.NoError(t, err)
			repo, err := store.CreateRepository(db.Repository{ProjectID: project.ID, SSHKeyID: none.ID, Name: "repo", GitURL: "git@example.com:test/test", GitBranch: "main"})
			require.NoError(t, err)
			template, err := store.CreateTemplate(db.Template{
				Name: "agent", App: db.AppClaude, ProjectID: project.ID, RepositoryID: repo.ID,
				TaskParams: db.MapStringAnyField{"prompt": "fix the build"}, HarnessKeyID: &llm.ID,
			})
			require.NoError(t, err)
			task, err := store.CreateTask(db.Task{ProjectID: project.ID, TemplateID: template.ID}, 0)
			require.NoError(t, err)

			tr := agentTaskRunner(t, &pool, encryption, task, key)
			var output strings.Builder
			tr.AddLogListener(func(_ time.Time, msg string) { output.WriteString(msg + "\n") })
			state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}
			// The pool is not running, so nothing would take the finished task.
			require.True(t, pool.StateStore().TryFinalize(task.ID))

			c.prepareRemoteJob(tr, &db.Runner{ID: 1}, &state)

			assert.Empty(t, state.NewJobs)
			assert.Empty(t, state.AccessKeys)
			assert.Equal(t, task_logger.TaskFailStatus, tr.Task.Status)
			assert.Contains(t, output.String(), `API key of claude, secret "llm key": access key type not supported for agent API key`)
			assert.NotContains(t, output.String(), secret)
		})
	}
}

// One secret serves an MCP server and the agent: the token keeps the value read
// together with its URL.
func TestAddAgentAPIKey_SecretSharedWithMcpServer(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	encryption := server.NewAccessKeyEncryptionService(store, store, store, store)
	c := &RunnerController{encryptionService: encryption}
	tr := agentTaskRunner(t, nil, encryption, db.Task{ID: 5, ProjectID: 3}, db.AccessKey{Type: db.AccessKeyString, String: "newer"})

	keys, err := c.addAgentAPIKey(tr, 1, map[int]db.AccessKey{61: {ID: 61, Type: db.AccessKeyString, String: runnerMcpToken}})

	require.NoError(t, err)
	assert.Equal(t, runnerMcpToken, keys[61].String)
}

// A key that can not be decrypted fails the dispatch.
func TestAddAgentAPIKey_NotDecrypted(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	c := &RunnerController{encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}

	broken := "not a ciphertext"
	key := db.AccessKey{ID: 61, Name: "llm key", Type: db.AccessKeyString, Secret: &broken}
	tr := mcpTaskRunner(nil)
	tr.Template = db.Template{ID: 7, ProjectID: 3, App: db.AppClaude, HarnessKeyID: &key.ID, HarnessKey: &key}

	keys, err := c.addAgentAPIKey(tr, 1, nil)
	assert.Error(t, err)
	assert.Empty(t, keys)
}

// A token that was not decrypted fails the dispatch instead of sending the
// job without it.
func TestCollectMcpTokenKeys_TokenMissing(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	c := &RunnerController{encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}

	keyID := 41
	tr := mcpTaskRunner([]db.McpServer{
		{ID: 1, Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &keyID},
	})

	keys, err := c.collectMcpTokenKeys(tr, 1)
	assert.ErrorContains(t, err, "mcp server github")
	assert.Empty(t, keys)
}

// Two tasks of one runner were queued before and after an edit of the same
// MCP server and of the value of its secret: each keeps the URL and the token
// it was queued with, and both tokens share one access key ID. The runner must
// get, for each job, the token that belongs to that job's URL.
func TestPrepareRemoteJob_McpTokensOfTwoJobsStayApart(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	c := &RunnerController{encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}

	const oldURL, oldToken = "https://old.example.com/mcp", "mcp-tok-old-51c7"
	const newURL, newToken = "https://new.example.com/mcp", "mcp-tok-new-a94f"

	keyID := 41
	queued := []struct {
		taskID     int
		url, token string
	}{
		{taskID: 5, url: oldURL, token: oldToken},
		{taskID: 6, url: newURL, token: newToken},
	}

	runner := db.Runner{ID: 1}
	state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)

	for _, q := range queued {
		tr := tasks.NewTaskRunner(db.Task{ID: q.taskID, ProjectID: 3}, &pool, "", nil)
		tr.Inventory = db.Inventory{ID: 9, ProjectID: 3, Type: db.InventoryMcp, McpServers: []db.McpServer{
			{ID: 1, Name: "github", URL: q.url, Enabled: true, Token: q.token, TokenKeyID: &keyID},
		}}
		c.prepareRemoteJob(tr, &runner, &state)
	}

	// The runner sees only what survives the wire.
	body, err := json.Marshal(state)
	require.NoError(t, err)

	var received runners.RunnerState
	require.NoError(t, json.Unmarshal(body, &received))
	require.Len(t, received.NewJobs, len(queued))

	for i, q := range queued {
		job := received.NewJobs[i]
		require.Equal(t, q.taskID, job.Task.ID)
		require.Len(t, job.Inventory.McpServers, 1)

		srv := job.Inventory.McpServers[0]
		require.NotNil(t, srv.TokenKeyID)
		assert.Equal(t, q.url, srv.URL)
		assert.Equal(t, q.token, job.AccessKeys[*srv.TokenKeyID].String,
			"task %d sends this token to %s", q.taskID, srv.URL)
	}

	assert.NotContains(t, received.AccessKeys, keyID, "a token is never shared between jobs")
}
