package util

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatsNewConfig_DefaultIsAll(t *testing.T) {
	var config ConfigType

	_, err := loadEnvironmentToObject(&config)
	require.NoError(t, err)
	require.NoError(t, loadDefaultsToObject(&config))

	require.NotNil(t, config.WhatsNew)
	assert.Equal(t, WhatsNewModeAll, config.WhatsNew.Mode)
	assert.NoError(t, config.WhatsNew.Validate())
}

func TestWhatsNewConfig_ModeFromEnvironment(t *testing.T) {
	t.Setenv("SEMAPHORE_WHATS_NEW_MODE", "off")
	var config ConfigType

	_, err := loadEnvironmentToObject(&config)
	require.NoError(t, err)
	require.NoError(t, loadDefaultsToObject(&config))

	assert.Equal(t, WhatsNewModeOff, config.WhatsNew.Mode)
}

func TestWhatsNewConfig_ModeFromFile(t *testing.T) {
	old := Config
	t.Cleanup(func() { Config = old })
	Config = new(ConfigType)

	decodeConfig(strings.NewReader("whats_new:\n  mode: current_plan\n"), "config.yaml")

	require.NotNil(t, Config.WhatsNew)
	assert.Equal(t, WhatsNewModeCurrentPlan, Config.WhatsNew.Mode)
}

func TestWhatsNewConfig_Validate(t *testing.T) {
	tests := []struct {
		mode  WhatsNewMode
		valid bool
	}{
		{WhatsNewModeAll, true},
		{WhatsNewModeCurrentPlan, true},
		{WhatsNewModeOff, true},
		{"", true},
		{"none", false},
		{"OFF", false},
		{"off ", false},
		{"all,off", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			err := (&WhatsNewConfig{Mode: tt.mode}).Validate()
			if tt.valid {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, "whats_new.mode must be all, current_plan or off")
		})
	}
}

func TestWhatsNewConfig_NilSection(t *testing.T) {
	var config *WhatsNewConfig

	assert.NoError(t, config.Validate())
	assert.Equal(t, WhatsNewModeAll, config.EffectiveMode())
	assert.Equal(t, WhatsNewModeAll, (&WhatsNewConfig{}).EffectiveMode())
	assert.Equal(t, WhatsNewModeOff, (&WhatsNewConfig{Mode: WhatsNewModeOff}).EffectiveMode())
}

func TestValidateConfig_RefusesUnknownWhatsNewMode(t *testing.T) {
	old := Config
	t.Cleanup(func() { Config = old })

	Config = &ConfigType{
		Port:               ":3000",
		Dialect:            DbDriverSQLite,
		GitClientId:        GoGitClientId,
		GitSubmoduleJobs:   4,
		EmailTlsMinVersion: "1.2",
		Auth:               &AuthConfig{},
		Galaxy:             &GalaxyConfig{UpstreamURL: "https://galaxy.ansible.com", CacheMaxBytes: 5 << 30},
		WhatsNew:           &WhatsNewConfig{Mode: WhatsNewModeOff},
	}

	// The rest of the config is valid, so a panic below can only come from whats_new.
	require.NotPanics(t, validateConfig)

	Config.WhatsNew.Mode = "sometimes"
	assert.Contains(t, panicMessage(validateConfig), "whats_new.mode must be all, current_plan or off")
}

// panicMessage runs f and returns the text of its panic, or "" when it does not panic.
func panicMessage(f func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}
