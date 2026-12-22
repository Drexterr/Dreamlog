package services

import (
	"context"
	"errors"
	"github.com/dreamlog/backend/pkg/apierr"
	"strings"
	"testing"
)

type waitlistRecorder struct {
	emails  []string
	sources []string
	err     error
}

func (r *waitlistRecorder) Join(_ context.Context, email, source string) error {
	r.emails = append(r.emails, email)
	r.sources = append(r.sources, source)
	return r.err
}

func TestWaitlistValidationAndNormalization(t *testing.T) {
	for _, email := range []string{"", "invalid", "Name <you@example.com>", "a@localhost", strings.Repeat("x", 250) + "@example.com", "a\r\nb@example.com"} {
		store := &waitlistRecorder{}
		err := NewWaitlistService(store).Join(context.Background(), email, "", "")
		api, ok := apierr.As(err)
		if !ok || api.Code != 400 || len(store.emails) != 0 {
			t.Fatalf("invalid email accepted: %q", email)
		}
	}
	store := &waitlistRecorder{}
	if err := NewWaitlistService(store).Join(context.Background(), "  You+ode@Example.COM  ", "", ""); err != nil {
		t.Fatal(err)
	}
	if len(store.emails) != 1 || store.emails[0] != "you+ode@example.com" {
		t.Fatal(store.emails)
	}
}

func TestWaitlistHoneypotAndFailure(t *testing.T) {
	store := &waitlistRecorder{err: errors.New("email sensitive@example.com database unavailable")}
	svc := NewWaitlistService(store)
	if err := svc.Join(context.Background(), "you@example.com", "bot.example", "x"); err != nil || len(store.emails) != 0 {
		t.Fatal("honeypot stored")
	}
	err := svc.Join(context.Background(), "you@example.com", "", "")
	api, ok := apierr.As(err)
	if !ok || api.Code != 500 || strings.Contains(err.Error(), "sensitive") || api.Cause != nil {
		t.Fatal("storage failure must be generic")
	}
}

func TestWaitlistSourceNeverBlocksSignup(t *testing.T) {
	for in, want := range map[string]string{
		"reddit-sideproject":    "reddit-sideproject",
		"  IndieHackers ":       "indiehackers",
		"":                      "",
		"-x":                    "",
		"a@b.com":               "",
		"<script>":              "",
		"two words":             "",
		"x\n":                   "x",
		"a\nb":                  "",
		strings.Repeat("a", 64): strings.Repeat("a", 64),
		strings.Repeat("a", 65): "",
	} {
		store := &waitlistRecorder{}
		if err := NewWaitlistService(store).Join(context.Background(), "you@example.com", "", in); err != nil {
			t.Fatalf("source %q blocked signup: %v", in, err)
		}
		if len(store.sources) != 1 || store.sources[0] != want {
			t.Fatalf("source %q: got %q want %q", in, store.sources, want)
		}
	}
}
