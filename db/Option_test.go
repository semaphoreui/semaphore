package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsSubscriptionOption(t *testing.T) {
	tests := []struct {
		key  string
		want bool
	}{
		{"subscription_key", true},
		{"subscription_token", true},
		{"Subscription_Key", true},
		{"SUBSCRIPTION_TOKEN", true},
		{"subscription", false},
		{"subscription_key.extra", false},
		{"user1.subscription_key", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			assert.Equal(t, tt.want, IsSubscriptionOption(tt.key))
		})
	}
}
