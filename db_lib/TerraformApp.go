package db_lib

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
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
	approval         terraformApproval // approval is the decision of the user on a prompt
	Name             string            // Name is the name of the terraform binary
	PlanHasNoChanges bool              // PlanHasNoChanges is true if terraform plan has no changes
	backendFilename  string            // backendFilename is the name of the backend file
	planNotSavable   bool              // planNotSavable is true if the backend refused to save the plan to a file
}

func isStopped(stopCh <-chan struct{}) bool {
	select {
	case <-stopCh:
		return true
	default:
		return false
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
	logger.AddStatusListener(t.approval.setStatus)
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

	// Closed when init needs no more input: it reported its result or exited.
	ctx, finish := context.WithCancel(context.Background())
	defer finish()

	t.Logger.AddLogListener(func(new time.Time, msg string) {
		s := strings.TrimSpace(msg)
		if strings.Contains(s, "Do you want to copy ") {
			t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)
		} else if strings.Contains(msg, "has been successfully initialized!") ||
			strings.Contains(msg, "Error:") {
			finish()
		}
	})

	// Unlike with cmd.Stdin, the command does not wait for the goroutine that writes the
	// answer: init may exit without a prompt.
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	go t.answerPrompt(stdin, stopCh, ctx.Done())

	return runCommand(cmd, stopCh, t.Logger)
}

// answerPrompt passes the decision of the user to a prompt of init and closes stdin.
func (t *TerraformApp) answerPrompt(stdin io.WriteCloser, stopCh <-chan struct{}, done <-chan struct{}) {
	defer stdin.Close() //nolint:errcheck

	confirmed, decided := t.approval.wait(stopCh, done)
	if !decided {
		return
	}

	t.Logger.SetStatus(task_logger.TaskRunningStatus)

	answer := "no\n"
	if confirmed {
		answer = "yes\n"
	}
	if _, err := io.WriteString(stdin, answer); err != nil {
		t.Logger.Log("Failed to pass the answer to terraform init: " + err.Error())
	}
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

func (t *TerraformApp) InstallRequirements(args LocalAppInstallingArgs) (err error) {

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

	if err = t.init(args.EnvironmentVars, args.Installer, p, args.InitArgs, args.StopCh); err != nil {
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

	t.Logger.AddLogListener(func(new time.Time, msg string) {
		if strings.Contains(msg, "No changes.") {
			t.PlanHasNoChanges = true
		}
		// The backend "remote" of HCP Terraform with remote operations.
		if strings.Contains(msg, "Saving a generated plan is currently not supported") {
			t.planNotSavable = true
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

// choosePlanFile returns the file the plan is saved to between the plan and
// apply stages, or an empty string when the apply stage has to plan again.
// The returned function removes the file: a plan holds the values of sensitive
// variables and resources in plain text.
func (t *TerraformApp) choosePlanFile(planArgs []string, applyArgs []string, environmentVars []string) (planFile string, cleanup func(), err error) {
	cleanup = func() {}

	appArgs := util.Config.Apps[t.Name].AppArgs
	if runsManyTerragruntUnits(t.Name, slices.Concat(appArgs, planArgs, applyArgs), environmentVars) {
		t.Logger.Log("Terragrunt runs several units, so the plan is not saved: apply will plan again, and its changes may differ from the plan shown.")
		return
	}

	if appliesOwnPlanFile(applyArgs, terraformPlanOut(planArgs)) {
		return
	}

	// The directory is readable by its owner only and is outside the repository,
	// which can be shared by parallel tasks or belong to the user.
	dir, err := os.MkdirTemp(util.Config.GetProjectTmpDir(t.Template.ProjectID), "terraform_plan_")
	if err != nil {
		return "", cleanup, fmt.Errorf("failed to create a directory for the plan: %w", err)
	}

	cleanup = func() {
		if err := os.RemoveAll(dir); err != nil {
			log.WithError(err).WithFields(log.Fields{
				"context":     "terraform",
				"template_id": t.Template.ID,
			}).Error("failed to remove the saved plan")
		}
	}

	// Terraform runs in the directory of the template, not in ours.
	planFile, err = filepath.Abs(filepath.Join(dir, "tfplan"))
	return
}

// planAndSave runs the plan stage and returns the file with the plan. The file
// is empty if the plan could not be saved and apply has to plan again.
func (t *TerraformApp) planAndSave(planArgs []string, planFile string, args LocalAppRunningArgs) (string, error) {
	environmentVars := args.EnvironmentVars
	if planFile != "" {
		environmentVars = slices.Concat(environmentVars, planningOptionsFromApplyEnv(environmentVars))
	}

	if planFile == "" {
		return "", t.Plan(planArgs, environmentVars, args.Inputs, args.StopCh)
	}

	err := t.Plan(slices.Concat(planArgs, []string{"-out=" + planFile}), environmentVars, args.Inputs, args.StopCh)
	if err == nil || !t.planNotSavable {
		return planFile, err
	}

	t.Logger.Log("The backend cannot save a plan, running plan without saving it: apply will plan again, and its changes may differ from the plan shown.")
	return "", t.Plan(planArgs, environmentVars, args.Inputs, args.StopCh)
}

// applySavedPlan applies exactly the plan stored in planFile. Terraform refuses
// the file if the state has changed since the plan was made.
func (t *TerraformApp) applySavedPlan(planArgs []string, applyArgs []string, planFile string, args LocalAppRunningArgs) error {
	environmentVars := args.EnvironmentVars
	cliArgsEnv := variablesInCLIArgsEnv(environmentVars)

	version := ""
	if hasTerraformVariables(planArgs) || len(cliArgsEnv) > 0 {
		version = t.version(environmentVars, args.StopCh)
	}
	if !acceptsVariablesWithPlan(version) {
		environmentVars = slices.Concat(environmentVars, cliArgsEnv)
	}

	return t.Apply(savedPlanApplyArgs(planArgs, applyArgs, planFile, version), environmentVars, args.Inputs, args.StopCh)
}

// version returns the output of the version command, or an empty string if it
// is unknown.
func (t *TerraformApp) version(environmentVars []string, stopCh <-chan struct{}) string {
	if t.Name == string(db.AppTerragrunt) {
		// Terragrunt removes the variables itself when it applies a plan file.
		return ""
	}

	// The version command would fail on the options of other commands.
	cmd := t.makeCmd(t.Name, []string{"version"}, slices.Concat(environmentVars, []string{"TF_CLI_ARGS="}))
	cmd.Stdin = strings.NewReader("")
	var output bytes.Buffer
	cmd.Stdout = &output
	if err := runCommand(cmd, stopCh, t.Logger); err != nil {
		return ""
	}
	return output.String()
}

func (t *TerraformApp) Run(args LocalAppRunningArgs) error {
	params := args.TaskParams.(*db.TerraformTaskParams)
	tplParams := args.TemplateParams.(*db.TerraformTemplateParams)

	// Use stage-specific args from map, with "default" fallback
	stageArgs := func(stage string) []string {
		if res, ok := args.CliArgs[stage]; ok {
			return res
		}
		return args.CliArgs["default"]
	}
	planArgs := stageArgs("plan")
	applyArgs := stageArgs("apply")

	planFile := ""
	if !params.Plan {
		var cleanup func()
		var err error
		planFile, cleanup, err = t.choosePlanFile(planArgs, applyArgs, args.EnvironmentVars)
		if err != nil {
			return err
		}
		defer cleanup()

		if planFile != "" {
			planArgs = mergePlanningOptions(withoutPlanOut(planArgs), applyArgs)
			applyArgs = withoutPositionalArgs(applyArgs)
		}
	}

	planFile, err := t.planAndSave(planArgs, planFile, args)
	if err != nil {
		return err
	}

	apply := func() error {
		if planFile == "" {
			return t.Apply(applyArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
		}
		return t.applySavedPlan(planArgs, applyArgs, planFile, args)
	}

	// A plan may handle SIGTERM and exit successfully; do not interpret that as
	// normal completion or continue to the next Terraform stage.
	select {
	case <-args.StopCh:
		return nil
	default:
	}

	// The status is left to the caller: it marks the task successful once Run
	// has returned, after everything that must precede a terminal status (the
	// outputs of a workflow task) is in place.
	if t.PlanHasNoChanges || params.Plan {
		return nil
	}

	if tplParams.AutoApprove || tplParams.AllowAutoApprove && params.AutoApprove {
		t.Logger.SetStatus(task_logger.TaskRunningStatus)
		return apply()
	}

	if params.AutoApprove {
		t.Logger.Log("Auto approval was requested, but the template does not allow it. Enable Auto approve in the template's task prompts to allow tasks and workflows to skip confirmation.")
	}

	t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)

	confirmed, decided := t.approval.wait(args.StopCh, nil)
	switch {
	case !decided:
		return nil
	case !confirmed:
		t.Logger.SetStatus(task_logger.TaskFailStatus)
		return nil
	}

	t.Logger.SetStatus(task_logger.TaskRunningStatus)
	return apply()
}
