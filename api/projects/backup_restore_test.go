package projects

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	projectService "github.com/semaphoreui/semaphore/services/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (f resourceFixture) backup(t *testing.T, controller *BackupController) string {
	t.Helper()
	r, _ := f.request(http.MethodGet, "", nil, nil)
	w := httptest.NewRecorder()
	controller.GetBackup(w, r)
	require.Equal(t, http.StatusOK, w.Code)
	return w.Body.String()
}

func TestRestore_RefusedFileSaysWhere(t *testing.T) {
	f := newResourceFixture(t)
	f.template(t)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)
	require.Contains(t, backup, `"repository": "r"`)
	backup = strings.Replace(backup, `"repository": "r"`, `"repository": "gone"`, 1)

	r, _ := f.request(http.MethodPost, backup, nil, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "error at templates[0]: repository does not exist")
}

func TestRestore_ResponseListsUnassignedRoles(t *testing.T) {
	f := newResourceFixture(t)
	tpl := f.template(t)
	ops, err := f.store.CreateRole(db.Role{Slug: "ops", Name: "Ops"})
	require.NoError(t, err)
	_, err = f.store.CreateTemplateRole(db.TemplateRolePerm{ProjectID: f.project.ID, TemplateID: tpl.ID, RoleID: ops.ID, Permissions: db.CanRunProjectTasks})
	require.NoError(t, err)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)

	r, _ := f.request(http.MethodPost, backup, nil, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var restored projectService.RestoredProject
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &restored))
	assert.Equal(t, "copy", restored.Name)
	require.Len(t, restored.UnassignedRoles, 1)
	assert.Equal(t, "ops", restored.UnassignedRoles[0].Slug)
	assert.Equal(t, "not_in_file", restored.UnassignedRoles[0].Reason)
	require.Len(t, restored.UnassignedRoles[0].Templates, 1)
	assert.Equal(t, db.CanRunProjectTasks, restored.UnassignedRoles[0].Templates[0].Permissions)
}

type failingDelete struct{ db.Store }

func (failingDelete) DeleteProject(int) error { return errors.New("locked") }

type brokenStore struct{ failingDelete }

func (brokenStore) CreateRepository(db.Repository) (db.Repository, error) {
	return db.Repository{}, errors.New("disk I/O error")
}

func TestRestore_ReportsAFailedCleanupWithoutStoreDetails(t *testing.T) {
	f := newResourceFixture(t)
	f.template(t)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)

	r, _ := f.request(http.MethodPost, backup, map[string]any{"store": brokenStore{failingDelete{f.store}}}, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "could not be removed, delete it by hand")
	assert.NotContains(t, w.Body.String(), "disk I/O error")
	assert.NotContains(t, w.Body.String(), "locked")
}

func TestAddProject_ReportsAFailedCleanup(t *testing.T) {
	f := newResourceFixture(t)
	r, _ := f.request(http.MethodPost, `{"name":"ops","demo":true}`, map[string]any{"store": failingDelete{f.store}}, nil)
	w := httptest.NewRecorder()

	NewProjectsController(&brokenKeyService{}).AddProject(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "no keys today")
	assert.Contains(t, w.Body.String(), "could not be removed, delete it by hand")
	assert.NotContains(t, w.Body.String(), "locked")
}

func TestAddProject_ReportsAFailedCleanupWithoutStoreDetails(t *testing.T) {
	f := newResourceFixture(t)
	r, _ := f.request(http.MethodPost, `{"name":"ops","demo":true}`, map[string]any{"store": failingDelete{f.store}}, nil)
	w := httptest.NewRecorder()

	NewProjectsController(&deadKeyService{}).AddProject(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "could not be removed, delete it by hand")
	assert.NotContains(t, w.Body.String(), "disk I/O error")
}

type deadKeyService struct{ mockAccessKeyService }

func (*deadKeyService) Create(db.AccessKey) (db.AccessKey, error) {
	return db.AccessKey{}, errors.New("disk I/O error")
}

type brokenKeyService struct{ mockAccessKeyService }

func (*brokenKeyService) Create(db.AccessKey) (db.AccessKey, error) {
	return db.AccessKey{}, common_errors.NewValidationError("no keys today")
}

func TestBackupRestore_KeepsManagedInventoryHosts(t *testing.T) {
	f := newResourceFixture(t)
	inv, err := f.store.CreateInventory(db.Inventory{ProjectID: f.project.ID, Name: "managed", Type: db.InventoryManaged, Variables: new("a: 1")})
	require.NoError(t, err)
	_, err = f.store.CreateInventoryHost(db.InventoryHost{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "web1", Enabled: true, Variables: "port: 80"}, nil)
	require.NoError(t, err)
	_, err = f.store.CreateInventoryHost(db.InventoryHost{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "web2", Description: "spare"}, nil)
	require.NoError(t, err)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)

	r, _ := f.request(http.MethodPost, backup, nil, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var restored projectService.RestoredProject
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &restored))
	invs, err := f.store.GetInventories(restored.ID, db.RetrieveQueryParams{}, []db.InventoryType{})
	require.NoError(t, err)
	require.Len(t, invs, 1)
	assert.Equal(t, "a: 1", invs[0].VariablesText())
	hosts, _, err := f.store.GetInventoryHosts(restored.ID, invs[0].ID, db.InventoryHostListParams{})
	require.NoError(t, err)
	require.Len(t, hosts, 2)
	assert.Equal(t, "web1", hosts[0].Name)
	assert.True(t, hosts[0].Enabled)
	assert.Equal(t, "port: 80", hosts[0].Variables)
	assert.Equal(t, "web2", hosts[1].Name)
	assert.False(t, hosts[1].Enabled)
	assert.Equal(t, "spare", hosts[1].Description)
}

func TestBackupRestore_KeepsInventoryGroups(t *testing.T) {
	f := newResourceFixture(t)
	inv, err := f.store.CreateInventory(db.Inventory{ProjectID: f.project.ID, Name: "managed", Type: db.InventoryManaged})
	require.NoError(t, err)
	web1, err := f.store.CreateInventoryHost(db.InventoryHost{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "web1"}, nil)
	require.NoError(t, err)
	web2, err := f.store.CreateInventoryHost(db.InventoryHost{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "web2"}, nil)
	require.NoError(t, err)
	web, err := f.store.CreateInventoryGroup(db.InventoryGroup{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "web"}, nil)
	require.NoError(t, err)
	edge, err := f.store.CreateInventoryGroup(db.InventoryGroup{ProjectID: f.project.ID, InventoryID: inv.ID, Name: "edge", Description: "front", Variables: "tier: front"}, []int{web.ID})
	require.NoError(t, err)
	_, _, err = f.store.ChangeInventoryHostGroups(f.project.ID, inv.ID, []int{web1.ID}, []int{edge.ID}, nil, false)
	require.NoError(t, err)
	_, _, err = f.store.ChangeInventoryHostGroups(f.project.ID, inv.ID, []int{web2.ID}, []int{web.ID}, nil, false)
	require.NoError(t, err)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)

	r, _ := f.request(http.MethodPost, backup, nil, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var restored projectService.RestoredProject
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &restored))
	invs, err := f.store.GetInventories(restored.ID, db.RetrieveQueryParams{}, []db.InventoryType{})
	require.NoError(t, err)
	require.Len(t, invs, 1)
	groups, err := f.store.GetInventoryGroups(restored.ID, invs[0].ID)
	require.NoError(t, err)
	require.Len(t, groups, 2)
	assert.Equal(t, "edge", groups[0].Name)
	assert.Equal(t, "front", groups[0].Description)
	assert.Equal(t, "tier: front", groups[0].Variables)
	assert.Equal(t, []int{groups[1].ID}, groups[0].Children)
	assert.Equal(t, "web", groups[1].Name)
	hosts, _, err := f.store.GetInventoryHosts(restored.ID, invs[0].ID, db.InventoryHostListParams{})
	require.NoError(t, err)
	require.Len(t, hosts, 2)
	assert.Equal(t, []int{groups[0].ID}, hosts[0].Groups)
	assert.Equal(t, []int{groups[1].ID}, hosts[1].Groups)
}

// A restored schedule is loaded into the schedule pool at once. The pool
// switches off an active "run at" schedule whose time has passed, so that
// change shows the pool was refreshed by the restore.
func TestRestore_RefreshesTheSchedulePool(t *testing.T) {
	f := newResourceFixture(t)
	pool := f.schedulePool(t)
	tpl := f.template(t)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := f.store.CreateSchedule(db.Schedule{
		ProjectID:  f.project.ID,
		TemplateID: &tpl.ID,
		Name:       "once",
		Type:       db.ScheduleTypeRunAt,
		RunAt:      &past,
		Active:     true,
	})
	require.NoError(t, err)
	controller := NewBackupController(proFactory.NewWorkflowStore(f.store), noLicense{})
	backup := strings.Replace(f.backup(t, controller), `"name": "p"`, `"name": "copy"`, 1)
	require.NoError(t, f.store.DeleteProject(f.project.ID))

	r, _ := f.request(http.MethodPost, backup, map[string]any{"schedule_pool": pool}, nil)
	w := httptest.NewRecorder()
	controller.Restore(w, r)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var restored projectService.RestoredProject
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &restored))
	got, err := f.store.GetProjectSchedules(restored.ID, true, true)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.False(t, got[0].Active)
}

func TestRestore_ExecutionEnvironmentsNeedTheFeature(t *testing.T) {
	const environments = `"execution_environments": [{"name": "ansible", "image": "alpine:3"}], "templates"`
	tests := []struct {
		name               string
		containerExecutors bool
		licensed           bool
		old, new           string
		status             int
	}{
		{"with the feature", true, true, `"templates"`, environments, http.StatusOK},
		{"without the feature", true, false, `"templates"`, environments, http.StatusForbidden},
		{"image of an older file without the feature", true, false, `"repository": "r"`, `"repository": "r", "executor_image": "alpine:3"`, http.StatusForbidden},
		{"no environment without the feature", true, false, "", "", http.StatusOK},
		{"build without container executors", false, false, `"templates"`, environments, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newResourceFixture(t)
			f.template(t)
			features := noFeatures
			if tt.licensed {
				features = allFeatures
			}
			controller := &BackupController{
				workflowStore:      proFactory.NewWorkflowStore(f.store),
				pro:                proFeatureGate{subscription: noLicense{}, getFeatures: features},
				containerExecutors: tt.containerExecutors,
			}
			backup := f.backup(t, controller)
			backup = strings.Replace(backup, `"name": "p"`, `"name": "copy"`, 1)
			if tt.old != "" {
				backup = strings.Replace(backup, `"execution_environments": [],`, "", 1)
				require.Contains(t, backup, tt.old)
				backup = strings.Replace(backup, tt.old, tt.new, 1)
			}

			r, _ := f.request(http.MethodPost, backup, nil, nil)
			w := httptest.NewRecorder()
			controller.Restore(w, r)

			assert.Equal(t, tt.status, w.Code, w.Body.String())
			projects, err := f.store.GetAllProjects()
			require.NoError(t, err)
			restored := 1
			if tt.status != http.StatusOK {
				restored = 0
				assert.Contains(t, w.Body.String(), "not available in your plan")
			}
			assert.Len(t, projects, 1+restored)
		})
	}
}
