package tasks

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/agentprompt"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

type LocalExecutor struct {
	Task        db.Task
	Template    db.Template
	Inventory   db.Inventory
	Repository  db.Repository
	Environment db.Environment
	Secret      string             // Secret contains secrets received from Survey variables
	Logger      task_logger.Logger // Logger allows to send logs and status to the server
	JWT         string             // server-signed JWT

	App db_lib.LocalApp

	// mu protects terminationRequested, stopCh and status.
	mu                   sync.Mutex
	terminationRequested bool
	// status is the last status passed through SetStatus. Run reads it to tell
	// a successful run from one that ended without an error but not
	// successfully (a rejected Terraform plan).
	status task_logger.TaskStatus
	// stopCh carries cancellation and remains non-nil after Run is invoked to
	// enforce the LocalExecutor's single-use lifecycle.
	stopCh chan struct{}

	sshKeyInstallation     ssh.AccessKeyInstallation
	hostConfigInstallation *ssh.HostConfigInstallation
	becomeKeyInstallation  ssh.AccessKeyInstallation
	vaultFileInstallations map[string]ssh.AccessKeyInstallation

	KeyInstaller db_lib.AccessKeyInstaller

	// HostConfigs are the credential mappings of the project, resolved with their
	// keys by the server: a remote runner has no database to read them from.
	HostConfigs []db.HostConfig

	// RepoLock serializes git operations on the shared per-template repository
	// directory. Tasks of the same template may run in parallel
	// (AllowParallelTasks) but share one working copy — concurrent `git pull`
	// on it is a race. Wired by TaskPool (local) and LocalExecutorProvider
	// (runner). Must be non-nil when Prepare is called for a git repository.
	RepoLock *KeyLock

	// OutputsCollector captures the outputs of a workflow task. Nil in the
	// open-source build and for callers that do not capture outputs.
	OutputsCollector pro_interfaces.TaskOutputsCollector
	outputsCapture   pro_interfaces.TaskOutputsCapture
	// outputs is the document to store on the task, set by Run when the task
	// succeeded and produced outputs.
	outputs *string

	hostsCapture *hostsCapture
	// hosts is the host stats document of an Ansible task, set by Run.
	hosts *string

	// extraVarsFile is the YAML file the extra vars of an Ansible task are
	// passed through, secretVarsFile the vault-encrypted one holding the
	// secrets among them (see extra_vars_file.go); both removed by Cleanup.
	// secretVaultID and secretVaultPassword are the one-off vault the
	// secrets file is encrypted with; the password only ever reaches the
	// stdin of ansible-playbook.
	extraVarsFile string
	// limitFile holds a limit too long for an argument, removed when the task ends.
	limitFile           string
	secretVarsFile      string
	secretVaultID       string
	secretVaultPassword string

	// Prepared state — populated by Prepare(), consumed by Run(). Lifted out of Run()
	// local variables so the lifecycle phases (Prepare / underlying App.Run / Cleanup)
	// can be invoked independently by callers that want phased execution (e.g. the
	// upcoming KubernetesExecutor, which will call Prepare to compute args/env on the
	// runner host and then dispatch them into a Pod).
	preparedEnv          []string
	preparedArgsMap      map[string][]string
	preparedInputs       map[string]string
	preparedParams       any
	preparedPromptValues agentprompt.Values
	preparedTplParams    any
	prepared             bool
}

func (t *LocalExecutor) IsKilled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.terminationRequested
}

// Async is false: LocalJob.Run executes the task synchronously and returns only
// once it has finished, so the task is finalized by TaskRunner.run.
func (t *LocalExecutor) Async() bool {
	return false
}

func (t *LocalExecutor) Kill() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.terminationRequested {
		return
	}

	t.terminationRequested = true
	if t.stopCh != nil {
		close(t.stopCh)
	}
}

func (t *LocalExecutor) Log(msg string) {
	t.Logger.Log(msg)
}

func (t *LocalExecutor) SetStatus(status task_logger.TaskStatus) {
	t.mu.Lock()
	t.status = status
	t.mu.Unlock()

	t.Logger.SetStatus(status)
}

// SetLogger wires the task log sink into the executor and threads it through to the
// underlying App so framework-specific logging (PTY output for Ansible, structured
// stages for Terraform) lands in the same stream.
func (t *LocalExecutor) SetLogger(logger task_logger.Logger) {
	if t.App != nil {
		t.Logger = t.App.SetLogger(logger)
		return
	}
	t.Logger = logger
}

func (t *LocalExecutor) SetCommit(hash, message string) {
	// TODO: is this the correct place to do?
	t.Task.CommitHash = &hash
	t.Task.CommitMessage = message
	t.Logger.SetCommit(hash, message)
}

func (t *LocalExecutor) getTaskDetails(username string, incomingVersion *string) (taskDetails map[string]any) {
	taskDetails = make(map[string]any)

	taskDetails["id"] = t.Task.ID

	if t.Task.Message != "" {
		taskDetails["message"] = t.Task.Message
	}

	taskDetails["username"] = username
	taskDetails["url"] = t.Task.GetUrl()
	taskDetails["commit_hash"] = t.Task.CommitHash
	taskDetails["commit_message"] = t.Task.CommitMessage
	taskDetails["inventory_name"] = t.Inventory.Name
	taskDetails["inventory_id"] = t.Inventory.ID
	taskDetails["repository_name"] = t.Repository.Name
	taskDetails["repository_id"] = t.Repository.ID

	if t.Template.Type != db.TemplateTask {
		taskDetails["type"] = t.Template.Type
		if incomingVersion != nil {
			taskDetails["incoming_version"] = incomingVersion
		}
		if t.Template.Type == db.TemplateBuild {
			taskDetails["target_version"] = t.Task.Version
		}
	}

	return
}

func (t *LocalExecutor) getEnvironmentExtraVars(username string, incomingVersion *string) (extraVars map[string]any, err error) {

	extraVars = make(map[string]any)

	if t.Environment.JSON != "" {
		err = json.Unmarshal([]byte(t.Environment.JSON), &extraVars)
		if err != nil {
			return
		}
	}

	// Merge Survey Secret variables. They arrive via the Secret field (kept
	// separate from Environment.JSON so they can be masked in logs and the
	// re-run dialog) but must still be passed to the task, including Shell and
	// Terraform tasks.
	if t.Secret != "" {
		extraSecretVars := make(map[string]any)
		if err = json.Unmarshal([]byte(t.Secret), &extraSecretVars); err != nil {
			return
		}
		maps.Copy(extraVars, extraSecretVars)
	}

	// Survey vars with the "env" target are delivered as process environment
	// variables (see getSurveyEnvVars), not as extra vars / CLI args.
	for _, v := range t.Template.SurveyVars {
		if v.Target == db.SurveyVarTargetEnv {
			delete(extraVars, v.Name)
		}
	}

	vars := make(map[string]any)
	vars["task_details"] = t.getTaskDetails(username, incomingVersion)
	extraVars["semaphore_vars"] = vars

	return
}

func (t *LocalExecutor) getEnvironmentENV() (res []string, err error) {
	environmentVars := make(map[string]string)

	if t.Environment.ENV != nil {
		err = json.Unmarshal([]byte(*t.Environment.ENV), &environmentVars)
		if err != nil {
			return
		}
	}

	for key, val := range environmentVars {
		res = append(res, fmt.Sprintf("%s=%s", key, val))
	}

	for _, secret := range t.Environment.Secrets {
		if secret.Type != db.EnvironmentSecretEnv {
			continue
		}
		res = append(res, fmt.Sprintf("%s=%s", secret.Name, secret.Secret))
	}

	if t.JWT != "" {
		res = append(res, fmt.Sprintf("SEMAPHORE_JWT=%s", t.JWT))
	}

	return
}

// formatVarValue renders a survey/extra var value for single-string contexts
// (process env vars, terraform -var). Arrays and objects (produced by
// multi-select survey vars) are JSON-encoded so lists survive the round-trip
// instead of degrading to Go's fmt representation like "[1 2]". JSON is also
// what terraform expects for list/object values passed via -var.
func formatVarValue(val any) string {
	switch v := val.(type) {
	case string:
		return v
	case []any, map[string]any:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(b)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// getSurveyEnvVars returns NAME=value pairs for survey vars with Target "env".
// Values are read from the merged task environment (Environment.JSON) and the
// Secret field — the same sources getEnvironmentExtraVars reads, which excludes
// these vars so each one is delivered exactly once.
func (t *LocalExecutor) getSurveyEnvVars() (res []string, err error) {
	vars := make(map[string]any)

	if t.Environment.JSON != "" {
		if err = json.Unmarshal([]byte(t.Environment.JSON), &vars); err != nil {
			return
		}
	}

	if t.Secret != "" {
		secretVars := make(map[string]any)
		if err = json.Unmarshal([]byte(t.Secret), &secretVars); err != nil {
			return
		}
		maps.Copy(vars, secretVars)
	}

	for _, v := range t.Template.SurveyVars {
		if v.Target != db.SurveyVarTargetEnv {
			continue
		}
		if val, ok := vars[v.Name]; ok {
			res = append(res, fmt.Sprintf("%s=%s", v.Name, formatVarValue(val)))
		}
	}

	return
}

// taskIdentityEnv returns the SEMAPHORE_* variables that identify the task and,
// when it is part of a workflow run, the workflow. Unlike the task-details
// variables they are set for every app, Ansible and Terraform included, so a
// script can always reach back to Semaphore for the task that started it.
func taskIdentityEnv(task db.Task) (env []string) {
	env = append(env,
		fmt.Sprintf("SEMAPHORE_PROJECT_ID=%d", task.ProjectID),
		fmt.Sprintf("SEMAPHORE_TASK_ID=%d", task.ID))

	if task.WorkflowRunID != nil {
		env = append(env, fmt.Sprintf("SEMAPHORE_WORKFLOW_RUN_ID=%d", *task.WorkflowRunID))
	}

	if task.WorkflowTemplateID != nil {
		env = append(env, fmt.Sprintf("SEMAPHORE_WORKFLOW_ID=%d", *task.WorkflowTemplateID))
	}

	if task.WorkflowVersion != nil && *task.WorkflowVersion != "" {
		env = append(env, fmt.Sprintf("SEMAPHORE_WORKFLOW_VERSION=%s", *task.WorkflowVersion))
	}

	if workflowUrl := task.GetWorkflowUrl(); workflowUrl != nil {
		env = append(env, fmt.Sprintf("SEMAPHORE_WORKFLOW_URL=%s", *workflowUrl))
	}

	return
}

func (t *LocalExecutor) getShellEnvironmentExtraENV(username string, incomingVersion *string) (extraShellVars []string) {
	taskDetails := t.getTaskDetails(username, incomingVersion)

	for taskDetail, taskDetailValue := range taskDetails {
		envVarName := fmt.Sprintf("SEMAPHORE_TASK_DETAILS_%s", strings.ToUpper(taskDetail))

		detailAsStr := ""
		switch taskDetailValueOfType := taskDetailValue.(type) {
		case string:
			detailAsStr = taskDetailValueOfType
		case *string:
			if taskDetailValueOfType != nil {
				detailAsStr = *taskDetailValueOfType
			}

		case int:
			detailAsStr = strconv.Itoa(taskDetailValueOfType)
		case *int:
			if taskDetailValueOfType != nil {
				detailAsStr = strconv.Itoa(*taskDetailValueOfType)
			}

		default:
			continue
		}

		if detailAsStr != "" {
			extraShellVars = append(extraShellVars, fmt.Sprintf("%s=%s", envVarName, util.ShellQuote(util.ShellStripUnsafe(detailAsStr))))
		}
	}

	return
}

// nolint: gocyclo
func (t *LocalExecutor) getShellArgs(username string, incomingVersion *string) (args []string, err error) {
	extraVars, err := t.getEnvironmentExtraVars(username, incomingVersion)

	if err != nil {
		t.Log(err.Error())
		t.Log("Error getting environment extra vars")
		return
	}

	templateArgs, taskArgs, err := t.getCLIArgs()
	if err != nil {
		t.Log(err.Error())
		return
	}

	// Script to run
	args = append(args, t.Template.Playbook)

	// Include Environment Secret Vars
	for _, secret := range t.Environment.Secrets {
		if secret.Type == db.EnvironmentSecretVar {
			args = append(args, fmt.Sprintf("%s=%s", secret.Name, secret.Secret))
		}
	}

	// Include extra args from template
	args = append(args, templateArgs...)

	// Include ExtraVars and Survey Vars
	for name, value := range extraVars {
		if name != "semaphore_vars" {
			args = append(args, fmt.Sprintf("%s=%s", name, formatVarValue(value)))
		}
	}

	// Include extra args from task
	args = append(args, taskArgs...)

	return
}

// nolint: gocyclo
func (t *LocalExecutor) getTerraformArgs(username string, incomingVersion *string) (argsMap map[string][]string, err error) {

	argsMap = make(map[string][]string)

	extraVars, err := t.getEnvironmentExtraVars(username, incomingVersion)

	if err != nil {
		t.Log(err.Error())
		t.Log("Could not remove command environment, if existent it will be passed to --extra-vars. This is not fatal but be aware of side effects")
		return
	}

	var params db.TerraformTaskParams
	err = t.Task.ExtractParams(&params)
	if err != nil {
		return
	}

	// Common args for destroy flag
	destroyArgs := []string{}
	if params.Destroy {
		destroyArgs = append(destroyArgs, "-destroy")
	}

	// Common args for environment variables
	varArgs := []string{}
	for name, value := range extraVars {
		if name == "semaphore_vars" {
			continue
		}
		varArgs = append(varArgs, "-var", fmt.Sprintf("%s=%s", name, formatVarValue(value)))
	}

	templateArgsMap, taskArgsMap, err := t.getCLIArgsMap()
	if err != nil {
		t.Log(err.Error())
		return
	}

	// Common args for environment secrets
	secretArgs := []string{}
	for _, secret := range t.Environment.Secrets {
		if secret.Type != db.EnvironmentSecretVar {
			continue
		}
		secretArgs = append(secretArgs, "-var", fmt.Sprintf("%s=%s", secret.Name, secret.Secret))
	}

	// Merge template and task args maps
	for stage, stageArgs := range templateArgsMap {
		argsMap[stage] = append([]string{}, stageArgs...)
	}

	for stage, stageArgs := range taskArgsMap {
		if existing, ok := argsMap[stage]; ok {
			argsMap[stage] = append(existing, stageArgs...)
		} else {
			argsMap[stage] = append([]string{}, stageArgs...)
		}
	}

	if len(argsMap) == 0 {
		argsMap["default"] = []string{}
	}

	// Add common args to each stage except init
	for stage := range argsMap {
		if stage == "init" {
			continue
		}
		// Prepend destroy args
		combined := append([]string{}, destroyArgs...)
		combined = append(combined, argsMap[stage]...)
		combined = append(combined, varArgs...)
		combined = append(combined, secretArgs...)
		argsMap[stage] = combined
	}

	return
}

// nolint: gocyclo
func (t *LocalExecutor) getPlaybookArgs(username string, incomingVersion *string) (args []string, inputs map[string]string, err error) {
	inputMap := make(map[db.AccessKeyRole]string)
	inputs = make(map[string]string)

	playbookFile := t.resolvePlaybookFile()

	inventoryFile, err := t.resolveInventoryFile()
	if err != nil {
		return
	}

	args = []string{
		"--inventory", inventoryFile,
	}

	// A host mapping selects the credential for an inventory host the same way it
	// does for a git server, so ansible is pointed at the generated config.
	if sshArgs := t.inventorySSHCommonArgs(); sshArgs != "" {
		args = append(args, "--ssh-common-args", sshArgs)
	}

	if t.Inventory.SSHKeyID != nil {
		switch t.Inventory.SSHKey.Type {
		case db.AccessKeySSH:
			if t.sshKeyInstallation.Login != "" {
				args = append(args, "--user", t.sshKeyInstallation.Login)
			}
		case db.AccessKeyLoginPassword:
			if t.sshKeyInstallation.Login != "" {
				args = append(args, "--user", t.sshKeyInstallation.Login)
			}
			if t.sshKeyInstallation.Password != "" {
				args = append(args, "--ask-pass")
				inputMap[db.AccessKeyRoleAnsibleUser] = t.sshKeyInstallation.Password
			}
		case db.AccessKeyNone:
		default:
			err = fmt.Errorf("access key does not suite for inventory's user credentials")
			return
		}
	}

	if t.Inventory.BecomeKeyID != nil {
		switch t.Inventory.BecomeKey.Type {
		case db.AccessKeyLoginPassword:
			if t.becomeKeyInstallation.Login != "" {
				args = append(args, "--become-user", t.becomeKeyInstallation.Login)
			}
			if t.becomeKeyInstallation.Password != "" {
				args = append(args, "--ask-become-pass")
				inputMap[db.AccessKeyRoleAnsibleBecomeUser] = t.becomeKeyInstallation.Password
			}
		case db.AccessKeyNone:
		default:
			err = fmt.Errorf("access key does not suite for inventory's sudo user credentials")
			return
		}
	}

	var tplParams db.AnsibleTemplateParams

	err = t.Template.FillParams(&tplParams)
	if err != nil {
		return
	}

	var params db.AnsibleTaskParams

	err = t.Task.ExtractParams(&params)
	if err != nil {
		return
	}

	if tplParams.AllowDebug && params.Debug {
		if params.DebugLevel < 1 {
			params.DebugLevel = 4
		}

		if params.DebugLevel > 6 {
			params.DebugLevel = 6
		}

		args = append(args, "-"+strings.Repeat("v", params.DebugLevel))
	}

	if !tplParams.HideDiff && params.Diff {
		args = append(args, "--diff")
	}

	if !tplParams.HideDryRun && params.DryRun {
		args = append(args, "--check")
	}

	for name, install := range t.vaultFileInstallations {
		if install.Password != "" {
			args = append(args, fmt.Sprintf("--vault-id=%s@prompt", name))
			inputs[fmt.Sprintf("Vault password (%s):", name)] = install.Password
		}
		if install.Script != "" {
			args = append(args, fmt.Sprintf("--vault-id=%s@%s", name, install.Script))
		}
	}

	// Every extra var goes through a YAML file with !unsafe tags: Ansible never
	// evaluates an expression inside a value, and no value shows up on the
	// command line. The secrets go in a second file, encrypted with a one-off
	// vault password that Ansible asks for on its prompt and gets on stdin,
	// the same way the template's vault passwords are answered above. The
	// secrets file comes last: the last --extra-vars wins in Ansible, so a
	// secret overrides a variable of the group with the same name.
	files, err := t.writeExtraVarsFiles(username, incomingVersion)
	if err != nil {
		t.Log("Failed to write the extra vars files: " + err.Error())
		return nil, nil, err
	}
	if files.Vault != "" {
		prompt := fmt.Sprintf("Vault password (%s):", files.VaultID)
		args = append(args, fmt.Sprintf("--vault-id=%s@prompt", files.VaultID))
		inputs[prompt] = files.VaultPassword
		t.extraVarsLog().WithFields(log.Fields{
			"vault_id":        files.VaultID,
			"prompt":          prompt,
			"template_vaults": len(t.vaultFileInstallations),
		}).Debug("Secret extra vars vault added to the ansible-playbook arguments, password answered on the prompt")
	}
	args = append(args, "--extra-vars", "@"+files.Open)
	if files.Vault != "" {
		args = append(args, "--extra-vars", "@"+files.Vault)
	}

	templateArgs, taskArgs, err := t.getCLIArgs()
	if err != nil {
		t.Log(err.Error())
		return
	}

	filter := tplParams.RunFilter(params)

	var limit []string
	if content, isFile := filter.LimitFile(); isFile {
		if t.limitFile, err = t.writeTaskTmpFile("limit", content); err != nil {
			t.Log("Failed to write the limit file: " + err.Error())
			return nil, nil, err
		}
		limit = []string{"--limit=@" + t.limitFile}
	} else if joined := strings.Join(filter.Limit, ","); joined != "" {
		limit = []string{"--limit=" + joined}
	}
	if params.RetryFailedTaskID == 0 {
		templateArgs = append(templateArgs, limit...)
	}

	if tags := strings.Join(filter.Tags, ","); tags != "" {
		templateArgs = append(templateArgs, "--tags="+tags)
	}

	if skipTags := strings.Join(filter.SkipTags, ","); skipTags != "" {
		templateArgs = append(templateArgs, "--skip-tags="+skipTags)
	}

	cliArgs := append(templateArgs, taskArgs...)
	if params.RetryFailedTaskID != 0 {
		// Ansible takes the last limit it gets and reads what follows "--" as playbooks
		at := slices.Index(cliArgs, "--")
		if at < 0 {
			at = len(cliArgs)
		}
		cliArgs = slices.Insert(cliArgs, at, limit...)
	}
	args = append(args, cliArgs...)
	args = append(args, playbookFile)

	if line, ok := inputMap[db.AccessKeyRoleAnsibleUser]; ok {
		inputs["SSH password:"] = line
	}

	if line, ok := inputMap[db.AccessKeyRoleAnsibleBecomeUser]; ok {
		inputs["BECOME password"] = line
	}

	if line, ok := inputMap[db.AccessKeyRoleAnsibleBecomeUser]; ok {
		inputs["SUDO password"] = line
	}

	return
}

func (t *LocalExecutor) resolvePlaybookFile() string {
	playbook := t.Task.Playbook
	if playbook == "" {
		playbook = t.Template.Playbook
	}

	root := t.Repository.GetFullPath(t.Template.ID)
	return filepath.Join(root, playbook)
}

func (t *LocalExecutor) resolveInventoryFile() (string, error) {
	switch t.Inventory.Type {
	case db.InventoryFile:
		root := t.Repository.GetFullPath(t.Template.ID)
		if t.Inventory.RepositoryID != nil {
			root = t.tmpInventoryFullPath()
		}
		return filepath.Join(root, t.Inventory.GetFilename()), nil
	case db.InventoryStatic, db.InventoryStaticYaml:
		return t.tmpInventoryFullPath(), nil
	default:
		return "", fmt.Errorf("invalid inventory type")
	}
}

// getAgentArgs returns the extra CLI arguments of an agent run: the
// template's, then the task's when the template allows them.
func (t *LocalExecutor) getAgentArgs() ([]string, error) {
	templateArgs, taskArgs, err := t.getCLIArgs()
	if err != nil {
		return nil, err
	}
	return append(templateArgs, taskArgs...), nil
}

func (t *LocalExecutor) getCLIArgs() (templateArgs []string, taskArgs []string, err error) {

	if t.Template.Arguments != nil {
		err = json.Unmarshal([]byte(*t.Template.Arguments), &templateArgs)
		if err != nil {
			err = fmt.Errorf("invalid format of the template extra arguments, must be valid JSON")
			return
		}
	}

	if t.Template.AllowOverrideArgsInTask && t.Task.Arguments != nil {
		err = json.Unmarshal([]byte(*t.Task.Arguments), &taskArgs)
		if err != nil {
			err = fmt.Errorf("invalid format of the TaskRunner extra arguments, must be valid JSON")
			return
		}
	}

	return
}

// convertArgsJSONIfArray converts array format JSON to map format with "default" key and returns the parsed result
func convertArgsJSONIfArray(argsJSON string) (map[string][]string, error) {
	if argsJSON == "" {
		return nil, nil
	}

	// Try to parse as array first
	var arr []string
	if err := json.Unmarshal([]byte(argsJSON), &arr); err == nil {
		// It's an array, convert to map format
		mapArgs := map[string][]string{
			"default": arr,
		}
		return mapArgs, nil
	}

	// If not an array, verify it's a valid map format
	var mapArgs map[string][]string
	if err := json.Unmarshal([]byte(argsJSON), &mapArgs); err != nil {
		return nil, fmt.Errorf("invalid format of arguments, must be valid JSON array or map: %v", err)
	}

	return mapArgs, nil
}

// getCLIArgsMap returns args that support both array and map formats
// Array format is automatically converted to map with "default" key for backward compatibility
// Returns: templateArgsMap (map), taskArgsMap (map), err
func (t *LocalExecutor) getCLIArgsMap() (templateArgsMap map[string][]string, taskArgsMap map[string][]string, err error) {

	// Convert template arguments if needed
	if t.Template.Arguments != nil {
		templateArgsMap, err = convertArgsJSONIfArray(*t.Template.Arguments)
		if err != nil {
			return nil, nil, err
		}
	}

	// Convert task arguments if needed
	if t.Template.AllowOverrideArgsInTask && t.Task.Arguments != nil {
		taskArgsMap, err = convertArgsJSONIfArray(*t.Task.Arguments)
		if err != nil {
			return nil, nil, err
		}
	}

	return
}

func (t *LocalExecutor) getTemplateParams() (any, error) {
	var params any
	switch t.Template.App {
	case db.AppAnsible:
		params = &db.AnsibleTemplateParams{}
	case db.AppTerraform, db.AppTofu, db.AppTerragrunt:
		params = &db.TerraformTemplateParams{}
	case db.AppCodex, db.AppClaude:
		params = &db.AgentTemplateParams{}
	default:
		return nil, nil
	}

	err := t.Template.FillParams(params)
	return params, err
}

func (t *LocalExecutor) getParams() (params any, err error) {
	switch t.Template.App {
	case db.AppAnsible:
		params = &db.AnsibleTaskParams{}
	case db.AppTerraform, db.AppTofu, db.AppTerragrunt:
		params = &db.TerraformTaskParams{}
	case db.AppCodex, db.AppClaude:
		params = &db.AgentTaskParams{}
	default:
		params = &db.DefaultTaskParams{}
	}

	err = t.Task.ExtractParams(params)

	if err != nil {
		return
	}

	return
}

// Run executes the task: prepares the working environment, dispatches it to the underlying
// app (Ansible / Terraform / shell), and tears everything down. It is the entry point the
// job pool uses (satisfying the Job interface); the lifecycle methods Prepare/Cleanup are
// available for callers that want to drive the phases explicitly.
func (t *LocalExecutor) Run(username string, incomingVersion *string, alias string) error {
	t.mu.Lock()
	if t.stopCh != nil {
		t.mu.Unlock()
		return fmt.Errorf("local executor has already been run")
	}
	t.stopCh = make(chan struct{})
	terminationRequested := t.terminationRequested
	t.mu.Unlock()

	defer t.Cleanup()

	if terminationRequested {
		t.SetStatus(task_logger.TaskStoppedStatus)
		return nil
	}

	if err := t.Prepare(username, incomingVersion, alias); err != nil {
		return err
	}

	err := t.App.Run(db_lib.LocalAppRunningArgs{
		CliArgs:           t.preparedArgsMap,
		EnvironmentVars:   t.preparedEnv,
		Inputs:            t.preparedInputs,
		TaskParams:        t.preparedParams,
		TemplateParams:    t.preparedTplParams,
		AgentPromptValues: t.preparedPromptValues,
		StopCh:            t.stopCh,
	})
	// A failed playbook still reaches its stats, so they are read regardless.
	t.collectHosts()
	if err != nil {
		return err
	}

	return t.collectOutputs()
}

// Outputs returns the outputs document of the task, or nil when the task has
// none. It is available once Run has returned without an error; the caller
// stores it before it marks the task successful.
func (t *LocalExecutor) Outputs() *string {
	return t.outputs
}

// Hosts returns the host stats document of an Ansible task, or nil when the
// playbook did not reach its stats.
func (t *LocalExecutor) Hosts() *string {
	return t.hosts
}

// beginHosts creates the host stats file of an Ansible task and returns the
// environment variables that load the callback plugin writing it. A failure
// only loses the stats: the task runs without them.
func (t *LocalExecutor) beginHosts(env []string) []string {
	if t.Template.App != db.AppAnsible {
		return nil
	}

	capture, err := beginHostsCapture(util.Config.GetProjectTmpDir(t.Template.ProjectID), t.Task.ID)
	if err != nil {
		t.Log("Host stats will not be captured: " + err.Error())
		return nil
	}

	dir, err := capture.CallbackDir()
	if err != nil {
		capture.Close()
		t.Log("Host stats will not be captured: " + err.Error())
		return nil
	}

	t.hostsCapture = capture

	return append(capture.Env(), ansibleCallbackPluginsEnv+"="+t.ansibleCallbackPlugins(env, dir))
}

// collectHosts reads the host stats after the app has finished. A broken
// document never fails the task: nothing downstream depends on it.
func (t *LocalExecutor) collectHosts() {
	if t.hostsCapture == nil || t.IsKilled() {
		return
	}

	document, err := t.hostsCapture.Read()
	if err != nil {
		t.Log("Host stats were not captured: " + err.Error())
		return
	}

	t.hosts = document
}

// beginOutputs creates the outputs file of a workflow task and returns the
// environment variables that tell the task process about it. Tasks outside a
// workflow run have no outputs.
func (t *LocalExecutor) beginOutputs(env []string) (res []string, err error) {
	if t.OutputsCollector == nil || t.Task.WorkflowRunID == nil {
		return
	}

	t.outputsCapture, err = t.OutputsCollector.Begin(util.Config.GetProjectTmpDir(t.Template.ProjectID), t.Task.ID)
	if err != nil {
		return
	}

	res = t.outputsCapture.Env()

	if t.Template.App == db.AppAnsible {
		var dir string
		dir, err = t.outputsCapture.AnsibleCallbackDir()
		if err != nil {
			return
		}
		res = append(res, ansibleCallbackPluginsEnv+"="+t.ansibleCallbackPlugins(env, dir))
	}

	return
}

const ansibleCallbackPluginsEnv = "ANSIBLE_CALLBACK_PLUGINS"

// ansibleCallbackPlugins returns the ANSIBLE_CALLBACK_PLUGINS value that adds
// dir to the callback plugin path. The variable replaces Ansible's whole path
// and beats ansible.cfg, so the value keeps what the task would have had
// without it: the value set for the task, callback_plugins of its ansible.cfg,
// or else Ansible's default path.
func (t *LocalExecutor) ansibleCallbackPlugins(env []string, dir string) string {
	current := ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, ansibleCallbackPluginsEnv+"="); ok {
			current = v
		}
	}
	if current == "" {
		current = db_lib.BaseEnvironmentVar(ansibleCallbackPluginsEnv)
	}
	if current == "" {
		current = t.ansibleConfigCallbackPlugins(env)
	}
	if current == "" {
		// ANSIBLE_HOME as the process gets it: the base value, the one of makeCmd, then the task's own
		ansibleHome := "~/.ansible"
		if v := db_lib.BaseEnvironmentVar("ANSIBLE_HOME"); v != "" {
			ansibleHome = v
		}
		if util.Config.HomeDirMode == util.HomeDirModeTemplateDir {
			ansibleHome = filepath.Join(t.Repository.GetHomePath(t.Template.ID), ".ansible")
		}
		for _, e := range env {
			if v, ok := strings.CutPrefix(e, "ANSIBLE_HOME="); ok && v != "" {
				ansibleHome = v
			}
		}
		current = filepath.Join(ansibleHome, "plugins", "callback") +
			string(os.PathListSeparator) + "/usr/share/ansible/plugins/callback"
	}

	return current + string(os.PathListSeparator) + dir
}

// ansibleConfigCallbackPlugins returns the callback plugin path Ansible itself
// reports for the task. It returns "" when Ansible can not be asked, as with
// a version whose ansible-config has no JSON output.
func (t *LocalExecutor) ansibleConfigCallbackPlugins(env []string) string {
	app, ok := t.App.(*db_lib.AnsibleApp)
	if !ok || app.Playbook == nil {
		return ""
	}

	paths, err := app.Playbook.CallbackPluginPaths(env)
	if err != nil {
		log.WithError(err).WithField("task_id", t.Task.ID).Debug("ansible-config did not report the callback plugin path")
		return ""
	}

	return strings.Join(paths, string(os.PathListSeparator))
}

func (t *LocalExecutor) collectOutputs() error {
	if t.outputsCapture == nil || t.IsKilled() {
		return nil
	}

	t.mu.Lock()
	status := t.status
	t.mu.Unlock()
	if status != task_logger.TaskRunningStatus {
		return nil
	}

	var terraformOutputs []byte
	if tfApp, ok := t.App.(*db_lib.TerraformApp); ok {
		var err error
		terraformOutputs, err = tfApp.Outputs(t.preparedEnv)
		if err != nil {
			t.Log("Terraform outputs were not captured: " + err.Error())
		}
	}

	document, notes, err := t.outputsCapture.Collect(terraformOutputs)
	if err != nil {
		t.Log("Invalid task outputs: " + err.Error())
		return fmt.Errorf("task outputs: %w", err)
	}

	for _, note := range notes {
		t.Log(note)
	}

	t.outputs = document

	return nil
}

// Prepare resolves everything the executor needs to start the underlying app: environment
// variables, task / template parameters, repository checkout, inventory file, access key
// and vault password installation, and the final CLI args / extra env. The result is
// stashed on the receiver so a subsequent Run() (or, in the future, a non-local executor)
// can consume it without recomputing.
//
// Prepare is idempotent: a second call is a no-op once the first one has succeeded. It
// also performs the SetStatus(running) transition the legacy Run() did inline, since
// callers driving the lifecycle manually still expect that signal to fire here.
func (t *LocalExecutor) Prepare(username string, incomingVersion *string, alias string) (err error) {
	if t.prepared {
		return nil
	}

	t.SetStatus(task_logger.TaskRunningStatus) // It is required for local mode. Don't delete

	// The credential mappings of the project apply to every git operation of the
	// task, so they are installed before the first clone.
	if err = t.installHostConfigs(); err != nil {
		return
	}

	// Defense in depth: reject playbook paths pointing outside the repository
	// even if they were stored before validation was added.
	if err = db.ValidatePlaybookPath(t.Template.Playbook, "template"); err != nil {
		t.Log(err.Error())
		return
	}
	if err = db.ValidatePlaybookPath(t.Task.Playbook, "task"); err != nil {
		t.Log(err.Error())
		return
	}

	environmentVariables, err := t.getEnvironmentENV()
	if err != nil {
		return
	}

	surveyEnvVars, err := t.getSurveyEnvVars()
	if err != nil {
		return
	}
	environmentVariables = append(environmentVariables, surveyEnvVars...)

	tplParams, err := t.getTemplateParams()
	if err != nil {
		return
	}

	params, err := t.getParams()
	if err != nil {
		return
	}

	if t.Template.App.IsTerraform() && alias != "" {
		environmentVariables = append(environmentVariables, "TF_HTTP_ADDRESS="+util.GetPublicAliasURL("terraform", alias))
	}

	// For Terraform apps, get args first so we can pass init args to prepareRun
	var argsMap map[string][]string
	var inputs map[string]string

	if t.Template.App.IsTerraform() {
		argsMap, err = t.getTerraformArgs(username, incomingVersion)
		if err != nil {
			return
		}
		// Use Terraform-specific prepareRun with init args
		if tfApp, ok := t.App.(*db_lib.TerraformApp); ok {
			initArgs := []string(nil)
			if argsMap != nil {
				if stageArgs, ok := argsMap["init"]; ok {
					initArgs = stageArgs
				}
			}

			err = t.prepareRunTerraform(tfApp, db_lib.LocalAppInstallingArgs{
				EnvironmentVars: environmentVariables,
				TplParams:       tplParams,
				Params:          params,
				Installer:       t.KeyInstaller,
			}, initArgs)
			if err != nil {
				return err
			}
		} else {
			err = t.prepareRun(db_lib.LocalAppInstallingArgs{
				EnvironmentVars: environmentVariables,
				TplParams:       tplParams,
				Params:          params,
				Installer:       t.KeyInstaller,
			})
			if err != nil {
				return err
			}
		}
	} else {
		err = t.prepareRun(db_lib.LocalAppInstallingArgs{
			EnvironmentVars: environmentVariables,
			TplParams:       tplParams,
			Params:          params,
			Installer:       t.KeyInstaller,
		})
		if err != nil {
			return err
		}
	}

	// Get args for non-Terraform apps
	var args []string
	switch t.Template.App {
	case db.AppAnsible:
		args, inputs, err = t.getPlaybookArgs(username, incomingVersion)
		if err != nil {
			return
		}
		// Convert to map format with "default" key
		argsMap = map[string][]string{"default": args}
	case db.AppTerraform, db.AppTofu, db.AppTerragrunt:
		// Already got args earlier for Terraform
	case db.AppCodex, db.AppClaude:
		// Only the template and task arguments: unlike a script, an agent gets
		// no secrets or extra vars on its command line, where ps shows them.
		args, err = t.getAgentArgs()
		if err != nil {
			t.Log(err.Error())
			return
		}
		t.preparedPromptValues, err = db_lib.NewAgentPromptValues(t.Environment, t.Secret, t.Template.SurveyVars)
		if err != nil {
			t.Log("Failed to read the variables of the prompt: " + err.Error())
			return
		}
		argsMap = map[string][]string{"default": args}
	default:
		args, err = t.getShellArgs(username, incomingVersion)
		if err != nil {
			return
		}
		// Convert to map format with "default" key
		argsMap = map[string][]string{"default": args}
	}

	// Get extra environment vars for non-Terraform apps
	switch t.Template.App {
	case db.AppAnsible:
		// Semaphore vars / task details were already passed
		// as 'extra vars' in JSON format
		break
	case db.AppTerraform, db.AppTofu, db.AppTerragrunt:
		break
	default:
		environmentVariables = append(environmentVariables, t.getShellEnvironmentExtraENV(username, incomingVersion)...)
	}

	if sshEnv := t.getSSHAgentEnv(); sshEnv != "" {
		environmentVariables = append(environmentVariables, sshEnv)
	}

	environmentVariables = append(environmentVariables, t.hostConfigEnv()...)

	outputsEnv, err := t.beginOutputs(environmentVariables)
	if err != nil {
		t.Log("Failed to prepare task outputs: " + err.Error())
		return
	}
	environmentVariables = append(environmentVariables, outputsEnv...)

	environmentVariables = append(environmentVariables, t.beginHosts(environmentVariables)...)

	environmentVariables = append(environmentVariables, taskIdentityEnv(t.Task)...)

	if t.Template.Type != db.TemplateTask {

		environmentVariables = append(environmentVariables, fmt.Sprintf("SEMAPHORE_TASK_TYPE=%s", t.Template.Type))

		if incomingVersion != nil {
			environmentVariables = append(
				environmentVariables,
				fmt.Sprintf("SEMAPHORE_TASK_INCOMING_VERSION=%s", *incomingVersion))
		}

		if t.Template.Type == db.TemplateBuild && t.Task.Version != nil {
			environmentVariables = append(
				environmentVariables,
				fmt.Sprintf("SEMAPHORE_TASK_TARGET_VERSION=%s", *t.Task.Version))
		}
	}

	t.preparedEnv = environmentVariables
	t.preparedArgsMap = argsMap
	t.preparedInputs = inputs
	t.preparedParams = params
	t.preparedTplParams = tplParams
	t.prepared = true

	return nil
}

// Cleanup releases every resource Prepare allocated: installed access keys, written
// inventory files, app-level working dirs. Safe to invoke on a partially-prepared
// executor — the underlying destroyers tolerate missing state.
func (t *LocalExecutor) Cleanup() {
	t.destroyKeys()
	t.destroyInventoryFile()
	t.destroyExtraVarsFiles()
	if t.limitFile != "" {
		_ = os.Remove(t.limitFile)
	}
	if t.outputsCapture != nil {
		t.outputsCapture.Close()
	}
	if t.hostsCapture != nil {
		t.hostsCapture.Close()
	}
	if t.App != nil {
		t.App.Clear()
	}
	t.destroyRunDir()
}

// resolveGitBranch computes the effective git branch for a run, applying the
// template-level and task-level overrides on top of the repository's configured
// branch. The task-supplied branch is honored only when the template explicitly
// permits it via AllowOverrideBranchInTask; otherwise it is ignored. This gate is
// what prevents a user who may only run tasks (Task Runner) from redirecting a
// branch-pinned template to an arbitrary branch of the repository.
func resolveGitBranch(repoBranch string, template db.Template, task db.Task) string {
	branch := repoBranch

	// Override git branch from template if set.
	if template.GitBranch != nil && *template.GitBranch != "" {
		branch = *template.GitBranch
	}

	// Override git branch from task only if the template allows it.
	if template.AllowOverrideBranchInTask && task.GitBranch != nil && *task.GitBranch != "" {
		branch = *task.GitBranch
	}

	return branch
}

// withEffectiveBranch settles the branch before the App is built, so the App
// and Git operations use the same branch-specific checkout directory.
//
// A monorepo is one checkout shared by every template on the repository's own
// branch, so the template's branch and the task's branch are ignored there even
// if a template still carries them from before the repository became a monorepo.
//
// A task of a repository whose checkout is shared by running tasks gets its
// own directory, set here so the App runs in it from the start.
func withEffectiveBranch(repository db.Repository, template db.Template, task db.Task) db.Repository {
	if repository.UsesTaskRunDir() {
		repository.RunDir = repository.GetTaskRunPath(task.ID)
	}

	if repository.Monorepo {
		return repository
	}

	repository.GitBranch = resolveGitBranch(repository.GitBranch, template, task)
	return repository
}

func (t *LocalExecutor) prepareRun(installingArgs db_lib.LocalAppInstallingArgs) error {

	t.Log("Preparing: " + strconv.Itoa(t.Task.ID))

	if err := checkTmpDir(util.Config.GetProjectTmpDir(t.Template.ProjectID)); err != nil {
		t.Log("Creating tmp dir failed: " + err.Error())
		return err
	}

	if util.Config.HomeDirMode != util.HomeDirModeProjectHome {
		if err := checkTmpDir(t.Repository.GetHomePath(t.Template.ID)); err != nil {
			t.Log("Creating task home dir failed: " + err.Error())
			return err
		}
	}

	if t.Repository.GetType() == db.RepositoryLocal {
		localPath := t.Repository.GetLocalPath()
		if _, err := os.Stat(localPath); err != nil {
			t.Log("Failed in finding static repository: " + err.Error())
			return err
		}
	} else {
		if err := t.updateAndCheckoutRepository(); err != nil {
			return err
		}
	}

	if err := t.installInventory(); err != nil {
		t.Log("Failed to install inventory: " + err.Error())
		return err
	}

	if sshEnv := t.getSSHAgentEnv(); sshEnv != "" {
		installingArgs.EnvironmentVars = append(installingArgs.EnvironmentVars, sshEnv)
	}

	installingArgs.EnvironmentVars = append(installingArgs.EnvironmentVars, t.hostConfigEnv()...)

	if err := t.App.InstallRequirements(installingArgs); err != nil {
		t.Log("Failed to install requirements: " + err.Error())
		return err
	}

	if err := t.installVaultKeyFiles(); err != nil {
		t.Log("Failed to install vault password files: " + err.Error())
		return err
	}

	return nil
}

func (t *LocalExecutor) prepareRunTerraform(tfApp *db_lib.TerraformApp, installingArgs db_lib.LocalAppInstallingArgs, initArgs []string) error {

	t.Log("Preparing: " + strconv.Itoa(t.Task.ID))

	if err := checkTmpDir(util.Config.GetProjectTmpDir(t.Template.ProjectID)); err != nil {
		t.Log("Creating tmp dir failed: " + err.Error())
		return err
	}

	if util.Config.HomeDirMode != util.HomeDirModeProjectHome {
		if err := checkTmpDir(t.Repository.GetHomePath(t.Template.ID)); err != nil {
			t.Log("Creating task home dir failed: " + err.Error())
			return err
		}
	}

	if t.Repository.GetType() == db.RepositoryLocal {
		localPath := t.Repository.GetLocalPath()
		if _, err := os.Stat(localPath); err != nil {
			t.Log("Failed in finding static repository: " + err.Error())
			return err
		}
	} else {
		if err := t.updateAndCheckoutRepository(); err != nil {
			return err
		}
	}

	if err := t.installInventory(); err != nil {
		t.Log("Failed to install inventory: " + err.Error())
		return err
	}

	if sshEnv := t.getSSHAgentEnv(); sshEnv != "" {
		installingArgs.EnvironmentVars = append(installingArgs.EnvironmentVars, sshEnv)
	}

	installingArgs.EnvironmentVars = append(installingArgs.EnvironmentVars, t.hostConfigEnv()...)

	// Call Terraform-specific install with init args
	if err := tfApp.InstallRequirementsWithInitArgs(installingArgs, initArgs); err != nil {
		t.Log("Failed to install requirements: " + err.Error())
		return err
	}

	if err := t.installVaultKeyFiles(); err != nil {
		t.Log("Failed to install vault password files: " + err.Error())
		return err
	}

	return nil
}

// updateAndCheckoutRepository runs the pull/clone + checkout sequence as one
// critical section per repository directory, so parallel tasks using the same
// branch checkout cannot run concurrent git operations.
//
// ponytail: the lock covers git operations only; parallel tasks pinned to
// different commits still share the working tree afterwards — per-task
// worktrees if that ever matters.
func (t *LocalExecutor) updateAndCheckoutRepository() error {
	unlock := t.RepoLock.Lock(t.Repository.GetCheckoutPath(t.Template.ID))
	defer unlock()

	if err := t.updateRepository(); err != nil {
		t.Log("Failed updating repository: " + err.Error())
		return err
	}

	if err := t.checkoutRepository(); err != nil {
		t.Log("Failed to checkout repository to required commit: " + err.Error())
		return err
	}

	// Still under the lock: the next task's update must not change the
	// checkout while it is being copied.
	if err := t.copyRepositoryToRunDir(); err != nil {
		t.Log("Failed to copy repository for this task: " + err.Error())
		return err
	}

	return nil
}

// copyRepositoryToRunDir gives the task its own copy of a checkout shared by
// running tasks (see Repository.UsesTaskRunDir). Cleanup removes it.
func (t *LocalExecutor) copyRepositoryToRunDir() error {
	if t.Repository.RunDir == "" {
		return nil
	}

	repo := db_lib.GitRepository{
		Logger:      t.Logger,
		TemplateID:  t.Template.ID,
		Repository:  t.Repository,
		HostConfigs: t.hostConfigInstallation,
	}

	return db_lib.ExportSvnWorkingCopy(repo, t.KeyInstaller, t.Repository.RunDir)
}

// destroyRunDir removes the task's own copy of the checkout, if it had one.
func (t *LocalExecutor) destroyRunDir() {
	if t.Repository.RunDir == "" {
		return
	}

	if err := os.RemoveAll(t.Repository.RunDir); err != nil {
		t.Log("Failed to remove the task's copy of the repository: " + err.Error())
	}
}

func (t *LocalExecutor) updateRepository() error {
	repo := db_lib.GitRepository{
		Logger:      t.Logger,
		TemplateID:  t.Template.ID,
		Repository:  t.Repository,
		Client:      db_lib.CreateDefaultGitClient(t.KeyInstaller),
		HostConfigs: t.hostConfigInstallation,
	}

	return repo.CloneOrPull()
}

func (t *LocalExecutor) checkoutRepository() error {

	repo := db_lib.GitRepository{
		Logger:      t.Logger,
		TemplateID:  t.Template.ID,
		Repository:  t.Repository,
		Client:      db_lib.CreateDefaultGitClient(t.KeyInstaller),
		HostConfigs: t.hostConfigInstallation,
	}

	err := repo.ValidateRepo()

	if err != nil {
		return err
	}

	// Checkout the commit the task asks for. A monorepo stays on the head of
	// its branch: the checkout is shared, and a task-supplied commit is ignored
	// the same way as a task-supplied branch.
	if t.Task.CommitHash != nil && !t.Repository.Monorepo {
		return repo.Checkout(*t.Task.CommitHash)
	}

	// store commit to TaskRunner table

	commitHash, err := repo.GetLastCommitHash()

	if err != nil {
		return err
	}

	commitMessage, err := repo.GetLastCommitMessage()

	if err != nil {
		t.Log(err.Error())
	}

	t.SetCommit(commitHash, commitMessage)

	return nil
}

func (t *LocalExecutor) installVaultKeyFiles() (err error) {
	t.vaultFileInstallations = make(map[string]ssh.AccessKeyInstallation)

	if len(t.Template.Vaults) == 0 {
		return nil
	}

	for _, vault := range t.Template.Vaults {
		var name string
		if vault.Name != nil {
			name = *vault.Name
		} else {
			name = "default"
		}

		var install ssh.AccessKeyInstallation
		if vault.Type == db.TemplateVaultPassword {
			// The API and a backup restore accept a password vault without a key.
			if vault.Vault == nil {
				err = fmt.Errorf("vault %q has no password key", name)
				return
			}
			install, err = t.KeyInstaller.Install(*vault.Vault, db.AccessKeyRoleAnsiblePasswordVault, t.Logger)
			if err != nil {
				return
			}
		}
		if vault.Type == db.TemplateVaultScript && vault.Script != nil {
			install.Script = *vault.Script
		}

		t.vaultFileInstallations[name] = install
	}

	return
}

func (t *LocalExecutor) getSSHAgentEnv() string {
	if t.Inventory.SSHKey.Type == db.AccessKeySSH && t.Inventory.SSHKeyID != nil && t.sshKeyInstallation.SSHAgent != nil {
		return fmt.Sprintf("SSH_AUTH_SOCK=%s", t.sshKeyInstallation.SSHAgent.SocketFile)
	}
	return ""
}

// hostConfigEnv returns the environment the credential mappings of the project
// need. Every command of a task can start git of its own — galaxy downloads a
// role, terraform fetches a module, a playbook clones a repository with the git
// module — and each has to reach a mapped host with the mapped credential.
//
// It carries the same kind of secret the environment of a task already does,
// which is what makes a mapping usable from a playbook at all.
func (t *LocalExecutor) hostConfigEnv() []string {
	if t.hostConfigInstallation == nil {
		return nil
	}

	// No key of its own: the mapped credentials are bound per host inside the
	// generated configuration.
	var noKey ssh.AccessKeyInstallation

	return noKey.GetGitEnvWithHostConfigs(t.hostConfigInstallation)
}

// inventorySSHCommonArgs returns the ssh options ansible must use to reach the
// hosts of the inventory, so a host mapping selects the credential for them the
// same way it does for git.
func (t *LocalExecutor) inventorySSHCommonArgs() string {
	configPath := t.hostConfigInstallation.SSHConfigPath()
	if configPath == "" {
		return ""
	}

	return fmt.Sprintf("-F %s", configPath)
}

// installHostConfigs generates the ssh config and git rewrites the credential
// mappings of the project describe. A project without mappings installs nothing
// and keeps its current behaviour.
func (t *LocalExecutor) installHostConfigs() (err error) {
	t.hostConfigInstallation, err = ssh.InstallHostConfigs(
		t.Template.ProjectID, t.HostConfigs, t.Logger)

	return
}
