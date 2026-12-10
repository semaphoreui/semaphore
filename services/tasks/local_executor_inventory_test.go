package tasks

import (
	"os"
	"os/exec"
	"path"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStaticInventoryFileIsScopedToTask(t *testing.T) {
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{TmpPath: t.TempDir()}
	projectID := 1
	require.NoError(t, os.MkdirAll(util.Config.GetProjectTmpDir(projectID), 0755))

	for _, inventoryType := range []db.InventoryType{db.InventoryStatic, db.InventoryStaticYaml} {
		t.Run(string(inventoryType), func(t *testing.T) {
			makeExecutor := func(taskID int) *LocalExecutor {
				return &LocalExecutor{
					Task:     db.Task{ID: taskID},
					Template: db.Template{ProjectID: projectID},
					Logger:   task_logger.NopLogger{},
					Inventory: db.Inventory{
						ID:        58,
						Type:      inventoryType,
						Inventory: "all:\n  hosts:\n    localhost:\n",
					},
				}
			}

			first := makeExecutor(101)
			second := makeExecutor(102)
			require.NotEqual(t, first.tmpInventoryFullPath(), second.tmpInventoryFullPath())
			require.NoError(t, first.installStaticInventory())
			require.NoError(t, second.installStaticInventory())

			first.destroyInventoryFile()
			assert.FileExists(t, second.tmpInventoryFullPath())
			second.destroyInventoryFile()
		})
	}
}

func TestTmpInventoryFullPath_StaticIsScopedPerTask(t *testing.T) {
	setupExecutorConfig(t)

	repo := &db.Repository{ID: 3, GitURL: "git@example.com:org/inv.git", GitBranch: "main"}
	tmpDir := util.Config.GetProjectTmpDir(7)

	tests := []struct {
		name      string
		inventory db.Inventory
		expected  string
	}{
		{
			name:      "static without repository",
			inventory: db.Inventory{ID: 5, Type: db.InventoryStatic},
			expected:  path.Join(tmpDir, "inventory_5_task_42"),
		},
		{
			name:      "static yaml without repository",
			inventory: db.Inventory{ID: 5, Type: db.InventoryStaticYaml},
			expected:  path.Join(tmpDir, "inventory_5_task_42.yml"),
		},
		{
			// A file inventory converted to static in the UI keeps its repository_id.
			name:      "static with stale repository",
			inventory: db.Inventory{ID: 5, Type: db.InventoryStatic, RepositoryID: &repo.ID, Repository: repo},
			expected:  path.Join(tmpDir, "inventory_5_task_42"),
		},
		{
			name: "static with stale local repository is not written into the repository",
			inventory: db.Inventory{
				ID:           5,
				Type:         db.InventoryStaticYaml,
				RepositoryID: &repo.ID,
				Repository:   &db.Repository{ID: 3, GitURL: "/srv/repos/inv"},
			},
			expected: path.Join(tmpDir, "inventory_5_task_42.yml"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := &LocalExecutor{
				Task:      db.Task{ID: 42},
				Template:  db.Template{ID: 11, ProjectID: 7},
				Inventory: tt.inventory,
			}
			assert.Equal(t, tt.expected, executor.tmpInventoryFullPath())
		})
	}
}

func TestTmpInventoryFullPath_ParallelTasksGetDistinctStaticFiles(t *testing.T) {
	setupExecutorConfig(t)

	repo := &db.Repository{ID: 3, GitURL: "git@example.com:org/inv.git", GitBranch: "main"}
	inventory := db.Inventory{ID: 5, Type: db.InventoryStatic, RepositoryID: &repo.ID, Repository: repo}
	template := db.Template{ID: 11, ProjectID: 7}

	first := &LocalExecutor{Task: db.Task{ID: 1}, Template: template, Inventory: inventory}
	second := &LocalExecutor{Task: db.Task{ID: 2}, Template: template, Inventory: inventory}

	assert.NotEqual(t, first.tmpInventoryFullPath(), second.tmpInventoryFullPath())
}

func TestTmpInventoryFullPath_FileInventoryKeepsSharedRepositoryPath(t *testing.T) {
	setupExecutorConfig(t)

	repo := &db.Repository{ID: 3, GitURL: "git@example.com:org/inv.git", GitBranch: "main"}
	template := db.Template{ID: 11, ProjectID: 7}
	inventory := db.Inventory{ID: 5, Type: db.InventoryFile, RepositoryID: &repo.ID, Repository: repo}

	first := &LocalExecutor{Task: db.Task{ID: 1}, Template: template, Inventory: inventory}
	second := &LocalExecutor{Task: db.Task{ID: 2}, Template: template, Inventory: inventory}

	expected := path.Join(util.Config.GetProjectTmpDir(7), repo.GetDirName(11)+"_inventory_5")
	assert.Equal(t, expected, first.tmpInventoryFullPath())
	assert.Equal(t, expected, second.tmpInventoryFullPath())

	local := &LocalExecutor{Task: db.Task{ID: 1}, Template: template, Inventory: db.Inventory{
		ID: 5, Type: db.InventoryFile, RepositoryID: &repo.ID,
		Repository: &db.Repository{ID: 3, GitURL: "/srv/repos/inv"},
	}}
	assert.Equal(t, "/srv/repos/inv", local.tmpInventoryFullPath())
}

func TestInstallStaticInventory_ParallelTasksDoNotClobberEachOther(t *testing.T) {
	setupExecutorConfig(t)

	repo := &db.Repository{ID: 3, GitURL: "git@example.com:org/inv.git", GitBranch: "main"}
	template := db.Template{ID: 11, ProjectID: 7}
	require.NoError(t, os.MkdirAll(util.Config.GetProjectTmpDir(7), 0755))

	first := &LocalExecutor{Task: db.Task{ID: 1}, Template: template, Logger: task_logger.NopLogger{}, Inventory: db.Inventory{
		ID: 5, Type: db.InventoryStatic, RepositoryID: &repo.ID, Repository: repo, Inventory: "host-a",
	}}
	second := &LocalExecutor{Task: db.Task{ID: 2}, Template: template, Logger: task_logger.NopLogger{}, Inventory: db.Inventory{
		ID: 5, Type: db.InventoryStatic, RepositoryID: &repo.ID, Repository: repo, Inventory: "host-b",
	}}

	require.NoError(t, first.installStaticInventory())
	require.NoError(t, second.installStaticInventory())

	// The second task finishing first must not remove the first task's inventory.
	second.destroyInventoryFile()

	content, err := os.ReadFile(first.tmpInventoryFullPath())
	require.NoError(t, err)
	assert.Equal(t, "host-a", string(content))

	_, err = os.Stat(second.tmpInventoryFullPath())
	assert.True(t, os.IsNotExist(err))
}

// cmdRecordingLogger records the directory of every command run through it.
type cmdRecordingLogger struct {
	task_logger.NopLogger
	dirs []string
}

func (l *cmdRecordingLogger) LogCmd(cmd *exec.Cmd) func() {
	l.dirs = append(l.dirs, cmd.Dir)
	return func() {}
}

// An interrupted clone leaves the inventory directory without .git. Running
// git fetch there makes git search the parent directories ("fatal: not a git
// repository") or, if tmp_path is inside another checkout, fetch that one. The
// directory must be replaced by a fresh clone without running git in it.
func TestCloneInventoryRepo_ReplacesDirectoryWithoutGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	setupExecutorConfig(t)

	upstream := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = upstream
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	logger := &cmdRecordingLogger{}
	repo := &db.Repository{
		ID:        3,
		ProjectID: 7,
		GitURL:    "file://" + upstream,
		GitBranch: "main",
		SSHKey:    db.AccessKey{Type: db.AccessKeyNone},
	}
	executor := &LocalExecutor{
		Template: db.Template{ID: 9, ProjectID: 7},
		Logger:   logger,
		RepoLock: &KeyLock{},
		Inventory: db.Inventory{
			ID:           5,
			Type:         db.InventoryFile,
			RepositoryID: &repo.ID,
			Repository:   repo,
		},
	}

	inventoryDir := util.Config.GetProjectTmpFile(7, executor.getGitClonedInventoryFilename())
	require.NoError(t, os.MkdirAll(inventoryDir, 0755))
	require.NoError(t, os.WriteFile(path.Join(inventoryDir, "hosts"), []byte("stale"), 0644))

	require.NoError(t, executor.cloneInventoryRepo(&KeyInstallerMock{}))

	assert.DirExists(t, path.Join(inventoryDir, ".git"))
	assert.NoFileExists(t, path.Join(inventoryDir, "hosts"))
	assert.NotContains(t, logger.dirs, inventoryDir, "git must not run in a directory that is not a repository")
}
