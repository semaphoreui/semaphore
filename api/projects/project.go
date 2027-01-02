package projects

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

// ProjectMiddleware ensures a project exists and loads it to the context
func ProjectMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := helpers.GetFromContext(r, "user").(*db.User)

		projectID, ok := helpers.GetIntParamOrAbort("project_id", w, r)

		if !ok {
			return
		}

		// An admin enters a project without being a member.
		member, err := helpers.Store(r).GetProjectMember(projectID, user.ID)
		if errors.Is(err, db.ErrNotFound) && user.Admin {
			err = nil
		}
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		project, err := helpers.Store(r).GetProject(projectID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		var permissions db.ProjectUserPermission
		for _, role := range member.Roles {
			permissions |= role.Permissions
		}
		for _, mapped := range member.MappedRoles {
			permissions |= mapped.RolePermissions
		}

		if helpers.HasParam("template_id", r) {
			templateID, templateOk := helpers.GetIntParamOrAbort("template_id", w, r)
			if !templateOk {
				return
			}
			grants, err := helpers.Store(r).GetTemplatePermission(project.ID, templateID, user.ID)
			if err != nil {
				helpers.WriteError(w, err)
				return
			}
			permissions |= grants
		}

		if helpers.HasParam("workflow_id", r) {
			workflowID, workflowOk := helpers.GetIntParamOrAbort("workflow_id", w, r)
			if !workflowOk {
				return
			}
			grants, err := helpers.Store(r).GetWorkflowPermission(project.ID, workflowID, user.ID)
			if err != nil {
				helpers.WriteError(w, err)
				return
			}
			permissions |= grants
		}

		r = helpers.SetContextValue(r, "projectMember", member)
		r = helpers.SetContextValue(r, "permissions", permissions)
		r = helpers.SetContextValue(r, "project", project)
		next.ServeHTTP(w, r)
	})
}

// GetMustCanMiddleware ensures that the user has administrator rights
func GetMustCanMiddleware(permissions db.ProjectUserPermission) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			me := helpers.GetFromContext(r, "user").(*db.User)

			userPerms := helpers.GetFromContext(r, "permissions").(db.ProjectUserPermission)

			// A read asks for read_project, whatever verb the route checks otherwise.
			required := permissions
			if r.Method == "GET" || r.Method == "HEAD" {
				required = db.CanReadProject
			}

			if !me.Admin && userPerms&required != required {
				projectID := 0
				if project, ok := helpers.GetOkFromContext(r, "project"); ok {
					projectID = project.(db.Project).ID
				}
				// Every call site passes a single permission bit.
				helpers.RecordDenied(r, strings.Join(audit.PermissionNames(required), ","), projectID)
				w.WriteHeader(http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type ProjectController struct {
	ProjectService server.ProjectService
}

// SendTestNotification triggers sending a test notification to enabled messengers for this project.
func (c *ProjectController) SendTestNotification(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	// Respect project.Alert flag: if disabled, still return 204 without sending
	if !project.Alert {
		w.WriteHeader(http.StatusConflict)
		return
	}

	err := tasks.SendProjectTestAlerts(project, helpers.Store(r))
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// sentID tells a field a client left out from one it cleared with null.
type sentID struct {
	sent  bool
	value *int
}

func (v *sentID) UnmarshalJSON(data []byte) error {
	v.sent = true
	return json.Unmarshal(data, &v.value)
}

// projectRequest is a project as a client sends it. A client written before there were execution
// environments does not send the default one, and saving a project name with it must not move the
// tasks of the project to the host.
type projectRequest struct {
	db.Project
	DefaultExecutionEnvironmentID sentID `json:"default_execution_environment_id"`
}

// checkDefaultExecutionEnvironment refuses to take an environment for the default while no runner
// could run a task in it: every template without an environment of its own would stop working.
func checkDefaultExecutionEnvironment(store db.Store, project db.Project, id *int) error {
	if id == nil || project.DefaultExecutionEnvironmentID != nil && *project.DefaultExecutionEnvironmentID == *id {
		return nil
	}

	projectRunners, err := store.GetRunners(project.ID, true, db.RunnerFilterIgnoreTags, nil)
	if err != nil {
		return err
	}

	globalRunners, err := store.GetAllRunners(true, true, db.RunnerFilterIgnoreTags, nil)
	if err != nil {
		return err
	}

	if slices.ContainsFunc(append(projectRunners, globalRunners...), db.Runner.MayRunContainers) {
		return nil
	}

	return common_errors.NewValidationError(
		"no active runner has the Docker or Kubernetes executor, so no task could run in the default execution environment")
}

func (c *ProjectController) UpdateProject(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	var request projectRequest

	if !helpers.Bind(w, r, &request) {
		return
	}

	body := request.Project
	body.DefaultExecutionEnvironmentID = project.DefaultExecutionEnvironmentID
	if request.DefaultExecutionEnvironmentID.sent {
		body.DefaultExecutionEnvironmentID = request.DefaultExecutionEnvironmentID.value
	}

	if body.ID != project.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Project ID in body and URL must be the same",
		})
		return
	}

	if err := checkDefaultExecutionEnvironment(helpers.Store(r), project, body.DefaultExecutionEnvironmentID); err != nil {
		helpers.WriteError(w, err)
		return
	}

	err := c.ProjectService.UpdateProject(body)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceProjectUpdate,
		Target:    audit.ResourceTarget(audit.TargetProject, project.ID, body.Name),
		ProjectID: project.ID,
	})

	w.WriteHeader(http.StatusNoContent)
}

// DeleteProject removes a project from the database
func (c *ProjectController) DeleteProject(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	err := c.ProjectService.DeleteProject(project.ID)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceProjectDelete,
		Target:    audit.ResourceTarget(audit.TargetProject, project.ID, project.Name),
		ProjectID: project.ID,
	})

	err = util.Config.ClearProjectTmpDir(project.ID)
	if err != nil {
		log.Error(err)
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetProject returns a project details
func GetProject(w http.ResponseWriter, r *http.Request) {
	helpers.WriteJSON(w, http.StatusOK, helpers.GetFromContext(r, "project"))
}

func GetUserRole(w http.ResponseWriter, r *http.Request) {
	result := struct {
		Role        string                   `json:"role"`
		Roles       []string                 `json:"roles"`
		Permissions db.ProjectUserPermission `json:"permissions"`
	}{Roles: []string{}}
	member := helpers.GetFromContext(r, "projectMember").(db.ProjectMember)
	roles := slices.Clone(member.Roles)
	for _, mapped := range member.MappedRoles {
		if !slices.ContainsFunc(roles, func(role db.Role) bool { return role.ID == mapped.RoleID }) {
			roles = append(roles, db.Role{ID: mapped.RoleID, Slug: mapped.RoleSlug, Name: mapped.RoleName})
		}
	}
	slices.SortStableFunc(roles, func(a, b db.Role) int { return strings.Compare(a.Name, b.Name) })
	for _, role := range roles {
		result.Roles = append(result.Roles, role.Slug)
	}
	if len(result.Roles) == 1 {
		result.Role = result.Roles[0]
	}
	result.Permissions = helpers.GetFromContext(r, "permissions").(db.ProjectUserPermission)
	helpers.WriteJSON(w, http.StatusOK, result)
}

func ClearCache(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	err := util.Config.ClearProjectTmpDir(project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
