package projects

import (
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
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

	var env db.ExecutionEnvironment
	if !helpers.Bind(w, r, &env) {
		return
	}

	if env.ProjectID != 0 && env.ProjectID != project.ID {
		helpers.WriteErrorStatus(w, "Project ID in body and URL must be the same", http.StatusBadRequest)
		return
	}

	env.ProjectID = project.ID
	newEnv, err := helpers.Store(r).CreateExecutionEnvironment(env)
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

	var env db.ExecutionEnvironment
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

	env.ID = old.ID
	env.ProjectID = old.ProjectID
	env.Normalize()

	if err := helpers.Store(r).UpdateExecutionEnvironment(env); err != nil {
		helpers.WriteError(w, err)
		return
	}

	c.record(r, helpers.EventLogUpdate, audit.ResourceExecutionEnvironmentUpdate, env)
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
