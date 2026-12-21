package util

import "fmt"

// WhatsNewMode says what the "What's new" dialog of the web interface does after an upgrade.
type WhatsNewMode string

const (
	// WhatsNewModeAll opens the dialog once for every user and lists the features of every
	// edition.
	WhatsNewModeAll WhatsNewMode = "all"
	// WhatsNewModeCurrentPlan opens the dialog once for every user and lists only the
	// features the installed license includes, with no offer to upgrade.
	WhatsNewModeCurrentPlan WhatsNewMode = "current_plan"
	// WhatsNewModeOff never opens the dialog on its own. A user can still open it by hand.
	WhatsNewModeOff WhatsNewMode = "off"
)

// WhatsNewConfig controls the "What's new" dialog that the web interface shows to a user
// after the server was upgraded to a new minor release.
type WhatsNewConfig struct {
	// What the "What's new" dialog does after an upgrade to a new minor release. `all` opens it once for every user and lists the new features of every edition, with an **Upgrade** button next to the ones the license does not include. `current_plan` opens it once too, but lists only the features the license includes and offers no upgrade. `off` never opens it on its own. In every mode a user can open the dialog by hand from **System Information** or from the version in the user menu.
	Mode WhatsNewMode `json:"mode,omitempty" default:"all" rule:"^(all|current_plan|off)?$" env:"SEMAPHORE_WHATS_NEW_MODE"`
}

// EffectiveMode returns the configured mode. A missing section or an empty value means
// [WhatsNewModeAll], which is also the default the config loader fills in.
func (c *WhatsNewConfig) EffectiveMode() WhatsNewMode {
	if c == nil || c.Mode == "" {
		return WhatsNewModeAll
	}
	return c.Mode
}

// Validate checks the section at config load, so a mistyped mode stops the server at start
// and does not silently fall back to showing the dialog.
func (c *WhatsNewConfig) Validate() error {
	if c == nil {
		return nil
	}
	if err := validate(c); err != nil {
		return fmt.Errorf("whats_new.mode must be all, current_plan or off: %w", err)
	}
	return nil
}
