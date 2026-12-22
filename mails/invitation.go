package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

// Invitation is the email that asks someone to join an org.
// An owner or admin sends it when they invite someone.
type Invitation struct {
	OrgName     string
	InviterName string
	Role        string
	URL         string
	// Email is the invited address. Only that inbox gets this email, so naming it reveals nothing.
	Email string
}

func (m Invitation) Build(context.Context) mail.Message {
	return mail.Message{
		Subject:  fmt.Sprintf("You're invited to join %s on agentsrouter", m.OrgName),
		View:     "mails.invitation",
		TextView: "mails.invitation",
		Data:     m,
	}
}
