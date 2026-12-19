package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// invitationTTL is how long an invitation can be accepted.
// The invitation email states this same period.
const invitationTTL = 7 * 24 * time.Hour

// invitationHistory is how long a declined or expired invitation stays listed,
// so whoever invited can see what happened and invite again.
const invitationHistory = 30 * 24 * time.Hour

// Invitation is an invitation as listed. The token is not stored.
type Invitation struct {
	ID        int64           `db:"id"`
	Email     string          `db:"email"`
	Role      Role            `db:"role"`
	State     InvitationState `db:"state"`
	InvitedBy *int64          `db:"invited_by"`
	ExpiresAt time.Time       `db:"expires_at"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
}

// InvitationView is an invitation found by its token and the invitee's email.
type InvitationView struct {
	ID        int64
	OrgID     int64
	OrgName   string
	Role      Role
	State     InvitationState
	ExpiresAt time.Time
}

type invitationLookup struct {
	ID        int64     `db:"invitation_id"`
	OrgID     int64     `db:"org_id"`
	OrgName   string    `db:"org_name"`
	Role      string    `db:"role"`
	State     string    `db:"state"`
	ExpiresAt time.Time `db:"expires_at"`
}

// Invite creates a pending invitation and returns its token once.
// The token is never stored and never included in an error.
func (s *Service) Invite(ctx context.Context, orgID int64, actor Actor, email string, role Role) (string, int64, error) {
	email = normalizeEmail(email)
	if !actor.Role.atLeast(role) {
		return "", 0, fmt.Errorf("accounts: invite: %w", ErrRoleTooHigh)
	}

	token := rand.Text()
	var id int64
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.SelectOne[int64](ctx, `
			select memberships.id
			from memberships
			join users on users.id = memberships.user_id
			where memberships.org_id = ? and lower(users.email) = ?
			limit 1`, orgID, email)
		switch {
		case err == nil:
			return ErrAlreadyMember
		case !db.IsNotFound(err):
			return err
		}

		now := date.Now(ctx)
		id, err = db.SelectOne[int64](ctx, `
			insert into invitations (org_id, email, role, token_hash, state, invited_by, expires_at, created_at, updated_at)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?)
			on conflict (org_id, email) where state = 'pending' do nothing
			returning id`,
			orgID, email, string(role), hashInvitation(token), string(InvitationPending), actor.UserID, now.Add(invitationTTL), now, now)
		if db.IsNotFound(err) {
			return ErrAlreadyInvited
		}
		if err != nil {
			return err
		}

		return record(ctx, orgID, &actor.UserID, AuditInvitationSent, id, role)
	})
	if err != nil {
		return "", 0, fmt.Errorf("accounts: invite: %w", err)
	}

	return token, id, nil
}

// Invitations returns the org's open invitations and those declined or expired
// in the last 30 days, newest first. Accepted ones are members; revoked ones
// were closed by the org itself. A pending invitation past its expiry is
// reported as expired, before the hourly sweep gets to it.
func (s *Service) Invitations(ctx context.Context, orgID int64) ([]Invitation, error) {
	var rows []Invitation
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		rows, err = db.Select[Invitation](ctx, `
			select id, email, role, state, invited_by, expires_at, created_at, updated_at
			from invitations
			where org_id = ?
			  and (state = ? or (state = any(?::text[]) and updated_at > ?))
			order by created_at desc, id desc`,
			orgID, string(InvitationPending),
			[]string{string(InvitationDeclined), string(InvitationExpired)},
			date.Now(ctx).Add(-invitationHistory))

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: invitations: %w", err)
	}

	now := date.Now(ctx)
	for i := range rows {
		if _, err := ParseInvitationState(string(rows[i].State)); err != nil {
			return nil, fmt.Errorf("accounts: invitations: %w", err)
		}
		if rows[i].State == InvitationPending && !rows[i].ExpiresAt.After(now) {
			rows[i].State = InvitationExpired
		}
	}

	return rows, nil
}

// Pending reports whether the invitation is still open.
func (i Invitation) Pending() bool {
	return i.State == InvitationPending
}

// RevokeInvitation moves a pending invitation to revoked.
// Revoking one that is already revoked is success. One in another org is ErrInvitationNotFound.
func (s *Service) RevokeInvitation(ctx context.Context, orgID, actorID, id int64) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		n, err := execCount(ctx, `
			update invitations
			set state = ?, updated_at = ?
			where id = ? and org_id = ? and state = any(?::text[])`,
			string(InvitationRevoked), date.Now(ctx), id, orgID, invitationFrom(InvitationRevoked))
		if err != nil {
			return err
		}
		if n > 0 {
			return record(ctx, orgID, &actorID, AuditInvitationRevoked, id, "")
		}

		state, err := db.SelectOne[string](ctx, "select state from invitations where id = ? and org_id = ?", id, orgID)
		if db.IsNotFound(err) {
			return ErrInvitationNotFound
		}
		if err != nil {
			return err
		}
		parsed, err := ParseInvitationState(state)
		if err != nil {
			return err
		}
		if parsed == InvitationRevoked {
			return nil
		}

		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, parsed, InvitationRevoked)
	})
	if err != nil {
		return fmt.Errorf("accounts: revoke invitation: %w", err)
	}

	return nil
}

// InvitationFor returns the invitation for this token and email.
// A pending invitation past its expiry is reported as expired. A wrong token
// or a different email is ErrInvitationNotFound.
func (s *Service) InvitationFor(ctx context.Context, token, email string) (InvitationView, error) {
	row, err := db.SelectOne[invitationLookup](ctx, "select * from invitation_by_token(?, ?)", hashInvitation(token), normalizeEmail(email))
	if db.IsNotFound(err) {
		return InvitationView{}, fmt.Errorf("accounts: invitation: %w", ErrInvitationNotFound)
	}
	if err != nil {
		return InvitationView{}, fmt.Errorf("accounts: invitation: %w", err)
	}

	view, err := viewFrom(ctx, row)
	if err != nil {
		return InvitationView{}, fmt.Errorf("accounts: invitation: %w", err)
	}

	return view, nil
}

// PendingInvitationsFor returns the pending, unexpired invitations sent to
// email, newest first. Pass only a signed-in user's verified email.
func (s *Service) PendingInvitationsFor(ctx context.Context, email string) ([]InvitationView, error) {
	all, err := invitationsForEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("accounts: pending invitations: %w", err)
	}

	pending := []InvitationView{}
	for _, view := range all {
		if view.State == InvitationPending {
			pending = append(pending, view)
		}
	}

	return pending, nil
}

// invitationByID finds one invitation sent to email. Another email's is ErrInvitationNotFound.
func invitationByID(ctx context.Context, id int64, email string) (InvitationView, error) {
	all, err := invitationsForEmail(ctx, email)
	if err != nil {
		return InvitationView{}, err
	}
	for _, view := range all {
		if view.ID == id {
			return view, nil
		}
	}

	return InvitationView{}, ErrInvitationNotFound
}

// ponytail: loads every invitation ever sent to the email; filter in SQL if anyone gets many.
func invitationsForEmail(ctx context.Context, email string) ([]InvitationView, error) {
	rows, err := db.Select[invitationLookup](ctx, "select * from invitations_for_email(?)", normalizeEmail(email))
	if err != nil {
		return nil, err
	}

	views := make([]InvitationView, 0, len(rows))
	for _, row := range rows {
		view, err := viewFrom(ctx, row)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return views, nil
}

// viewFrom checks a looked-up row. A pending invitation past its expiry is reported as expired.
func viewFrom(ctx context.Context, row invitationLookup) (InvitationView, error) {
	role, err := ParseRole(row.Role)
	if err != nil {
		return InvitationView{}, err
	}
	state, err := ParseInvitationState(row.State)
	if err != nil {
		return InvitationView{}, err
	}
	view := InvitationView{
		ID:        row.ID,
		OrgID:     row.OrgID,
		OrgName:   row.OrgName,
		Role:      role,
		State:     state,
		ExpiresAt: row.ExpiresAt,
	}
	if view.State == InvitationPending && !view.ExpiresAt.After(date.Now(ctx)) {
		view.State = InvitationExpired
	}

	return view, nil
}

// InvitationExists reports whether this token is a pending, unexpired
// invitation for an org that still exists. It does not identify the email or the org.
func (s *Service) InvitationExists(ctx context.Context, token string) (bool, error) {
	exists, err := db.SelectOne[bool](ctx, "select invitation_token_exists(?)", hashInvitation(token))
	if err != nil {
		return false, fmt.Errorf("accounts: invitation exists: %w", err)
	}

	return exists, nil
}

// InvitationHasAccount reports whether this pending invitation's email already
// has an account. Like InvitationExists, it does not identify the email or the org.
func (s *Service) InvitationHasAccount(ctx context.Context, token string) (bool, error) {
	has, err := db.SelectOne[bool](ctx, "select invitation_has_account(?)", hashInvitation(token))
	if err != nil {
		return false, fmt.Errorf("accounts: invitation has account: %w", err)
	}

	return has, nil
}

// AcceptInvitation moves a pending invitation to accepted and adds the user
// with the invitation's role. Someone who is already a member keeps their role.
// Accepting the same invitation again is success once that membership exists.
func (s *Service) AcceptInvitation(ctx context.Context, token string, userID int64, email string) (InvitationView, error) {
	view, err := s.InvitationFor(ctx, token, email)
	if err != nil {
		return InvitationView{}, err
	}

	return accept(ctx, view, userID)
}

// AcceptInvitationByID is AcceptInvitation without the link, for onboarding:
// the invitation must have been sent to the user's verified email.
func (s *Service) AcceptInvitationByID(ctx context.Context, id, userID int64, email string) (InvitationView, error) {
	view, err := invitationByID(ctx, id, email)
	if err != nil {
		return InvitationView{}, fmt.Errorf("accounts: accept invitation: %w", err)
	}

	return accept(ctx, view, userID)
}

func accept(ctx context.Context, view InvitationView, userID int64) (InvitationView, error) {
	var err error
	if view.State == InvitationAccepted {
		err = inOrg(ctx, view.OrgID, func(ctx context.Context) error {
			return acceptMembership(ctx, view.OrgID, userID)
		})
		if err != nil {
			return InvitationView{}, fmt.Errorf("accounts: accept invitation: %w", err)
		}

		return view, nil
	}
	if view.State != InvitationPending {
		return InvitationView{}, fmt.Errorf("accounts: accept invitation: %w", ErrInvitationNotPending)
	}

	err = inOrg(ctx, view.OrgID, func(ctx context.Context) error {
		now := date.Now(ctx)
		n, err := execCount(ctx, `
			update invitations
			set state = ?, accepted_at = ?, updated_at = ?
			where id = ? and org_id = ? and state = any(?::text[]) and expires_at > ?`,
			string(InvitationAccepted), now, now, view.ID, view.OrgID, invitationFrom(InvitationAccepted), now)
		if err != nil {
			return err
		}
		if n == 0 {
			return acceptRetry(ctx, view.OrgID, view.ID, userID)
		}

		if _, err = db.Exec(ctx, `
			insert into memberships (org_id, user_id, role, created_at, updated_at)
			values (?, ?, ?, ?, ?)
			on conflict (org_id, user_id) do nothing`,
			view.OrgID, userID, string(view.Role), now, now); err != nil {
			return err
		}

		return record(ctx, view.OrgID, &userID, AuditInvitationAccepted, view.ID, view.Role)
	})
	if err != nil {
		return InvitationView{}, fmt.Errorf("accounts: accept invitation: %w", err)
	}

	view.State = InvitationAccepted

	return view, nil
}

// DeclineInvitationByID is DeclineInvitation without the link, for onboarding.
func (s *Service) DeclineInvitationByID(ctx context.Context, id, userID int64, email string) error {
	view, err := invitationByID(ctx, id, email)
	if err != nil {
		return fmt.Errorf("accounts: decline invitation: %w", err)
	}

	return decline(ctx, view, userID)
}

// DeclineInvitation moves a pending invitation to declined, for the invitee
// whose verified email it was sent to. Declining again is success.
func (s *Service) DeclineInvitation(ctx context.Context, token string, userID int64, email string) error {
	view, err := s.InvitationFor(ctx, token, email)
	if err != nil {
		return err
	}

	return decline(ctx, view, userID)
}

func decline(ctx context.Context, view InvitationView, userID int64) error {
	if view.State == InvitationDeclined {
		return nil
	}
	if view.State != InvitationPending {
		return fmt.Errorf("accounts: decline invitation: %w", ErrInvitationNotPending)
	}

	err := inOrg(ctx, view.OrgID, func(ctx context.Context) error {
		now := date.Now(ctx)
		n, err := execCount(ctx, `
			update invitations
			set state = ?, updated_at = ?
			where id = ? and org_id = ? and state = any(?::text[]) and expires_at > ?`,
			string(InvitationDeclined), now, view.ID, view.OrgID, invitationFrom(InvitationDeclined), now)
		if err != nil {
			return err
		}
		if n > 0 {
			return record(ctx, view.OrgID, &userID, AuditInvitationDeclined, view.ID, "")
		}

		state, err := db.SelectOne[string](ctx, "select state from invitations where id = ? and org_id = ?", view.ID, view.OrgID)
		if err != nil {
			return err
		}
		if InvitationState(state) == InvitationDeclined {
			return nil
		}

		return ErrInvitationNotPending
	})
	if err != nil {
		return fmt.Errorf("accounts: decline invitation: %w", err)
	}

	return nil
}

// ExpireInvitations marks pending invitations past their expiry as expired.
func (s *Service) ExpireInvitations(ctx context.Context) (int64, error) {
	n, err := db.SelectOne[int64](ctx, "select expire_invitations()")
	if err != nil {
		return 0, fmt.Errorf("accounts: expire invitations: %w", err)
	}

	return n, nil
}

// acceptRetry runs when the conditional update changed nothing.
// Already accepted, with a membership for this user, is a successful retry.
func acceptRetry(ctx context.Context, orgID, id, userID int64) error {
	state, err := db.SelectOne[string](ctx, "select state from invitations where id = ? and org_id = ?", id, orgID)
	if db.IsNotFound(err) {
		return ErrInvitationNotPending
	}
	if err != nil {
		return err
	}
	parsed, err := ParseInvitationState(state)
	if err != nil {
		return err
	}
	if parsed != InvitationAccepted {
		return ErrInvitationNotPending
	}

	return acceptMembership(ctx, orgID, userID)
}

// acceptMembership is the membership that makes accepting again succeed.
// No row is ErrInvitationNotPending.
func acceptMembership(ctx context.Context, orgID, userID int64) error {
	_, err := db.SelectOne[int64](ctx, "select id from memberships where org_id = ? and user_id = ?", orgID, userID)
	if db.IsNotFound(err) {
		return ErrInvitationNotPending
	}

	return err
}

func execCount(ctx context.Context, query string, args ...any) (int64, error) {
	result, err := db.Exec(ctx, query, args...)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func hashInvitation(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
