package sql

import (
	"fmt"
	"sync"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAnsibleTaskHostFixture(t *testing.T) (*SqlDb, db.Project, db.Task, db.Task) {
	t.Helper()
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: project.ID, SSHKeyID: key.ID, Name: "Repo", GitURL: "git@example.com:test/test", GitBranch: "master"})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{ProjectID: project.ID, RepositoryID: repo.ID, Name: "Tpl", Playbook: "test.yml"})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: project.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)
	other, err := store.CreateTask(db.Task{ProjectID: project.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)
	return store, project, task, other
}

func TestReplaceAnsibleTaskHosts(t *testing.T) {
	s, project, task, _ := newAnsibleTaskHostFixture(t)
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, []db.AnsibleTaskHost{{ProjectID: project.ID, TaskID: task.ID, Host: "old"}}, nil))

	hosts := make([]db.AnsibleTaskHost, 3)
	for i := range hosts {
		hosts[i] = db.AnsibleTaskHost{ProjectID: project.ID, TaskID: task.ID, Host: fmt.Sprintf("h%d", i), Ok: i + 1, Changed: 2, Failed: 3, Ignored: 4, Rescued: 5, Skipped: 6, Unreachable: 7}
	}
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, hosts, nil))

	got, err := s.GetAnsibleTaskHosts(project.ID, task.ID)
	require.NoError(t, err)
	require.Len(t, got, 3)
	byHost := map[string]db.AnsibleTaskHost{}
	for _, h := range got {
		byHost[h.Host] = h
	}
	assert.NotContains(t, byHost, "old")
	first := byHost["h0"]
	assert.Equal(t, 1, first.Ok)
	assert.Equal(t, 2, first.Changed)
	assert.Equal(t, 3, first.Failed)
	assert.Equal(t, 4, first.Ignored)
	assert.Equal(t, 5, first.Rescued)
	assert.Equal(t, 6, first.Skipped)
	assert.Equal(t, 7, first.Unreachable)
}

func TestReplaceAnsibleTaskHosts_HostIDs(t *testing.T) {
	s, project, task, _ := newAnsibleTaskHostFixture(t)
	hosts := []db.AnsibleTaskHost{
		{ProjectID: project.ID, TaskID: task.ID, Host: "Web-01"},
		{ProjectID: project.ID, TaskID: task.ID, Host: "web-02"},
	}

	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, hosts, map[string]int{"web-01": 7}))

	linked, err := s.Sql().SelectNullInt("select host_id from task__ansible_host where task_id = ? and host = 'Web-01'", task.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(7), linked.Int64)
	loose, err := s.Sql().SelectNullInt("select host_id from task__ansible_host where task_id = ? and host = 'web-02'", task.ID)
	require.NoError(t, err)
	assert.False(t, loose.Valid)
}

func TestReplaceAnsibleTaskHosts_EmptyClears(t *testing.T) {
	s, project, task, _ := newAnsibleTaskHostFixture(t)
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, []db.AnsibleTaskHost{{ProjectID: project.ID, TaskID: task.ID, Host: "old"}}, nil))

	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, nil, nil))

	got, err := s.GetAnsibleTaskHosts(project.ID, task.ID)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestReplaceAnsibleTaskHosts_OtherTaskUntouched(t *testing.T) {
	s, project, task, other := newAnsibleTaskHostFixture(t)
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, other.ID, []db.AnsibleTaskHost{{ProjectID: project.ID, TaskID: other.ID, Host: "keep"}}, nil))

	hosts := []db.AnsibleTaskHost{{ProjectID: project.ID, TaskID: task.ID, Host: "new"}}
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, hosts, nil))

	got, err := s.GetAnsibleTaskHosts(project.ID, other.ID)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "keep", got[0].Host)
}

func TestReplaceAnsibleTaskHosts_TwoWritersLeaveOneSet(t *testing.T) {
	s, project, task, _ := newAnsibleTaskHostFixture(t)
	hosts := make([]db.AnsibleTaskHost, 600)
	for i := range hosts {
		hosts[i] = db.AnsibleTaskHost{ProjectID: project.ID, TaskID: task.ID, Host: fmt.Sprintf("h%d", i)}
	}

	var wg sync.WaitGroup
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 3; i++ {
				assert.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, hosts, nil))
			}
		}()
	}
	wg.Wait()

	got, err := s.GetAnsibleTaskHosts(project.ID, task.ID)
	require.NoError(t, err)
	assert.Len(t, got, 600)
}

func TestGetAnsibleTaskFailedHosts(t *testing.T) {
	s, project, task, other := newAnsibleTaskHostFixture(t)
	row := func(taskID int, host string, failed, unreachable int) db.AnsibleTaskHost {
		return db.AnsibleTaskHost{ProjectID: project.ID, TaskID: taskID, Host: host, Ok: 1, Failed: failed, Unreachable: unreachable}
	}
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, task.ID, []db.AnsibleTaskHost{
		row(task.ID, "web-ok", 0, 0),
		row(task.ID, "web-failed", 1, 0),
		row(task.ID, "db-unreachable", 0, 1),
	}, nil))
	require.NoError(t, s.ReplaceAnsibleTaskHosts(project.ID, other.ID, []db.AnsibleTaskHost{row(other.ID, "other-failed", 1, 0)}, nil))

	got, err := s.GetAnsibleTaskFailedHosts(project.ID, task.ID)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "db-unreachable", got[0].Host)
	assert.Equal(t, "web-failed", got[1].Host)
}
