package db

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// PullPolicy says when a container executor pulls the image of a task.
type PullPolicy string

const (
	PullPolicyAlways       PullPolicy = "always"
	PullPolicyIfNotPresent PullPolicy = "if-not-present"
	PullPolicyNever        PullPolicy = "never"
)

// IsValid reports whether the policy is one a container executor knows.
func (p PullPolicy) IsValid() bool {
	switch p {
	case PullPolicyAlways, PullPolicyIfNotPresent, PullPolicyNever:
		return true
	default:
		return false
	}
}

const (
	// DefaultImageRegistry serves the images whose reference names no registry.
	DefaultImageRegistry = "docker.io"

	executionEnvironmentTextMax = 255
)

// ExecutionEnvironment is a container image the tasks of a project run in, with its pull
// policy and the credential of its registry.
type ExecutionEnvironment struct {
	ID          int    `db:"id" json:"id" backup:"-"`
	ProjectID   int    `db:"project_id" json:"project_id" backup:"-"`
	Name        string `db:"name" json:"name" binding:"required"`
	Description string `db:"description" json:"description"`
	Image       string `db:"image" json:"image" binding:"required"`

	// PullPolicy is nil when the configuration of the runner decides.
	PullPolicy *PullPolicy `db:"pull_policy" json:"pull_policy"`

	// RegistryKeyID is a login/password credential of the registry the image is pulled from.
	RegistryKeyID *int `db:"registry_key_id" json:"registry_key_id" backup:"-"`

	// ProjectDefault is read only: the project names its default environment.
	ProjectDefault bool `db:"project_default" json:"project_default" backup:"-"`
}

// ExecutionEnvironmentReferrers are the objects that keep an environment from being deleted.
type ExecutionEnvironmentReferrers struct {
	Templates []ObjectReferrer `json:"templates"`
	// Projects holds the project itself when the environment is its default.
	Projects []ObjectReferrer `json:"projects"`
}

// InUse reports whether anything refers to the environment.
func (r ExecutionEnvironmentReferrers) InUse() bool {
	return len(r.Templates) > 0 || len(r.Projects) > 0
}

// The grammar of github.com/distribution/reference, with the repository in lower case. The web
// form checks the same one (web/src/lib/executionEnvironments.js).
var imageReferenceRE = regexp.MustCompile(
	`^(?:(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)*|\[[a-fA-F0-9:]+\])(?::[0-9]+)?/)?` +
		`[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*(?:/[a-z0-9]+(?:(?:\.|_|__|-+)[a-z0-9]+)*)*` +
		`(?::[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127})?(?:@[a-z0-9]+:[a-f0-9]{32,})?$`)

// IsImageReference reports whether the text refers to a container image.
func IsImageReference(image string) bool {
	return imageReferenceRE.MatchString(image)
}

// ImageRegistry is the registry an image is pulled from, by the rule of Docker: the part before
// the first slash is a host only when it has a dot, a port or an upper case letter, or is localhost.
func ImageRegistry(image string) string {
	host, _, found := strings.Cut(strings.TrimSpace(image), "/")
	if !found {
		return DefaultImageRegistry
	}
	if !strings.ContainsAny(host, ".:") && host == strings.ToLower(host) && host != "localhost" {
		return DefaultImageRegistry
	}

	switch host = strings.ToLower(host); host {
	case "index.docker.io", "registry-1.docker.io":
		return DefaultImageRegistry
	default:
		return host
	}
}

// ExecutionEnvironmentNameForImage names an environment made out of an image a template had before
// there were environments: the image itself, with a number when one of the names of the project
// differs from it at most in the case.
func ExecutionEnvironmentNameForImage(image string, names []string) string {
	taken := make(map[string]bool, len(names))
	for _, name := range names {
		taken[strings.ToLower(name)] = true
	}

	runes := []rune(image)
	name := image
	for i := 2; taken[strings.ToLower(name)]; i++ {
		suffix := fmt.Sprintf(" (%d)", i)
		name = string(runes[:min(len(runes), executionEnvironmentTextMax-len(suffix))]) + suffix
	}

	return name
}

// Normalize trims what a form sends and keeps "no value" a single representation.
func (e *ExecutionEnvironment) Normalize() {
	e.Name = strings.TrimSpace(e.Name)
	e.Image = strings.TrimSpace(e.Image)

	if e.PullPolicy != nil && *e.PullPolicy == "" {
		e.PullPolicy = nil
	}
}

// Validate checks the fields of the environment itself. The store checks its credential. The image
// may be any text here: the upgrade and the backups of older versions keep what a template had, and
// the container engine refuses a wrong one. ValidateImage checks what a user enters.
func (e *ExecutionEnvironment) Validate() error {
	e.Normalize()

	switch {
	case e.Name == "":
		return common_errors.NewValidationError("execution environment name can not be empty")
	case len([]rune(e.Name)) > executionEnvironmentTextMax:
		return common_errors.NewValidationError("execution environment name is longer than 255 characters")
	case e.Image == "":
		return common_errors.NewValidationError("execution environment image can not be empty")
	case len([]rune(e.Image)) > executionEnvironmentTextMax:
		return common_errors.NewValidationError("execution environment image is longer than 255 characters")
	case e.PullPolicy != nil && !e.PullPolicy.IsValid():
		return common_errors.NewValidationError("pull policy must be always, if-not-present or never")
	}

	return nil
}

// ValidateImage checks that the image is a reference to a container image.
func (e *ExecutionEnvironment) ValidateImage() error {
	if !IsImageReference(e.Image) {
		return common_errors.NewValidationError("image must be a container image reference, for example registry.example.com/team/image:tag")
	}
	return nil
}

// ValidateRegistryKey checks that the credential can sign in to a registry.
func (e *ExecutionEnvironment) ValidateRegistryKey(key AccessKey) error {
	if key.Type != AccessKeyLoginPassword {
		return common_errors.NewValidationError("the registry credential must be a login with password")
	}
	return nil
}

// ExecutionEnvironmentManager handles the execution environments of a project.
type ExecutionEnvironmentManager interface {
	GetExecutionEnvironment(projectID int, id int) (ExecutionEnvironment, error)
	GetExecutionEnvironments(projectID int) ([]ExecutionEnvironment, error)
	CreateExecutionEnvironment(env ExecutionEnvironment) (ExecutionEnvironment, error)
	UpdateExecutionEnvironment(env ExecutionEnvironment) error
	// DeleteExecutionEnvironment refuses an environment that is in use with a validation error.
	DeleteExecutionEnvironment(projectID int, id int) error
	GetExecutionEnvironmentRefs(projectID int, id int) (ExecutionEnvironmentReferrers, error)
	// SetDefaultExecutionEnvironment names the environment of the templates that choose none; nil clears it.
	SetDefaultExecutionEnvironment(projectID int, id *int) error
}
