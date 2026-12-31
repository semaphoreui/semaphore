package db_lib

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
)

// TerraformLockTimeoutArg makes init, plan and apply wait for a state lock held by
// another run instead of failing at once. Two templates may share one state while the
// task queue only serializes the tasks of a single template. It goes before the
// user's arguments, so a template can still pass its own -lock-timeout or -lock.
const TerraformLockTimeoutArg = "-lock-timeout=5m"

// TerraformHTTPBackendEnv returns the variables that point Terraform's http backend
// to the state of the task in Semaphore. The lock addresses are set only when
// Semaphore writes the backend block itself: a repository with its own http backend
// and no lock_address would otherwise lock its state in Semaphore.
func TerraformHTTPBackendEnv(alias string, overrideBackend bool) []string {
	if alias == "" {
		return nil
	}

	address := util.GetPublicAliasURL("terraform", alias)
	env := []string{"TF_HTTP_ADDRESS=" + address}
	if overrideBackend {
		env = append(env, "TF_HTTP_LOCK_ADDRESS="+address, "TF_HTTP_UNLOCK_ADDRESS="+address)
	}
	return env
}

type TerraformApp struct {
	Logger           task_logger.Logger
	Template         db.Template
	Repository       db.Repository
	Inventory        db.Inventory
	reader           terraformReader // reader
	Name             string          // Name is the name of the terraform binary
	PlanHasNoChanges bool            // PlanHasNoChanges is true if terraform plan has no changes
	backendFilename  string          // backendFilename is the name of the backend file
}

type terraformReader struct {
	EOF    bool
	status task_logger.TaskStatus
	logger task_logger.Logger
	stopCh <-chan struct{} // stopCh is closed when the task is stopped
}

func isStopped(stopCh <-chan struct{}) bool {
	select {
	case <-stopCh:
		return true
	default:
		return false
	}
}

func (r *terraformReader) Read(p []byte) (n int, err error) {
	if r.EOF || isStopped(r.stopCh) {
		return 0, io.EOF
	}

	if r.status != task_logger.TaskWaitingConfirmation {
		time.Sleep(time.Second * 3)
		return 0, nil
	}

	for {
		time.Sleep(time.Second * 3)
		if isStopped(r.stopCh) {
			return 0, io.EOF
		}
		if r.status.IsFinished() ||
			r.status == task_logger.TaskConfirmed ||
			r.status == task_logger.TaskRejected {
			break
		}
	}

	r.EOF = true

	switch r.status {
	case task_logger.TaskConfirmed:
		copy(p, "yes\n")
		r.logger.SetStatus(task_logger.TaskRunningStatus)
		return 4, nil
	case task_logger.TaskRejected:
		copy(p, "no\n")
		r.logger.SetStatus(task_logger.TaskRunningStatus)
		return 3, nil
	default:
		copy(p, "\n")
		return 1, nil
	}
}

func (t *TerraformApp) makeCmd(command string, args []string, environmentVars []string) *exec.Cmd {

	if app, ok := util.Config.Apps[t.Name]; ok {
		if app.AppPath != "" {
			command = app.AppPath
		}
		if app.AppArgs != nil {
			args = append(app.AppArgs, args...)
		}
	}

	if t.Name == string(db.AppTerragrunt) {
		hasTfPath := false
		for i := 0; i < len(args); i++ {
			a := args[i]
			if a == "--tf-path" || strings.HasPrefix(a, "--tf-path=") {
				hasTfPath = true
				break
			}
		}
		if !hasTfPath {
			args = append(args, "--tf-path=terraform")
		}
	}

	cmd := exec.Command(command, args...) //nolint:gosec
	cmd.Dir = t.GetFullPath()

	cmd.Env = BaseEnvironmentVars()
	cmd.Env = append(cmd.Env, fmt.Sprintf("HOME=%s", GetHomeDir(t.Repository, t.Template.ID)))
	cmd.Env = append(cmd.Env, fmt.Sprintf("PWD=%s", cmd.Dir))

	if environmentVars != nil {
		cmd.Env = append(cmd.Env, environmentVars...)
	}

	cmd.SysProcAttr = appSysProcAttr()

	return cmd
}

func (t *TerraformApp) runCmd(command string, args []string) error {
	cmd := t.makeCmd(command, args, nil)
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()
	return cmd.Run()
}

func (t *TerraformApp) GetFullPath() string {
	return path.Join(t.Repository.GetFullPath(t.Template.ID), strings.TrimPrefix(t.Template.Playbook, "/"))
}

func (t *TerraformApp) SetLogger(logger task_logger.Logger) task_logger.Logger {
	logger.AddStatusListener(func(status task_logger.TaskStatus) {
		t.reader.status = status
	})

	t.reader.logger = logger
	t.Logger = logger
	return logger
}

func (t *TerraformApp) init(environmentVars []string, keyInstaller AccessKeyInstaller, params *db.TerraformTaskParams, extraArgs []string, stopCh <-chan struct{}) error {

	keyInstallation, err := keyInstaller.Install(t.Inventory.SSHKey, db.AccessKeyRoleGit, t.Logger)
	if err != nil {
		return err
	}

	defer func() {
		if err := keyInstallation.Destroy(); err != nil {
			log.WithFields(log.Fields{
				"context": "app.terraform.init",
				"key_id":  t.Inventory.SSHKey.ID,
			}).WithError(err).Error("failed to destroy key")
		}
	}()

	args := []string{"init", TerraformLockTimeoutArg}

	if params.Upgrade {
		args = append(args, "-upgrade")
	}

	if params.Reconfigure {
		args = append(args, "-reconfigure")
	} else {
		args = append(args, "-migrate-state")
	}

	// Add extra args specific to init stage
	if extraArgs != nil {
		args = append(args, extraArgs...)
	}

	cmd := t.makeCmd(t.Name, args, environmentVars)
	cmd.Env = append(cmd.Env, keyInstallation.GetGitEnv()...)
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	t.Logger.AddLogListener(func(new time.Time, msg string) {
		s := strings.TrimSpace(msg)
		if strings.Contains(s, "Do you want to copy ") {
			t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)
		} else if strings.Contains(msg, "has been successfully initialized!") ||
			strings.Contains(msg, "Error:") {
			t.reader.EOF = true
		}
	})

	t.reader.stopCh = stopCh
	cmd.Stdin = &t.reader
	return runCommand(cmd, stopCh, t.Logger)
}

func (t *TerraformApp) isWorkspacesSupported(environmentVars []string) bool {
	args := []string{"workspace", "list"}

	cmd := t.makeCmd(t.Name, args, environmentVars)
	err := cmd.Run()

	return err == nil
}

func (t *TerraformApp) selectWorkspace(workspace string, environmentVars []string) error {
	args := []string{"workspace", "select", "-or-create=true", workspace}
	if t.Name == string(db.AppTerragrunt) {

		tgArgs := []string{"run"}

		hasTfPath := false
		for i := 0; i < len(tgArgs); i++ {
			a := tgArgs[i]
			if a == "--tf-path" || strings.HasPrefix(a, "--tf-path=") {
				hasTfPath = true
				break
			}
		}
		if !hasTfPath {
			tgArgs = append(tgArgs, "--tf-path=terraform")
		}

		tgArgs = append(tgArgs, "--")

		args = append(tgArgs, args...)
	}
	cmd := t.makeCmd(t.Name, args, environmentVars)
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	err := cmd.Start()
	if err != nil {
		return err
	}

	err = cmd.Wait()
	if err != nil {
		return err
	}

	return nil
}

func (t *TerraformApp) Clear() {
	if t.backendFilename == "" {
		return
	}

	err := os.Remove(path.Join(t.GetFullPath(), t.backendFilename))
	if os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"context": "terraform",
			"task_id": t.Template.ID,
		}).Warn("Unable to remove backend file")
	}
}

type TerraformInstallRequirementsArgs struct {
	LocalAppInstallingArgs
	InitArgs []string // Stage-specific args for init
}

func (t *TerraformApp) InstallRequirements(args LocalAppInstallingArgs) (err error) {
	return t.InstallRequirementsWithInitArgs(args, nil)
}

func (t *TerraformApp) InstallRequirementsWithInitArgs(args LocalAppInstallingArgs, initArgs []string) (err error) {

	tpl := args.TplParams.(*db.TerraformTemplateParams)
	p := args.Params.(*db.TerraformTaskParams)

	if tpl.OverrideBackend {
		t.backendFilename = "backend.tf"
		if tpl.BackendFilename != "" {
			t.backendFilename = tpl.BackendFilename
		}

		backendFile := path.Join(t.GetFullPath(), t.backendFilename)
		err = os.WriteFile(backendFile, []byte("terraform {\n  backend \"http\" {\n  }\n}\n"), 0644)
		if err != nil {
			return
		}
	}

	if err = t.init(args.EnvironmentVars, args.Installer, p, initArgs, args.StopCh); err != nil {
		return
	}

	if isStopped(args.StopCh) {
		return
	}

	workspace := "default"

	if t.Inventory.Inventory != "" {
		workspace = t.Inventory.Inventory
	}

	if !t.isWorkspacesSupported(args.EnvironmentVars) {
		t.Logger.Log("Workspaces are not supported, skipping workspace selection")
		return
	}

	t.Logger.Logf("Selecting workspace \"%s\"", workspace)
	err = t.selectWorkspace(workspace, args.EnvironmentVars)
	return
}

func (t *TerraformApp) Plan(args []string, environmentVars []string, inputs map[string]string, stopCh <-chan struct{}) error {
	planArgs := []string{"plan", TerraformLockTimeoutArg}
	planArgs = append(planArgs, args...)
	cmd := t.makeCmd(t.Name, planArgs, environmentVars)
	cmd.WaitDelay = 250 * time.Millisecond
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	t.reader.logger.AddLogListener(func(new time.Time, msg string) {
		if strings.Contains(msg, "No changes.") {
			t.PlanHasNoChanges = true
		}
	})

	cmd.Stdin = strings.NewReader("")
	err := runCommand(cmd, stopCh, t.Logger)
	finishLog()
	if errors.Is(err, exec.ErrWaitDelay) {
		t.Logger.Logf("terraform command output draining exceeded %s and was stopped", cmd.WaitDelay)
		return nil
	}
	return err
}

func (t *TerraformApp) Apply(args []string, environmentVars []string, inputs map[string]string, stopCh <-chan struct{}) error {
	applyArgs := []string{"apply", "-auto-approve", TerraformLockTimeoutArg}
	applyArgs = append(applyArgs, args...)
	cmd := t.makeCmd(t.Name, applyArgs, environmentVars)
	cmd.WaitDelay = 250 * time.Millisecond
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()
	cmd.Stdin = strings.NewReader("")
	err := runCommand(cmd, stopCh, t.Logger)
	finishLog()
	if errors.Is(err, exec.ErrWaitDelay) {
		t.Logger.Logf("terraform command output draining exceeded %s and was stopped", cmd.WaitDelay)
		return nil
	}
	return err
}

// Outputs returns the raw result of `<binary> output -json` for the current
// state. The result is not written to the task log: it carries the values of
// sensitive outputs in plain text.
func (t *TerraformApp) Outputs(environmentVars []string) ([]byte, error) {
	cmd := t.makeCmd(t.Name, []string{"output", "-json"}, environmentVars)
	cmd.Stdin = strings.NewReader("")
	return cmd.Output()
}

func (t *TerraformApp) Run(args LocalAppRunningArgs) error {
	// Determine which args to use for plan and apply stages
	var planArgs []string
	var applyArgs []string

	// Use stage-specific args from map, with "default" fallback
	if pArgs, ok := args.CliArgs["plan"]; ok {
		planArgs = pArgs
	} else if aArgs, ok := args.CliArgs["apply"]; ok {
		applyArgs = aArgs
	} else if defaultArgs, ok := args.CliArgs["default"]; ok {
		planArgs = defaultArgs
	}

	if aArgs, ok := args.CliArgs["apply"]; ok {
		applyArgs = aArgs
	} else if defaultArgs, ok := args.CliArgs["default"]; ok {
		applyArgs = defaultArgs
	}

	err := t.Plan(planArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	if err != nil {
		return err
	}

	// A plan may handle SIGTERM and exit successfully; do not interpret that as
	// normal completion or continue to the next Terraform stage.
	select {
	case <-args.StopCh:
		return nil
	default:
	}

	params := args.TaskParams.(*db.TerraformTaskParams)
	tplParams := args.TemplateParams.(*db.TerraformTemplateParams)

	// The status is left to the caller: it marks the task successful once Run
	// has returned, after everything that must precede a terminal status (the
	// outputs of a workflow task) is in place.
	if t.PlanHasNoChanges || params.Plan {
		return nil
	}

	if tplParams.AutoApprove || tplParams.AllowAutoApprove && params.AutoApprove {
		t.Logger.SetStatus(task_logger.TaskRunningStatus)
		return t.Apply(applyArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	}

	if params.AutoApprove {
		t.Logger.Log("Auto approval was requested, but the template does not allow it. Enable Auto approve in the template's task prompts to allow tasks and workflows to skip confirmation.")
	}

	t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)

	for {
		time.Sleep(time.Second * 3)
		if t.reader.status.IsFinished() ||
			t.reader.status == task_logger.TaskConfirmed ||
			t.reader.status == task_logger.TaskRejected ||
			t.reader.status == task_logger.TaskStoppingStatus {
			break
		}
	}

	switch t.reader.status {
	case task_logger.TaskRejected:
		t.Logger.SetStatus(task_logger.TaskFailStatus)
	case task_logger.TaskConfirmed:
		t.Logger.SetStatus(task_logger.TaskRunningStatus)
		return t.Apply(applyArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	}

	return nil
}
