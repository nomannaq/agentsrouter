// Package members lists the current org's people and changes their roles.
package members

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/models"
	"app/policies"
	"app/services"
)

type listedMember struct {
	UserID   int64     `json:"user_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// listedInvitation is one invitation row. UpdatedAt is when it was declined or
// expired; for a pending one it is when it was sent.
type listedInvitation struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	State     string    `json:"state"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type roleForm struct {
	Role string `json:"role"`
}

func (f *roleForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required))
}

func Index(r *web.Request) *web.Response {
	orgID, role := orgs.Current(r)
	user := models.CurrentUser(r)
	svc := services.From(r).Accounts

	rows, err := svc.Members(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := svc.Invitations(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	can, err := auth.Can(r, policies.ManageMembers())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Members", inertia.Props{
		"members":     listMembers(rows),
		"invitations": listInvitations(pending, rows),
		"can_manage":  can,
		"my_role":     string(role),
		"my_user_id":  user.ID,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageMembers()); err != nil {
		return web.Fail(err)
	}

	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	role, err := accounts.ParseRole(form.Role)
	if err != nil {
		return web.Invalid("role", "The selected role is invalid.")
	}

	orgID, actorRole := orgs.Current(r)
	actor := accounts.Actor{UserID: models.CurrentUser(r).ID, Role: actorRole}
	err = services.From(r).Accounts.ChangeRole(r, orgID, actor, userID, role)
	if err != nil {
		return failMember(err)
	}

	inertia.Flash(r, "status", "Role updated.")

	return web.RedirectRoute("members")
}

func Destroy(r *web.Request) *web.Response {
	userID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.ID != userID {
		if err := auth.Authorize(r, policies.ManageMembers()); err != nil {
			return web.Fail(err)
		}
	}

	orgID, actorRole := orgs.Current(r)
	svc := services.From(r).Accounts
	leaving := user.ID == userID
	var name string
	if leaving {
		name, err = svc.OrgName(r, orgID)
		if err != nil {
			return web.Fail(err)
		}
	}
	err = svc.RemoveMember(r, orgID, accounts.Actor{UserID: user.ID, Role: actorRole}, userID)
	if err != nil {
		return failMember(err)
	}
	if leaving {
		// The next request finds another org. This one must not pick it.
		inertia.Flash(r, "status", "You left "+name+".")

		return web.RedirectRoute("dashboard")
	}

	inertia.Flash(r, "status", "Member removed. Their API keys were revoked.")

	return web.RedirectRoute("members")
}

func failMember(err error) *web.Response {
	switch {
	case errors.Is(err, accounts.ErrRoleTooHigh):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, accounts.ErrNotMember):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrLastOwner):
		return web.Invalid("role", "An organisation needs at least one owner.")
	default:
		return web.Fail(err)
	}
}

func listMembers(rows []accounts.Member) []listedMember {
	listed := make([]listedMember, 0, len(rows))
	for _, row := range rows {
		listed = append(listed, listedMember{
			UserID:   row.UserID,
			Name:     row.Name,
			Email:    row.Email,
			Role:     string(row.Role),
			JoinedAt: row.JoinedAt,
		})
	}

	return listed
}

// listInvitations leaves out a declined or expired invitation for someone who
// has since joined: there is nothing left to do about it.
func listInvitations(rows []accounts.Invitation, members []accounts.Member) []listedInvitation {
	joined := make(map[string]bool, len(members))
	for _, member := range members {
		joined[strings.ToLower(member.Email)] = true
	}

	listed := make([]listedInvitation, 0, len(rows))
	for _, row := range rows {
		if !row.Pending() && joined[strings.ToLower(row.Email)] {
			continue
		}
		listed = append(listed, listedInvitation{
			ID:        row.ID,
			Email:     row.Email,
			Role:      string(row.Role),
			State:     string(row.State),
			ExpiresAt: row.ExpiresAt,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}

	return listed
}
