// Package mails holds the application's email transports.
package mails

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"slices"

	"go.laravel.com/mail"
)

// Mailpit delivers a rendered email to a local Mailpit over plain SMTP.
// Development only: it sends without TLS or authentication, so it must never
// point at a real mail server.
type Mailpit struct {
	Addr string
}

// Send delivers email to the Mailpit listening on Addr.
func (m Mailpit) Send(ctx context.Context, email *mail.Email) error {
	if err := m.deliver(ctx, email); err != nil {
		return fmt.Errorf("mails: mailpit: %w", err)
	}

	return nil
}

func (m Mailpit) deliver(ctx context.Context, email *mail.Email) error {
	host, _, err := net.SplitHostPort(m.Addr)
	if err != nil {
		return err
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", m.Addr)
	if err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	// Quit closes the connection. Closing it earlier aborts an unfinished DATA command.
	fail := func(err error) error {
		return errors.Join(err, client.Close())
	}

	if err := client.Mail(email.From.Email); err != nil {
		return fail(err)
	}
	for _, address := range slices.Concat(email.To, email.CC, email.BCC) {
		if err := client.Rcpt(address.Email); err != nil {
			return fail(err)
		}
	}

	raw, err := email.MIME(ctx)
	if err != nil {
		return fail(err)
	}
	w, err := client.Data()
	if err != nil {
		return fail(err)
	}
	if _, err := w.Write(raw); err != nil {
		return fail(err)
	}
	if err := w.Close(); err != nil {
		return fail(err)
	}
	if err := client.Quit(); err != nil {
		return fail(err)
	}

	return nil
}
