package accounts

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Member is a person in an org.
type Member struct {
	UserID   int64     `db:"user_id"`
	Name     string    `db:"name"`
	Email    string    `db:"email"`
	Role     Role      `db:"role"`
	JoinedAt time.Time `db:"joined_at"`
}

// OrgSummary is an org a user belongs to.
type OrgSummary struct {
	ID   int64
	Name string
	Role Role
}

// Members returns the org's members, owners first and then by join date.
func (s *Service) Members(ctx context.Context, orgID int64) ([]Member, error) {
	var rows []Member
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		rows, err = db.Select[Member](ctx, `
			select users.id as user_id, users.name, users.email, memberships.role, memberships.created_at as joined_at
			from memberships
			join users on users.id = memberships.user_id
			where memberships.org_id = ?
			order by case memberships.role when 'owner' then 0 else 1 end, memberships.created_at, memberships.id`, orgID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: members: %w", err)
	}
	if rows == nil {
		return []Member{}, nil
	}

	return rows, nil
}

// ChangeRole sets userID's role. actor.Role must be at least the new role and
// at least the target's current role. Demoting the last owner is refused.
// A member who already has the role is left unchanged, with no audit row.
func (s *Service) ChangeRole(ctx context.Context, orgID int64, actor Actor, userID int64, role Role) error {
	if !actor.Role.atLeast(role) {
		return fmt.Errorf("accounts: change role: %w", ErrRoleTooHigh)
	}

	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if err := guardMember(ctx, orgID, actor.Role, userID, role != RoleOwner); err != nil {
			return err
		}
		current, err := memberRole(ctx, orgID, userID)
		if err != nil {
			return err
		}
		if current == role {
			return nil
		}

		n, err := execCount(ctx, `
			update memberships set role = ?, updated_at = ? where org_id = ? and user_id = ?`,
			string(role), date.Now(ctx), orgID, userID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotMember
		}

		return record(ctx, orgID, &actor.UserID, AuditMemberRoleChanged, userID, role)
	})
	if err != nil {
		return fmt.Errorf("accounts: change role: %w", err)
	}

	return nil
}

// RemoveMember deletes the membership and revokes the API keys this user
// created in the org. Removing the last owner is refused. Removing yourself
// uses the same rules and is recorded as leaving.
func (s *Service) RemoveMember(ctx context.Context, orgID int64, actor Actor, userID int64) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if err := guardMember(ctx, orgID, actor.Role, userID, true); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			update api_keys set state = 'revoked', revoked_at = ?
			where org_id = ? and created_by = ? and state = any(?)`, date.Now(ctx), orgID, userID, keyFrom(KeyRevoked)); err != nil {
			return err
		}
		n, err := execCount(ctx, `delete from memberships where org_id = ? and user_id = ?`, orgID, userID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotMember
		}

		action := AuditMemberRemoved
		if actor.UserID == userID {
			action = AuditMemberLeft
		}

		return record(ctx, orgID, &actor.UserID, action, userID, "")
	})
	if err != nil {
		return fmt.Errorf("accounts: remove member: %w", err)
	}

	return nil
}

// Orgs returns the user's orgs, oldest membership first.
// A soft-deleted org or a missing membership is left out.
func (s *Service) Orgs(ctx context.Context, userID int64) ([]OrgSummary, error) {
	ids, err := s.OrgIDs(ctx, userID)
	if err != nil {
		return nil, err
	}

	summaries := make([]OrgSummary, 0, len(ids))
	for _, id := range ids {
		summary, ok, err := orgSummary(ctx, id, userID)
		if err != nil {
			return nil, err
		}
		if ok {
			summaries = append(summaries, summary)
		}
	}

	return summaries, nil
}

// OrgName returns the org's name. A soft-deleted org is not found.
func (s *Service) OrgName(ctx context.Context, orgID int64) (string, error) {
	var name string
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		name, err = db.SelectOne[string](ctx, "select name from orgs where id = ? and deleted_at is null", orgID)

		return err
	})
	if err != nil {
		return "", fmt.Errorf("accounts: org name: %w", err)
	}

	return name, nil
}

// guardMember refuses a change the actor's role cannot make, and refuses
// removing or demoting the last owner. demoting is true when the target
// would stop being an owner. The org row is locked first, every time, so the
// role and the owner count are read under that lock. It isn't a full "for update":
// that also stops everyone who adds a row to the org, and deadlocks with RevokeKey.
func guardMember(ctx context.Context, orgID int64, actorRole Role, userID int64, demoting bool) error {
	if _, err := db.SelectOne[int64](ctx, "select id from orgs where id = ? for no key update", orgID); err != nil {
		return err
	}
	current, err := memberRole(ctx, orgID, userID)
	if err != nil {
		return err
	}
	if !actorRole.atLeast(current) {
		return ErrRoleTooHigh
	}
	if current != RoleOwner || !demoting {
		return nil
	}

	owners, err := db.SelectOne[int64](ctx, "select count(*) from memberships where org_id = ? and role = ?", orgID, string(RoleOwner))
	if err != nil {
		return err
	}
	if owners <= 1 {
		return ErrLastOwner
	}

	return nil
}

// lockMembership refuses someone outside the org and keeps them from being
// removed until the transaction ends. RemoveMember locks the same org row, so a
// key or app added at that moment can't outlive the membership.
func lockMembership(ctx context.Context, orgID, userID int64) error {
	_, err := db.SelectOne[int64](ctx, "select id from orgs where id = ? and deleted_at is null for no key update", orgID)
	if db.IsNotFound(err) {
		return ErrNotMember
	}
	if err != nil {
		return err
	}
	_, err = memberRole(ctx, orgID, userID)

	return err
}

func memberRole(ctx context.Context, orgID, userID int64) (Role, error) {
	raw, err := db.SelectOne[string](ctx, "select role from memberships where org_id = ? and user_id = ?", orgID, userID)
	if db.IsNotFound(err) {
		return "", ErrNotMember
	}
	if err != nil {
		return "", err
	}

	return ParseRole(raw)
}

func orgSummary(ctx context.Context, orgID, userID int64) (OrgSummary, bool, error) {
	var summary OrgSummary
	found := false
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var row struct {
			Name string `db:"name"`
			Role string `db:"role"`
		}
		err := db.SelectOneInto(ctx, &row, `
			select orgs.name, memberships.role
			from orgs
			join memberships on memberships.org_id = orgs.id
			where orgs.id = ? and memberships.user_id = ? and orgs.deleted_at is null`, orgID, userID)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		role, err := ParseRole(row.Role)
		if err != nil {
			return err
		}
		summary = OrgSummary{ID: orgID, Name: row.Name, Role: role}
		found = true

		return nil
	})
	if err != nil {
		return OrgSummary{}, false, fmt.Errorf("accounts: orgs: %w", err)
	}

	return summary, found, nil
}
