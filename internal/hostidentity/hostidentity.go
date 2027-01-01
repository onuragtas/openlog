// Package hostidentity decides which machine a request comes from (docs/contracts/host-identity.md, D-160).
//
// A license key authenticates an organization; host.id is what the sender claims. An agent therefore signs its requests
// with a key that is bound to (organization, host.id) on first use. Verifier checks the signature on ingest, Manager
// is the administrator's side, and VerifiedHost tells the rest of the backend the result.
//
// The wire format is shared with the agents: libs/release/hostidentity.
package hostidentity

import (
	"context"
	"errors"
	"time"
)

// Mode is an organization's setting (organizations.host_identity_mode).
type Mode string

// Modes.
const (
	ModeOff     Mode = "off"     // signatures are neither checked nor enrolled
	ModeObserve Mode = "observe" // checked, enrolled and counted; nothing is refused (default)
	ModeEnforce Mode = "enforce" // host data that fails a check is refused
)

// Valid reports whether m is a known mode.
func (m Mode) Valid() bool { return m == ModeOff || m == ModeObserve || m == ModeEnforce }

// Status of a bound key.
const (
	StatusActive  = "active"
	StatusRevoked = "revoked"
)

// Status of another key that signed for a bound host.
const (
	CandidatePending  = "pending"
	CandidateRejected = "rejected"
	CandidateReplaced = "replaced"
)

// Errors.
var (
	// ErrUnavailable: the identity state is needed for a decision, is not cached and cannot be read. Ingest answers
	// 503 so the sender keeps the data, as it does for an unknown license key (tenant.ErrUnavailable).
	ErrUnavailable = errors.New("host identity store unavailable")
	ErrNotFound    = errors.New("host identity: not found")
)

// Binding is the key a host id is bound to.
type Binding struct {
	PublicKey [32]byte
	Status    string
	// Secrets: the host may receive integration passwords. Binding a key does not give it: anybody with a license key can
	// bind a host id nobody has used.
	Secrets bool
}

// Org is an organization's identity state as ingest needs it.
type Org struct {
	ID    string
	Mode  Mode
	Hosts map[string]Binding
}

// HostKey names a host of an organization.
type HostKey struct{ OrgID, HostID string }

// CandidateKey is another key that signed for a bound host.
type CandidateKey struct {
	HostKey
	PublicKey [32]byte
}

// FailureKey counts failed checks of a bound host.
type FailureKey struct {
	HostKey
	Reason string
}

// Tally accumulates occurrences between two writes.
type Tally struct {
	Count       int64
	First, Last time.Time
	Addr        string
}

// Observations are what ingest writes in batches.
type Observations struct {
	Verified   map[HostKey]time.Time
	Candidates map[CandidateKey]Tally
	Failures   map[FailureKey]Tally
	// Sensors are the hosts whose security sensor sent something.
	Sensors map[HostKey]Contact
}

// Contact is the latest sign of life of a host's security sensor.
type Contact struct {
	At       time.Time
	HostName string
}

// LivenessStore is an IngestStore that also records that an ingest process is listening (PGStore). Silence of a host counts only
// against that: nobody can be heard while ingest is down.
type LivenessStore interface {
	Alive(ctx context.Context, instance string, at time.Time) error
}

// IngestStore is the persistence ingest needs (PGStore).
type IngestStore interface {
	// LoadOrg returns the state of the organization with tenantID, or ErrNotFound.
	LoadOrg(ctx context.Context, tenantID string) (Org, error)
	// Enrol binds the host to key unless it is bound already, and returns the binding in force afterwards. Of two
	// concurrent first enrolments exactly one wins, and both callers see the winner.
	Enrol(ctx context.Context, h HostKey, key [32]byte, addr string, at time.Time) (Binding, error)
	// WriteObservations adds a batch. Hosts that are no longer bound are skipped.
	WriteObservations(ctx context.Context, o Observations) error
}

type verifiedKey struct{}

// WithVerifiedHost marks ctx as belonging to a request whose signature proved hostID. Only code that ran
// Verifier.Verify may call it.
func WithVerifiedHost(ctx context.Context, hostID string) context.Context {
	return context.WithValue(ctx, verifiedKey{}, hostID)
}

// VerifiedHost answers "is this request from a verified host, and which": ok is true only when the request carried a
// valid, fresh signature of the active key of hostID, and every host.id in its payload is hostID. It holds in both
// observe and enforce mode; in mode off it is always false.
//
// false means "not proven", not "forged": old agents, language agents and third-party senders are never verified.
func VerifiedHost(ctx context.Context) (hostID string, ok bool) {
	hostID, ok = ctx.Value(verifiedKey{}).(string)
	return hostID, ok
}
