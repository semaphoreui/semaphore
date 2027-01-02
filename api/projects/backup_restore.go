package projects

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/semaphoreui/semaphore/util"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	proFeatures "github.com/semaphoreui/semaphore/pro/pkg/features"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	projectService "github.com/semaphoreui/semaphore/services/project"
	log "github.com/sirupsen/logrus"
)

// BackupController serves project backup/restore. Workflows live outside
// db.Store (Pro feature, see db.WorkflowManager), so the workflow store is
// injected and threaded into the backup/restore routines. A restore creates
// integrations too, so it is held to the same license check as the
// integrations API (see IntegrationController).
type BackupController struct {
	workflowStore db.WorkflowManager
	pro           proFeatureGate
	// The runners of this build can run tasks in execution environments.
	containerExecutors bool
}

func NewBackupController(workflowStore db.WorkflowManager, subscription pro_interfaces.SubscriptionService) *BackupController {
	return &BackupController{
		workflowStore:      workflowStore,
		pro:                newProFeatureGate(subscription),
		containerExecutors: proFeatures.ContainerExecutors(),
	}
}

// workflowIntegrationsAllowed refuses, before anything is created, a backup
// holding an integration or a schedule that starts a workflow when the user
// lacks the matching feature (workflow_integrations_management,
// workflow_schedules_management). The answer is written on refusal.
func (c *BackupController) workflowIntegrationsAllowed(w http.ResponseWriter, r *http.Request, user *db.User, backup *projectService.BackupFormat) bool {
	integrationRunsWorkflow := false
	for _, integration := range backup.Integration {
		if integration.Workflow != nil {
			integrationRunsWorkflow = true
			break
		}
	}
	scheduleRunsWorkflow := false
	for _, schedule := range backup.Schedules {
		if schedule.Workflow != nil {
			scheduleRunsWorkflow = true
			break
		}
	}
	if !integrationRunsWorkflow && !scheduleRunsWorkflow {
		return true
	}

	features, err := c.pro.features(user)
	if err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("Failed to read the subscription plan")
		helpers.WriteErrorStatus(w, "Failed to read the subscription plan", http.StatusInternalServerError)
		return false
	}
	if integrationRunsWorkflow && !features.WorkflowIntegrationsManagement {
		helpers.WriteErrorStatus(w, workflowIntegrationsProOnly, http.StatusForbidden)
		return false
	}
	if scheduleRunsWorkflow && !features.WorkflowSchedulesManagement {
		helpers.WriteErrorStatus(w, workflowSchedulesProOnly, http.StatusForbidden)
		return false
	}
	return true
}

// executionEnvironmentsAllowed refuses, before anything is created, a backup with execution
// environments when the user lacks the feature, like the API of the environments does. The images of
// an older file count too: they become environments. A build without container executors has no
// plan to sell, so the backup is restored there, and a task with an environment fails until its
// template refuses it. The answer is written on refusal.
func (c *BackupController) executionEnvironmentsAllowed(w http.ResponseWriter, user *db.User, backup *projectService.BackupFormat) bool {
	if !c.containerExecutors || len(backup.ExecutionEnvironments) == 0 {
		return true
	}

	features, err := c.pro.features(user)
	if err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("Failed to read the subscription plan")
		helpers.WriteErrorStatus(w, "Failed to read the subscription plan", http.StatusInternalServerError)
		return false
	}
	if !features.ExecutionEnvironments {
		helpers.WriteErrorStatus(w, "The backup has execution environments, and they are not available in your plan", http.StatusForbidden)
		return false
	}
	return true
}

// workflowGrantsAllowed refuses, before anything is created, a backup holding
// a workflow grant when the user lacks the custom roles feature, like the
// workflow permissions API does. The answer is written on refusal.
func (c *BackupController) workflowGrantsAllowed(w http.ResponseWriter, r *http.Request, user *db.User, backup *projectService.BackupFormat) bool {
	granted := false
	for _, workflow := range backup.Workflows {
		if len(workflow.Roles) > 0 {
			granted = true
			break
		}
	}
	if !granted {
		return true
	}

	features, err := c.pro.features(user)
	if err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("Failed to read the subscription plan")
		helpers.WriteErrorStatus(w, "Failed to read the subscription plan", http.StatusInternalServerError)
		return false
	}
	if !features.CustomRolesManagement {
		helpers.WriteErrorStatus(w, workflowPermsEnterpriseOnly, http.StatusForbidden)
		return false
	}
	return true
}

func (c *BackupController) GetBackup(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	store := helpers.Store(r)

	backup, err := projectService.GetBackup(project.ID, store, c.workflowStore)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	str, err := backup.Marshal()
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceProjectBackupExport,
		Target:    audit.ResourceTarget(audit.TargetProject, project.ID, project.Name),
		ProjectID: project.ID,
	})

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(str))
}

func (c *BackupController) Restore(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	if !user.Admin && !util.Config.NonAdminCanCreateProject {
		log.Warn(user.Username + " is not permitted to restore the project")
		helpers.RecordDenied(r, "admin", 0)
		w.WriteHeader(http.StatusForbidden)
		return
	}

	var backup projectService.BackupFormat

	buf := new(strings.Builder)
	if _, err := io.Copy(buf, r.Body); err != nil {
		log.Error(err)
		helpers.WriteError(w, err)
		return
	}

	str := buf.String()

	if err := backup.Unmarshal(str); err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("failed to unmarshal backup")
		helpers.WriteError(w, err)
		return
	}

	store := helpers.Store(r)

	if err := backup.Verify(); err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("failed to verify backup")
		helpers.WriteErrorStatus(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !c.executionEnvironmentsAllowed(w, user, &backup) {
		return
	}

	if !c.workflowIntegrationsAllowed(w, r, user, &backup) {
		return
	}

	if !c.workflowGrantsAllowed(w, r, user, &backup) {
		return
	}

	p, err := backup.Restore(*user, store, c.workflowStore)
	if err != nil {
		log.WithFields(log.Fields{
			"context": "backup_api",
		}).WithError(err).Error("failed to restore backup")
		if cleanup, ok := errors.AsType[*projectService.CleanupError](err); ok {
			writeCleanupFailure(w, cleanup.Err, cleanup.ProjectID)
			return
		}
		if _, ok := errors.AsType[*common_errors.ValidationError](err); ok {
			helpers.WriteErrorStatus(w, err.Error(), http.StatusBadRequest)
			return
		}
		helpers.WriteError(w, err)
		return
	}

	if len(backup.Schedules) > 0 {
		refreshSchedulePool(r)
	}

	endpointAliases := 0
	for _, endpoint := range backup.Endpoints {
		endpointAliases += len(endpoint.Aliases)
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceProjectBackupRestore,
		Target:    audit.ResourceTarget(audit.TargetProject, p.ID, p.Name),
		ProjectID: p.ID,
		Metadata: audit.BackupRestoreMetadata{Objects: map[string]int{
			"templates":          len(backup.Templates),
			"repositories":       len(backup.Repositories),
			"host_configs":       len(backup.HostConfigs),
			"keys":               len(backup.Keys),
			"views":              len(backup.Views),
			"inventories":        len(backup.Inventories),
			"environments":       len(backup.Environments),
			"endpoints":          len(backup.Endpoints),
			"endpoint_aliases":   endpointAliases,
			"integration_groups": len(backup.IntegrationGroups),
			"integrations":       len(backup.Integration),
			"schedules":          len(backup.Schedules),
			"secret_storages":    len(backup.SecretStorages),
			"roles":              len(backup.Roles),
			"runners":            len(backup.Runners),
			"workflows":          len(backup.Workflows),
		}},
	})

	helpers.WriteJSON(w, http.StatusOK, p)
}
