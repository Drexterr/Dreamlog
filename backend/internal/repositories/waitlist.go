package repositories

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WaitlistRepository struct{ db *pgxpool.Pool }

func NewWaitlistRepository(db *pgxpool.Pool) *WaitlistRepository { return &WaitlistRepository{db: db} }

// Join keeps the first signup: a repeat never changes its time or source.
func (r *WaitlistRepository) Join(ctx context.Context, email, source string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO launch_waitlist(email, source) VALUES ($1, NULLIF($2, '')) ON CONFLICT (email) DO NOTHING`, email, source)
	return err
}

// WaitlistSourceCount is an aggregate: it never carries an email address.
type WaitlistSourceCount struct {
	Source  string `json:"source"`
	Signups int    `json:"signups"`
}

// CountBySource returns signups per source, with "unknown" for untagged ones.
func (r *WaitlistRepository) CountBySource(ctx context.Context) ([]WaitlistSourceCount, error) {
	rows, err := r.db.Query(ctx, `SELECT COALESCE(source, 'unknown'), count(*) FROM launch_waitlist GROUP BY 1 ORDER BY 2 DESC, 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := []WaitlistSourceCount{}
	for rows.Next() {
		var c WaitlistSourceCount
		if err := rows.Scan(&c.Source, &c.Signups); err != nil {
			return nil, err
		}
		counts = append(counts, c)
	}
	return counts, rows.Err()
}
