// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/store/search_cache.go

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"

	"github.com/lex0de/shiapedia/internal/search"
)

// Only identifiers and ranking numbers are retained. Quotations are always
// fetched through current permission views. The shared library lock excludes
// catalogue writes; generation and provider-clock transitions invalidate keys.
type rankedID [7]any

type rankedEntry struct {
	key string
	ids []rankedID
}

type rankedCache struct {
	mu      sync.Mutex
	pending map[string]chan struct{}
	entries []rankedEntry
}

func (s *Store) rankedIDs(ctx context.Context, tx *sql.Tx, q search.Query, key string, generation int64) ([]rankedID, error) {
	read := func() ([]rankedID, error) {
		stmt, args := rankStatement(q, 0)
		rows, err := tx.QueryContext(ctx, stmt, args...)
		if err != nil {
			return nil, err
		}
		var out []rankedID
		for rows.Next() {
			var passage int64
			var version, document string
			var tier, round, field int
			var score float64
			if err := rows.Scan(&passage, &version, &document, &tier, &round, &field, &score); err != nil {
				return nil, errors.Join(err, rows.Close())
			}
			out = append(out, rankedID{passage, version, document, tier, round, field, score})
		}
		return out, errors.Join(rows.Err(), rows.Close())
	}
	if s.write {
		return read()
	}
	c := &s.rankingCache
	key = mustJSON([]any{generation, key})
	for {
		c.mu.Lock()
		for i, e := range c.entries {
			if e.key == key {
				copy(c.entries[i:], c.entries[i+1:])
				c.entries[len(c.entries)-1] = e
				c.mu.Unlock()
				return e.ids, nil
			}
		}
		if done, ok := c.pending[key]; ok {
			c.mu.Unlock()
			select {
			case <-done:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		if c.pending == nil {
			c.pending = map[string]chan struct{}{}
		}
		done := make(chan struct{})
		c.pending[key] = done
		c.mu.Unlock()
		ids, err := read()
		c.mu.Lock()
		if err == nil {
			if len(c.entries) == 32 {
				copy(c.entries, c.entries[1:])
				c.entries = c.entries[:31]
			}
			c.entries = append(c.entries, rankedEntry{key, ids})
		}
		delete(c.pending, key)
		close(done)
		c.mu.Unlock()
		return ids, err
	}
}

func rankedJSON(ids []rankedID) string {
	b, _ := json.Marshal(ids)
	return string(b)
}
