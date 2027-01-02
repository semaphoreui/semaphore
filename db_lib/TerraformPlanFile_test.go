//go:build !windows

package db_lib

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// terraformConfirmLogger answers the confirmation and lets a test act while the
// task waits for it. It passes the output of the commands to the log listeners.
type terraformConfirmLogger struct {
	task_logger.NopLogger
	t              *testing.T
	answer         task_logger.TaskStatus
	onConfirmation func()
	commands       [][]string
	messages       []string
	status         task_logger.StatusListener
	listeners      []task_logger.LogListener
}

func (l *terraformConfirmLogger) LogCmd(cmd *exec.Cmd) func() {
	l.commands = append(l.commands, append([]string(nil), cmd.Args[1:]...))
	output, err := os.CreateTemp(l.t.TempDir(), "output")
	require.NoError(l.t, err)
	cmd.Stdout = output
	cmd.Stderr = output

	done := false
	return func() {
		if done {
			return
		}
		done = true
		_ = output.Close()
		content, _ := os.ReadFile(output.Name())
		l.t.Logf("%v\n%s", cmd.Args[1:], content)
		for _, line := range strings.Split(string(content), "\n") {
			for _, listener := range l.listeners {
				listener(time.Now(), line)
			}
		}
	}
}

func (l *terraformConfirmLogger) Log(message string) { l.messages = append(l.messages, message) }

func (l *terraformConfirmLogger) AddLogListener(listener task_logger.LogListener) {
	l.listeners = append(l.listeners, listener)
}

func (l *terraformConfirmLogger) AddStatusListener(listener task_logger.StatusListener) {
	l.status = listener
}

func (l *terraformConfirmLogger) SetStatus(status task_logger.TaskStatus) {
	if status == task_logger.TaskWaitingConfirmation {
		if l.onConfirmation != nil {
			l.onConfirmation()
		}
		status = l.answer
	}
	l.status(status)
}

// setupTerraformRun configures binary as the app and returns a runner for a
// repository in a new directory.
func setupTerraformRun(t *testing.T, app db.TemplateApp, binary string) (*TerraformApp, *terraformConfirmLogger, string) {
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	util.Config = &util.ConfigType{TmpPath: t.TempDir(), Apps: map[string]util.App{
		string(app): {AppPath: binary},
	}}
	require.NoError(t, os.Mkdir(util.Config.GetProjectTmpDir(0), 0755))

	dir := t.TempDir()
	logger := &terraformConfirmLogger{t: t, answer: task_logger.TaskConfirmed}
	runner := &TerraformApp{Name: string(app), Repository: db.Repository{GitURL: dir}}
	runner.SetLogger(logger)
	return runner, logger, dir
}

func assertNoSavedPlans(t *testing.T) {
	entries, err := os.ReadDir(util.Config.GetProjectTmpDir(0))
	require.NoError(t, err)
	assert.Empty(t, entries, "the saved plan must be removed")
}

func writeFakeTerraform(t *testing.T, script string) string {
	binary := filepath.Join(t.TempDir(), "terraform")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\n"+script), 0700))
	return binary
}

func TestTerraformApp_RunRemovesSavedPlan(t *testing.T) {
	// The fake plan writes the file given with -out, the last argument.
	script := `if [ "$1" = plan ]; then for a; do :; done; echo secret > "${a#-out=}"; fi
[ "$1" != "$FAIL" ]
`
	for _, tt := range []struct {
		name         string
		answer       task_logger.TaskStatus
		fail         string
		wantErr      bool
		wantCommands int
	}{
		{"confirmed", task_logger.TaskConfirmed, "", false, 2},
		{"rejected", task_logger.TaskRejected, "", false, 1},
		{"stopped", task_logger.TaskStoppingStatus, "", false, 1},
		{"plan fails", task_logger.TaskConfirmed, "plan", true, 1},
		{"apply fails", task_logger.TaskConfirmed, "apply", true, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runner, logger, _ := setupTerraformRun(t, db.AppTerraform, writeFakeTerraform(t, script))
			logger.answer = tt.answer
			logger.onConfirmation = func() {
				planFile := terraformPlanOut(logger.commands[0])
				require.FileExists(t, planFile)
				info, err := os.Stat(filepath.Dir(planFile))
				require.NoError(t, err)
				assert.Equal(t, os.FileMode(0700), info.Mode().Perm())
			}

			err := runner.Run(LocalAppRunningArgs{
				EnvironmentVars: []string{"FAIL=" + tt.fail},
				TaskParams:      &db.TerraformTaskParams{},
				TemplateParams:  &db.TerraformTemplateParams{},
			})

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Len(t, logger.commands, tt.wantCommands)
			assertNoSavedPlans(t)
		})
	}
}

func TestTerraformApp_RunPlansAgainWhenPlanCannotBeSaved(t *testing.T) {
	autoApprove := &db.TerraformTemplateParams{AutoApprove: true}

	t.Run("remote backend", func(t *testing.T) {
		runner, logger, _ := setupTerraformRun(t, db.AppTerraform, writeFakeTerraform(t, `case "$*" in
*-out=*) echo "Error: Saving a generated plan is currently not supported"; exit 1;; esac
`))
		require.NoError(t, runner.Run(LocalAppRunningArgs{
			CliArgs:        map[string][]string{"default": {"-var", "a=1"}},
			TaskParams:     &db.TerraformTaskParams{},
			TemplateParams: autoApprove,
		}))

		require.Len(t, logger.commands, 3)
		assert.Equal(t, []string{"plan", TerraformLockTimeoutArg, "-var", "a=1"}, logger.commands[1])
		assert.Equal(t, []string{"apply", "-auto-approve", TerraformLockTimeoutArg, "-var", "a=1"}, logger.commands[2])
		require.Len(t, logger.messages, 1)
		assert.Contains(t, logger.messages[0], "apply will plan again")
	})

	t.Run("remote backend and a file chosen by the template", func(t *testing.T) {
		runner, logger, _ := setupTerraformRun(t, db.AppTerraform, writeFakeTerraform(t, `case "$*" in
*-out=*) echo "Error: Saving a generated plan is currently not supported"; exit 1;; esac
`))
		require.NoError(t, runner.Run(LocalAppRunningArgs{
			CliArgs:        map[string][]string{"plan": {"-var", "a=1", "-out=tfplan"}, "apply": {"-var", "a=1", "tfplan"}},
			TaskParams:     &db.TerraformTaskParams{},
			TemplateParams: autoApprove,
		}))

		require.Len(t, logger.commands, 3)
		assert.Equal(t, []string{"plan", TerraformLockTimeoutArg, "-var", "a=1"}, logger.commands[1])
		assert.Equal(t, []string{"apply", "-auto-approve", TerraformLockTimeoutArg, "-var", "a=1"}, logger.commands[2])
		require.Len(t, logger.messages, 1)
		assert.Contains(t, logger.messages[0], "apply will plan again")
	})

	t.Run("several Terragrunt units", func(t *testing.T) {
		runner, logger, _ := setupTerraformRun(t, db.AppTerragrunt, writeFakeTerraform(t, ""))
		require.NoError(t, runner.Run(LocalAppRunningArgs{
			CliArgs:        map[string][]string{"default": {"--all"}},
			TaskParams:     &db.TerraformTaskParams{},
			TemplateParams: autoApprove,
		}))

		assert.Equal(t, [][]string{
			{"plan", TerraformLockTimeoutArg, "--all", "--tf-path=terraform"},
			{"apply", "-auto-approve", TerraformLockTimeoutArg, "--all", "--tf-path=terraform"},
		}, logger.commands)
		require.Len(t, logger.messages, 1)
		assert.Contains(t, logger.messages[0], "apply will plan again")
	})
}

func TestTerraformApp_RunStageArgs(t *testing.T) {
	for _, tt := range []struct {
		name      string
		version   string
		args      map[string][]string
		wantPlan  []string // PLAN stands for the file Semaphore chooses
		wantApply []string
	}{
		{
			name:      "variables are not repeated for old versions",
			version:   "Terraform v1.9.8",
			args:      map[string][]string{"default": {"-destroy", "-parallelism", "1", "-var", "a=1"}},
			wantPlan:  []string{"-destroy", "-parallelism", "1", "-var", "a=1", "-out=PLAN"},
			wantApply: []string{"-parallelism", "1", "PLAN"},
		},
		{
			name:      "variables are repeated for new versions",
			version:   "OpenTofu v1.11.0",
			args:      map[string][]string{"default": {"-var", "a=1", "-var-file=x.tfvars"}},
			wantPlan:  []string{"-var", "a=1", "-var-file=x.tfvars", "-out=PLAN"},
			wantApply: []string{"-var", "a=1", "-var-file=x.tfvars", "PLAN"},
		},
		{
			name:      "Terraform 1.10.0 gets no lists",
			version:   "Terraform v1.10.0",
			args:      map[string][]string{"default": {"-var", "a=1", "-var", `l=["x"]`, "-var=o={}"}},
			wantPlan:  []string{"-var", "a=1", "-var", `l=["x"]`, "-var=o={}", "-out=PLAN"},
			wantApply: []string{"-var", "a=1", "PLAN"},
		},
		{
			name:      "planning options of apply take part in the plan",
			args:      map[string][]string{"plan": {"-refresh=false"}, "apply": {"-refresh=false", "-target", "null.a", "-no-color"}},
			wantPlan:  []string{"-refresh=false", "-target", "null.a", "-out=PLAN"},
			wantApply: []string{"-no-color", "PLAN"},
		},
		{
			name:      "plan uses the default args when only apply has its own",
			args:      map[string][]string{"default": {"-destroy"}, "apply": {"-destroy", "-parallelism=1"}},
			wantPlan:  []string{"-destroy", "-out=PLAN"},
			wantApply: []string{"-parallelism=1", "PLAN"},
		},
		{
			name:      "variables of the task win over those of both stages",
			args:      map[string][]string{"plan": {"-var", "a=plan", "-var", "a=survey"}, "apply": {"-var", "a=apply", "-var", "a=survey"}},
			wantPlan:  []string{"-var", "a=plan", "-var", "a=apply", "-var", "a=survey", "-out=PLAN"},
			wantApply: []string{"PLAN"},
		},
		{
			name:      "apply value wins over a repeated variable of the plan stage",
			args:      map[string][]string{"plan": {"-var", "a=prod", "-var", "a=dev"}, "apply": {"-var", "a=prod"}},
			wantPlan:  []string{"-var", "a=dev", "-var", "a=prod", "-out=PLAN"},
			wantApply: []string{"PLAN"},
		},
		{
			name:      "state of the apply stage is planned and applied",
			args:      map[string][]string{"plan": {}, "apply": {"-state=prod.tfstate"}},
			wantPlan:  []string{"-state=prod.tfstate", "-out=PLAN"},
			wantApply: []string{"-state=prod.tfstate", "PLAN"},
		},
		{
			name:      "option separator",
			args:      map[string][]string{"default": {"-no-color", "--"}},
			wantPlan:  []string{"-no-color", "-out=PLAN"},
			wantApply: []string{"-no-color", "PLAN"},
		},
		{
			name:      "file chosen by the template",
			args:      map[string][]string{"plan": {"-destroy", "-out=tfplan"}, "apply": {"-destroy", "tfplan"}},
			wantPlan:  []string{"-destroy", "-out=PLAN"},
			wantApply: []string{"PLAN"},
		},
		{
			name:      "apply of a file which is not from the plan stage",
			args:      map[string][]string{"plan": {}, "apply": {"committed.tfplan"}},
			wantPlan:  []string{},
			wantApply: []string{"committed.tfplan"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runner, logger, _ := setupTerraformRun(t, db.AppTerraform, writeFakeTerraform(t, `[ "$1" != version ] || echo "$VERSION"`))
			require.NoError(t, runner.Run(LocalAppRunningArgs{
				CliArgs:         tt.args,
				EnvironmentVars: []string{"VERSION=" + tt.version},
				TaskParams:      &db.TerraformTaskParams{},
				TemplateParams:  &db.TerraformTemplateParams{AutoApprove: true},
			}))

			require.Len(t, logger.commands, 2)
			planFile := terraformPlanOut(logger.commands[0])
			for _, command := range logger.commands {
				for i := range command {
					if filepath.IsAbs(planFile) {
						command[i] = strings.ReplaceAll(command[i], planFile, "PLAN")
					}
				}
			}
			assert.Equal(t, append([]string{"plan", TerraformLockTimeoutArg}, tt.wantPlan...), logger.commands[0])
			assert.Equal(t, append([]string{"apply", "-auto-approve", TerraformLockTimeoutArg}, tt.wantApply...), logger.commands[1])
		})
	}
}

func TestTerraformApp_VersionProbeStopsWithTask(t *testing.T) {
	runner, _, _ := setupTerraformRun(t, db.AppTerraform, writeFakeTerraform(t, "exec sleep 60\n"))
	stopCh := make(chan struct{})
	time.AfterFunc(200*time.Millisecond, func() { close(stopCh) })

	started := time.Now()
	assert.Empty(t, runner.version(nil, stopCh))
	assert.Less(t, time.Since(started), 10*time.Second)
}

func TestAcceptsVariablesWithPlan(t *testing.T) {
	for output, expected := range map[string]bool{
		"Terraform v1.5.7\non linux_amd64": false,
		"Terraform v1.9.8":                 false,
		"Terraform v1.10.0":                true,
		"Terraform v1.11.3":                true,
		"Terraform v2.0.0":                 true,
		"OpenTofu v1.10.6":                 false,
		"OpenTofu v1.11.0":                 true,
		"unknown":                          false,
	} {
		t.Run(output, func(t *testing.T) {
			assert.Equal(t, expected, acceptsVariablesWithPlan(output))
		})
	}
}

func TestRunsManyTerragruntUnits(t *testing.T) {
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	util.Config = &util.ConfigType{}

	for _, tt := range []struct {
		name     string
		app      db.TemplateApp
		args     []string
		env      []string
		expected bool
	}{
		{"single unit", db.AppTerragrunt, []string{"-var", "all=1"}, nil, false},
		{"all", db.AppTerragrunt, []string{"--all"}, nil, true},
		{"all disabled", db.AppTerragrunt, []string{"--all=false"}, nil, false},
		{"graph after disabled all", db.AppTerragrunt, []string{"--all=false", "--graph"}, nil, true},
		{"environment", db.AppTerragrunt, nil, []string{"TG_ALL=true"}, true},
		{"environment disabled", db.AppTerragrunt, nil, []string{"TG_ALL=true", "TG_ALL=false"}, false},
		{"not Terragrunt", db.AppTerraform, []string{"--all"}, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, runsManyTerragruntUnits(string(tt.app), tt.args, tt.env))
		})
	}
}

func TestVariablesInCLIArgsEnv(t *testing.T) {
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	util.Config = &util.ConfigType{}

	assert.Empty(t, variablesInCLIArgsEnv([]string{"TF_CLI_ARGS=-no-color", "TF_CLI_ARGS_plan=-var a=1"}))
	assert.Equal(t,
		[]string{"TF_CLI_ARGS=-no-color", "TF_CLI_ARGS_apply=-parallelism=1"},
		variablesInCLIArgsEnv([]string{
			`TF_CLI_ARGS=-var-file=prod.tfvars -no-color -var 'a=b c'`,
			`TF_CLI_ARGS_apply=-var="x=y z" -parallelism=1`,
		}))
}

func TestPlanningOptionsFromApplyEnv(t *testing.T) {
	original := util.Config
	t.Cleanup(func() { util.Config = original })
	util.Config = &util.ConfigType{}

	assert.Empty(t, planningOptionsFromApplyEnv([]string{"TF_CLI_ARGS_apply=-parallelism=1", "TF_CLI_ARGS_plan=-no-color"}))
	assert.Equal(t,
		[]string{`TF_CLI_ARGS_plan=-no-color '-target=module.a["x y"]' -destroy -var a="b c"`},
		planningOptionsFromApplyEnv([]string{
			"TF_CLI_ARGS_plan=-no-color",
			`TF_CLI_ARGS_apply='-target=module.a["x y"]' -parallelism 1 -destroy -var a="b c"`,
		}))
}

// TestTerraformApp_AppliesApprovedPlan runs the real binaries which are in PATH.
// The resource it uses is built into them, so nothing is downloaded.
func TestTerraformApp_AppliesApprovedPlan(t *testing.T) {
	const config = `
variable "a" {}
variable "l" { type = list(string) }
resource "terraform_data" "r" {
  input = "${var.a}-planned"
}
`
	for _, app := range []db.TemplateApp{db.AppTerraform, db.AppTofu} {
		binary, err := exec.LookPath(string(app))
		if err != nil {
			t.Logf("%s is not installed, skipping it", app)
			continue
		}

		setup := func(t *testing.T) (*TerraformApp, *terraformConfirmLogger, string, LocalAppRunningArgs) {
			runner, logger, dir := setupTerraformRun(t, app, binary)
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(config), 0600))
			// The variable of the task overrides the file in both stages.
			require.NoError(t, os.WriteFile(filepath.Join(dir, "terraform.tfvars"), []byte(`a = "file"`), 0600))
			output, err := runner.makeCmd(string(app), []string{"init"}, nil).CombinedOutput()
			require.NoError(t, err, string(output))
			return runner, logger, dir, LocalAppRunningArgs{
				CliArgs:         map[string][]string{"default": {"-var", "a=task", "-var", `l=["x"]`}},
				EnvironmentVars: []string{"TF_CLI_ARGS=-var a=env"},
				TaskParams:      &db.TerraformTaskParams{},
				TemplateParams:  &db.TerraformTemplateParams{},
			}
		}

		readInput := func(t *testing.T, dir string) any {
			content, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
			require.NoError(t, err)
			var state struct {
				Resources []struct {
					Instances []struct {
						Attributes struct {
							Input struct{ Value any }
						}
					}
				}
			}
			require.NoError(t, json.Unmarshal(content, &state))
			require.Len(t, state.Resources, 1)
			return state.Resources[0].Instances[0].Attributes.Input.Value
		}

		t.Run(string(app)+"/config changes before confirmation", func(t *testing.T) {
			runner, logger, dir, args := setup(t)
			logger.onConfirmation = func() {
				changed := strings.ReplaceAll(config, "planned", "changed")
				require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(changed), 0600))
			}

			require.NoError(t, runner.Run(args))
			assert.Equal(t, "task-planned", readInput(t, dir))
			assertNoSavedPlans(t)
		})

		t.Run(string(app)+"/apply options from the environment", func(t *testing.T) {
			runner, logger, dir, args := setup(t)
			args.EnvironmentVars = []string{`TF_CLI_ARGS_apply="-target=terraform_data.r"`}
			other := config + "resource \"terraform_data\" \"other\" {}\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(other), 0600))

			require.NoError(t, runner.Run(args))
			assert.Len(t, logger.commands, 2)
			assert.Equal(t, "task-planned", readInput(t, dir), "only the targeted resource must be applied")
		})

		t.Run(string(app)+"/state file of the apply stage", func(t *testing.T) {
			runner, logger, dir, args := setup(t)
			defaultArgs := args.CliArgs["default"]
			args.CliArgs["apply"] = append([]string{"-state=other.tfstate"}, defaultArgs...)

			require.NoError(t, runner.Run(args))
			assert.Len(t, logger.commands, 2)
			assert.FileExists(t, filepath.Join(dir, "other.tfstate"))
			assert.NoFileExists(t, filepath.Join(dir, "terraform.tfstate"))
		})

		t.Run(string(app)+"/state changes before confirmation", func(t *testing.T) {
			runner, logger, dir, args := setup(t)
			logger.onConfirmation = func() {
				output, err := runner.makeCmd(string(app), []string{"apply", "-auto-approve", "-var", "a=other", "-var", `l=["x"]`}, nil).CombinedOutput()
				require.NoError(t, err, string(output))
			}

			require.Error(t, runner.Run(args))
			assert.Equal(t, "other-planned", readInput(t, dir), "a stale plan must not be applied")
			assertNoSavedPlans(t)
		})
	}
}
