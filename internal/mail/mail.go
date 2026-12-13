// Package mail sends archdoc's emails (platform-plan §8.3, §8.9): sign-in links and invites, as
// plain text. In development every email goes to Mailpit, which catches it and shows it on :8025;
// elsewhere, to the SMTP server MAIL_SMTP names.
package mail

import (
	"context"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

// Message is one email, in plain text.
type Message struct {
	To      string
	Subject string
	Text    string
}

// Sender sends a message, or says why it could not.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SMTP sends through an SMTP server: Mailpit in development, which takes mail without a password.
// User and Password, when set, sign in with PLAIN — which net/smtp sends only over TLS, or to
// localhost.
type SMTP struct {
	Addr     string
	From     string
	User     string
	Password string
}

// Send delivers m, giving up when ctx ends.
func (s SMTP) Send(ctx context.Context, m Message) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("mail: MAIL_FROM: %w", err)
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil {
		return fmt.Errorf("mail: the address: %w", err)
	}
	var auth smtp.Auth
	if s.User != "" {
		host, _, _ := net.SplitHostPort(s.Addr)
		auth = smtp.PlainAuth("", s.User, s.Password, host)
	}
	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(s.Addr, auth, from.Address, []string{to.Address}, Compose(s.From, m, time.Now()))
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Compose is a message as it is sent: its headers, then its text, every line ending in CRLF.
func Compose(from string, m Message, at time.Time) []byte {
	var b strings.Builder
	header := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	header("From", from)
	header("To", m.To)
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", at.Format(time.RFC1123Z))
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	header("Content-Transfer-Encoding", "8bit")
	b.WriteString("\r\n")
	for _, line := range strings.Split(strings.ReplaceAll(m.Text, "\r\n", "\n"), "\n") {
		// A line of a lone dot ends an SMTP message; net/smtp's writer escapes it, but be plain.
		b.WriteString(line)
		b.WriteString("\r\n")
	}
	return []byte(b.String())
}

// Outbox keeps every message instead of sending it: for the tests.
type Outbox struct {
	mu   sync.Mutex
	sent []Message
	Fail error
}

func (o *Outbox) Send(_ context.Context, m Message) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.Fail != nil {
		return o.Fail
	}
	o.sent = append(o.sent, m)
	return nil
}

// Sent is every message so far.
func (o *Outbox) Sent() []Message {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]Message(nil), o.sent...)
}

// Last is the latest message to an address, and whether there is one.
func (o *Outbox) Last(to string) (Message, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i := len(o.sent) - 1; i >= 0; i-- {
		if strings.EqualFold(o.sent[i].To, to) {
			return o.sent[i], true
		}
	}
	return Message{}, false
}
