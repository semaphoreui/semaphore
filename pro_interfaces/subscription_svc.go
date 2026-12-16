package pro_interfaces

import "time"

// SubscriptionState is the state of a license. The value comes from the "state" claim of the
// subscription token, so a token may carry a state that is not listed here; only
// SubscriptionStateActive unlocks the paid features.
type SubscriptionState string

const (
	SubscriptionStateNone    SubscriptionState = ""
	SubscriptionStateActive  SubscriptionState = "active"
	SubscriptionStateExpired SubscriptionState = "expired"
)

type SubscriptionToken struct {
	Company   string            `json:"company,omitempty"`
	State     SubscriptionState `json:"state"`
	Key       string            `json:"key"`
	Plan      string            `json:"plan"`
	Users     int               `json:"users"`
	ExpiresAt time.Time         `json:"expiresAt"`
	Nodes     int               `json:"nodes,omitempty"`
	UIs       int               `json:"uis,omitempty"`
}

func (t *SubscriptionToken) Validate() error {
	return nil
}

type SubscriptionService interface {
	HasActiveSubscription() bool
	CanAddProUser() (ok bool, err error)
	CanAddRunner() (ok bool, err error)
	CanAddTerraformHTTPBackend() (ok bool, err error)
	StartValidationCron()
	GetToken() (res SubscriptionToken, err error)
}
