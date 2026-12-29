package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixedLicense stands in for the subscription service and answers GetToken with one token
// or one error.
type fixedLicense struct {
	pro_interfaces.SubscriptionService
	token pro_interfaces.SubscriptionToken
	err   error
}

func (l fixedLicense) GetToken() (pro_interfaces.SubscriptionToken, error) {
	return l.token, l.err
}

func TestPlanTier(t *testing.T) {
	tests := []struct {
		plan string
		want string
	}{
		{"", ""},
		{"pro1", "pro"},
		{"pro_personal", "pro"},
		{"pro_team", "pro"},
		{"pro10", "pro"},
		{"custom_acme", "pro"},
		{"enterprise_core", "enterprise"},
		{"enterprise_edge", "enterprise"},
		{"enterprise_scale", "enterprise"},
	}
	for _, tt := range tests {
		t.Run(tt.plan, func(t *testing.T) {
			assert.Equal(t, tt.want, planTier(tt.plan))
		})
	}
}

// systemInfoFields reads the fields the "What's new" dialog depends on from GET /api/info.
// It checks only them: the feature flags differ between the community and the Pro build.
func systemInfoFields(t *testing.T, license pro_interfaces.SubscriptionService) (res struct {
	Version      string `json:"version"`
	Release      string `json:"release"`
	PlanTier     string `json:"plan_tier"`
	WhatsNewMode string `json:"whats_new_mode"`
	Galaxy       struct {
		Enabled bool `json:"enabled"`
	} `json:"galaxy"`
}) {
	t.Helper()

	store := sql.InitConfigCreateTestStore()
	// GetSystemInfo reads these sections; the test config has none of them.
	util.Config.Mfa = &util.MultifactorAuthConfig{Totp: &util.TotpConfig{}, Email: &util.EmailAuthConfig{}}
	util.Config.Schedule = &util.ScheduleConfig{}
	util.Config.JWT = &util.JWTConfig{}
	util.Config.Galaxy = &util.GalaxyConfig{Enabled: true}

	r := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	r = helpers.SetContextValue(r, "store", store)
	r = helpers.SetContextValue(r, "user", &db.User{ID: 1, Admin: true})
	w := httptest.NewRecorder()

	NewSystemInfoController(license).GetSystemInfo(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res
}

func setBuildVersion(t *testing.T, version string) {
	t.Helper()
	old := util.Ver
	util.Ver = version
	t.Cleanup(func() { util.Ver = old })
}

func TestGetSystemInfo_Galaxy(t *testing.T) {
	assert.True(t, systemInfoFields(t, fixedLicense{err: db.ErrNotFound}).Galaxy.Enabled)
}

func TestGetSystemInfo_Release(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{"2.21.0", "2.21"},
		{"2.21.7", "2.21"},
		{"v2.22.0-rc1", "2.22"},
		{"undefined", ""},
		{"feat/new_features_dialog", ""},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			setBuildVersion(t, tt.version)

			info := systemInfoFields(t, fixedLicense{err: db.ErrNotFound})

			assert.Equal(t, tt.want, info.Release)
			assert.Contains(t, info.Version, tt.version, "version keeps the full build version")
		})
	}
}

func TestGetSystemInfo_PlanTier(t *testing.T) {
	tests := []struct {
		name    string
		license fixedLicense
		want    string
	}{
		{"no license", fixedLicense{err: db.ErrNotFound}, ""},
		{"license cannot be read", fixedLicense{err: errors.New("database is down")}, ""},
		{"active Pro", fixedLicense{token: pro_interfaces.SubscriptionToken{State: pro_interfaces.SubscriptionStateActive, Plan: "pro_team"}}, "pro"},
		{"active Enterprise", fixedLicense{token: pro_interfaces.SubscriptionToken{State: pro_interfaces.SubscriptionStateActive, Plan: "enterprise_core"}}, "enterprise"},
		{"expired Enterprise", fixedLicense{token: pro_interfaces.SubscriptionToken{State: pro_interfaces.SubscriptionStateExpired, Plan: "enterprise_core"}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := systemInfoFields(t, tt.license)

			assert.Equal(t, tt.want, info.PlanTier)
		})
	}
}

func TestGetSystemInfo_WhatsNewMode(t *testing.T) {
	t.Run("no section means all", func(t *testing.T) {
		info := systemInfoFields(t, fixedLicense{err: db.ErrNotFound})

		assert.Equal(t, "all", info.WhatsNewMode)
	})

	for _, mode := range []util.WhatsNewMode{util.WhatsNewModeAll, util.WhatsNewModeCurrentPlan, util.WhatsNewModeOff} {
		t.Run(string(mode), func(t *testing.T) {
			store := sql.InitConfigCreateTestStore()
			util.Config.Mfa = &util.MultifactorAuthConfig{Totp: &util.TotpConfig{}, Email: &util.EmailAuthConfig{}}
			util.Config.Schedule = &util.ScheduleConfig{}
			util.Config.JWT = &util.JWTConfig{}
			util.Config.Galaxy = &util.GalaxyConfig{Enabled: true}
			util.Config.WhatsNew = &util.WhatsNewConfig{Mode: mode}

			r := httptest.NewRequest(http.MethodGet, "/api/info", nil)
			r = helpers.SetContextValue(r, "store", store)
			r = helpers.SetContextValue(r, "user", &db.User{ID: 1})
			w := httptest.NewRecorder()

			NewSystemInfoController(fixedLicense{err: db.ErrNotFound}).GetSystemInfo(w, r)

			require.Equal(t, http.StatusOK, w.Code)
			var info struct {
				WhatsNewMode string `json:"whats_new_mode"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &info))
			assert.Equal(t, string(mode), info.WhatsNewMode)
		})
	}
}

func TestGetSystemInfo_MCPEnabled(t *testing.T) {
	for _, tt := range []struct {
		name string
		mcp  *util.MCPConfig
		want bool
	}{
		{"no section", nil, false},
		{"off", &util.MCPConfig{Enabled: false}, false},
		{"on", &util.MCPConfig{Enabled: true}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := sql.InitConfigCreateTestStore()
			util.Config.Mfa = &util.MultifactorAuthConfig{Totp: &util.TotpConfig{}, Email: &util.EmailAuthConfig{}}
			util.Config.Schedule = &util.ScheduleConfig{}
			util.Config.JWT = &util.JWTConfig{}
			util.Config.Galaxy = &util.GalaxyConfig{Enabled: true}
			util.Config.MCP = tt.mcp

			r := httptest.NewRequest(http.MethodGet, "/api/info", nil)
			r = helpers.SetContextValue(r, "store", store)
			r = helpers.SetContextValue(r, "user", &db.User{ID: 1})
			w := httptest.NewRecorder()

			NewSystemInfoController(fixedLicense{err: db.ErrNotFound}).GetSystemInfo(w, r)

			require.Equal(t, http.StatusOK, w.Code)
			var info struct {
				MCP struct {
					Enabled bool `json:"enabled"`
				} `json:"mcp"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &info))
			assert.Equal(t, tt.want, info.MCP.Enabled)
		})
	}
}
