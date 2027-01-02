package hostidentity

import (
	"context"
	"errors"
	"strings"
	"time"

	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

// recent is how far back a failed check still makes a host "failing" and an agent without a key counts as reporting.
const recent = 24 * time.Hour

// Errors of Manager.
var (
	// ErrChanged: the key on record is not the one the administrator decided about.
	ErrChanged = errors.New("host identity: key changed")
	ErrInvalid = errors.New("host identity: invalid argument")
)

// Overview is an organization's setting and counts.
type Overview struct {
	Mode    Mode
	Active  int // hosts with an accepted key
	Revoked int
	// Unapproved hosts have an accepted key and get no passwords until somebody approves it.
	Unapproved int
	Pending    int // hosts with a key waiting for a decision
	Failing    int // hosts with a failed check in the last 24 hours: what enforce would refuse
	// Unenrolled counts agents that synced in the last 24 hours and have no key: older versions, or signing is off.
	Unenrolled int
}

// Host is a bound host.
type Host struct {
	HostID, HostName string
	Fingerprint      string
	Status           string
	EnrolledAt       time.Time // when the current key was bound
	EnrolledFrom     string
	LastVerifiedAt   *time.Time
	ApprovedAt       *time.Time
	ApprovedBy       string // email
	RevokedAt        *time.Time
	// PasswordsAllowed: integration passwords are sent to the host.
	PasswordsAllowed bool
	Candidates       []Candidate // pending first
	Failures         []Failure   // latest first
}

// Candidate is another key that signed for the host.
type Candidate struct {
	Fingerprint             string
	Status                  string
	Requests                int64
	FirstSeenAt, LastSeenAt time.Time
	LastAddress             string
}

// Failure counts one kind of failed check.
type Failure struct {
	Reason          string
	Requests        int64
	FirstAt, LastAt time.Time
	LastAddress     string
}

// HostFilter selects hosts; the list is ordered by host id.
type HostFilter struct {
	State string // "", pending, unapproved, failing, revoked
	Query string // substring of host id or name
	After string // host id of the last row of the previous page
	Limit int
	// FailingSince is set by Manager.
	FailingSince time.Time
}

// Actor is the person behind a change. Changes are user-only (auth.ActManageFleet), so the API key fields stay empty;
// they are recorded for symmetry with the other actors.
type Actor struct {
	UserID, Email, IP    string
	APIKeyID, APIKeyName string
	Device               string // this and Elevated are those of auth.Actor
	Elevated             bool
}

// ManagerStore is the persistence of Manager (PGStore). Every change writes its audit_log entry in the same transaction.
type ManagerStore interface {
	Overview(ctx context.Context, orgID string, since time.Time) (Overview, error)
	SetMode(ctx context.Context, orgID string, m Mode, a Actor, at time.Time) error
	Hosts(ctx context.Context, orgID string, f HostFilter) ([]Host, error)
	Host(ctx context.Context, orgID, hostID string) (Host, error)
	// Approve makes the candidate with this fingerprint the host's key, or vouches for the key in force when it has this
	// fingerprint. Either way the host may receive integration passwords from then on.
	Approve(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error
	Reject(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error
	// Revoke stops accepting the bound key if it has this fingerprint (ErrChanged otherwise). The host stays bound.
	Revoke(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error
	// Forget removes the binding: the next key that signs for the host id is enrolled again.
	Forget(ctx context.Context, orgID, hostID string, a Actor, at time.Time) error
}

// Manager is the administration of host identities. Ingest replicas see a change within their cache time (30 seconds).
type Manager struct {
	store ManagerStore
	now   func() time.Time
}

// NewManager creates a manager.
func NewManager(store ManagerStore) *Manager { return &Manager{store: store, now: time.Now} }

// Overview returns the organization's setting and counts.
func (m *Manager) Overview(ctx context.Context, orgID string) (Overview, error) {
	return m.store.Overview(ctx, orgID, m.now().Add(-recent))
}

// SetMode changes the organization's mode.
func (m *Manager) SetMode(ctx context.Context, orgID string, mode Mode, a Actor) (Overview, error) {
	if !mode.Valid() {
		return Overview{}, ErrInvalid
	}
	if err := m.store.SetMode(ctx, orgID, mode, a, m.now()); err != nil {
		return Overview{}, err
	}
	return m.Overview(ctx, orgID)
}

// Hosts returns a page of hosts and the cursor of the next one ("" at the end).
func (m *Manager) Hosts(ctx context.Context, orgID string, f HostFilter) ([]Host, string, error) {
	if _, ok := hostWhere[f.State]; !ok {
		return nil, "", ErrInvalid
	}
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	f.Limit, f.FailingSince = limit+1, m.now().Add(-recent)
	hosts, err := m.store.Hosts(ctx, orgID, f)
	if err != nil {
		return nil, "", err
	}
	if len(hosts) > limit {
		return hosts[:limit], hosts[limit-1].HostID, nil
	}
	return hosts, "", nil
}

// Host returns one host, or ErrNotFound when no key is bound to it.
func (m *Manager) Host(ctx context.Context, orgID, hostID string) (Host, error) {
	return m.store.Host(ctx, orgID, hostID)
}

func (m *Manager) decide(ctx context.Context, orgID, hostID, fingerprint string,
	do func(ctx context.Context, orgID, hostID, fingerprint string, a Actor, at time.Time) error, a Actor) (Host, error) {
	fingerprint = strings.ToLower(strings.TrimSpace(fingerprint))
	if len(fingerprint) != 64 || !wire.ValidHostID(hostID) {
		return Host{}, ErrInvalid
	}
	if err := do(ctx, orgID, hostID, fingerprint, a, m.now()); err != nil {
		return Host{}, err
	}
	return m.store.Host(ctx, orgID, hostID)
}

// Approve accepts another key as the host's key. The fingerprint is required, so a key that appeared after the
// administrator looked cannot be approved by accident.
func (m *Manager) Approve(ctx context.Context, orgID, hostID, fingerprint string, a Actor) (Host, error) {
	return m.decide(ctx, orgID, hostID, fingerprint, m.store.Approve, a)
}

// Reject marks another key as not belonging to the host.
func (m *Manager) Reject(ctx context.Context, orgID, hostID, fingerprint string, a Actor) (Host, error) {
	return m.decide(ctx, orgID, hostID, fingerprint, m.store.Reject, a)
}

// Revoke stops accepting the host's key.
func (m *Manager) Revoke(ctx context.Context, orgID, hostID, fingerprint string, a Actor) (Host, error) {
	return m.decide(ctx, orgID, hostID, fingerprint, m.store.Revoke, a)
}

// Forget removes the host's binding.
func (m *Manager) Forget(ctx context.Context, orgID, hostID string, a Actor) error {
	return m.store.Forget(ctx, orgID, hostID, a, m.now())
}
