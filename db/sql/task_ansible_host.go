package sql

import (
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/semaphoreui/semaphore/db"
)

// 11 columns x 500 rows = 5500 bound parameters, under the SQLite variable limit.
const ansibleTaskHostBatchSize = 500

func (d *SqlDb) GetAnsibleTaskHosts(projectID int, taskID int) (res []db.AnsibleTaskHost, err error) {
	query, args, err := squirrel.Select("id", "task_id", "project_id", "host", "changed", "failed", "ignored", "ok", "rescued", "skipped", "unreachable").
		From("task__ansible_host").
		Where("project_id=? and task_id=?", projectID, taskID).
		ToSql()
	if err != nil {
		return
	}

	_, err = d.selectAll(&res, query, args...)
	return
}

func (d *SqlDb) GetAnsibleTaskFailedHosts(projectID int, taskID int) (res []db.AnsibleTaskHost, err error) {
	query, args, err := squirrel.Select("id", "task_id", "project_id", "host", "changed", "failed", "ignored", "ok", "rescued", "skipped", "unreachable").
		From("task__ansible_host").
		Where("project_id=? and task_id=?", projectID, taskID).
		Where("(failed > 0 or unreachable > 0)").
		OrderBy("host").
		ToSql()
	if err != nil {
		return
	}

	_, err = d.selectAll(&res, query, args...)
	return
}

func (d *SqlDb) ReplaceAnsibleTaskHosts(projectID int, taskID int, hosts []db.AnsibleTaskHost, hostIDs map[string]int) error {
	// One transaction behind the task's row lock: a runner whose report timed out
	// sends the document again while the first copy is still being written.
	tx, err := d.connection.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err = d.connection.ExecTx(tx, "update task set id = id where id = ?", taskID); err != nil {
		return err
	}
	// A delete that matches nothing still gap-locks the index on InnoDB, and two first reports
	// finishing together would deadlock on their inserts.
	var written int
	if err = tx.SelectOne(&written, d.PrepareQuery("select count(*) from task__ansible_host where project_id=? and task_id=?"), projectID, taskID); err != nil {
		return err
	}
	if written > 0 {
		if _, err = d.connection.ExecTx(tx, "delete from task__ansible_host where project_id=? and task_id=?", projectID, taskID); err != nil {
			return err
		}
	}

	for start := 0; start < len(hosts); start += ansibleTaskHostBatchSize {
		q := squirrel.Insert("task__ansible_host").
			Columns("project_id", "task_id", "host", "failed", "changed", "ignored", "ok", "rescued", "skipped", "unreachable", "host_id")
		for _, h := range hosts[start:min(start+ansibleTaskHostBatchSize, len(hosts))] {
			var hostID any
			if id, ok := hostIDs[strings.ToLower(h.Host)]; ok {
				hostID = id
			}
			q = q.Values(h.ProjectID, h.TaskID, h.Host, h.Failed, h.Changed, h.Ignored, h.Ok, h.Rescued, h.Skipped, h.Unreachable, hostID)
		}

		query, args, err := q.ToSql()
		if err != nil {
			return err
		}
		if _, err = d.connection.ExecTx(tx, query, args...); err != nil {
			return err
		}
	}

	return tx.Commit()
}
