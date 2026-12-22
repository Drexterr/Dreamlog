// Command waitlist-stats prints launch waitlist signups per source as JSON.
// Read-only, and it never prints an email address.
//
//	railway run go run ./cmd/waitlist-stats
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/dreamlog/backend/internal/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "waitlist-stats:", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("could not open the database (check DATABASE_URL)")
	}
	defer db.Close()
	counts, err := repositories.NewWaitlistRepository(db).CountBySource(ctx)
	if err != nil {
		return err
	}
	total := 0
	for _, c := range counts {
		total += c.Signups
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"total": total, "sources": counts})
}
