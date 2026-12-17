package projects

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/semaphoreui/semaphore/util"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
)

// TemplatesMiddleware ensures a template exists and loads it to the context
func TemplatesMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		project := helpers.GetFromContext(r, "project").(db.Project)
		templateID, ok := helpers.GetIntParamOrAbort("template_id", w, r)
		if !ok {
			return
		}

		template, err := helpers.Store(r).GetTemplate(project.ID, templateID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		// A template the member may not read is not there for them.
		user := helpers.GetFromContext(r, "user").(*db.User)
		permissions := helpers.GetFromContext(r, "permissions").(db.ProjectUserPermission)
		if !user.Admin && permissions&db.CanReadProject == 0 {
			helpers.WriteError(w, db.ErrNotFound)
			return
		}

		r = helpers.SetContextValue(r, "template", template)
		next.ServeHTTP(w, r)
	})
}

type TemplateController struct {
	templateRepo db.TemplateManager
	roleRepo     db.RoleRepository
}

func NewTemplateController(
	templateRepo db.TemplateManager,
	roleRepo db.RoleRepository,
) *TemplateController {
	return &TemplateController{
		templateRepo: templateRepo,
		roleRepo:     roleRepo,
	}
}

// GetTemplate returns single template by ID
func GetTemplate(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)
	permissions := helpers.GetFromContext(r, "permissions").(db.ProjectUserPermission)
	user := helpers.GetFromContext(r, "user").(*db.User)

	// The last task is loaded again through the viewer filter so a hidden build task is left out.
	if !user.Admin && template.LastTask != nil {
		filter := db.TaskFilter{Viewer: &db.Viewer{UserID: user.ID}}
		tasks, err := helpers.Store(r).GetTemplateTasks(template.ProjectID, template.ID, db.RetrieveQueryParams{Count: 1, TaskFilter: &filter})
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		if len(tasks) > 0 {
			template.LastTask = &tasks[0]
		}
	}

	res := db.TemplateWithPerms{
		Template:    template,
		Permissions: &permissions,
	}
	helpers.WriteJSON(w, http.StatusOK, res)
}

func GetTemplateRefs(w http.ResponseWriter, r *http.Request) {
	tpl := helpers.GetFromContext(r, "template").(db.Template)
	user := helpers.GetFromContext(r, "user").(*db.User)
	refs, err := helpers.Store(r).GetTemplateRefs(tpl.ProjectID, tpl.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	// Templates built on this one are named only when the member may read them.
	if !user.Admin {
		filter := db.TemplateFilter{Viewer: &db.Viewer{UserID: user.ID}}
		visible, err := helpers.Store(r).GetTemplates(tpl.ProjectID, filter, db.RetrieveQueryParams{})
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		seen := map[int]bool{}
		for _, t := range visible {
			seen[t.ID] = true
		}
		kept := []db.ObjectReferrer{}
		for _, ref := range refs.Templates {
			if seen[ref.ID] {
				kept = append(kept, ref)
			}
		}
		refs.Templates = kept
	}

	helpers.WriteJSON(w, http.StatusOK, refs)
}

// GetTemplates returns all templates for a project in a sort order
func GetTemplates(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	user := helpers.UserFromContext(r)
	filter := db.TemplateFilter{Viewer: &db.Viewer{UserID: user.ID, Admin: user.Admin}}
	if r.URL.Query().Get("app") != "" {
		app := db.TemplateApp(r.URL.Query().Get("app"))
		filter.App = &app
	}
	templates, err := helpers.Store(r).GetTemplatesWithPermissions(project.ID, user.ID, filter, helpers.QueryParams(r.URL))

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, templates)
}

// AddTemplate adds a template to the database
func AddTemplate(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	var template db.Template
	if !helpers.Bind(w, r, &template) {
		return
	}

	var err error

	template.ProjectID = project.ID
	newTemplate, err := helpers.Store(r).CreateTemplate(template)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	// Check workspace and create it if required.
	createdInventoryID := 0
	// The template row exists, so a failed inventory step is still recorded.
	recordPartial := func() {
		helpers.Audit(r).Record(r.Context(), audit.Event{
			Kind:      audit.ResourceTemplateCreate,
			Target:    audit.ResourceTarget(audit.TargetTemplate, newTemplate.ID, newTemplate.Name),
			ProjectID: project.ID,
			Reason:    audit.ReasonInventoryFailed,
			Metadata:  audit.TemplateMetadata{App: string(newTemplate.App), CreatedInventoryID: createdInventoryID, Partial: true},
		})
	}
	if newTemplate.App.IsTerraform() {
		var inv db.Inventory

		if newTemplate.InventoryID == nil {
			var inventoryType db.InventoryType

			if invTypes := newTemplate.App.InventoryTypes(); len(invTypes) > 0 {
				inventoryType = invTypes[0]
			} else {
				recordPartial()
				helpers.WriteErrorStatus(w, "Inventory type is not supported for this template", http.StatusBadRequest)
				return
			}

			inv, err = helpers.Store(r).CreateInventory(db.Inventory{
				Name:       "default",
				ProjectID:  project.ID,
				TemplateID: &newTemplate.ID,
				Type:       inventoryType,
				Inventory:  "default",
			})

			if err != nil {
				recordPartial()
				helpers.WriteError(w, err)
				return
			}

			createdInventoryID = inv.ID
			newTemplate.InventoryID = &inv.ID
			err = helpers.Store(r).UpdateTemplate(newTemplate)

		} else {
			inv, err = helpers.Store(r).GetInventory(project.ID, *newTemplate.InventoryID)
			if err != nil {
				recordPartial()
				helpers.WriteError(w, err)
				return
			}

			// A shared workspace stays shared: the template is attached to
			// it, next to the templates that already run in it.
			if inv.Shared {
				err = helpers.Store(r).AttachSharedInventory(project.ID, newTemplate.ID, inv.ID)
			} else {
				inv.TemplateID = &newTemplate.ID
				err = helpers.Store(r).UpdateInventory(inv)
			}
		}

		if err != nil {
			recordPartial()
			helpers.WriteError(w, err)
			return
		}
	}

	helpers.EventLog(r, helpers.EventLogCreate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   project.ID,
		ObjectType:  db.EventSchedule,
		ObjectID:    newTemplate.ID,
		Description: fmt.Sprintf("Template ID %d created", newTemplate.ID),
	})

	// The inventory created for a Terraform template has no event of its own.
	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateCreate,
		Target:    audit.ResourceTarget(audit.TargetTemplate, newTemplate.ID, newTemplate.Name),
		ProjectID: project.ID,
		Metadata:  audit.TemplateMetadata{App: string(newTemplate.App), CreatedInventoryID: createdInventoryID},
	})

	helpers.WriteJSON(w, http.StatusCreated, newTemplate)
}

func UpdateTemplateDescription(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)

	var tpl struct {
		Description string `json:"description"`
	}

	if !helpers.Bind(w, r, &tpl) {
		return
	}

	err := helpers.Store(r).SetTemplateDescription(template.ProjectID, template.ID, tpl.Description)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   template.ProjectID,
		ObjectType:  db.EventTemplate,
		ObjectID:    template.ID,
		Description: fmt.Sprintf("Template ID %d description updated", template.ID),
	})

	w.WriteHeader(http.StatusNoContent)
}

// UpdateTemplate writes a template to an existing key in the database
func UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	oldTemplate := helpers.GetFromContext(r, "template").(db.Template)

	var template db.Template
	if !helpers.Bind(w, r, &template) {
		return
	}

	if _, ok := util.Config.Apps[string(template.App)]; !ok {
		helpers.WriteErrorStatus(w, "Invalid app id: "+string(template.App), http.StatusBadRequest)
		return
	}

	// project ID and template ID in the body and the path must be the same

	if template.ID != oldTemplate.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "template id in URL and in body must be the same",
		})
		return
	}

	if template.ProjectID != oldTemplate.ProjectID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "You can not move template to other project",
		})
		return
	}

	if template.Arguments != nil && *template.Arguments == "" {
		template.Arguments = nil
	}

	if template.Type != db.TemplateDeploy {
		template.BuildTemplateID = nil
	}

	if template.Type != db.TemplateBuild {
		template.StartVersion = nil
	}

	// The form offers a workspace template the workspaces of the project
	// that have no owner, free and shared: the store gives the template the
	// one it is saved with, as AddTemplate does for a new template.
	err := helpers.Store(r).UpdateTemplate(template)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   oldTemplate.ProjectID,
		ObjectType:  db.EventTemplate,
		ObjectID:    oldTemplate.ID,
		Description: fmt.Sprintf("Template ID %d updated", template.ID),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateUpdate,
		Target:    audit.ResourceTarget(audit.TargetTemplate, oldTemplate.ID, template.Name),
		ProjectID: oldTemplate.ProjectID,
		Metadata:  audit.TemplateMetadata{App: string(template.App)},
	})

	w.WriteHeader(http.StatusNoContent)
}

// RemoveTemplate deletes a template from the database
func RemoveTemplate(w http.ResponseWriter, r *http.Request) {
	tpl := helpers.GetFromContext(r, "template").(db.Template)

	err := helpers.Store(r).DeleteTemplate(tpl.ProjectID, tpl.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogDelete, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   tpl.ProjectID,
		ObjectType:  db.EventTemplate,
		ObjectID:    tpl.ID,
		Description: fmt.Sprintf("Template ID %d deleted", tpl.ID),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateDelete,
		Target:    audit.ResourceTarget(audit.TargetTemplate, tpl.ID, tpl.Name),
		ProjectID: tpl.ProjectID,
	})

	w.WriteHeader(http.StatusNoContent)
}

func SetTemplateInventory(w http.ResponseWriter, r *http.Request) {
	tpl := helpers.GetFromContext(r, "template").(db.Template)
	inv := helpers.GetFromContext(r, "inventory").(db.Inventory)

	if !tpl.App.HasInventoryType(inv.Type) {
		helpers.WriteErrorStatus(w, "Inventory type is not supported for this template", http.StatusBadRequest)
		return
	}

	if tpl.App.IsTerraform() {
		attached, err := isInventoryAttached(helpers.Store(r), tpl, inv)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		if !attached {
			helpers.WriteError(w, db.ErrInventoryNotAttached)
			return
		}
	}

	// The template and the inventory were read when the request came in, and
	// a detach may have come since: the store checks the attachment again
	// while it holds the template, and writes the default inventory only.
	err := helpers.Store(r).SetTemplateInventory(tpl.ProjectID, tpl.ID, inv.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateSetDefaultInventory,
		Target:    audit.ResourceTarget(audit.TargetTemplate, tpl.ID, tpl.Name),
		ProjectID: tpl.ProjectID,
		Metadata:  audit.TemplateInventoryMetadata{InventoryID: inv.ID},
	})

	w.WriteHeader(http.StatusNoContent)
}

// isInventoryAttached reports whether the template runs with the inventory:
// it owns it, or the inventory is a shared workspace the template is attached
// to.
func isInventoryAttached(store db.Store, tpl db.Template, inv db.Inventory) (bool, error) {
	if inv.TemplateID != nil {
		return *inv.TemplateID == tpl.ID, nil
	}

	if !inv.Shared {
		return false, nil
	}

	return store.IsSharedInventoryAttached(tpl.ProjectID, tpl.ID, inv.ID)
}

// AttachInventory attaches an inventory without an owner to the template. A
// shared workspace stays shared and takes the template next to the ones it
// already has; any other inventory gets the template as its owner.
func AttachInventory(w http.ResponseWriter, r *http.Request) {
	tpl := helpers.GetFromContext(r, "template").(db.Template)
	inv := helpers.GetFromContext(r, "inventory").(db.Inventory)

	if inv.TemplateID != nil {
		helpers.WriteErrorStatus(w, "Inventory is already attached to another template", http.StatusBadRequest)
		return
	}

	if !tpl.App.HasInventoryType(inv.Type) {
		helpers.WriteErrorStatus(w, "Inventory type is not supported for this template", http.StatusBadRequest)
		return
	}

	var err error

	if inv.Shared {
		var attached bool
		attached, err = helpers.Store(r).IsSharedInventoryAttached(tpl.ProjectID, tpl.ID, inv.ID)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		if attached {
			helpers.WriteErrorStatus(w, "Inventory is already attached to this template", http.StatusBadRequest)
			return
		}

		err = helpers.Store(r).AttachSharedInventory(tpl.ProjectID, tpl.ID, inv.ID)
	} else {
		inv.TemplateID = &tpl.ID
		err = helpers.Store(r).UpdateInventory(inv)
	}

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateAttachInventory,
		Target:    audit.ResourceTarget(audit.TargetTemplate, tpl.ID, tpl.Name),
		ProjectID: tpl.ProjectID,
		Metadata:  audit.TemplateInventoryMetadata{InventoryID: inv.ID},
	})

	w.WriteHeader(http.StatusNoContent)
}

func DetachInventory(w http.ResponseWriter, r *http.Request) {
	tpl := helpers.GetFromContext(r, "template").(db.Template)
	inv := helpers.GetFromContext(r, "inventory").(db.Inventory)

	attached, err := isInventoryAttached(helpers.Store(r), tpl, inv)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	if !attached {
		helpers.WriteError(w, db.ErrInventoryNotAttached)
		return
	}

	// A workspace template runs its tasks in the default workspace: without
	// it among its workspaces the template could not start one.
	if tpl.App.IsTerraform() && tpl.InventoryID != nil && *tpl.InventoryID == inv.ID {
		helpers.WriteError(w, db.ErrDefaultWorkspaceDetach)
		return
	}

	// The default above is the one this request has read. Either way the
	// store checks the stored one while it holds the template, so a request
	// that makes the workspace the default meanwhile does not lose it.
	if inv.Shared {
		// A shared workspace leaves this template only; the other templates
		// attached to it keep it.
		err = helpers.Store(r).DetachSharedInventory(tpl.ProjectID, tpl.ID, inv.ID)
		if errors.Is(err, db.ErrNotFound) {
			// Detached by another request since the check above.
			err = db.ErrInventoryNotAttached
		}
	} else {
		// An inventory that leaves its owner is free: another template, or
		// this one again, can take it.
		err = helpers.Store(r).DetachOwnedInventory(tpl.ProjectID, tpl.ID, inv.ID)
	}

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceTemplateDetachInventory,
		Target:    audit.ResourceTarget(audit.TargetTemplate, tpl.ID, tpl.Name),
		ProjectID: tpl.ProjectID,
		Metadata:  audit.TemplateInventoryMetadata{InventoryID: inv.ID},
	})

	w.WriteHeader(http.StatusNoContent)
}

func (c *TemplateController) GetTemplatePerms(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	tpl := helpers.GetFromContext(r, "template").(db.Template)

	perms, err := helpers.Store(r).GetTemplateRoles(project.ID, tpl.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, perms)
}

func (c *TemplateController) AddTemplatePerm(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)

	var perm db.TemplateRolePerm
	if !helpers.Bind(w, r, &perm) {
		return
	}
	if perm.Permissions&^db.TemplateGrantPermissions != 0 {
		helpers.WriteErrorStatus(w, "Permissions are not template permissions", http.StatusBadRequest)
		return
	}
	// A verb on a template includes seeing it.
	if perm.Permissions != 0 {
		perm.Permissions |= db.CanReadProject
	}

	role, err := helpers.Store(r).GetProjectOrSharedRoleBySlug(template.ProjectID, perm.RoleSlug)
	if errors.Is(err, db.ErrNotFound) {
		helpers.WriteErrorStatus(w, "Role does not exist in this project", http.StatusBadRequest)
		return
	}
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	perm.RoleID = role.ID
	perm.ProjectID = template.ProjectID
	perm.TemplateID = template.ID

	newPerm, err := c.templateRepo.CreateTemplateRole(perm)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	newPerm.RoleSlug = role.Slug

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.IAMTemplatePermissionCreate,
		Target:    &audit.Target{Type: audit.TargetTemplatePermission, ID: strconv.Itoa(newPerm.ID)},
		ProjectID: template.ProjectID,
		Metadata: audit.TemplatePermissionMetadata{
			TemplateID:  template.ID,
			Role:        audit.NewRoleRef(role),
			Permissions: audit.PermissionNames(newPerm.Permissions),
		},
	})

	helpers.WriteJSON(w, http.StatusCreated, newPerm)
}

func (c *TemplateController) UpdateTemplatePerm(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)
	permID, ok := helpers.GetIntParamOrAbort("perm_id", w, r)
	if !ok {
		return
	}

	var perm db.TemplateRolePerm
	if !helpers.Bind(w, r, &perm) {
		return
	}
	if perm.Permissions&^db.TemplateGrantPermissions != 0 {
		helpers.WriteErrorStatus(w, "Permissions are not template permissions", http.StatusBadRequest)
		return
	}
	// A verb on a template includes seeing it.
	if perm.Permissions != 0 {
		perm.Permissions |= db.CanReadProject
	}

	perm.ID = permID
	perm.ProjectID = template.ProjectID
	perm.TemplateID = template.ID

	// The update changes only permissions, so the role comes from the stored grant.
	stored, err := c.templateRepo.GetTemplateRole(template.ProjectID, template.ID, permID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	if err = c.templateRepo.UpdateTemplateRole(perm); err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.IAMTemplatePermissionUpdate,
		Target:    &audit.Target{Type: audit.TargetTemplatePermission, ID: strconv.Itoa(permID)},
		ProjectID: template.ProjectID,
		Metadata: audit.TemplatePermissionMetadata{
			TemplateID:  template.ID,
			Role:        audit.NewRoleRef(db.Role{ID: stored.RoleID, Slug: stored.RoleSlug}),
			Permissions: audit.PermissionNames(perm.Permissions),
		},
	})

	w.WriteHeader(http.StatusNoContent)
}

func (c *TemplateController) DeleteTemplatePerm(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)
	permID, ok := helpers.GetIntParamOrAbort("perm_id", w, r)
	if !ok {
		return
	}

	err := c.templateRepo.DeleteTemplateRole(template.ProjectID, template.ID, permID)
	if errors.Is(err, db.ErrNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.IAMTemplatePermissionDelete,
		Target:    &audit.Target{Type: audit.TargetTemplatePermission, ID: strconv.Itoa(permID)},
		ProjectID: template.ProjectID,
		Metadata:  audit.TemplatePermissionMetadata{TemplateID: template.ID},
	})

	w.WriteHeader(http.StatusNoContent)
}

func (c *TemplateController) GetTemplatePerm(w http.ResponseWriter, r *http.Request) {
	template := helpers.GetFromContext(r, "template").(db.Template)
	permID, ok := helpers.GetIntParamOrAbort("perm_id", w, r)
	if !ok {
		return
	}

	perm, err := c.templateRepo.GetTemplateRole(template.ProjectID, template.ID, permID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, perm)
}
