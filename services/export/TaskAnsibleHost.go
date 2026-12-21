package export

import (
	"strconv"

	"github.com/semaphoreui/semaphore/db"
)

type TaskAnsibleHostExporter struct {
	ValueMap[db.AnsibleTaskHost]
}

func (e *TaskAnsibleHostExporter) load(store db.Store, exporter DataExporter, progress Progress) error {
	projs, err := exporter.getLoadedKeysInt(Project, GlobalScope)
	if err != nil {
		return err
	}

	for _, projId := range projs {
		tasks, err := exporter.getLoadedKeysInt(Task, strconv.Itoa(projId))
		if err != nil {
			return err
		}

		for _, task := range tasks {
			hosts, err := store.GetAnsibleTaskHosts(projId, task)
			if err != nil {
				return err
			}
			if err = e.appendValues(hosts, strconv.Itoa(projId)); err != nil {
				return err
			}
		}
	}

	return nil
}

func (e *TaskAnsibleHostExporter) restore(store db.Store, exporter DataExporter, progress Progress) (err error) {
	// The hosts of a task are written together, a write replaces the rows the task had
	byTask := map[int][]db.AnsibleTaskHost{}
	projects := map[int]int{}
	for _, val := range e.values {
		host := val.value

		host.TaskID, err = exporter.getNewKeyInt(Task, val.scope, host.TaskID)
		if err != nil {
			return err
		}
		host.ProjectID, err = exporter.getNewKeyInt(Project, GlobalScope, host.ProjectID)
		if err != nil {
			return err
		}

		byTask[host.TaskID] = append(byTask[host.TaskID], host)
		projects[host.TaskID] = host.ProjectID
	}

	written := 0
	for taskID, hosts := range byTask {
		if err = store.ReplaceAnsibleTaskHosts(projects[taskID], taskID, hosts, nil); err != nil {
			return err
		}
		written += len(hosts)
		progress.update(float32(written)/float32(len(e.values)), int64(written))
	}

	return nil
}

func (e *TaskAnsibleHostExporter) getName() string {
	return TaskAnsibleHost
}

func (e *TaskAnsibleHostExporter) exportDependsOn() []string {
	return []string{Task}
}

func (e *TaskAnsibleHostExporter) importDependsOn() []string {
	return []string{Task}
}
