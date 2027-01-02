//go:build !windows

package db_lib

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noopKeyInstaller struct{}

func (noopKeyInstaller) Install(db.AccessKey, db.AccessKeyRole, task_logger.Logger) (ssh.AccessKeyInstallation, error) {
	return ssh.AccessKeyInstallation{}, nil
}

// init may wait for a state lock, so Stop has to end it and nothing may run after it.
func TestTerraformApp_StopDuringInit(t *testing.T) {
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	dir := t.TempDir()
	binary := filepath.Join(dir, "terraform")
	calls := filepath.Join(dir, "calls")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\necho $1 >> '"+calls+"'\nexec sleep 60\n"), 0700))
	util.Config = &util.ConfigType{Apps: map[string]util.App{"terraform": {AppPath: binary}}}

	app := TerraformApp{Name: "terraform", Repository: db.Repository{GitURL: dir}}
	app.SetLogger(&terraformApprovalLogger{})
	stopCh := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- app.InstallRequirements(LocalAppInstallingArgs{
			TplParams: &db.TerraformTemplateParams{},
			Params:    &db.TerraformTaskParams{},
			Installer: noopKeyInstaller{},
			StopCh:    stopCh,
		})
	}()

	require.Eventually(t, func() bool { _, err := os.Stat(calls); return err == nil }, 10*time.Second, 10*time.Millisecond)
	close(stopCh)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		require.Fail(t, "init was not stopped")
	}
	content, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "init\n", string(content))
}

// promptLogger is safe for concurrent use and answers a prompt from another goroutine, as
// the server and the runner do.
type promptLogger struct {
	task_logger.NopLogger
	mu        sync.Mutex
	listener  task_logger.StatusListener
	listeners []task_logger.LogListener
	commands  []string
	onPrompt  func(l *promptLogger)
}

func (l *promptLogger) AddStatusListener(listener task_logger.StatusListener) { l.listener = listener }

func (l *promptLogger) AddLogListener(listener task_logger.LogListener) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.listeners = append(l.listeners, listener)
}

func (l *promptLogger) SetStatus(status task_logger.TaskStatus) {
	if status == task_logger.TaskWaitingConfirmation {
		go l.onPrompt(l)
	}
	l.listener(status)
}

func (l *promptLogger) LogCmd(cmd *exec.Cmd) func() {
	l.mu.Lock()
	l.commands = append(l.commands, cmd.Args[1])
	l.mu.Unlock()
	reader, writer := io.Pipe()
	cmd.Stdout = writer
	cmd.Stderr = writer
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			l.mu.Lock()
			listeners := slices.Clone(l.listeners)
			l.mu.Unlock()
			for _, listener := range listeners {
				listener(time.Now(), scanner.Text())
			}
		}
	}()
	return func() {
		_ = writer.Close()
		<-finished
	}
}

func (l *promptLogger) ran() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.commands)
}

func newPromptApp(t *testing.T, script string, onPrompt func(l *promptLogger)) (*TerraformApp, *promptLogger) {
	t.Helper()
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	dir := t.TempDir()
	binary := filepath.Join(dir, "terraform")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\n"+script), 0700))
	util.Config = &util.ConfigType{TmpPath: dir, Apps: map[string]util.App{"terraform": {AppPath: binary}}}
	// The plan is saved there, as in a real task, which creates it beforehand.
	require.NoError(t, os.MkdirAll(util.Config.GetProjectTmpDir(0), 0700))
	logger := &promptLogger{onPrompt: onPrompt}
	app := &TerraformApp{Name: "terraform", Repository: db.Repository{GitURL: dir}}
	app.SetLogger(logger)
	return app, logger
}

func requireReturns(t *testing.T, call func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- call() }()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		require.Fail(t, "did not return")
		return nil
	}
}

func TestTerraformApp_RunPrompt(t *testing.T) {
	tests := []struct {
		name     string
		onPrompt func(stop func()) func(l *promptLogger)
		commands []string
	}{
		{"confirmed at once", func(func()) func(*promptLogger) {
			return func(l *promptLogger) { l.SetStatus(task_logger.TaskConfirmed) }
		}, []string{"plan", "apply"}},
		{"rejected", func(func()) func(*promptLogger) {
			return func(l *promptLogger) { l.SetStatus(task_logger.TaskRejected) }
		}, []string{"plan"}},
		{"stopped", func(stop func()) func(*promptLogger) {
			return func(*promptLogger) { stop() }
		}, []string{"plan"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stopCh := make(chan struct{})
			app, logger := newPromptApp(t, "exit 0\n", tt.onPrompt(func() { close(stopCh) }))

			err := requireReturns(t, func() error {
				return app.Run(LocalAppRunningArgs{
					TaskParams: &db.TerraformTaskParams{}, TemplateParams: &db.TerraformTemplateParams{}, StopCh: stopCh,
				})
			})

			require.NoError(t, err)
			assert.Equal(t, tt.commands, logger.ran())
		})
	}
}

func TestTerraformApp_InitPrompt(t *testing.T) {
	// The answer is the exit code: 0 for yes, 3 for no, 4 for a closed stdin.
	const script = `[ "$1" = init ] || exit 0
echo "Do you want to copy existing state to the new backend?"
read answer || exit 4
[ "$answer" = yes ] || exit 3
`
	tests := []struct {
		name   string
		script string
		answer task_logger.TaskStatus
		stop   bool
		err    string
	}{
		{name: "confirmed", script: script, answer: task_logger.TaskConfirmed},
		{name: "rejected", script: script, answer: task_logger.TaskRejected, err: "exit status 3"},
		{name: "stopped", script: script, stop: true},
		{name: "exits without a prompt", script: "exit 5\n", err: "exit status 5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stopCh := make(chan struct{})
			app, _ := newPromptApp(t, tt.script, func(l *promptLogger) {
				if tt.stop {
					close(stopCh)
					return
				}
				l.SetStatus(tt.answer)
			})

			err := requireReturns(t, func() error {
				return app.InstallRequirements(LocalAppInstallingArgs{
					TplParams: &db.TerraformTemplateParams{}, Params: &db.TerraformTaskParams{}, Installer: noopKeyInstaller{}, StopCh: stopCh,
				})
			})

			switch {
			case tt.stop:
				// Only the return matters: a signal and a closed stdin race for the exit code.
			case tt.err == "":
				require.NoError(t, err)
			default:
				require.EqualError(t, err, tt.err)
			}
		})
	}
}

func TestTerraformApp_InstallRequirementsPassesInitArgs(t *testing.T) {
	out := filepath.Join(t.TempDir(), "args")
	app, _ := newPromptApp(t, `[ "$1" != init ] || echo "$@" > '`+out+"'\n", nil)

	require.NoError(t, app.InstallRequirements(LocalAppInstallingArgs{
		TplParams: &db.TerraformTemplateParams{}, Params: &db.TerraformTaskParams{}, Installer: noopKeyInstaller{},
		InitArgs: []string{"-backend-config=x"},
	}))

	args, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, "init "+TerraformLockTimeoutArg+" -migrate-state -backend-config=x\n", string(args))
}
