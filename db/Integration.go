package db

import (
	"strconv"
	"strings"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

type IntegrationMatchType string

const (
	IntegrationMatchHeader IntegrationMatchType = "header"
	IntegrationMatchBody   IntegrationMatchType = "body"
	// IntegrationMatchAlways accepts every request. A run without matchers
	// never starts, so this is how a run says it starts on every request its
	// group lets through.
	IntegrationMatchAlways IntegrationMatchType = "always"
)

type IntegrationMatchMethodType string

const (
	IntegrationMatchMethodEquals   IntegrationMatchMethodType = "equals"
	IntegrationMatchMethodUnEquals IntegrationMatchMethodType = "unequals"
	IntegrationMatchMethodContains IntegrationMatchMethodType = "contains"
)

type IntegrationBodyDataType string

const (
	IntegrationBodyDataJSON   IntegrationBodyDataType = "json"
	IntegrationBodyDataString IntegrationBodyDataType = "string"
)

type IntegrationVariableType string

const (
	IntegrationVariableEnvironment IntegrationVariableType = "environment"
	IntegrationVariableTaskParam   IntegrationVariableType = "task"
)

type IntegrationMatcher struct {
	ID            int                        `db:"id" json:"id" backup:"-"`
	IntegrationID int                        `db:"integration_id" json:"integration_id" backup:"-"`
	Name          string                     `db:"name" json:"name"`
	MatchType     IntegrationMatchType       `db:"match_type" json:"match_type"`
	Method        IntegrationMatchMethodType `db:"method" json:"method"`
	BodyDataType  IntegrationBodyDataType    `db:"body_data_type" json:"body_data_type"`
	Key           string                     `db:"key" json:"key"`
	Value         string                     `db:"value" json:"value"`
}

type IntegrationExtractValueSource string

const (
	IntegrationExtractBodyValue   IntegrationExtractValueSource = "body"
	IntegrationExtractHeaderValue IntegrationExtractValueSource = "header"
)

type IntegrationExtractValue struct {
	ID            int                           `db:"id" json:"id" backup:"-"`
	IntegrationID int                           `db:"integration_id" json:"integration_id" backup:"-"`
	Name          string                        `db:"name" json:"name"`
	ValueSource   IntegrationExtractValueSource `db:"value_source" json:"value_source"`
	BodyDataType  IntegrationBodyDataType       `db:"body_data_type" json:"body_data_type"`
	Key           string                        `db:"key" json:"key"`
	Variable      string                        `db:"variable" json:"variable"`
	VariableType  IntegrationVariableType       `db:"variable_type" json:"variable_type"`
}

// Integration is what runs when a webhook reaches its group's endpoint: a
// template or a workflow with its task params. Matchers filter the requests
// it reacts to and extract values feed the task. The URL and the
// authorization live on the Endpoint and the IntegrationGroup.
type Integration struct {
	ID        int    `db:"id" json:"id" backup:"-"`
	Name      string `db:"name" json:"name"`
	ProjectID int    `db:"project_id" json:"project_id" backup:"-"`
	GroupID   int    `db:"group_id" json:"group_id" backup:"-"`

	// TemplateID is the task template the integration starts. Exactly one of
	// TemplateID and WorkflowID is set; the store refuses anything else.
	TemplateID *int `db:"template_id" json:"template_id" backup:"-"`
	// WorkflowID is the workflow (a project__workflow_template row) the
	// integration starts instead of a template. The webhook's extracted values
	// go to the task of the workflow's root node; TaskParams do not apply and
	// are dropped by the store.
	WorkflowID *int `db:"workflow_id" json:"workflow_id" backup:"-"`

	TaskParamsID *int        `db:"task_params_id" json:"-" backup:"-"`
	TaskParams   *TaskParams `db:"-" json:"task_params,omitempty" backup:"task_params"`
}

func (env *Integration) Validate() error {
	if env.Name == "" {
		return common_errors.NewValidationError("No Name set for integration")
	}

	if env.GroupID <= 0 {
		return common_errors.NewValidationError("Integration must belong to an integration group")
	}

	if env.TemplateID == nil && env.WorkflowID == nil {
		return common_errors.NewValidationError("Integration must run a template or a workflow")
	}

	if env.TemplateID != nil && env.WorkflowID != nil {
		return common_errors.NewValidationError("Integration can run either a template or a workflow, not both")
	}

	return nil
}

// RunsWorkflow reports whether the integration starts a workflow rather than
// a task template.
func (env *Integration) RunsWorkflow() bool {
	return env.WorkflowID != nil
}

func (env *IntegrationMatcher) Validate() error {
	switch env.MatchType {
	case "":
		return common_errors.NewValidationError("No Match Type set")
	case IntegrationMatchHeader, IntegrationMatchBody:
		if env.Key == "" {
			return common_errors.NewValidationError("No key set")
		}
		if env.Value == "" {
			return common_errors.NewValidationError("No value set")
		}
	case IntegrationMatchAlways:
	default:
		return common_errors.NewValidationError("Unknown Match Type: " + string(env.MatchType))
	}

	if env.Name == "" {
		return common_errors.NewValidationError("No Name set for integration")
	}

	return nil
}

func (env *IntegrationExtractValue) Validate() error {
	if env.ValueSource == "" {
		return common_errors.NewValidationError("No Value Source defined")
	}

	if env.Name == "" {
		return common_errors.NewValidationError("No Name set for integration")
	}

	if env.ValueSource == IntegrationExtractBodyValue {
		if env.BodyDataType == "" {
			return common_errors.NewValidationError("Value Source but no body data type set")
		}

		if env.BodyDataType == IntegrationBodyDataJSON {
			if env.Key == "" {
				return common_errors.NewValidationError("No Key set for JSON Body Data extraction.")
			}
		}
	}

	if env.ValueSource == IntegrationExtractHeaderValue {
		if env.Key == "" {
			return common_errors.NewValidationError("Value Source set but no Key set")
		}
	}

	return nil
}

// Normalize clears the fields an always matcher does not read, so a value
// left in the form never looks like a condition.
func (env *IntegrationMatcher) Normalize() {
	if env.MatchType != IntegrationMatchAlways {
		return
	}

	env.Method = ""
	env.BodyDataType = ""
	env.Key = ""
	env.Value = ""
}

func (matcher *IntegrationMatcher) String() string {
	var builder strings.Builder
	// ID:1234 body/json key == value on Extractor: 1234
	builder.WriteString("ID:" + strconv.Itoa(matcher.ID) + " " + string(matcher.MatchType))

	if matcher.MatchType == IntegrationMatchAlways {
		builder.WriteString(", on Extractor: " + strconv.Itoa(matcher.IntegrationID))
		return builder.String()
	}

	if matcher.MatchType == IntegrationMatchBody {
		builder.WriteString("/" + string(matcher.BodyDataType))
	}

	builder.WriteString(" " + matcher.Key + " ")

	switch matcher.Method {
	case IntegrationMatchMethodEquals:
		builder.WriteString("==")
	case IntegrationMatchMethodUnEquals:
		builder.WriteString("!=")
	case IntegrationMatchMethodContains:
		builder.WriteString(" contains ")
	default:

	}

	builder.WriteString(matcher.Value + ", on Extractor: " + strconv.Itoa(matcher.IntegrationID))

	return builder.String()
}

func (value *IntegrationExtractValue) String() string {
	var builder strings.Builder

	// ID:1234 body/json from key as argument
	builder.WriteString("ID:" + strconv.Itoa(value.ID) + " " + string(value.ValueSource))

	if value.ValueSource == IntegrationExtractBodyValue {
		builder.WriteString("/" + string(value.BodyDataType))
	}

	builder.WriteString(" from " + value.Key + " as " + value.Variable)

	return builder.String()
}
