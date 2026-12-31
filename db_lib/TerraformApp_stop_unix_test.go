//go:build !windows

package db_lib

import (
	"os"
	"path/filepath"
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
