// Package accounts holds orgs, members, roles, invitations, API keys and the audit log.
package accounts

import "fmt"

// Service is the accounts domain.
type Service struct {
	keySecret     []byte
	providerKeys  Keyring
	ownKeyAllowed func(providerID string) bool
}

// New returns an accounts service with its API key secret, provider keyring and approval check.
func New(keySecret []byte, providerKeys Keyring, ownKeyAllowed func(providerID string) bool) (*Service, error) {
	if len(keySecret) < 32 {
		return nil, fmt.Errorf("accounts: new: %w", ErrWeakKeySecret)
	}

	if providerKeys.current == 0 {
		return nil, fmt.Errorf("accounts: new: %w", ErrInvalidKeyring)
	}

	if ownKeyAllowed == nil {
		return nil, fmt.Errorf("accounts: new: %w", ErrMissingProviderApproval)
	}

	return &Service{keySecret: keySecret, providerKeys: providerKeys, ownKeyAllowed: ownKeyAllowed}, nil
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
