package projects

import (
	"net/http"
	"strconv"

	log "github.com/sirupsen/logrus"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
)

// integrationHistoryProOnly is the 403 body when the history is read without the
// integration_history feature; the web client shows it as is.
const integrationHistoryProOnly = "The integration call history is only available for PRO users."

// IntegrationCallController serves the integration call history, a Pro feature. Calls are
// recorded whatever the plan, so an upgrade shows the history that is already there.
type IntegrationCallController struct {
	pro proFeatureGate
}

func NewIntegrationCallController(subscription pro_interfaces.SubscriptionService) *IntegrationCallController {
	return &IntegrationCallController{pro: newProFeatureGate(subscription)}
}

// historyAllowed lets the request through only with the integration_history feature. The answer
// is written on refusal (403 without the feature, 500 when the plan cannot be read); like the
// other plan refusals this records no audit deny event.
func (c *IntegrationCallController) historyAllowed(w http.ResponseWriter, r *http.Request, project db.Project) bool {
	features, err := c.pro.features(helpers.UserFromContext(r))
	if err != nil {
		log.WithFields(log.Fields{
			"context":    "integrations",
			"project_id": project.ID,
		}).WithError(err).Error("Failed to read the subscription plan")
		helpers.WriteErrorStatus(w, "Failed to read the subscription plan", http.StatusInternalServerError)
		return false
	}
	if !features.IntegrationHistory {
		helpers.WriteErrorStatus(w, integrationHistoryProOnly, http.StatusForbidden)
		return false
	}
	return true
}

// GetIntegrationCalls returns a page of the project's integration call history,
// newest first. The history is project-wide on purpose: an alias or an
// integration can be deleted and its past calls must stay visible. The optional
// `alias` and `integration_id` query parameters filter the list, `count` and
// `before` page it, and X-Has-Next reports whether older calls exist.
func (c *IntegrationCallController) GetIntegrationCalls(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	if !c.historyAllowed(w, r, project) {
		return
	}

	query := r.URL.Query()

	// The same keyset cursor the task history uses: `count` capped, `before` cursor.
	params, pageSize := parseTasksPageParams(query, helpers.QueryParams(r.URL))

	var integrationID *int
	if str := query.Get("integration_id"); str != "" {
		id, err := strconv.Atoi(str)
		if err != nil {
			helpers.WriteErrorStatus(w, "Invalid integration_id", http.StatusBadRequest)
			return
		}
		integrationID = &id
	}

	calls, err := helpers.Store(r).GetIntegrationCalls(project.ID, params, query.Get("alias"), integrationID, false)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	hasNext := len(calls) > pageSize
	if hasNext {
		calls = calls[:pageSize]
	}

	w.Header().Set("X-Has-Next", strconv.FormatBool(hasNext))
	helpers.WriteJSON(w, http.StatusOK, calls)
}

// GetIntegrationCall returns one call of the project's integration history,
// with the request body the list leaves out.
func (c *IntegrationCallController) GetIntegrationCall(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	if !c.historyAllowed(w, r, project) {
		return
	}

	callID, ok := helpers.GetIntParamOrAbort("call_id", w, r)
	if !ok {
		return
	}

	call, err := helpers.Store(r).GetIntegrationCall(project.ID, callID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, call)
}
