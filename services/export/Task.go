package export

import (
	"maps"
	"slices"
	"strconv"

	"github.com/semaphoreui/semaphore/db"
)

type TaskExporter struct {
	ValueMap[db.Task]
}

func (e *TaskExporter) load(store db.Store, exporter DataExporter, progress Progress) error {
	projs, err := exporter.getLoadedKeysInt(Project, GlobalScope)
	if err != nil {
		return err
	}

	for _, proj := range projs {
		tasksTmpl, err := store.GetProjectTasks(proj, db.RetrieveQueryParams{})
		if err != nil {
			return err
		}

		tasks := make([]db.Task, len(tasksTmpl))
		for i, task := range tasksTmpl {
			tasks[i] = task.Task
		}

		slices.Reverse(tasks)

		err = e.appendValues(tasks, strconv.Itoa(proj))
		if err != nil {
			return err
		}
	}

	return nil
}
func (e *TaskExporter) restore(store db.Store, exporter DataExporter, progress Progress) (err error) {
	return e.restoreValues(store, exporter, progress, e)
}

func (e *TaskExporter) restoreValue(val EntityObject[db.Task], store db.Store, exporter DataExporter) (err error) {
	old := val.value

	old.ProjectID, err = exporter.getNewKeyInt(Project, GlobalScope, old.ProjectID)
	if err != nil {
		return err
	}

	old.TemplateID, err = exporter.getNewKeyInt(Template, val.scope, old.TemplateID)
	if err != nil {
		return err
	}

	old.InventoryID, err = exporter.getNewKeyIntRef(Inventory, val.scope, old.InventoryID, e)
	if err != nil {
		return err
	}

	// The recorded inventory has no foreign key and may be gone, so it is not carried over.
	old.EffectiveInventoryID = nil

	// The execution environment has none either; the task keeps its name and image.
	if old.ExecutionEnvironmentID != nil {
		id, mapErr := exporter.getNewKeyInt(ExecutionEnvironment, val.scope, *old.ExecutionEnvironmentID)
		old.ExecutionEnvironmentID = &id
		if mapErr != nil {
			old.ExecutionEnvironmentID = nil
		}
	}

	old.ScheduleID, err = exporter.getNewKeyIntRef(Schedule, val.scope, old.ScheduleID, e)
	if err != nil {
		return err
	}

	old.UserID, err = exporter.getNewKeyIntRef(User, GlobalScope, old.UserID, e)
	if err != nil {
		return err
	}

	old.IntegrationID, err = exporter.getNewKeyIntRef(Integration, val.scope, old.IntegrationID, e)
	if err != nil {
		return err
	}

	old.BuildTaskID, err = exporter.getNewKeyIntRef(Task, val.scope, old.BuildTaskID, e)
	if err != nil {
		return err
	}

	// A retry names the task it repeats by id, and that task may be gone
	var params db.AnsibleTaskParams
	if old.ExtractParams(&params) == nil && params.RetryFailedTaskID != 0 {
		old.Params = maps.Clone(old.Params)
		delete(old.Params, "retry_failed_task_id")
		if source, err := exporter.getNewKeyInt(Task, val.scope, params.RetryFailedTaskID); err == nil {
			old.Params["retry_failed_task_id"] = source
		}
	}

	newObj, err := store.CreateTask(old, 0)
	if err != nil {
		return err
	}

	return exporter.mapKeys(e.getName(), val.scope, old.GetDbKey(), newObj.GetDbKey())
}

func (e *TaskExporter) getName() string {
	return Task
}

func (e *TaskExporter) exportDependsOn() []string {
	return []string{Project}
}

func (e *TaskExporter) importDependsOn() []string {
	return []string{Project, Template, Inventory, Integration, Schedule, User, ExecutionEnvironment}
}
