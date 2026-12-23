package sql

import (
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateTaskEffectiveInventory_KeepsOtherColumns(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "inv"})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "tpl", Playbook: "tpl.yml"})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: time.Now()}, 0)
	require.NoError(t, err)
	task.Status = task_logger.TaskRunningStatus
	require.NoError(t, store.UpdateTask(task))

	require.NoError(t, store.UpdateTaskEffectiveInventory(projectID, task.ID, &inventory.ID))

	stored, err := store.GetTask(projectID, task.ID)
	require.NoError(t, err)
	require.NotNil(t, stored.EffectiveInventoryID)
	assert.Equal(t, inventory.ID, *stored.EffectiveInventoryID)
	assert.Equal(t, task_logger.TaskRunningStatus, stored.Status)
	assert.Nil(t, stored.InventoryID)
}

func TestUpdateTask_KeepsRecordedInventory(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "inv"})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "tpl", Playbook: "tpl.yml"})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: time.Now()}, 0)
	require.NoError(t, err)
	require.NoError(t, store.UpdateTaskEffectiveInventory(projectID, task.ID, &inventory.ID))

	task.Status = task_logger.TaskSuccessStatus
	require.NoError(t, store.UpdateTask(task))

	stored, err := store.GetTask(projectID, task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskSuccessStatus, stored.Status)
	require.NotNil(t, stored.EffectiveInventoryID)
	assert.Equal(t, inventory.ID, *stored.EffectiveInventoryID)
}

func TestCreateTask_CleanupKeepsTheTaskAnUnfinishedRetryRepeats(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "tpl", Playbook: "tpl.yml"})
	require.NoError(t, err)
	now := time.Now()
	source, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-3 * time.Hour)}, 0)
	require.NoError(t, err)
	other, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-2 * time.Hour)}, 0)
	require.NoError(t, err)
	failed, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-90 * time.Minute), Status: task_logger.TaskFailStatus, Params: db.MapStringAnyField{"retry_failed_task_id": other.ID}}, 0)
	require.NoError(t, err)
	retry, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-time.Hour), Params: db.MapStringAnyField{"retry_failed_task_id": source.ID}}, 2)
	require.NoError(t, err)

	// The retry still waits when other tasks of the template are created
	_, err = store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-time.Minute)}, 2)
	require.NoError(t, err)
	_, err = store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now}, 2)
	require.NoError(t, err)

	_, err = store.GetTask(projectID, source.ID)
	assert.NoError(t, err)
	_, err = store.GetTask(projectID, retry.ID)
	assert.NoError(t, err)
	// A retry that failed before it was queued has no end time and keeps nothing
	_, err = store.GetTask(projectID, failed.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	_, err = store.GetTask(projectID, other.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}
