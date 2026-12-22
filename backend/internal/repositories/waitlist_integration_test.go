//go:build integration

package repositories

import (
	"context"
	"slices"
	"sync"
	"testing"
)

func TestIntegrationWaitlistConcurrentJoin(t *testing.T) {
	db := regressionDB(t)
	repo := NewWaitlistRepository(db)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := repo.Join(context.Background(), "waitlist@example.test", "x"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	var count int
	if err := db.QueryRow(context.Background(), `SELECT count(*) FROM launch_waitlist WHERE email='waitlist@example.test' AND consent_version='launch-notification-v1'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	var enabled bool
	if err := db.QueryRow(context.Background(), `SELECT relrowsecurity FROM pg_class WHERE oid='launch_waitlist'::regclass`).Scan(&enabled); err != nil || !enabled {
		t.Fatal("RLS disabled", err)
	}
}

func TestIntegrationWaitlistCountBySource(t *testing.T) {
	repo, ctx := NewWaitlistRepository(regressionDB(t)), context.Background()
	for _, in := range [][2]string{
		{"a@example.test", "reddit-sideproject"},
		{"b@example.test", "reddit-sideproject"},
		{"c@example.test", ""},
		{"a@example.test", "x"}, // repeat signup: the first source stays
	} {
		if err := repo.Join(ctx, in[0], in[1]); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.CountBySource(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []WaitlistSourceCount{{"reddit-sideproject", 2}, {"unknown", 1}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if err := repo.Join(ctx, "d@example.test", "Not Valid"); err == nil {
		t.Fatal("database accepted a malformed source")
	}
}
