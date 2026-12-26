package projects

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsValidInventoryPath(t *testing.T) {
	if !IsValidInventoryPath("inventories/test") {
		t.Fatal(" a path below the cwd should be valid")
	}

	if !IsValidInventoryPath("inventories/test/../prod") {
		t.Fatal(" a path below the cwd should be valid")
	}

	if IsValidInventoryPath("/test/../../../inventory") {
		t.Fatal(" a path out of the cwd should be invalid")
	}

	if IsValidInventoryPath("/test/inventory") {
		t.Fatal(" a path out of the cwd should be invalid")
	}

	if runtime.GOOS == "windows" && IsValidInventoryPath("c:\\test\\inventory") {
		t.Fatal(" a path out of the cwd should be invalid")
	}
}

// An inventory a schedule overrides with can not be deleted, and its refs name
// the schedule to change first.
func TestRemoveInventory_UsedBySchedule(t *testing.T) {
	f := newResourceFixture(t)
	tpl := f.template(t)
	inventory, err := f.store.CreateInventory(db.Inventory{ProjectID: f.project.ID, Name: "override", Type: db.InventoryStatic})
	require.NoError(t, err)
	schedule, err := f.store.CreateSchedule(db.Schedule{
		ProjectID: f.project.ID, TemplateID: &tpl.ID, Name: "nightly", CronFormat: "0 0 * * *",
		TaskParams: &db.TaskParams{InventoryID: &inventory.ID},
	})
	require.NoError(t, err)

	values := map[string]any{"inventory": inventory}

	r, _ := f.request(http.MethodGet, "", values, nil)
	w := httptest.NewRecorder()
	GetInventoryRefs(w, r)
	require.Equal(t, http.StatusOK, w.Code)
	var refs db.ObjectReferrers
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &refs))
	assert.Equal(t, []db.ObjectReferrer{{ID: schedule.ID, Name: "nightly"}}, refs.Schedules)

	r, rec := f.request(http.MethodDelete, "", values, nil)
	w = httptest.NewRecorder()
	RemoveInventory(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Inventory is in use by a template, schedule, integration or workflow revision","inUse":true}`, w.Body.String())
	assert.Empty(t, rec.All())
}
