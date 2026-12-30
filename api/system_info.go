package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	proFeatures "github.com/semaphoreui/semaphore/pro/pkg/features"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

type SystemInfoController struct {
	subscriptionService pro_interfaces.SubscriptionService
}

type SystemInfo struct {
	Version string `json:"version"`
	// Release is the release of this build as "major.minor", or "" for a development build
	// whose version is not a release. The interface compares it with the release a user has
	// seen to decide whether to open the "What's new" dialog; a patch does not change it.
	Release string `json:"release"`
	// PlanTier is the edition the active license unlocks: "pro", "enterprise", or "" when
	// there is no active license.
	PlanTier string `json:"plan_tier"`
	// WhatsNewMode is the whats_new.mode setting: "all", "current_plan" or "off".
	WhatsNewMode      string                           `json:"whats_new_mode"`
	WebHost           string                           `json:"web_host"`
	UseRemoteRunner   bool                             `json:"use_remote_runner"`
	AuthMethods       LoginAuthMethods                 `json:"auth_methods"`
	LoginWithPassword bool                             `json:"login_with_password"`
	Features          pro_interfaces.Features          `json:"features"`
	SubscriptionState pro_interfaces.SubscriptionState `json:"subscription_state"`
	GitClient         string                           `json:"git_client"`
	ScheduleTimezone  string                           `json:"schedule_timezone"`
	Teams             *util.TeamsConfig                `json:"teams"`
	Roles             []db.Role                        `json:"roles"`
	BoltdbUsed        bool                             `json:"boltdb_used"`
	JWT               SystemInfoJWT                    `json:"jwt"`
	MCP               SystemInfoMCP                    `json:"mcp"`
	Galaxy            SystemInfoGalaxy                 `json:"galaxy"`
}

// SystemInfoGalaxy tells the WebUI whether the administrator has switched the
// built-in Galaxy server on. Whether the plan has it is features.galaxy_server.
type SystemInfoGalaxy struct {
	Enabled       bool  `json:"enabled"`
	CacheMaxBytes int64 `json:"cache_max_bytes"`
}

// SystemInfoMCP tells the WebUI whether the administrator has switched the
// built-in MCP server on. Whether the user may use it is features.mcp.
type SystemInfoMCP struct {
	Enabled bool `json:"enabled"`
}

// SystemInfoJWT exposes the global JWT configuration for the WebUI.
type SystemInfoJWT struct {
	Enabled bool   `json:"enabled"`
	MaxTTL  string `json:"max_ttl,omitempty"`
}

// planTier reduces the name of a license plan to the edition it unlocks: "enterprise" for an
// Enterprise plan, "pro" for any other plan, "" for no plan. The interface needs the edition
// and not the plan name to decide which features to offer an upgrade for.
func planTier(plan string) string {
	switch {
	case plan == "":
		return ""
	case strings.HasPrefix(plan, "enterprise_"):
		return "enterprise"
	default:
		return "pro"
	}
}

func NewSystemInfoController(subscriptionService pro_interfaces.SubscriptionService) *SystemInfoController {
	return &SystemInfoController{
		subscriptionService,
	}
}

func (c *SystemInfoController) GetSystemInfo(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	var authMethods LoginAuthMethods

	if util.Config.Mfa.Totp.Enabled {
		authMethods.Totp = &LoginTotpAuthMethod{
			AllowRecovery: util.Config.Mfa.Totp.AllowRecovery,
		}
	}

	if util.Config.Mfa.Email.Enabled {
		authMethods.Email = &LoginEmailAuthMethod{}
	}

	timezone := util.Config.Schedule.Timezone

	if timezone == "" {
		timezone = "UTC"
	}

	roles, err := helpers.Store(r).GetSharedRoles()
	if err != nil {
		log.WithFields(log.Fields{
			"context": "system_info",
			"user_id": user.ID,
		}).WithError(err).Error("Failed to get roles")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var plan string

	token, err := c.subscriptionService.GetToken()

	switch {
	case errors.Is(err, db.ErrNotFound):
		plan = ""
	case err != nil:
		log.WithFields(log.Fields{
			"context": "system_info",
			"user_id": user.ID,
		}).WithError(err).Error("Failed to get subscription plan")
		plan = ""
	default:
		if token.State == pro_interfaces.SubscriptionStateExpired {
			plan = ""
		} else {
			plan = token.Plan
		}
	}

	// A development build has no release: the field stays empty and the dialog stays closed.
	release, _ := util.MinorVersion()

	body := SystemInfo{
		Version:           util.Version(),
		Release:           release,
		PlanTier:          planTier(plan),
		WhatsNewMode:      string(util.Config.WhatsNew.EffectiveMode()),
		WebHost:           util.Config.WebHost,
		UseRemoteRunner:   util.Config.IsUseRemoteRunner(),
		AuthMethods:       authMethods,
		LoginWithPassword: !util.Config.PasswordLoginDisable,
		Features:          proFeatures.GetFeatures(user, plan),
		SubscriptionState: token.State,
		GitClient:         util.Config.GitClientId,
		ScheduleTimezone:  timezone,
		Teams:             util.Config.Teams,
		Roles:             roles,
		BoltdbUsed:        util.Config.Dialect == "bolt",
		JWT: SystemInfoJWT{
			Enabled: util.Config.JWT.Enabled,
			MaxTTL:  util.Config.JWT.MaxTTL,
		},
		MCP: SystemInfoMCP{
			Enabled: util.MCPEnabled(),
		},
		Galaxy: SystemInfoGalaxy{
			Enabled:       util.Config.Galaxy.Enabled,
			CacheMaxBytes: util.Config.Galaxy.CacheMaxBytes,
		},
	}

	helpers.WriteJSON(w, http.StatusOK, body)
}
