package mails

import (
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
}

func (m Invitation) Build() mail.Message {
	return mail.Message{
		Subject:  fmt.Sprintf("You're invited to join %s on agentsrouter", m.OrgName),
		View:     "mails.invitation",
		TextView: "mails.invitation",
		Data:     m,
	}
}
