package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/pkg/git"
	"github.com/semaphoreui/semaphore/pkg/tz"

	"github.com/go-gorp/gorp/v3"

	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
)

type DefaultTaskParams struct {
}

type TerraformTaskParams struct {
	Plan        bool `json:"plan"`
	Destroy     bool `json:"destroy"`
	AutoApprove bool `json:"auto_approve"`
	Upgrade     bool `json:"upgrade"`
	Reconfigure bool `json:"reconfigure"`
}

// AgentTaskParams are the params of an AI agent task.
type AgentTaskParams struct {
	// Prompt replaces the template prompt when the template allows it.
	Prompt string `json:"prompt,omitempty"`
}

type AnsibleTaskParams struct {
	Debug             bool     `json:"debug"`
	DebugLevel        int      `json:"debug_level"`
	DryRun            bool     `json:"dry_run"`
	Diff              bool     `json:"diff"`
	Limit             []string `json:"limit"`
	Tags              []string `json:"tags"`
	SkipTags          []string `json:"skip_tags"`
	SkipGalaxyInstall bool     `json:"skip_galaxy_install"`
	// RetryFailedTaskID names an earlier task of the template, the task runs only on the hosts that failed in it.
	RetryFailedTaskID int `json:"retry_failed_task_id,omitempty"`
}

// TaskParamGitBranch is the reserved task parameter an integration may fill
// to set the git branch of the task it starts. It is moved onto Task.GitBranch
// and never reaches the app-specific params.
const TaskParamGitBranch = "git_branch"

// Task is a model of a task which will be executed by the runner
type Task struct {
	ID         int `db:"id" json:"id"`
	TemplateID int `db:"template_id" json:"template_id"`
	ProjectID  int `db:"project_id" json:"project_id"`

	// TemplateName allows a task to reference its template by name instead of
	// by id when it is created through the API. It is resolved to TemplateID by
	// the API and never stored.
	TemplateName string `db:"-" json:"template_name,omitempty"`

	Status task_logger.TaskStatus `db:"status" json:"status"`

	// override variables
	Playbook    string  `db:"playbook" json:"playbook"`
	Environment string  `db:"environment" json:"environment,omitempty"`
	Secret      string  `db:"-" json:"secret,omitempty"`
	Arguments   *string `db:"arguments" json:"arguments,omitempty"`
	GitBranch   *string `db:"git_branch" json:"git_branch,omitempty"`

	UserID        *int `db:"user_id" json:"user_id,omitempty"`
	IntegrationID *int `db:"integration_id" json:"integration_id,omitempty"`
	ScheduleID    *int `db:"schedule_id" json:"schedule_id,omitempty"`
	// RunnerID is set while a task is assigned to a remote runner (cleared when the task finishes).
	// Used so runner progress API can authorize updates on any HA node.
	RunnerID *int `db:"runner_id" json:"-"`

	Created time.Time  `db:"created" json:"created"`
	Start   *time.Time `db:"start" json:"start,omitempty"`
	End     *time.Time `db:"end" json:"end,omitempty"`

	Message string `db:"message" json:"message,omitempty"`

	// CommitHash is a git commit hash of playbook repository which
	// was active when task was created.
	CommitHash *string `db:"commit_hash" json:"commit_hash,omitempty"`
	// CommitMessage contains message retrieved from git repository after checkout to CommitHash.
	// It is readonly by API.
	CommitMessage  string `db:"commit_message" json:"commit_message,omitempty"`
	BuildTaskID    *int   `db:"build_task_id" json:"build_task_id,omitempty"`
	WorkflowRunID  *int   `db:"workflow_run_id" json:"workflow_run_id,omitempty"`
	WorkflowNodeID *int   `db:"workflow_node_id" json:"workflow_node_id,omitempty"`
	// WorkflowTemplateID is the workflow the run of WorkflowRunID belongs to.
	// It is not stored with the task: the server resolves it from the run before
	// the task starts so that executors (local or on a remote runner) can expose
	// the workflow in the task environment without a database.
	WorkflowTemplateID *int `db:"-" json:"workflow_template_id,omitempty"`
	// WorkflowVersion is the version of the workflow run of WorkflowRunID.
	// Like WorkflowTemplateID it is not stored with the task but resolved from
	// the run before the task starts, so executors can expose it as
	// SEMAPHORE_WORKFLOW_VERSION.
	WorkflowVersion *string `db:"-" json:"workflow_version,omitempty"`
	// Version is a build version.
	// This field available only for Build tasks.
	Version *string `db:"version" json:"version,omitempty"`

	InventoryID *int `db:"inventory_id" json:"inventory_id,omitempty"`
	// EffectiveInventoryID is the inventory the run was handed to execution with.
	EffectiveInventoryID *int `db:"effective_inventory_id" json:"-"`

	Params MapStringAnyField `db:"params" json:"params,omitempty"`

	// The execution environment as it was when the task was created. Set by the server only, all
	// of them empty for a task that runs in none.
	ExecutionEnvironmentID         *int        `db:"execution_environment_id" json:"execution_environment_id,omitempty"`
	ExecutionEnvironmentName       *string     `db:"execution_environment_name" json:"execution_environment_name,omitempty"`
	ExecutionEnvironmentImage      *string     `db:"execution_environment_image" json:"execution_environment_image,omitempty"`
	ExecutionEnvironmentPullPolicy *PullPolicy `db:"execution_environment_pull_policy" json:"execution_environment_pull_policy,omitempty"`

	Artifacts *string `db:"artifacts" json:"artifacts,omitempty"`

	// Limit is deprecated, use Params.Limit instead
	Limit string `db:"-" json:"limit"`
}

// InExecutionEnvironment reports whether the task runs in a container of its execution environment
// and never on the host of a runner or of the server.
func (task *Task) InExecutionEnvironment() bool {
	return task.ExecutionEnvironmentID != nil || task.ExecutionEnvironmentImage != nil
}

// SetExecutionEnvironment records the environment the task runs in, nil for none.
func (task *Task) SetExecutionEnvironment(env *ExecutionEnvironment) {
	task.ExecutionEnvironmentID = nil
	task.ExecutionEnvironmentName = nil
	task.ExecutionEnvironmentImage = nil
	task.ExecutionEnvironmentPullPolicy = nil

	if env == nil {
		return
	}

	id, name, image := env.ID, env.Name, env.Image
	task.ExecutionEnvironmentID = &id
	task.ExecutionEnvironmentName = &name
	task.ExecutionEnvironmentImage = &image
	if env.PullPolicy != nil {
		policy := *env.PullPolicy
		task.ExecutionEnvironmentPullPolicy = &policy
	}
}

func (task *Task) ExtractParams(target any) (err error) {
	content, err := json.Marshal(task.Params)
	if err != nil {
		return
	}
	err = json.Unmarshal(content, target)
	return
}

// PreInsert is a hook which is called before inserting task into database.
// Called directly in BoltDB implementation.
func (task *Task) PreInsert(gorp.SqlExecutor) error {
	task.Created = tz.In(task.Created)

	if _, ok := task.Params["limit"]; !ok {
		if task.Params == nil {
			task.Params = make(MapStringAnyField)
		}

		if task.Limit != "" {
			limits := strings.Split(task.Limit, ",")

			for i := range limits {
				limits[i] = strings.TrimSpace(limits[i])
			}

			task.Params["limit"] = limits
		}
	}

	return nil
}

func (task *Task) PreUpdate(gorp.SqlExecutor) error {
	if task.Start != nil {
		start := tz.In(*task.Start)
		task.Start = &start
	}

	if task.End != nil {
		end := tz.In(*task.End)
		task.End = &end
	}
	return nil
}

func (task *Task) GetIncomingVersion(d Store) *string {
	if task.BuildTaskID == nil {
		return nil
	}

	buildTask, err := d.GetTask(task.ProjectID, *task.BuildTaskID)

	if err != nil {
		return nil
	}

	tpl, err := d.GetTemplate(task.ProjectID, buildTask.TemplateID)
	if err != nil {
		return nil
	}

	if tpl.Type == TemplateBuild {
		return buildTask.Version
	}

	return buildTask.GetIncomingVersion(d)
}

func (task *Task) GetUrl() *string {
	if util.Config.WebHost != "" {
		taskUrl := fmt.Sprintf("%s/project/%d/history?t=%d", util.Config.WebHost, task.ProjectID, task.ID)
		return &taskUrl
	}

	return nil
}

// GetWorkflowUrl returns the URL of the workflow run page the task belongs to,
// or nil when the task is not part of a workflow run or the web host is unknown.
func (task *Task) GetWorkflowUrl() *string {
	if util.Config.WebHost == "" || task.WorkflowRunID == nil || task.WorkflowTemplateID == nil {
		return nil
	}

	workflowUrl := fmt.Sprintf("%s/project/%d/workflows/%d/runs/%d",
		util.Config.WebHost, task.ProjectID, *task.WorkflowTemplateID, *task.WorkflowRunID)

	return &workflowUrl
}

func (task *Task) ValidateNewTask(template Template) error {
	if task.GitBranch != nil {
		if err := git.ValidateGitBranch(*task.GitBranch, "task"); err != nil {
			return err
		}
	}

	if task.CommitHash != nil {
		if err := git.ValidateCommitHash(*task.CommitHash, "task"); err != nil {
			return err
		}
	}

	if err := ValidatePlaybookPath(task.Playbook, "task"); err != nil {
		return err
	}

	if template.App.IsAgent() {
		var params AgentTaskParams
		if err := task.ExtractParams(&params); err != nil {
			return err
		}
		_, err := template.AgentPrompt(params)
		return err
	}

	var params any
	switch template.App {
	case AppAnsible:
		params = &AnsibleTaskParams{}
	case AppTerraform, AppTofu, AppTerragrunt:
		params = &TerraformTaskParams{}
	default:
		params = &DefaultTaskParams{}
	}

	return task.ExtractParams(params)
}

func (task *TaskWithTpl) Fill(d Store) error {
	if task.BuildTaskID != nil {
		build, err := d.GetTask(task.ProjectID, *task.BuildTaskID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		task.BuildTask = &build
	}
	return nil
}

// TaskWithTpl is the task data with additional fields
type TaskWithTpl struct {
	Task
	TemplatePlaybook string       `db:"tpl_playbook" json:"tpl_playbook"`
	TemplateAlias    string       `db:"tpl_alias" json:"tpl_alias"`
	TemplateType     TemplateType `db:"tpl_type" json:"tpl_type,omitempty"`
	TemplateApp      TemplateApp  `db:"tpl_app" json:"tpl_app,omitempty"`
	UserName         *string      `db:"user_name" json:"user_name,omitempty"`
	// UsedRunnerID exposes Task.RunnerID through the API. Task.RunnerID itself
	// stays unexported (json:"-"); we re-select it under a distinct column so the
	// embedded struct's mapping is not duplicated.
	UsedRunnerID   *int    `db:"used_runner_id" json:"used_runner_id,omitempty"`
	UsedRunnerName *string `db:"used_runner_name" json:"used_runner_name,omitempty"`
	BuildTask      *Task   `db:"-" json:"build_task,omitempty"`
}

// TaskOutput is the ansible log output from the task
type TaskOutput struct {
	ID      int       `db:"id" json:"id"`
	TaskID  int       `db:"task_id" json:"task_id"`
	Time    time.Time `db:"time" json:"time"`
	Output  string    `db:"output" json:"output"`
	StageID *int      `db:"stage_id" json:"stage_id"`
}

type TaskStageType string

const (
	TaskStageInit          TaskStageType = "init"
	TaskStageTerraformPlan TaskStageType = "terraform_plan"
	TaskStageRunning       TaskStageType = "running"
	TaskStagePrintResult   TaskStageType = "print_result"
)

type TaskStage struct {
	ID     int           `db:"id" json:"id"`
	TaskID int           `db:"task_id" json:"task_id"`
	Start  *time.Time    `db:"start" json:"start"`
	End    *time.Time    `db:"end" json:"end"`
	Type   TaskStageType `db:"type" json:"type"`
}

type TaskStageWithResult struct {
	ID            int           `db:"id" json:"id"`
	TaskID        int           `db:"task_id" json:"task_id"`
	Start         *time.Time    `db:"start" json:"start"`
	End           *time.Time    `db:"end" json:"end"`
	StartOutputID *int          `db:"start_output_id" json:"start_output_id"`
	EndOutputID   *int          `db:"end_output_id" json:"end_output_id"`
	Type          TaskStageType `db:"type" json:"type"`
	JSON          string        `db:"json" json:"-"`
	Result        any           `db:"-" json:"result"`
}

type TaskStageResult struct {
	ID      int    `db:"id" json:"id"`
	TaskID  int    `db:"task_id" json:"task_id"`
	StageID int    `db:"stage_id" json:"stage_id"`
	JSON    string `db:"json" json:"json"`
}
