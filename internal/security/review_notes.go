package security

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Notes are short facts that people write for reviews: "the 03:00 rsync is the backup job". Claude can propose one, and only a person adds
// it, so that a review that was fooled does not become the evidence of the next one.

// Scopes of a note.
const (
	NoteOrganization = "organization"
	NoteHost         = "host"
	NoteRule         = "rule"
	NoteAddress      = "address"
)

// NoteScopes lists the scopes, the most specific first.
var NoteScopes = []string{NoteAddress, NoteHost, NoteRule, NoteOrganization}

const (
	// MaxReviewNotes is per organization.
	MaxReviewNotes   = 500
	maxNoteText      = 1000
	maxMatchingNotes = 20
)

// ReviewNote is one note.
type ReviewNote struct {
	ID         string
	Scope      string
	ScopeValue string
	// HostName is what the host is called in its findings; "" when it has none.
	HostName     string
	Text         string
	Suggested    bool
	CreatedEmail string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (n *ReviewNote) normalize() error {
	if n.Text = Clean(Mask(n.Text), maxNoteText); n.Text == "" {
		return invalid("text", "is required")
	}
	n.ScopeValue = strings.TrimSpace(n.ScopeValue)
	switch n.Scope {
	case NoteOrganization:
		n.ScopeValue = ""
		return nil
	case NoteHost, NoteRule:
		if n.ScopeValue == "" || len(n.ScopeValue) > 512 || n.ScopeValue != oneLine(n.ScopeValue, 512) {
			return invalid("scope_value", "is required")
		}
		return nil
	case NoteAddress:
		p, err := netip.ParsePrefix(n.ScopeValue)
		if err != nil {
			a, aerr := netip.ParseAddr(n.ScopeValue)
			if aerr != nil || a.Zone() != "" {
				return invalid("scope_value", "must be an address or a network such as 192.0.2.0/28")
			}
			n.ScopeValue = a.Unmap().String()
			return nil
		}
		n.ScopeValue = p.Masked().String()
		return nil
	}
	return invalid("scope", "must be one of %s", strings.Join(NoteScopes, ", "))
}

// matches reports whether the note is about the finding.
func (n *ReviewNote) matches(f *Finding, addresses []string) bool {
	switch n.Scope {
	case NoteOrganization:
		return true
	case NoteHost:
		return f.Subject.Type == SubjectHost && f.Subject.ID == n.ScopeValue
	case NoteRule:
		return f.RuleID == n.ScopeValue
	}
	p, err := netip.ParsePrefix(n.ScopeValue)
	return slices.ContainsFunc(addresses, func(a string) bool {
		if err != nil {
			return a == n.ScopeValue
		}
		ip, perr := netip.ParseAddr(a)
		return perr == nil && p.Contains(ip)
	})
}

const noteSelect = `SELECT n.id::text, n.scope, n.scope_value, CASE WHEN n.scope = 'host' THEN coalesce((SELECT f.subject_name FROM security_findings f
		WHERE f.org_id = n.org_id AND f.subject_type = 'host' AND f.subject_id = n.scope_value AND f.subject_name <> '' ORDER BY f.last_seen_at DESC LIMIT 1), '') ELSE '' END,
	n.text, n.suggested, coalesce(u.email, ''), n.created_at, n.updated_at FROM security_review_notes n LEFT JOIN users u ON u.id = n.created_by WHERE n.org_id = $1`

func scanNote(row pgx.CollectableRow) (ReviewNote, error) {
	var n ReviewNote
	return n, row.Scan(&n.ID, &n.Scope, &n.ScopeValue, &n.HostName, &n.Text, &n.Suggested, &n.CreatedEmail, &n.CreatedAt, &n.UpdatedAt)
}

// ReviewNotes lists the notes of the organization, newest first.
func (s *Store) ReviewNotes(ctx context.Context, orgID string) ([]ReviewNote, error) {
	rows, err := s.pool.Query(ctx, noteSelect+` ORDER BY n.updated_at DESC, n.id LIMIT $2`, orgID, MaxReviewNotes)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, scanNote)
	if out == nil {
		out = []ReviewNote{}
	}
	return out, err
}

// NotesFor returns the notes that are about a finding, the most specific first.
func (s *Store) NotesFor(ctx context.Context, orgID string, f *Finding) ([]ReviewNote, error) {
	all, err := s.ReviewNotes(ctx, orgID)
	if err != nil {
		return nil, err
	}
	addresses := f.Addresses()
	out := slices.DeleteFunc(all, func(n ReviewNote) bool { return !n.matches(f, addresses) })
	slices.SortStableFunc(out, func(a, b ReviewNote) int {
		return slices.Index(NoteScopes, a.Scope) - slices.Index(NoteScopes, b.Scope)
	})
	return out[:min(len(out), maxMatchingNotes)], nil
}

// NotesForQuestion returns the notes that an answer to a question is given: it is not known yet what it is about, so the newest of every kind, those
// about everything first.
func (s *Store) NotesForQuestion(ctx context.Context, orgID string) ([]ReviewNote, error) {
	all, err := s.ReviewNotes(ctx, orgID)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(all, func(a, b ReviewNote) int {
		rank := func(n ReviewNote) int {
			if n.Scope == NoteOrganization {
				return 0
			}
			return 1
		}
		return rank(a) - rank(b)
	})
	return all[:min(len(all), maxMatchingNotes)], nil
}

// SaveReviewNote adds a note (ID "") or changes the scope and text of one.
func (s *Store) SaveReviewNote(ctx context.Context, orgID string, n ReviewNote, a Actor) (*ReviewNote, error) {
	if err := n.normalize(); err != nil {
		return nil, err
	}
	if n.ID != "" && !validID(n.ID) {
		return nil, ErrNotFound
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		action := "security.review.note.update"
		if n.ID == "" {
			action = "security.review.note.create"
			// The organization's row serializes the count.
			if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR NO KEY UPDATE`, orgID); err != nil {
				return err
			}
			var count int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_review_notes WHERE org_id = $1`, orgID).Scan(&count); err != nil {
				return err
			}
			if count >= MaxReviewNotes {
				return invalid("", "the organization already has %d notes; delete some first", MaxReviewNotes)
			}
			if err := tx.QueryRow(ctx, `INSERT INTO security_review_notes (org_id, scope, scope_value, text, suggested, created_by, created_at, updated_by, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $6, $7) RETURNING id::text`, orgID, n.Scope, n.ScopeValue, n.Text, n.Suggested, nullID(a.UserID), now).Scan(&n.ID); err != nil {
				return err
			}
		} else {
			tag, err := tx.Exec(ctx, `UPDATE security_review_notes SET scope = $3, scope_value = $4, text = $5, updated_by = $6, updated_at = $7 WHERE org_id = $1 AND id = $2`,
				orgID, n.ID, n.Scope, n.ScopeValue, n.Text, nullID(a.UserID), now)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, action, "security_review_note", n.ID, map[string]any{"scope": n.Scope, "scope_value": n.ScopeValue, "text": Clean(n.Text, 500), "suggested": n.Suggested})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, noteSelect+` AND n.id = $2`, orgID, n.ID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, scanNote)
	return &out, mapErr(err)
}

// DeleteReviewNote removes a note.
func (s *Store) DeleteReviewNote(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var scope, value, text string
		if err := tx.QueryRow(ctx, `DELETE FROM security_review_notes WHERE org_id = $1 AND id::text = $2 RETURNING scope, scope_value, text`, orgID, id).
			Scan(&scope, &value, &text); err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.review.note.delete", "security_review_note", id, map[string]any{"scope": scope, "scope_value": value, "text": Clean(text, 500)})
		return tx.SendBatch(ctx, b).Close()
	})
}
