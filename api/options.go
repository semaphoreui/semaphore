package api

import (
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
)

// setOption and getOptions sit under systemAPI: globalPermissionMiddleware(db.CanManageGlobalSystem) has already
// admitted the caller (an admin or a holder of a global role with that permission), so neither re-checks the
// admin flag.
//
// The subscription options are the exception: they belong to CanManageGlobalSubscription, so a system manager
// without it neither changes nor reads them here. Otherwise /options would be a way around /subscription.
func setOption(w http.ResponseWriter, r *http.Request) {
	var option db.Option
	if !helpers.Bind(w, r, &option) {
		return
	}

	// A key outside this format may still be the subscription row for the database: MySQL ignores accents and
	// trailing spaces when it compares keys.
	if err := db.ValidateOptionKey(option.Key); err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid option key",
		})
		return
	}

	if db.IsSubscriptionOption(option.Key) {
		user := helpers.GetFromContext(r, "user").(*db.User)
		allowed, err := hasGlobalPermission(r, user, db.CanManageGlobalSubscription)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		if !allowed {
			helpers.RecordDenied(r, globalPermissionName(db.CanManageGlobalSubscription), 0)
			w.WriteHeader(http.StatusForbidden)
			return
		}
	}

	err := helpers.Store(r).SetOption(option.Key, option.Value)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Can not set option",
		})
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:     audit.SystemSettingsUpdate,
		Metadata: audit.SettingsMetadata{Keys: []string{audit.TruncateName(option.Key, audit.MaxNameBytes)}},
	})

	helpers.WriteJSON(w, http.StatusOK, option)
}

func getOptions(w http.ResponseWriter, r *http.Request) {
	options, err := helpers.Store(r).GetOptions(db.RetrieveQueryParams{})
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Can not get options",
		})
		return
	}

	user := helpers.GetFromContext(r, "user").(*db.User)
	allowed, err := hasGlobalPermission(r, user, db.CanManageGlobalSubscription)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	if !allowed {
		for key := range options {
			if db.IsSubscriptionOption(key) {
				delete(options, key)
			}
		}
	}

	helpers.WriteJSON(w, http.StatusOK, options)
}
