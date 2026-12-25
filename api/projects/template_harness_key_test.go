package projects

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const llmTestSecret = "llm-key-91be44"

func newAgentTemplateFixture(t *testing.T) (resourceFixture, db.Repository) {
	t.Helper()
	f := newResourceFixture(t)
	util.Config.Apps[string(db.AppClaude)] = util.App{Active: true}
	repo, err := f.store.CreateRepository(db.Repository{Name: "r", ProjectID: f.project.ID, GitURL: "git@example.com:r.git", GitBranch: "main", SSHKeyID: f.key.ID})
	require.NoError(t, err)
	return f, repo
}

func (f resourceFixture) postTemplate(body string) *httptest.ResponseRecorder {
	r, _ := f.request(http.MethodPost, body, nil, nil)
	w := httptest.NewRecorder()
	AddTemplate(w, r)
	return w
}

func (f resourceFixture) putTemplate(t *testing.T, id int, body string) *httptest.ResponseRecorder {
	t.Helper()
	stored, err := f.store.GetTemplate(f.project.ID, id)
	require.NoError(t, err)
	r, _ := f.request(http.MethodPut, body, map[string]any{"template": stored}, nil)
	w := httptest.NewRecorder()
	UpdateTemplate(w, r)
	return w
}

func TestTemplateHarnessKey_API(t *testing.T) {
	f, repo := newAgentTemplateFixture(t)
	first := f.addMcpTokenKey(t, "first", llmTestSecret)
	second := f.addMcpTokenKey(t, "second", llmTestSecret)

	w := f.postTemplate(fmt.Sprintf(
		`{"name":"agent","app":"claude","repository_id":%d,"task_params":{"prompt":"hi"},"harness_key_id":%d}`, repo.ID, first.ID))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.NotContains(t, w.Body.String(), llmTestSecret)
	var created db.Template
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	assert.Equal(t, &first.ID, created.HarnessKeyID)

	w = f.putTemplate(t, created.ID, fmt.Sprintf(
		`{"id":%d,"project_id":%d,"name":"agent","app":"claude","repository_id":%d,"task_params":{"prompt":"hi"},"harness_key_id":%d}`,
		created.ID, f.project.ID, repo.ID, second.ID))
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	stored, err := f.store.GetTemplate(f.project.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, &second.ID, stored.HarnessKeyID)

	r, _ := f.request(http.MethodGet, "", map[string]any{"template": stored, "permissions": db.CanManageProjectResources}, nil)
	w = httptest.NewRecorder()
	GetTemplate(w, r)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), fmt.Sprintf(`"harness_key_id":%d`, second.ID))
	assert.NotContains(t, w.Body.String(), llmTestSecret)
}

func TestTemplateHarnessKey_APIRejects(t *testing.T) {
	f, repo := newAgentTemplateFixture(t)
	key := f.addMcpTokenKey(t, "llm key", llmTestSecret)

	other, err := f.store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	secret := "encrypted"
	foreign, err := f.store.CreateAccessKey(db.AccessKey{Name: "foreign", Type: db.AccessKeyString, ProjectID: &other.ID, Secret: &secret})
	require.NoError(t, err)

	tests := []struct {
		name    string
		fields  string
		wantErr string
	}{
		{"agent without a key", `"app":"claude","task_params":{"prompt":"hi"}`, "agent template API key can not be empty"},
		{"key of another project", fmt.Sprintf(`"app":"claude","task_params":{"prompt":"hi"},"harness_key_id":%d`, foreign.ID), "not found in the project"},
		{"key of another type", fmt.Sprintf(`"app":"claude","task_params":{"prompt":"hi"},"harness_key_id":%d`, f.key.ID), "must be a secret of type string"},
		{"script with a key", fmt.Sprintf(`"app":"bash","playbook":"deploy.sh","harness_key_id":%d`, key.ID), "supported only for AI agent templates"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := f.postTemplate(fmt.Sprintf(`{"name":"t","repository_id":%d,%s}`, repo.ID, tt.fields))

			assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), tt.wantErr)
		})
	}

	templates, err := f.store.GetTemplates(f.project.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Empty(t, templates)
}
