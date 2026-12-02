package searches

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// Kisetsu keeps one saved search of its own for the seasons of the old
// Japanese calendar (ADR 0060): rotation fetches its images like those of
// any saved search, and its query follows the season. The setting
// seasonKey names it; it is left out of List and FindByName, so the user
// does not see it among their searches. No new column is needed, so the
// library still opens in versions before 0.13.0, which show it as an
// ordinary saved search.
const (
	seasonKey  = "season.search"
	seasonName = "季節 Kisetsu"
)

// notSeason is the SQL condition that leaves out the season's search.
const notSeason = `id IS NOT (SELECT json_extract(value, '$.id') FROM settings WHERE key = '` + seasonKey + `')`

type seasonState struct {
	ID     int64  `json:"id"`
	Period string `json:"period"`
	Text   string `json:"text"`
}

// Season returns the ID of the season's saved search, made the first
// time, with the query q. period names the season as it falls this year:
// when it changes, the images fetched for the previous season leave the
// search (they stay in Fetched until they are pruned, and kept ones in
// the library). When the text of q changes, fetching starts again at
// the first page.
func (s *Store) Season(ctx context.Context, period string, q Query) (int64, error) {
	if err := q.Validate(); err != nil {
		return 0, err
	}
	raw, err := json.Marshal(q)
	if err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("season search: %w", err)
	}
	defer tx.Rollback()

	var st seasonState
	var value string
	err = tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, seasonKey).Scan(&value)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return 0, fmt.Errorf("season search: %w", err)
	default:
		if json.Unmarshal([]byte(value), &st) != nil {
			st = seasonState{}
		}
	}
	exists := false
	if st.ID > 0 {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM saved_searches WHERE id = ?`, st.ID).Scan(&n); err != nil {
			return 0, fmt.Errorf("season search: %w", err)
		}
		exists = n > 0
	}
	if !exists {
		// A name of the user's own may be taken; the ID is what counts.
		name := seasonName
		for i := 2; ; i++ {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM saved_searches WHERE name = ?`, name).Scan(&n); err != nil {
				return 0, fmt.Errorf("season search: %w", err)
			}
			if n == 0 {
				break
			}
			name = fmt.Sprintf("%s %d", seasonName, i)
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO saved_searches (name, query) VALUES (?, ?) RETURNING id`, name, string(raw)).Scan(&st.ID); err != nil {
			return 0, fmt.Errorf("season search: %w", err)
		}
		st.Period, st.Text = period, q.Text
	}
	if st.Period != period {
		if _, err := tx.ExecContext(ctx, `UPDATE images SET saved_search_id = NULL WHERE saved_search_id = ?`, st.ID); err != nil {
			return 0, fmt.Errorf("season search: %w", err)
		}
		st.Period = period
	}
	if st.Text != q.Text {
		if _, err := tx.ExecContext(ctx, `DELETE FROM fetch_cursors WHERE saved_search_id = ?`, st.ID); err != nil {
			return 0, fmt.Errorf("season search: %w", err)
		}
		st.Text = q.Text
	}
	if _, err := tx.ExecContext(ctx, `UPDATE saved_searches SET query = ? WHERE id = ?`, string(raw), st.ID); err != nil {
		return 0, fmt.Errorf("season search: %w", err)
	}
	state, err := json.Marshal(st)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value,
			updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')`, seasonKey, string(state)); err != nil {
		return 0, fmt.Errorf("season search: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("season search: %w", err)
	}
	return st.ID, nil
}
