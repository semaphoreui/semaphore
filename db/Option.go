package db

import (
	"fmt"
	"regexp"
	"strings"
)

// UserOptionWhatsNewSeen is the suffix of the per-user option that holds the newest release
// whose "What's new" dialog the user has dismissed. The value is a JSON string with the
// release as "major.minor", for example "2.21".
const UserOptionWhatsNewSeen = "whatsNew.seenVersion"

// The options that hold the subscription of the instance: the key the owner entered and the token issued
// for it.
const (
	OptionSubscriptionKey   = "subscription_key"
	OptionSubscriptionToken = "subscription_token"
)

type Option struct {
	Key   string `db:"key" json:"key"`
	Value string `db:"value" json:"value"`
}

// IsSubscriptionOption is true for the options only a holder of CanManageGlobalSubscription may read or
// change. The case is ignored because MySQL compares keys that way: "Subscription_Key" is the same row there.
func IsSubscriptionOption(key string) bool {
	return strings.EqualFold(key, OptionSubscriptionKey) || strings.EqualFold(key, OptionSubscriptionToken)
}

func ValidateOptionKey(key string) error {
	m, err := regexp.Match(`^[\w.]+$`, []byte(key))
	if err != nil {
		return err
	}

	if !m {
		return fmt.Errorf("invalid key format")
	}

	return nil
}

// UserOptionKey returns the key of a per-user option in the option table. Every option of a
// user lives under the "user<ID>." prefix, which is what DeleteOptions removes with the user.
func UserOptionKey(userID int, suffix string) string {
	return fmt.Sprintf("user%d.%s", userID, suffix)
}
