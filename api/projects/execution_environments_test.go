package projects

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func environmentController(getFeatures func(*db.User, string) pro_interfaces.Features) *ExecutionEnvironmentController {
	return &ExecutionEnvironmentController{pro: proFeatureGate{subscription: noLicense{}, getFeatures: getFeatures}}
}

func (f resourceFixture) environment(t *testing.T, name string) db.ExecutionEnvironment {
	t.Helper()
	env, err := f.store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: f.project.ID, Name: name, Image: "alpine:3"})
	require.NoError(t, err)
	return env
}

func TestAddExecutionEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		getFeatures func(*db.User, string) pro_interfaces.Features
		body        string
		wantCode    int
		wantBody    string
	}{
		{"created", allFeatures, `{"name":"ansible","image":"ghcr.io/acme/ansible:1","pull_policy":"always"}`, http.StatusCreated, `"pull_policy":"always"`},
		{"without the feature", noFeatures, `{"name":"ansible","image":"alpine"}`, http.StatusForbidden, executionEnvironmentsProOnly},
		{"no image", allFeatures, `{"name":"ansible"}`, http.StatusBadRequest, ""},
		{"an invalid image", allFeatures, `{"name":"ansible","image":"A B"}`, http.StatusBadRequest, "container image reference"},
		{"an unknown policy", allFeatures, `{"name":"ansible","image":"alpine","pull_policy":"x"}`, http.StatusBadRequest, "pull policy"},
		{"an unknown credential", allFeatures, `{"name":"ansible","image":"alpine","registry_key_id":999}`, http.StatusBadRequest, "not found in the project"},
		{"another project", allFeatures, `{"name":"ansible","image":"alpine","project_id":999}`, http.StatusBadRequest, "Project ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newResourceFixture(t)
			r, rec := f.request(http.MethodPost, tt.body, nil, nil)
			w := httptest.NewRecorder()

			environmentController(tt.getFeatures).Add(w, r)

			require.Equal(t, tt.wantCode, w.Code, w.Body.String())
			assert.Contains(t, w.Body.String(), tt.wantBody)
			envs, err := f.store.GetExecutionEnvironments(f.project.ID)
			require.NoError(t, err)
			if tt.wantCode != http.StatusCreated {
				assert.Empty(t, envs)
				assert.Empty(t, rec.All())
				return
			}
			require.Len(t, envs, 1)
			event := only(t, rec, audit.ResourceExecutionEnvironmentCreate).Event
			assert.Equal(t, audit.ResourceTarget(audit.TargetExecutionEnvironment, envs[0].ID, "ansible"), event.Target)
			assert.Equal(t, audit.ExecutionEnvironmentMetadata{Image: "ghcr.io/acme/ansible:1", PullPolicy: "always"}, event.Metadata)
		})
	}
}

func TestUpdateExecutionEnvironment(t *testing.T) {
	f := newResourceFixture(t)
	env := f.environment(t, "ansible")
	update := func(getFeatures func(*db.User, string) pro_interfaces.Features, body string) *httptest.ResponseRecorder {
		r, _ := f.request(http.MethodPut, body, map[string]any{"execution_environment": env}, nil)
		w := httptest.NewRecorder()
		environmentController(getFeatures).Update(w, r)
		return w
	}

	assert.Equal(t, http.StatusForbidden, update(noFeatures, `{"name":"a","image":"alpine:4"}`).Code)
	assert.Equal(t, http.StatusBadRequest, update(allFeatures, `{"name":"a","image":"A B"}`).Code)
	assert.Equal(t, http.StatusBadRequest, update(allFeatures, `{"id":999,"name":"a","image":"alpine:4"}`).Code)
	assert.Equal(t, http.StatusBadRequest, update(allFeatures, `{"project_id":999,"name":"a","image":"alpine:4"}`).Code)
	stored, err := f.store.GetExecutionEnvironment(f.project.ID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, env, stored)

	require.Equal(t, http.StatusNoContent, update(allFeatures, `{"name":"a","image":"alpine:4"}`).Code)
	stored, err = f.store.GetExecutionEnvironment(f.project.ID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, "alpine:4", stored.Image)
}

// A credential goes only to the registry it was chosen for.
func TestUpdateExecutionEnvironment_MoveToAnotherRegistry(t *testing.T) {
	f := newResourceFixture(t)
	key := func(name string) int {
		created, err := f.store.CreateAccessKey(db.AccessKey{ProjectID: &f.project.ID, Name: name, Type: db.AccessKeyLoginPassword})
		require.NoError(t, err)
		return created.ID
	}
	own, another := key("own"), key("another")

	tests := []struct {
		name string
		key  *int
		body string
		want int
	}{
		{"the same credential", &own, `"image":"evil.example.com/a:1","registry_key_id":` + strconv.Itoa(own), http.StatusBadRequest},
		{"the same credential, confirmed", &own, `"image":"evil.example.com/a:1","registry_key_confirmed":true,"registry_key_id":` + strconv.Itoa(own), http.StatusNoContent},
		{"another credential", &own, `"image":"ghcr.io/a:1","registry_key_id":` + strconv.Itoa(another), http.StatusNoContent},
		{"no credential", &own, `"image":"ghcr.io/a:1"`, http.StatusNoContent},
		{"the first credential", nil, `"image":"ghcr.io/a:1","registry_key_id":` + strconv.Itoa(own), http.StatusNoContent},
		{"the same registry", &own, `"image":"quay.io/b:2","registry_key_id":` + strconv.Itoa(own), http.StatusNoContent},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, err := f.store.CreateExecutionEnvironment(db.ExecutionEnvironment{
				ProjectID: f.project.ID, Name: strconv.Itoa(i), Image: "quay.io/a:1", RegistryKeyID: tt.key,
			})
			require.NoError(t, err)
			r, _ := f.request(http.MethodPut, `{"name":"`+env.Name+`",`+tt.body+`}`, map[string]any{"execution_environment": env}, nil)
			w := httptest.NewRecorder()

			environmentController(allFeatures).Update(w, r)

			require.Equal(t, tt.want, w.Code, w.Body.String())
			if tt.want == http.StatusBadRequest {
				assert.Contains(t, w.Body.String(), "registry_key_confirmed")
				stored, err := f.store.GetExecutionEnvironment(f.project.ID, env.ID)
				require.NoError(t, err)
				assert.Equal(t, env, stored)
			}
		})
	}
}

func TestRemoveExecutionEnvironment_WithoutTheFeature(t *testing.T) {
	f := newResourceFixture(t)
	env := f.environment(t, "ansible")
	tpl := f.template(t)
	tpl.ExecutionEnvironmentID = &env.ID
	require.NoError(t, f.store.UpdateTemplate(tpl))
	controller := environmentController(noFeatures)

	r, rec := f.request(http.MethodDelete, "", map[string]any{"execution_environment": env}, nil)
	w := httptest.NewRecorder()
	controller.Remove(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"the execution environment is in use"}`, w.Body.String())
	assert.Empty(t, rec.All())

	r, _ = f.request(http.MethodGet, "", map[string]any{"execution_environment": env}, nil)
	w = httptest.NewRecorder()
	controller.GetRefs(w, r)
	assert.JSONEq(t, `{"templates":[{"id":`+strconv.Itoa(tpl.ID)+`,"name":"deploy"}],"projects":[]}`, w.Body.String())

	require.NoError(t, f.store.DeleteTemplate(f.project.ID, tpl.ID))
	r, rec = f.request(http.MethodDelete, "", map[string]any{"execution_environment": env}, nil)
	w = httptest.NewRecorder()
	controller.Remove(w, r)
	assert.Equal(t, http.StatusNoContent, w.Code)
	only(t, rec, audit.ResourceExecutionEnvironmentDelete)
}

func TestExecutionEnvironmentMiddleware_KnowsOnlyTheProject(t *testing.T) {
	f := newResourceFixture(t)
	own := f.environment(t, "ansible")
	other, err := f.store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	foreign, err := f.store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: other.ID, Name: "foreign", Image: "alpine"})
	require.NoError(t, err)
	controller := environmentController(noFeatures)

	for id, want := range map[int]int{own.ID: http.StatusOK, foreign.ID: http.StatusNotFound, 999: http.StatusNotFound} {
		r, _ := f.request(http.MethodGet, "", nil, map[string]string{"execution_environment_id": strconv.Itoa(id)})
		w := httptest.NewRecorder()
		controller.Middleware(http.HandlerFunc(controller.Get)).ServeHTTP(w, r)
		assert.Equal(t, want, w.Code, "environment %d", id)
	}
}

// A member who may not see a template learns neither its name nor that it exists.
func TestGetExecutionEnvironmentRefs_HidesTemplates(t *testing.T) {
	f := newResourceFixture(t)
	env := f.environment(t, "ansible")
	tpl := f.template(t)
	tpl.ExecutionEnvironmentID = &env.ID
	require.NoError(t, f.store.UpdateTemplate(tpl))

	r, _ := f.request(http.MethodGet, "", map[string]any{"execution_environment": env}, nil)
	r = helpers.SetContextValue(r, "user", &db.User{ID: 999})
	w := httptest.NewRecorder()
	environmentController(allFeatures).GetRefs(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"templates":[],"projects":[]}`, w.Body.String())
}

func TestTemplateExecutorImage_IsRefused(t *testing.T) {
	f := newResourceFixture(t)
	util.Config.Apps = map[string]util.App{"ansible": {}}
	tpl := f.template(t)
	env := f.environment(t, "ansible")
	body := func(extra string) string {
		return `{"id":` + strconv.Itoa(tpl.ID) + `,"project_id":` + strconv.Itoa(f.project.ID) + `,"name":"deploy","repository_id":` +
			strconv.Itoa(tpl.RepositoryID) + `,"inventory_id":` + strconv.Itoa(*tpl.InventoryID) + `,"playbook":"site.yml","app":"ansible"` + extra + `}`
	}

	for extra, want := range map[string]int{
		`,"executor_image":"alpine"`:                          http.StatusBadRequest,
		`,"executor_image":""`:                                http.StatusNoContent,
		`,"executor_image":null`:                              http.StatusNoContent,
		`,"execution_environment_id":999`:                     http.StatusBadRequest,
		`,"execution_environment_id":` + strconv.Itoa(env.ID): http.StatusNoContent,
	} {
		t.Run(extra, func(t *testing.T) {
			r, _ := f.request(http.MethodPut, body(extra), map[string]any{"template": tpl}, nil)
			w := httptest.NewRecorder()
			UpdateTemplate(w, r)
			assert.Equal(t, want, w.Code, w.Body.String())
		})
	}

	r, _ := f.request(http.MethodPost, body(`,"executor_image":"alpine"`), nil, nil)
	w := httptest.NewRecorder()
	AddTemplate(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "execution_environment_id")
}

func TestUpdateProject_DefaultExecutionEnvironment(t *testing.T) {
	f := newResourceFixture(t)
	env := f.environment(t, "ansible")
	controller := &ProjectController{ProjectService: server.NewProjectService(f.store, nil)}
	id := strconv.Itoa(f.project.ID)
	update := func(extra string) *httptest.ResponseRecorder {
		project, err := f.store.GetProject(f.project.ID)
		require.NoError(t, err)
		r, _ := f.request(http.MethodPut, `{"id":`+id+`,"name":"p"`+extra+`}`, map[string]any{"project": project}, nil)
		w := httptest.NewRecorder()
		controller.UpdateProject(w, r)
		return w
	}
	stored := func() *int {
		project, err := f.store.GetProject(f.project.ID)
		require.NoError(t, err)
		return project.DefaultExecutionEnvironmentID
	}
	set := `,"default_execution_environment_id":` + strconv.Itoa(env.ID)

	w := update(set)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "no active runner has the Docker or Kubernetes executor")
	assert.Nil(t, stored())

	runner, err := f.store.CreateRunner(db.Runner{Name: "r", Active: true, Token: "token"})
	require.NoError(t, err)
	runner.Executor = new("docker")
	require.NoError(t, f.store.TouchRunner(runner))

	require.Equal(t, http.StatusNoContent, update(set).Code)
	assert.Equal(t, &env.ID, stored())
	require.Equal(t, http.StatusNoContent, update("").Code)
	assert.Equal(t, &env.ID, stored(), "a client that does not know the field keeps it")
	assert.Equal(t, http.StatusBadRequest, update(`,"default_execution_environment_id":999`).Code)
	require.Equal(t, http.StatusNoContent, update(`,"default_execution_environment_id":null`).Code)
	assert.Nil(t, stored())
}

func TestExecutionEnvironmentRoutes_Permissions(t *testing.T) {
	f := newResourceFixture(t)
	env := f.environment(t, "ansible")
	controller := environmentController(allFeatures)
	router := mux.NewRouter()
	protected := router.PathPrefix("/x").Subrouter()
	protected.Use(GetMustCanMiddleware(db.CanManageProjectResources))
	protected.HandleFunc("", controller.GetAll).Methods(http.MethodGet)
	protected.HandleFunc("", controller.Add).Methods(http.MethodPost)

	for _, tt := range []struct {
		method      string
		permissions db.ProjectUserPermission
		want        int
	}{
		{http.MethodGet, db.CanReadProject, http.StatusOK},
		{http.MethodPost, db.CanReadProject | db.CanRunProjectTasks, http.StatusForbidden},
		{http.MethodPost, db.CanReadProject | db.CanManageProjectResources, http.StatusCreated},
	} {
		r, _ := f.request(tt.method, `{"name":"new","image":"alpine"}`, map[string]any{"user": &db.User{ID: 7}, "permissions": tt.permissions}, nil)
		r.URL.Path = "/x"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		assert.Equal(t, tt.want, w.Code, "%s %d", tt.method, tt.permissions)
		if tt.method == http.MethodGet {
			var envs []db.ExecutionEnvironment
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &envs))
			assert.Equal(t, []db.ExecutionEnvironment{env}, envs)
		}
	}
}
