package db

import "time"

// Identity type values stored in user__external_identity.type (varchar(4)).
const (
	IdentityTypeLdap = "ldap"
	IdentityTypeOidc = "oidc"
)

// UserExternalIdentity links a Semaphore user to an identity at an external
// auth provider. Provider is "ldap" or a key of the oidc_providers config map.
// ExternalUID is the provider's stable user ID: the OIDC "sub" claim or the
// LDAP entry DN. Matching by this pair (instead of by email) prevents account
// takeover via reused/unverified emails.
type UserExternalIdentity struct {
	ID          int       `db:"id" json:"id"`
	UserID      int       `db:"user_id" json:"user_id"`
	Type        string    `db:"type" json:"type"`
	Provider    string    `db:"provider" json:"provider"`
	ExternalUID string    `db:"external_uid" json:"external_uid"`
	Created     time.Time `db:"created" json:"created"`
	// LoginGroups are the groups the provider reported at the last sign-in. Nil when they are not known.
	LoginGroups *StringArrayField `db:"login_groups" json:"groups"`
}
