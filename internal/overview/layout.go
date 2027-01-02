// Package overview keeps how each person arranged the start page (docs/contracts/api.md "Overview", D-205). What the page shows is read by
// internal/api.
package overview

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sections are the parts of the page that can be moved and hidden, in their usual order.
var Sections = []string{"first", "changes", "anomalies", "machines", "applications", "security", "checks"}

// Layout is the order of the sections and the hidden ones.
type Layout struct {
	Order  []string
	Hidden []string
}

// Normalize makes a layout complete: every section is in Order exactly once. What is not a section is dropped, and a section that is
// missing, because the console that saved the layout did not know it, comes after the one it usually follows.
func (l Layout) Normalize() Layout {
	out := Layout{Order: make([]string, 0, len(Sections)), Hidden: []string{}}
	for _, s := range l.Order {
		if slices.Contains(Sections, s) && !slices.Contains(out.Order, s) {
			out.Order = append(out.Order, s)
		}
	}
	for i, s := range Sections {
		if slices.Contains(out.Order, s) {
			continue
		}
		at := 0
		if i > 0 {
			at = slices.Index(out.Order, Sections[i-1]) + 1
		}
		out.Order = slices.Insert(out.Order, at, s)
	}
	for _, s := range Sections {
		if slices.Contains(l.Hidden, s) {
			out.Hidden = append(out.Hidden, s)
		}
	}
	return out
}

// Store keeps the layouts.
type Store interface {
	// Layout returns the layout of a person in an organization, the usual one if they never changed it.
	Layout(ctx context.Context, orgID, userID string) (Layout, error)
	PutLayout(ctx context.Context, orgID, userID string, l Layout, now time.Time) error
}

// PGStore implements Store.
type PGStore struct{ Pool *pgxpool.Pool }

// Layout implements Store.
func (s PGStore) Layout(ctx context.Context, orgID, userID string) (Layout, error) {
	var l Layout
	err := s.Pool.QueryRow(ctx, `SELECT section_order, hidden FROM overview_layouts WHERE org_id = $1 AND user_id = $2`, orgID, userID).Scan(&l.Order, &l.Hidden)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Layout{}, err
	}
	return l.Normalize(), nil
}

// PutLayout implements Store.
func (s PGStore) PutLayout(ctx context.Context, orgID, userID string, l Layout, now time.Time) error {
	l = l.Normalize()
	_, err := s.Pool.Exec(ctx, `INSERT INTO overview_layouts (user_id, org_id, section_order, hidden, updated_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, org_id) DO UPDATE SET section_order = excluded.section_order, hidden = excluded.hidden, updated_at = excluded.updated_at`,
		userID, orgID, l.Order, l.Hidden, now)
	return err
}
