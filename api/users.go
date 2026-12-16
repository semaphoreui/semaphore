package api

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	"github.com/semaphoreui/semaphore/util"
)

type UsersController struct {
	subscriptionService pro_interfaces.SubscriptionService
	log                 *log.Entry
}

func NewUsersController(subscriptionService pro_interfaces.SubscriptionService) *UsersController {
	return &UsersController{
		subscriptionService: subscriptionService,
		log:                 log.WithField("context", "api.users"),
	}
}

type minimalUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func (c *UsersController) GetUsers(w http.ResponseWriter, r *http.Request) {
	currentUser := helpers.GetFromContext(r, "user").(*db.User)
	users, err := helpers.Store(r).GetUsers(db.RetrieveQueryParams{
		Filter: r.URL.Query().Get("s"),
	})

	if err != nil {
		panic(err)
	}

	// Everyone may look members up by name; the details are for those who manage users.
	managesUsers, err := hasGlobalPermission(r, currentUser, db.CanManageGlobalUsers)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	if managesUsers {
		helpers.WriteJSON(w, http.StatusOK, users)
	} else {
		var result = make([]minimalUser, 0)

		for _, user := range users {
			result = append(result, minimalUser{
				ID:       user.ID,
				Name:     user.Name,
				Username: user.Username,
			})
		}

		helpers.WriteJSON(w, http.StatusOK, result)
	}
}

func (c *UsersController) AddUser(w http.ResponseWriter, r *http.Request) {
	var user db.UserWithPwd
	if !helpers.Bind(w, r, &user) {
		return
	}

	// The route requires CanManageGlobalUsers; the admin and Pro flags stay with admins, so that a user
	// manager cannot create an account more powerful than their own.
	editor := helpers.GetFromContext(r, "user").(*db.User)
	if !editor.Admin && (user.Admin || user.Pro) {
		c.log.WithField("editor", editor.Username).Debug("Not permitted to create admin or Pro users")
		helpers.RecordDenied(r, "admin", 0)
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if user.Pro {
		ok, err := c.subscriptionService.CanAddProUser()

		if err != nil {
			c.log.WithError(err).Error("Failed to check Pro user limit")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if !ok {
			helpers.WriteErrorStatus(
				w,
				"You have reached the limit of Pro users for your subscription.",
				http.StatusForbidden,
			)
			return
		}
	}

	var err error
	var newUser db.User

	if user.External {
		newUser, err = helpers.Store(r).CreateUserWithoutPassword(user.User)
	} else {
		newUser, err = helpers.Store(r).CreateUser(user)
	}

	if err != nil {
		c.log.WithError(err).WithField("username", user.Username).Error("Failed to create user")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:     audit.IAMUserCreate,
		Target:   audit.UserTarget(newUser.ID, newUser.Username),
		Metadata: audit.UserCreateMetadata{Admin: newUser.Admin, Pro: newUser.Pro, External: newUser.External},
	})

	helpers.WriteJSON(w, http.StatusCreated, newUser)
}
func (c *UsersController) ReadonlyUserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := helpers.GetIntParamOrAbort("user_id", w, r)

		if !ok {
			return
		}

		user, err := helpers.Store(r).GetUser(userID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		editor := helpers.GetFromContext(r, "user").(*db.User)

		mayManage, err := userMayManageUser(r, editor, user)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		if !mayManage && editor.ID != user.ID {
			user = db.User{
				ID:       user.ID,
				Username: user.Username,
				Name:     user.Name,
			}
		}

		r = helpers.SetContextValue(r, "_user", user)
		next.ServeHTTP(w, r)
	})
}

func (c *UsersController) GetUserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := helpers.GetIntParamOrAbort("user_id", w, r)

		if !ok {
			return
		}

		user, err := helpers.Store(r).GetUser(userID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		editor := helpers.GetFromContext(r, "user").(*db.User)

		mayManage, err := userMayManageUser(r, editor, user)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		if !mayManage && editor.ID != user.ID {
			c.log.WithFields(log.Fields{
				"editor":  editor.Username,
				"user_id": user.ID,
			}).Debug("Not permitted to access another user")
			// Reads of another user are not audited, attempts to change them are.
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				helpers.RecordDenied(r, "admin", 0)
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		r = helpers.SetContextValue(r, "_user", user)
		next.ServeHTTP(w, r)
	})
}

// userUpdateRequest is the body of PUT /users/{user_id}. CurrentPwd is read only when the body also carries
// a new password, see allowPasswordChange.
type userUpdateRequest struct {
	db.UserWithPwd
	CurrentPwd string `json:"current_password"`
}

func (c *UsersController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	oldTargetUser := helpers.GetFromContext(r, "_user").(db.User)
	editor := helpers.GetFromContext(r, "user").(*db.User)

	var req userUpdateRequest
	if !helpers.Bind(w, r, &req) {
		return
	}
	targentUser := req.UserWithPwd

	if !editor.Admin && (targentUser.Pro && !oldTargetUser.Pro) {
		c.log.WithFields(log.Fields{
			"editor":  editor.Username,
			"user_id": oldTargetUser.ID,
		}).Debug("Not permitted to mark users as Pro")
		helpers.RecordDenied(r, "admin", 0)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if targentUser.Pro && !oldTargetUser.Pro {
		ok, err := c.subscriptionService.CanAddProUser()

		if err != nil {
			c.log.WithError(err).Error("Failed to check Pro user limit")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if !ok {
			helpers.WriteErrorStatus(
				w,
				"You have reached the limit of Pro users for your subscription.",
				http.StatusForbidden,
			)
			return
		}
	}

	// GetUserMiddleware let the editor in: an admin, a user manager allowed to touch this user, or the user.
	if editor.ID == oldTargetUser.ID && oldTargetUser.Admin != targentUser.Admin {
		c.log.WithField("editor", editor.Username).Debug("Not permitted to change own admin status")
		helpers.RecordDenied(r, "admin", 0)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Only an admin hands out the admin flag.
	if !editor.Admin && oldTargetUser.Admin != targentUser.Admin {
		c.log.WithField("editor", editor.Username).Debug("Not permitted to change the admin flag")
		helpers.RecordDenied(r, "admin", 0)
		w.WriteHeader(http.StatusForbidden)
		return
	}

	if oldTargetUser.External && oldTargetUser.Username != targentUser.Username {
		c.log.WithField("user_id", oldTargetUser.ID).Debug("Username is not editable for external users")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// The password column is also written by POST /users/{user_id}/password; both routes apply one rule.
	if targentUser.Pwd != "" && !c.allowPasswordChange(w, r, editor, oldTargetUser, req.CurrentPwd) {
		return
	}

	meta := userUpdateMetadata(oldTargetUser, targentUser)
	targentUser.ID = oldTargetUser.ID
	if err := helpers.Store(r).UpdateUser(targentUser); err != nil {
		if errors.Is(err, db.ErrInvalidOperation) {
			helpers.WriteError(w, err)
			return
		}
		c.log.WithError(err).WithField("user_id", oldTargetUser.ID).Error("Failed to update user")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:     audit.IAMUserUpdate,
		Target:   audit.UserTarget(oldTargetUser.ID, targentUser.Username),
		Metadata: meta,
	})
	if targentUser.Pwd != "" {
		passwordKind := audit.IAMUserPasswordAdminReset
		if editor.ID == oldTargetUser.ID {
			passwordKind = audit.IAMUserPasswordChange
		}
		helpers.Audit(r).Record(r.Context(), audit.Event{Kind: passwordKind, Target: audit.UserTarget(oldTargetUser.ID, targentUser.Username)})
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *UsersController) UpdateUserPassword(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)
	editor := helpers.GetFromContext(r, "user").(*db.User)

	var pwd struct {
		Pwd        string `json:"password"`
		CurrentPwd string `json:"current_password"`
	}

	if !helpers.Bind(w, r, &pwd) {
		return
	}

	if !c.allowPasswordChange(w, r, editor, user, pwd.CurrentPwd) {
		return
	}

	if err := helpers.Store(r).SetUserPassword(user.ID, pwd.Pwd); err != nil {
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to set user password")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	passwordKind := audit.IAMUserPasswordAdminReset
	if editor.ID == user.ID {
		passwordKind = audit.IAMUserPasswordChange
	}
	helpers.Audit(r).Record(r.Context(), audit.Event{Kind: passwordKind, Target: audit.UserTarget(user.ID, user.Username)})

	w.WriteHeader(http.StatusNoContent)
}

// allowPasswordChange reports whether editor may give target a new password. When it does not, it has
// already answered the request. Every handler that writes a password calls it before the write, so that
// sibling routes cannot drift apart (GHSA-3gg5-457g-m9cg).
//
// CWE-620: a user changing their own password must give the current one, so that a stolen session or API
// token can't be turned into the account's credential. This holds for admins too. An editor resetting
// someone else's password is exempt: GetUserMiddleware only admits editors who may manage that user, and
// they can't know the password. External users have no local password to change.
func (c *UsersController) allowPasswordChange(
	w http.ResponseWriter,
	r *http.Request,
	editor *db.User,
	target db.User,
	currentPwd string,
) bool {
	if target.External {
		c.log.WithField("user_id", target.ID).Debug("Password is not editable for external users")
		w.WriteHeader(http.StatusBadRequest)
		return false
	}

	if editor.ID != target.ID {
		return true
	}

	if err := bcrypt.CompareHashAndPassword([]byte(target.Password), []byte(currentPwd)); err != nil {
		c.log.WithField("user_id", target.ID).Debug("Current password does not match")
		helpers.Audit(r).Record(r.Context(), audit.Event{
			Kind:    audit.IAMUserPasswordChange,
			Outcome: audit.OutcomeFailure,
			Reason:  audit.ReasonInvalidCurrentPassword,
			Target:  audit.UserTarget(target.ID, target.Username),
		})
		helpers.WriteErrorStatus(w, "Current password is incorrect", http.StatusBadRequest)
		return false
	}

	return true
}

func (c *UsersController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)

	if err := helpers.Store(r).DeleteUser(user.ID); err != nil {
		if errors.Is(err, db.ErrInvalidOperation) {
			helpers.WriteError(w, err)
			return
		}
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to delete user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{Kind: audit.IAMUserDelete, Target: audit.UserTarget(user.ID, user.Username)})

	if err := helpers.Store(r).DeleteOptions(fmt.Sprintf("user%d", user.ID)); err != nil {
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to delete options of removed user")
	}

	w.WriteHeader(http.StatusNoContent)
}

func (c *UsersController) GetUserIdentities(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)

	identities, err := helpers.Store(r).GetUserExternalIdentities(user.ID)
	if err != nil {
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to get user identities")
		helpers.WriteErrorStatus(w, "Failed to get identities", http.StatusInternalServerError)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, identities)
}

func (c *UsersController) DeleteUserIdentity(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)
	idType := mux.Vars(r)["type"]
	provider := mux.Vars(r)["provider"]

	if idType != db.IdentityTypeLdap && idType != db.IdentityTypeOidc {
		helpers.WriteErrorStatus(w, "Invalid identity type", http.StatusBadRequest)
		return
	}

	identities, err := helpers.Store(r).GetUserExternalIdentities(user.ID)
	if err != nil {
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to get user identities")
		helpers.WriteErrorStatus(w, "Failed to delete identity", http.StatusInternalServerError)
		return
	}
	// Only block unlinking when the requested identity exists and it is the last one.
	targetExists := false
	for _, identity := range identities {
		if identity.Type == idType && identity.Provider == provider {
			targetExists = true
			break
		}
	}
	if user.External && targetExists && len(identities) <= 1 {
		helpers.WriteErrorStatus(w, errCannotUnlinkLastIdentity.Error(), http.StatusConflict)
		return
	}

	err = helpers.Store(r).DeleteExternalIdentity(user.ID, idType, provider)
	if errors.Is(err, db.ErrNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		c.log.WithError(err).WithField("user_id", user.ID).Error("Failed to delete user identity")
		helpers.WriteErrorStatus(w, "Failed to delete identity", http.StatusInternalServerError)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:     audit.IAMExternalIdentityUnlink,
		Target:   audit.UserTarget(user.ID, user.Username),
		Metadata: audit.AuthMethodMetadata{Method: idType, Provider: provider},
	})

	w.WriteHeader(http.StatusNoContent)
}

func (c *UsersController) TotpQr(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)

	if user.Totp == nil {
		helpers.WriteErrorStatus(w, "TOTP not enabled", http.StatusNotFound)
		return
	}

	key, err := otp.NewKeyFromURL(user.Totp.URL)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	image, err := key.Image(256, 256)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	var buf bytes.Buffer
	err = png.Encode(&buf, image)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	pngBytes := buf.Bytes()

	helpers.Audit(r).Record(r.Context(), audit.Event{Kind: audit.IAMMFAViewQR, Target: audit.UserTarget(user.ID, user.Username)})

	w.Header().Add("Content-Type", "image/png")
	_, _ = w.Write(pngBytes)
}

func (c *UsersController) EnableTotp(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)

	if !util.Config.Mfa.Totp.Enabled {
		helpers.WriteErrorStatus(w, "TOTP not enabled", http.StatusBadRequest)
		return
	}

	if user.Totp != nil {
		helpers.WriteErrorStatus(w, "TOTP already enabled", http.StatusBadRequest)
		return
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Semaphore",
		AccountName: user.Email,
	})

	if err != nil {
		c.log.WithError(err).WithFields(log.Fields{"user_id": user.ID}).Error("Failed to generate TOTP key")
		http.Error(w, "Error generating key", http.StatusInternalServerError)
		return
	}

	var code, hash string

	if util.Config.Mfa.Totp.AllowRecovery {
		code, hash, err = util.GenerateRecoveryCode()
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
	}

	newTotp, err := helpers.Store(r).AddTotpVerification(user.ID, key.URL(), hash)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	newTotp.RecoveryCode = code

	helpers.Audit(r).Record(r.Context(), audit.Event{Kind: audit.IAMMFAEnable, Target: audit.UserTarget(user.ID, user.Username)})

	helpers.WriteJSON(w, http.StatusOK, newTotp)
}

func (c *UsersController) DisableTotp(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "_user").(db.User)
	if user.Totp == nil {
		helpers.WriteErrorStatus(w, "TOTP not enabled", http.StatusBadRequest)
		return
	}

	totpID, ok := helpers.GetIntParamOrAbort("totp_id", w, r)
	if !ok {
		return
	}

	err := helpers.Store(r).DeleteTotpVerification(user.ID, totpID)
	if errors.Is(err, db.ErrNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{Kind: audit.IAMMFADisable, Target: audit.UserTarget(user.ID, user.Username)})

	w.WriteHeader(http.StatusNoContent)
}

func userUpdateMetadata(before db.User, after db.UserWithPwd) audit.UserUpdateMetadata {
	meta := audit.UserUpdateMetadata{Fields: []string{}}
	if before.Username != after.Username {
		meta.Fields = append(meta.Fields, "username")
	}
	if before.Name != after.Name {
		meta.Fields = append(meta.Fields, "name")
	}
	if before.Email != after.Email {
		meta.Fields = append(meta.Fields, "email")
	}
	if before.Alert != after.Alert {
		meta.Fields = append(meta.Fields, "alert")
	}
	if before.Admin != after.Admin {
		meta.Fields = append(meta.Fields, "admin")
		meta.Admin = &audit.BoolChange{Old: before.Admin, New: after.Admin}
	}
	if before.Pro != after.Pro {
		meta.Fields = append(meta.Fields, "pro")
		meta.Pro = &audit.BoolChange{Old: before.Pro, New: after.Pro}
	}
	if after.Pwd != "" {
		meta.Fields = append(meta.Fields, "password")
	}
	return meta
}
