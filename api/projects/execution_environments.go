package projects

import (
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
)

// executionEnvironmentsProOnly is the 403 body when an environment is created or changed without
// the execution_environments feature.
const executionEnvironmentsProOnly = "Execution environments are only available for PRO users."

// ExecutionEnvironmentController serves the execution environments of a project. Creating and
// changing one needs the license. Reading and deleting do not: an upgrade turns the images of the
// templates into environments in every edition, and an expired license must not lock them in.
type ExecutionEnvironmentController struct {
	pro proFeatureGate
}

// executionEnvironmentRequest is what a client sends.
type executionEnvironmentRequest struct {
	db.ExecutionEnvironment

	// RegistryKeyConfirmed says that the credential is meant for the new registry when the image
	// moves to another one. Without it the move is refused: the password would go to a registry it
	// was not chosen for.
	RegistryKeyConfirmed bool `json:"registry_key_confirmed"`
}

// validate checks what the store does not know: whether a user may send such an image, and whether
// the credential of the old environment was chosen for the new registry. old is nil for a new one.
func (e *executionEnvironmentRequest) validate(old *db.ExecutionEnvironment) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if err := e.ValidateImage(); err != nil {
		return err
	}

	if old == nil || old.RegistryKeyID == nil || e.RegistryKeyID == nil || *old.RegistryKeyID != *e.RegistryKeyID {
		return nil
	}
	if e.RegistryKeyConfirmed || db.ImageRegistry(old.Image) == db.ImageRegistry(e.Image) {
		return nil
	}

	return common_errors.NewValidationError(fmt.Sprintf(
		"the image moves to the registry %s and the registry credential was chosen for %s. "+
			"Send registry_key_confirmed to use it there, or another registry_key_id",
		db.ImageRegistry(e.Image), db.ImageRegistry(old.Image)))
}

func NewExecutionEnvironmentController(subscription pro_interfaces.SubscriptionService) *ExecutionEnvironmentController {
	return &ExecutionEnvironmentController{pro: newProFeatureGate(subscription)}
}

func (c *ExecutionEnvironmentController) allowed(w http.ResponseWriter, r *http.Request) bool {
	features, err := c.pro.features(helpers.UserFromContext(r))
	if err != nil {
		helpers.WriteError(w, err)
		return false
	}
	if !features.ExecutionEnvironments {
		helpers.WriteErrorStatus(w, executionEnvironmentsProOnly, http.StatusForbidden)
		return false
	}
	return true
}

// Middleware ensures an environment of the project exists and loads it to the context
func (c *ExecutionEnvironmentController) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		project := helpers.GetFromContext(r, "project").(db.Project)
		id, ok := helpers.GetIntParamOrAbort("execution_environment_id", w, r)
		if !ok {
			return
		}

		env, err := helpers.Store(r).GetExecutionEnvironment(project.ID, id)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		r = helpers.SetContextValue(r, "execution_environment", env)
		next.ServeHTTP(w, r)
	})
}

// GetAll returns the environments of the project
func (c *ExecutionEnvironmentController) GetAll(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	envs, err := helpers.Store(r).GetExecutionEnvironments(project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, envs)
}

// Get returns one environment
func (c *ExecutionEnvironmentController) Get(w http.ResponseWriter, r *http.Request) {
	helpers.WriteJSON(w, http.StatusOK, helpers.GetFromContext(r, "execution_environment"))
}

// GetRefs returns what keeps the environment from being deleted
func (c *ExecutionEnvironmentController) GetRefs(w http.ResponseWriter, r *http.Request) {
	env := helpers.GetFromContext(r, "execution_environment").(db.ExecutionEnvironment)

	refs, err := helpers.Store(r).GetExecutionEnvironmentRefs(env.ProjectID, env.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	refs.Templates, err = visibleTemplateRefs(r, env.ProjectID, refs.Templates)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, refs)
}

// Add creates an environment
func (c *ExecutionEnvironmentController) Add(w http.ResponseWriter, r *http.Request) {
	if !c.allowed(w, r) {
		return
	}

	project := helpers.GetFromContext(r, "project").(db.Project)

	var env executionEnvironmentRequest
	if !helpers.Bind(w, r, &env) {
		return
	}

	if env.ProjectID != 0 && env.ProjectID != project.ID {
		helpers.WriteErrorStatus(w, "Project ID in body and URL must be the same", http.StatusBadRequest)
		return
	}

	if err := env.validate(nil); err != nil {
		helpers.WriteError(w, err)
		return
	}

	env.ProjectID = project.ID
	newEnv, err := helpers.Store(r).CreateExecutionEnvironment(env.ExecutionEnvironment)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	c.record(r, helpers.EventLogCreate, audit.ResourceExecutionEnvironmentCreate, newEnv)
	helpers.WriteJSON(w, http.StatusCreated, newEnv)
}

// Update changes an environment
func (c *ExecutionEnvironmentController) Update(w http.ResponseWriter, r *http.Request) {
	if !c.allowed(w, r) {
		return
	}

	old := helpers.GetFromContext(r, "execution_environment").(db.ExecutionEnvironment)

	var env executionEnvironmentRequest
	if !helpers.Bind(w, r, &env) {
		return
	}

	if env.ID != 0 && env.ID != old.ID {
		helpers.WriteErrorStatus(w, "Execution environment ID in body and URL must be the same", http.StatusBadRequest)
		return
	}

	if env.ProjectID != 0 && env.ProjectID != old.ProjectID {
		helpers.WriteErrorStatus(w, "Project ID in body and URL must be the same", http.StatusBadRequest)
		return
	}

	if err := env.validate(&old); err != nil {
		helpers.WriteError(w, err)
		return
	}

	env.ID = old.ID
	env.ProjectID = old.ProjectID

	if err := helpers.Store(r).UpdateExecutionEnvironment(env.ExecutionEnvironment); err != nil {
		helpers.WriteError(w, err)
		return
	}

	c.record(r, helpers.EventLogUpdate, audit.ResourceExecutionEnvironmentUpdate, env.ExecutionEnvironment)
	w.WriteHeader(http.StatusNoContent)
}

// Remove deletes an environment nothing refers to
func (c *ExecutionEnvironmentController) Remove(w http.ResponseWriter, r *http.Request) {
	env := helpers.GetFromContext(r, "execution_environment").(db.ExecutionEnvironment)

	if err := helpers.Store(r).DeleteExecutionEnvironment(env.ProjectID, env.ID); err != nil {
		helpers.WriteError(w, err)
		return
	}

	c.record(r, helpers.EventLogDelete, audit.ResourceExecutionEnvironmentDelete, env)
	w.WriteHeader(http.StatusNoContent)
}

func (c *ExecutionEnvironmentController) record(
	r *http.Request,
	action helpers.EventLogType,
	kind audit.Kind,
	env db.ExecutionEnvironment,
) {
	verb := map[audit.Kind]string{
		audit.ResourceExecutionEnvironmentCreate: "created",
		audit.ResourceExecutionEnvironmentUpdate: "updated",
		audit.ResourceExecutionEnvironmentDelete: "deleted",
	}[kind]

	helpers.EventLog(r, action, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   env.ProjectID,
		ObjectType:  db.EventExecutionEnvironment,
		ObjectID:    env.ID,
		Description: fmt.Sprintf("Execution environment %s %s", env.Name, verb),
	})

	event := audit.Event{
		Kind:      kind,
		Target:    audit.ResourceTarget(audit.TargetExecutionEnvironment, env.ID, env.Name),
		ProjectID: env.ProjectID,
	}

	if kind != audit.ResourceExecutionEnvironmentDelete {
		metadata := audit.ExecutionEnvironmentMetadata{Image: env.Image}
		if env.PullPolicy != nil {
			metadata.PullPolicy = string(*env.PullPolicy)
		}
		if env.RegistryKeyID != nil {
			metadata.RegistryKeyID = *env.RegistryKeyID
		}
		event.Metadata = metadata
	}

	helpers.Audit(r).Record(r.Context(), event)
}
