// Package accounts holds orgs, members, roles, invitations, API keys and the audit log.
package accounts

import "fmt"

// Service is the accounts domain.
type Service struct {
	keySecret []byte
}

// New returns an accounts service. keySecret is the HMAC key for API keys.
// A short key still produces hashes, so anything under 32 bytes is refused.
func New(keySecret []byte) (*Service, error) {
	if len(keySecret) < 32 {
		return nil, fmt.Errorf("accounts: new: %w", ErrWeakKeySecret)
	}

	return &Service{keySecret: keySecret}, nil
}

// Role is a member's role in an org. The memberships check allows these values.
type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// Actor is the person making a change and the role they hold in that org.
type Actor struct {
	UserID int64
	Role   Role
}

// atLeast reports whether r is other or a higher role. Owner is highest.
// A role that is not one of the known values is not high enough.
func (r Role) atLeast(other Role) bool {
	return roleRank(r) >= roleRank(other) && roleRank(other) > 0
}

func roleRank(r Role) int {
	switch r {
	case RoleOwner:
		return 3
	case RoleAdmin:
		return 2
	case RoleMember:
		return 1
	default:
		return 0
	}
}

// ParseRole checks a role read from outside the program.
func ParseRole(s string) (Role, error) {
	switch Role(s) {
	case RoleOwner:
		return RoleOwner, nil
	case RoleAdmin:
		return RoleAdmin, nil
	case RoleMember:
		return RoleMember, nil
	default:
		return "", fmt.Errorf("accounts: parse role: %w: %q", ErrInvalidRole, s)
	}
}
