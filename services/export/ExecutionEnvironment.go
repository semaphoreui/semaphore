package export

import (
	"strconv"

	"github.com/semaphoreui/semaphore/db"
)

type ExecutionEnvironmentExporter struct {
	ValueMap[db.ExecutionEnvironment]
}

func (e *ExecutionEnvironmentExporter) load(store db.Store, exporter DataExporter, progress Progress) error {
	projs, err := exporter.getLoadedKeysInt(Project, GlobalScope)
	if err != nil {
		return err
	}

	for _, projId := range projs {
		envs, err := store.GetExecutionEnvironments(projId)
		if err != nil {
			return err
		}

		err = e.appendValues(envs, strconv.Itoa(projId))
		if err != nil {
			return err
		}
	}

	return nil
}

func (e *ExecutionEnvironmentExporter) restore(store db.Store, exporter DataExporter, progress Progress) (err error) {
	return e.restoreValues(store, exporter, progress, e)
}

func (e *ExecutionEnvironmentExporter) restoreValue(val EntityObject[db.ExecutionEnvironment], store db.Store, exporter DataExporter) (err error) {
	old := val.value

	old.ProjectID, err = exporter.getNewKeyInt(Project, GlobalScope, old.ProjectID)
	if err != nil {
		return err
	}

	old.RegistryKeyID, err = exporter.getNewKeyIntRef(AccessKey, val.scope, old.RegistryKeyID, e)
	if err != nil {
		return err
	}

	newObj, err := store.CreateExecutionEnvironment(old)
	if err != nil {
		return err
	}

	// The project is restored before its environments, so its default is set here.
	if old.ProjectDefault {
		if err = store.SetDefaultExecutionEnvironment(newObj.ProjectID, &newObj.ID); err != nil {
			return err
		}
	}

	return exporter.mapKeys(e.getName(), val.scope, old.GetDbKey(), newObj.GetDbKey())
}

func (e *ExecutionEnvironmentExporter) exportDependsOn() []string {
	return []string{Project}
}

func (e *ExecutionEnvironmentExporter) importDependsOn() []string {
	return []string{Project, AccessKey}
}

func (e *ExecutionEnvironmentExporter) getName() string {
	return ExecutionEnvironment
}
