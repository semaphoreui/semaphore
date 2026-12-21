package db

import (
	"regexp"
	"time"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

type WorkflowEdgeCondition string

const (
	WorkflowEdgeOnSuccess WorkflowEdgeCondition = "on_success"
	WorkflowEdgeOnFailure WorkflowEdgeCondition = "on_failure"
	WorkflowEdgeAlways    WorkflowEdgeCondition = "always"
)

type WorkflowNodeKind string

const (
	WorkflowNodeTaskKind     WorkflowNodeKind = "task"
	WorkflowNodeApprovalKind WorkflowNodeKind = "approval"
	WorkflowNodeNoteKind     WorkflowNodeKind = "note"
	WorkflowNodeDelayKind    WorkflowNodeKind = "delay"
	// WorkflowNodeInventorySyncKind syncs every source of a managed inventory.
	WorkflowNodeInventorySyncKind WorkflowNodeKind = "inventory_sync"
)

// WorkflowEdgeInputMode says how the outputs of the edge's source node feed
// the survey variables of its destination task node.
type WorkflowEdgeInputMode string

const (
	// WorkflowEdgeInputByName delivers every output whose name equals the name
	// of a non-secret survey variable of the destination template. The default;
	// an empty mode means by_name.
	WorkflowEdgeInputByName WorkflowEdgeInputMode = "by_name"
	// WorkflowEdgeInputExplicit delivers only the pairs listed in InputMappings.
	WorkflowEdgeInputExplicit WorkflowEdgeInputMode = "explicit"
)

// WorkflowInputMapping feeds one survey variable of the destination template
// (Var) from one top-level output of the source node (Key).
type WorkflowInputMapping struct {
	Var string `json:"var" backup:"var"`
	Key string `json:"key" backup:"key"`
}

// WorkflowNodeSurveyInput feeds one survey variable of the node's template
// (Var) from one survey variable of the workflow (WorkflowVar), whose value
// the run collected at start. The delivery is explicit only: a variable
// without such a binding never receives a workflow value, whatever its name.
type WorkflowNodeSurveyInput struct {
	Var         string `json:"var" backup:"var"`
	WorkflowVar string `json:"workflow_var" backup:"workflow_var"`
}

// WorkflowRunParams is the body of POST .../workflows/{id}/runs: the answers
// to the workflow's survey as a JSON object, variable name → value. An empty
// body starts the run with the survey defaults only.
type WorkflowRunParams struct {
	Environment MapStringAnyField `json:"environment,omitempty"`

	// IntegrationID is set by the server when a webhook integration starts
	// the run: it is stamped on the root task (task.integration_id), so the
	// task page and the audit trail show which integration started the run.
	// Never read from a request body.
	IntegrationID *int `json:"-"`

	// ScheduleID is set by the server when a schedule starts the run: it is
	// stamped on the root task (task.schedule_id), so the task page and the
	// audit trail show which schedule started the run. Never read from a
	// request body.
	ScheduleID *int `json:"-"`
}

// workflowOutputNamePattern is the shape of an output name. The hyphen is
// allowed because Terraform output names may contain it.
var workflowOutputNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// IsValidWorkflowOutputName reports whether name may be the key of an output
// or of an input mapping.
func IsValidWorkflowOutputName(name string) bool {
	return workflowOutputNamePattern.MatchString(name)
}

type WorkflowConvergenceMode string

const (
	WorkflowConvergenceAll WorkflowConvergenceMode = "all"
	WorkflowConvergenceAny WorkflowConvergenceMode = "any"
)

type WorkflowTemplate struct {
	ID int `db:"id" json:"id" backup:"-"`

	ProjectID int    `db:"project_id" json:"project_id" backup:"-"`
	Name      string `db:"name" json:"name" backup:"name"`

	Description *string `db:"description" json:"description,omitempty" backup:"description"`

	StartVersion *string `db:"start_version" json:"start_version,omitempty" backup:"start_version"`

	Nodes []WorkflowNode `db:"-" bolt:"include" json:"nodes" backup:"-"`
	Edges []WorkflowEdge `db:"-" bolt:"include" json:"edges" backup:"edges"`

	// What the caller may do with this workflow, filled by the API, never stored.
	Permissions *ProjectUserPermission `db:"-" json:"permissions,omitempty" backup:"-"`

	// SurveyVars is the survey a run asks for before it starts, the same
	// shape as Template.SurveyVars. It belongs to the revision together with
	// the graph (the node bindings of a revision refer to its names), so it is
	// loaded with the nodes and edges and saved with every PUT.
	SurveyVars []SurveyVar `db:"-" json:"survey_vars" backup:"survey_vars"`

	// RevisionID and Revision describe the graph revision the Nodes/Edges were
	// loaded from: the latest one for a template read through
	// GetWorkflowTemplate, the run's own for a graph read for a run. Ignored on
	// write — every PUT creates a new revision.
	RevisionID int `db:"-" json:"revision_id,omitempty" backup:"-"`
	Revision   int `db:"-" json:"revision,omitempty" backup:"-"`

	// RevisionAuthorID is set by the API layer before Create/Update so the
	// revision records who saved it. Not part of the JSON contract.
	RevisionAuthorID *int `db:"-" json:"-" backup:"-"`

	LastRun *WorkflowRun `db:"-" json:"last_run,omitempty" backup:"-"`
}

// WorkflowRevision is one immutable snapshot of a workflow template's graph.
// Nodes and edges belong to a revision and are never rewritten: saving a
// template appends a revision, a run pins the revision it started from, so an
// edit can neither change a running run nor orphan the node ids of past runs.
// Revisions no run refers to are deleted when a newer one is saved.
type WorkflowRevision struct {
	ID int `db:"id" json:"id"`

	ProjectID          int `db:"project_id" json:"project_id"`
	WorkflowTemplateID int `db:"workflow_template_id" json:"workflow_template_id"`

	// Number is the 1-based ordinal of the revision within its template; the
	// highest number is the current graph.
	Number int `db:"number" json:"number"`

	Created         time.Time `db:"created" json:"created"`
	CreatedByUserID *int      `db:"created_by_user_id" json:"created_by_user_id,omitempty"`

	// SurveyVarsJSON used internally for read from database.
	// It is not used for store survey vars to database.
	// Do not use it in your code. Use SurveyVars instead.
	SurveyVarsJSON *string     `db:"survey_vars" json:"-"`
	SurveyVars     []SurveyVar `db:"-" json:"survey_vars,omitempty"`

	// HasRuns is filled by list queries: true when at least one run pins this
	// revision (such a revision survives later saves).
	HasRuns bool `db:"-" json:"has_runs"`
}

// WorkflowNodeNameMaxLength is the longest WorkflowNode.Name, in characters:
// the width of the project__workflow_node.name column.
const WorkflowNodeNameMaxLength = 255

type WorkflowNode struct {
	ID int `db:"id" json:"id" backup:"id"`

	WorkflowTemplateID int `db:"workflow_template_id" json:"workflow_template_id" backup:"-"`
	RevisionID         int `db:"revision_id" json:"-" backup:"-"`

	// Name is the title the node shows on the canvas. Empty means the title
	// is derived from the node: its template, its inventory or its kind.
	Name string `db:"name" json:"name,omitempty" backup:"name"`

	TemplateID      int                     `db:"template_id" json:"template_id,omitempty" backup:"-"`
	Kind            WorkflowNodeKind        `db:"kind" json:"kind,omitempty" backup:"kind"`
	ConvergenceMode WorkflowConvergenceMode `db:"convergence_mode" json:"convergence_mode,omitempty" backup:"convergence_mode"`
	ApprovalTimeout *int                    `db:"approval_timeout" json:"approval_timeout,omitempty" backup:"approval_timeout"`
	ApprovalMessage *string                 `db:"approval_message" json:"approval_message,omitempty" backup:"approval_message"`

	TaskParamsID *int        `db:"task_params_id" json:"-" backup:"-"`
	TaskParams   *TaskParams `db:"-" json:"task_params,omitempty" backup:"task_params"`

	Note         *string `db:"note" json:"note,omitempty" backup:"note"`
	DelaySeconds *int    `db:"delay_seconds" json:"delay_seconds,omitempty" backup:"delay_seconds"`
	// InventoryID is the managed inventory an inventory sync node syncs.
	InventoryID *int `db:"inventory_id" json:"inventory_id,omitempty" backup:"-"`

	// SurveyInputsJSON used internally for read from database.
	// It is not used for store survey inputs to database.
	// Do not use it in your code. Use SurveyInputs instead.
	SurveyInputsJSON *string `db:"survey_inputs" json:"-" backup:"-"`
	// SurveyInputs binds survey variables of the node's template to survey
	// variables of the workflow; only a task node may carry them.
	SurveyInputs []WorkflowNodeSurveyInput `db:"-" json:"survey_inputs,omitempty" backup:"survey_inputs"`

	PositionX int `db:"position_x" json:"position_x" backup:"position_x"`
	PositionY int `db:"position_y" json:"position_y" backup:"position_y"`
}

type WorkflowEdge struct {
	ID int `db:"id" json:"id" backup:"-"`

	WorkflowTemplateID int `db:"workflow_template_id" json:"workflow_template_id" backup:"-"`
	RevisionID         int `db:"revision_id" json:"-" backup:"-"`
	SourceNodeID       int `db:"source_node_id" json:"source_node_id" backup:"source_node_id"`
	DestinationNodeID  int `db:"destination_node_id" json:"destination_node_id" backup:"destination_node_id"`

	Condition WorkflowEdgeCondition `db:"condition" json:"condition" backup:"condition"`

	// InputMode and InputMappings say how the outputs of the source node feed
	// the survey variables of the destination task node; see
	// AGENTS/work/workflow-editor/artifacts.md § Consumer. Only an edge into a
	// task node may carry them.
	InputMode WorkflowEdgeInputMode `db:"input_mode" json:"input_mode,omitempty" backup:"input_mode"`

	// InputMappingsJSON used internally for read from database.
	// It is not used for store input mappings to database.
	// Do not use it in your code. Use InputMappings instead.
	InputMappingsJSON *string                `db:"input_mappings" json:"-" backup:"-"`
	InputMappings     []WorkflowInputMapping `db:"-" json:"input_mappings,omitempty" backup:"input_mappings"`
}

func (mode WorkflowEdgeInputMode) Validate() error {
	switch mode {
	case WorkflowEdgeInputByName, WorkflowEdgeInputExplicit:
		return nil
	default:
		return common_errors.NewValidationError("workflow edge input mode is invalid")
	}
}

func (edge WorkflowEdge) EffectiveInputMode() WorkflowEdgeInputMode {
	if edge.InputMode == "" {
		return WorkflowEdgeInputByName
	}
	return edge.InputMode
}

type WorkflowDelayStatus string

const (
	WorkflowDelayWaiting WorkflowDelayStatus = "waiting"
	WorkflowDelaySuccess WorkflowDelayStatus = "success"
	WorkflowDelayStopped WorkflowDelayStatus = "stopped"
)

func (status WorkflowDelayStatus) Validate() error {
	switch status {
	case WorkflowDelayWaiting, WorkflowDelaySuccess, WorkflowDelayStopped:
		return nil
	default:
		return common_errors.NewValidationError("workflow delay status is invalid")
	}
}

type WorkflowDelay struct {
	ID int `db:"id" json:"id" backup:"-"`

	ProjectID      int                 `db:"project_id" json:"project_id" backup:"-"`
	WorkflowRunID  int                 `db:"workflow_run_id" json:"workflow_run_id" backup:"workflow_run_id"`
	WorkflowNodeID int                 `db:"workflow_node_id" json:"workflow_node_id" backup:"workflow_node_id"`
	Status         WorkflowDelayStatus `db:"status" json:"status" backup:"status"`
	ResumeAt       time.Time           `db:"resume_at" json:"resume_at" backup:"resume_at"`
	Created        time.Time           `db:"created" json:"created" backup:"created"`
	Resolved       *time.Time          `db:"resolved" json:"resolved,omitempty" backup:"resolved"`
}

type WorkflowSyncStatus string

const (
	WorkflowSyncWaiting WorkflowSyncStatus = "waiting"
	WorkflowSyncSuccess WorkflowSyncStatus = "success"
	WorkflowSyncFailed  WorkflowSyncStatus = "failed"
	WorkflowSyncStopped WorkflowSyncStatus = "stopped"
)

// WorkflowSync is the state of an inventory sync node in a run. The result of
// the sync itself is read from the sources of the inventory.
type WorkflowSync struct {
	ID int `db:"id" json:"id"`

	ProjectID      int                `db:"project_id" json:"project_id"`
	WorkflowRunID  int                `db:"workflow_run_id" json:"workflow_run_id"`
	WorkflowNodeID int                `db:"workflow_node_id" json:"workflow_node_id"`
	Status         WorkflowSyncStatus `db:"status" json:"status"`
	Started        time.Time          `db:"started" json:"started"`
	Error          string             `db:"error" json:"error"`
	Resolved       *time.Time         `db:"resolved" json:"resolved,omitempty"`
}

type WorkflowRunStatus string

const (
	WorkflowRunRunning  WorkflowRunStatus = "running"
	WorkflowRunApproval WorkflowRunStatus = "approval"
	WorkflowRunSuccess  WorkflowRunStatus = "success"
	WorkflowRunStopped  WorkflowRunStatus = "stopped"
	WorkflowRunFailed   WorkflowRunStatus = "failed"
)

func (status WorkflowRunStatus) IsFinished() bool {
	return status == WorkflowRunSuccess || status == WorkflowRunStopped || status == WorkflowRunFailed
}

type WorkflowRun struct {
	ID int `db:"id" json:"id" backup:"-"`

	ProjectID          int `db:"project_id" json:"project_id" backup:"-"`
	WorkflowTemplateID int `db:"workflow_template_id" json:"workflow_template_id" backup:"workflow_template_id"`

	// RevisionID pins the graph revision the run executes; the engine and the
	// run view read nodes and edges through it, never through the template.
	RevisionID int `db:"revision_id" json:"revision_id,omitempty" backup:"-"`

	Status WorkflowRunStatus `db:"status" json:"status" backup:"status"`

	Version *string `db:"version" json:"version,omitempty" backup:"version"`

	// Environment holds the values of the workflow's survey variables the run
	// was started with: a JSON object in the API, JSON text in the database
	// (MapStringAnyField, as Task.Params). Written once by the engine at
	// start, after defaults and type checks; every node of a cluster reads
	// it when it launches a task. Nil when the workflow has no survey (and
	// for runs created before the column existed). Never holds a secret.
	Environment MapStringAnyField `db:"environment" json:"environment,omitempty" backup:"-"`

	Start *time.Time `db:"start" json:"start,omitempty" backup:"start"`
	End   *time.Time `db:"end" json:"end,omitempty" backup:"end"`

	RootTaskID *int `db:"root_task_id" json:"root_task_id,omitempty" backup:"root_task_id"`

	// RerunOfRunID is the run this one repeats, RerunMode how: nil for a run
	// started the usual way. A re-run pins the revision and inherits the
	// Environment of the run it repeats.
	RerunOfRunID *int               `db:"rerun_of_run_id" json:"rerun_of_run_id,omitempty" backup:"-"`
	RerunMode    *WorkflowRerunMode `db:"rerun_mode" json:"rerun_mode,omitempty" backup:"-"`
}

// IsFailedRerun reports whether the run repeats only the failed part of
// another run, carrying the rest over (WorkflowRunCarry).
func (run WorkflowRun) IsFailedRerun() bool {
	return run.RerunMode != nil && *run.RerunMode == WorkflowRerunFailed
}

// WorkflowRerunMode says how much of a finished run a re-run executes again.
type WorkflowRerunMode string

const (
	// WorkflowRerunAll executes every node again.
	WorkflowRerunAll WorkflowRerunMode = "all"
	// WorkflowRerunFailed executes the failed nodes and everything after them
	// again; nodes that succeeded are carried over from the repeated run.
	WorkflowRerunFailed WorkflowRerunMode = "failed"
)

func (mode WorkflowRerunMode) Validate() error {
	switch mode {
	case WorkflowRerunAll, WorkflowRerunFailed:
		return nil
	default:
		return common_errors.NewValidationError("workflow re-run mode is invalid")
	}
}

// WorkflowRerunParams is the body of POST .../runs/{run_id}/rerun.
type WorkflowRerunParams struct {
	Mode WorkflowRerunMode `json:"mode"`
}

// WorkflowRunCarry marks a node that a failed-only re-run does not execute
// again: in WorkflowRunID the node counts as succeeded, and its result is the
// one it produced in OriginRunID. The origin is always the run that really
// executed the node, also when a re-run is itself re-run.
//
// The row, not the task it points at, is the node's state: a task deleted
// later (TaskID becomes nil) leaves the node carried over, only without
// outputs for the nodes after it.
type WorkflowRunCarry struct {
	ID int `db:"id" json:"-"`

	ProjectID      int `db:"project_id" json:"-"`
	WorkflowRunID  int `db:"workflow_run_id" json:"-"`
	WorkflowNodeID int `db:"workflow_node_id" json:"workflow_node_id"`
	OriginRunID    int `db:"origin_run_id" json:"origin_run_id"`
	// TaskID is the task that executed the node in OriginRunID; nil for an
	// approval or delay node.
	TaskID *int `db:"task_id" json:"task_id,omitempty"`
}

type WorkflowApprovalStatus string

const (
	WorkflowApprovalPending  WorkflowApprovalStatus = "pending"
	WorkflowApprovalApproved WorkflowApprovalStatus = "approved"
	WorkflowApprovalRejected WorkflowApprovalStatus = "rejected"
)

type WorkflowApproval struct {
	ID int `db:"id" json:"id" backup:"-"`

	ProjectID        int                    `db:"project_id" json:"project_id" backup:"-"`
	WorkflowRunID    int                    `db:"workflow_run_id" json:"workflow_run_id" backup:"workflow_run_id"`
	WorkflowNodeID   int                    `db:"workflow_node_id" json:"workflow_node_id" backup:"workflow_node_id"`
	Status           WorkflowApprovalStatus `db:"status" json:"status" backup:"status"`
	Created          time.Time              `db:"created" json:"created" backup:"created"`
	Resolved         *time.Time             `db:"resolved" json:"resolved,omitempty" backup:"resolved"`
	ResolvedByUserID *int                   `db:"resolved_by_user_id" json:"resolved_by_user_id,omitempty" backup:"resolved_by_user_id"`
}

func (condition WorkflowEdgeCondition) Validate() error {
	switch condition {
	case WorkflowEdgeOnSuccess, WorkflowEdgeOnFailure, WorkflowEdgeAlways:
		return nil
	default:
		return common_errors.NewValidationError("workflow edge condition is invalid")
	}
}

func (kind WorkflowNodeKind) Validate() error {
	switch kind {
	case WorkflowNodeTaskKind,
		WorkflowNodeApprovalKind,
		WorkflowNodeNoteKind,
		WorkflowNodeDelayKind,
		WorkflowNodeInventorySyncKind:
		return nil
	default:
		return common_errors.NewValidationError("workflow node kind is invalid")
	}
}

func (node WorkflowNode) EffectiveKind() WorkflowNodeKind {
	if node.Kind == "" {
		return WorkflowNodeTaskKind
	}
	return node.Kind
}

func (mode WorkflowConvergenceMode) Validate() error {
	switch mode {
	case WorkflowConvergenceAll, WorkflowConvergenceAny:
		return nil
	default:
		return common_errors.NewValidationError("workflow node convergence mode is invalid")
	}
}

func (node WorkflowNode) EffectiveConvergenceMode() WorkflowConvergenceMode {
	if node.ConvergenceMode == "" {
		return WorkflowConvergenceAll
	}
	return node.ConvergenceMode
}

func (status WorkflowApprovalStatus) Validate() error {
	switch status {
	case WorkflowApprovalPending, WorkflowApprovalApproved, WorkflowApprovalRejected:
		return nil
	default:
		return common_errors.NewValidationError("workflow approval status is invalid")
	}
}

// ValidateWorkflowSurveyVars checks the survey of a workflow: every variable
// has a unique, non-empty name, a known target, a default that fits its type
// (ValidateSurveyVar) and is not a secret. A secret can not be a workflow
// variable because the run stores its survey values in clear in
// WorkflowRun.Environment, exactly as a task does.
func ValidateWorkflowSurveyVars(vars []SurveyVar) error {
	seen := make(map[string]struct{}, len(vars))
	for _, v := range vars {
		if v.Name == "" {
			return common_errors.NewValidationError("workflow survey variable name can not be empty")
		}
		if _, dup := seen[v.Name]; dup {
			return common_errors.NewValidationError("workflow survey variable \"" + v.Name + "\" is declared more than once")
		}
		seen[v.Name] = struct{}{}

		if v.Type == SurveyVarSecret {
			return common_errors.NewValidationError("workflow survey variable \"" + v.Name + "\" can not be a secret")
		}

		switch v.Target {
		case SurveyVarTargetDefault, SurveyVarTargetEnv:
		default:
			return common_errors.NewValidationError("workflow survey variable \"" + v.Name + "\": invalid target \"" + string(v.Target) + "\"")
		}

		if err := ValidateSurveyVar(v); err != nil {
			return err
		}
	}
	return nil
}

// SurveyVarByName returns the workflow's survey variable called name.
func (workflow WorkflowTemplate) SurveyVarByName(name string) (SurveyVar, bool) {
	for _, v := range workflow.SurveyVars {
		if v.Name == name {
			return v, true
		}
	}
	return SurveyVar{}, false
}

// WorkflowTemplateValidationStore is the slice of Store workflow template
// validation depends on. Narrowing the dependency lets callers (and tests)
// validate against a minimal mock instead of a full store.
type WorkflowTemplateValidationStore interface {
	GetTemplate(projectID int, templateID int) (Template, error)
	GetInventory(projectID int, inventoryID int) (Inventory, error)
}
