package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// allowedUserOptionKeys lists the suffixes a user is allowed to store via the
// per-user options API. The handler always namespaces them with the user ID.
var allowedUserOptionKeys = map[string]bool{
	"lang":                    true,
	"nav.unpinnedItems":       true,
	db.UserOptionWhatsNewSeen: true,
}

// whatsNewSeenValueRE is the only shape the value of db.UserOptionWhatsNewSeen may have: a
// JSON string holding a release as "major.minor". The same key is written by the server when
// a user is created, and the interface compares the two as numbers.
var whatsNewSeenValueRE = regexp.MustCompile(`^"\d{1,4}\.\d{1,4}"$`)

// validateUserOptionValue checks the value of an allowed key. Every value must be valid JSON;
// a key with a fixed format is checked against it as well, so that nothing else can be stored
// under it.
func validateUserOptionValue(key, value string) error {
	if !json.Valid([]byte(value)) {
		return fmt.Errorf("user option value must be valid JSON")
	}

	if key == db.UserOptionWhatsNewSeen && !whatsNewSeenValueRE.MatchString(value) {
		return fmt.Errorf("%s must be a release as a JSON string, for example \"2.21\"", key)
	}

	return nil
}

func getUserOptions(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)
	prefix := fmt.Sprintf("user%d.", user.ID)

	all, err := helpers.Store(r).GetOptions(db.RetrieveQueryParams{Filter: fmt.Sprintf("user%d", user.ID)})
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Can not get user options",
		})
		return
	}

	res := map[string]string{}
	for k, v := range all {
		res[strings.TrimPrefix(k, prefix)] = v
	}

	helpers.WriteJSON(w, http.StatusOK, res)
}

func setUserOption(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	var opt db.Option
	if !helpers.Bind(w, r, &opt) {
		return
	}

	if !allowedUserOptionKeys[opt.Key] {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "unknown user option key",
		})
		return
	}

	if err := validateUserOptionValue(opt.Key, opt.Value); err != nil {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	err := helpers.Store(r).SetOption(db.UserOptionKey(user.ID, opt.Key), opt.Value)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Can not set user option",
		})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, opt)
}
