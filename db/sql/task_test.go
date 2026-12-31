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
	source, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-3 * time.Hour), Status: task_logger.TaskFailStatus}, 0)
	require.NoError(t, err)
	other, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: now.Add(-2 * time.Hour), Status: task_logger.TaskSuccessStatus}, 0)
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

// The Terraform state lock of a task is deleted together with the task, so the
// cleanup must not take a task that is still running.
func TestCreateTask_CleanupKeepsUnfinishedTasks(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "tpl", Playbook: "tpl.yml"})
	require.NoError(t, err)

	now := time.Now().UTC()
	create := func(age time.Duration, status task_logger.TaskStatus, maxTasks int) db.Task {
		task, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Status: status, Created: now.Add(-age)}, maxTasks)
		require.NoError(t, err)
		return task
	}
	running := create(4*time.Hour, task_logger.TaskRunningStatus, 0)
	finished := create(3*time.Hour, task_logger.TaskSuccessStatus, 0)
	create(2*time.Hour, task_logger.TaskSuccessStatus, 0)
	create(time.Hour, task_logger.TaskSuccessStatus, 2)

	_, err = store.GetTask(projectID, running.ID)
	assert.NoError(t, err)
	_, err = store.GetTask(projectID, finished.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

// Deleting a template does not stop its tasks: the lock of a running Terraform stays.
func TestDeleteTemplate_KeepsTerraformLockOfUnfinishedTask(t *testing.T) {
	for status, kept := range map[task_logger.TaskStatus]int64{
		task_logger.TaskRunningStatus: 1,
		task_logger.TaskFailStatus:    0,
	} {
		t.Run(string(status), func(t *testing.T) {
			store := InitConfigCreateTestStore()
			projectID, repositoryID := newTemplateTestProject(t, store)
			inventory, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "ws"})
			require.NoError(t, err)
			tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "tpl", Playbook: "tpl.yml"})
			require.NoError(t, err)
			task, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: time.Now(), Status: status}, 0)
			require.NoError(t, err)
			_, err = store.exec("insert into project__terraform_inventory_lock (inventory_id, project_id, lock_id, info, task_id, created) values (?, ?, 'a', '{}', ?, ?)",
				inventory.ID, projectID, task.ID, time.Now())
			require.NoError(t, err)

			require.NoError(t, store.DeleteTemplate(projectID, tpl.ID))

			count, err := store.Sql().SelectInt("select count(*) from project__terraform_inventory_lock")
			require.NoError(t, err)
			assert.Equal(t, kept, count)
		})
	}
}

// A template another one builds from can not be deleted, so its locks stay with their tasks.
func TestDeleteTemplate_RejectedDeleteKeepsLockTask(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "ws"})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "build", Playbook: "tpl.yml"})
	require.NoError(t, err)
	deploy, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "tpl.yml"})
	require.NoError(t, err)
	_, err = store.exec("update project__template set build_template_id=? where id=?", tpl.ID, deploy.ID)
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: time.Now(), Status: task_logger.TaskRunningStatus}, 0)
	require.NoError(t, err)
	_, err = store.exec("insert into project__terraform_inventory_lock (inventory_id, project_id, lock_id, info, task_id, created) values (?, ?, 'a', '{}', ?, ?)",
		inventory.ID, projectID, task.ID, time.Now())
	require.NoError(t, err)

	require.Error(t, store.DeleteTemplate(projectID, tpl.ID))

	count, err := store.Sql().SelectInt("select count(*) from project__terraform_inventory_lock where task_id=?", task.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}
