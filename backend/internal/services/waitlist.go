package services

import (
	"context"
	"github.com/dreamlog/backend/pkg/apierr"
	"net/mail"
	"regexp"
	"strings"
)

type waitlistStore interface {
	Join(ctx context.Context, email, source string) error
}

var waitlistSource = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type WaitlistService struct{ store waitlistStore }

func NewWaitlistService(store waitlistStore) *WaitlistService { return &WaitlistService{store: store} }

func (s *WaitlistService) Join(ctx context.Context, email, website, source string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || len(email) > 254 || address.Address != email || !strings.Contains(email, ".") {
		return apierr.BadRequest("Enter a valid email address.")
	}
	// Honeypot submissions get the same response without storing anything.
	if website != "" {
		return nil
	}
	// The source comes from a public URL. An odd one is dropped, never an error:
	// attribution must not cost a signup.
	source = strings.ToLower(strings.TrimSpace(source))
	if !waitlistSource.MatchString(source) {
		source = ""
	}
	if err := s.store.Join(ctx, email, source); err != nil {
		// Do not attach raw database errors: constraint failures can include emails.
		return apierr.Internal("We couldn't save your place. Please try again.")
	}
	return nil
}
