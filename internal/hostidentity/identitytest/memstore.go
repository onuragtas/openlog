// Package identitytest is an in-memory store of host identities for tests.
package identitytest

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/onuragtas/openlog/internal/hostidentity"
	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

// OrgID is the organization every tenant of a MemStore belongs to.
const OrgID = "11111111-1111-1111-1111-111111111111"

type candidate struct {
	status string
	tally  hostidentity.Tally
}

type host struct {
	key        [32]byte
	status     string
	secrets    bool
	enrolled   time.Time
	from       string
	verified   *time.Time
	candidates map[[32]byte]candidate
	failures   map[string]hostidentity.Tally
}

// MemStore implements hostidentity.IngestStore and ManagerStore for one organization.
type MemStore struct {
	mu    sync.Mutex
	org   string
	mode  hostidentity.Mode
	hosts map[string]*host
	err   error

	Loads, Enrols int
	Audit         []string
}

// NewMemStore creates a store with the given mode.
func NewMemStore(mode hostidentity.Mode) *MemStore {
	return &MemStore{org: OrgID, mode: mode, hosts: map[string]*host{}}
}

// SetOrg changes the organization id.
func (s *MemStore) SetOrg(id string) { s.mu.Lock(); defer s.mu.Unlock(); s.org = id }

// Fail makes every call return err (nil: work again).
func (s *MemStore) Fail(err error) { s.mu.Lock(); defer s.mu.Unlock(); s.err = err }

// Mode sets the mode without an audit entry.
func (s *MemStore) Mode(m hostidentity.Mode) { s.mu.Lock(); defer s.mu.Unlock(); s.mode = m }

// Calls returns how often LoadOrg and Enrol ran.
func (s *MemStore) Calls() (loads, enrols int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Loads, s.Enrols
}

// LoadOrg implements hostidentity.IngestStore.
func (s *MemStore) LoadOrg(context.Context, string) (hostidentity.Org, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Loads++
	if s.err != nil {
		return hostidentity.Org{}, s.err
	}
	o := hostidentity.Org{ID: s.org, Mode: s.mode, Hosts: map[string]hostidentity.Binding{}}
	for id, h := range s.hosts {
		o.Hosts[id] = hostidentity.Binding{PublicKey: h.key, Status: h.status, Secrets: h.secrets}
	}
	return o, nil
}

// Enrol implements hostidentity.IngestStore.
func (s *MemStore) Enrol(_ context.Context, k hostidentity.HostKey, key [32]byte, addr string, at time.Time) (hostidentity.Binding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Enrols++
	if s.err != nil {
		return hostidentity.Binding{}, s.err
	}
	h := s.hosts[k.HostID]
	if h == nil {
		h = &host{key: key, status: hostidentity.StatusActive, enrolled: at, from: addr,
			candidates: map[[32]byte]candidate{}, failures: map[string]hostidentity.Tally{}}
		s.hosts[k.HostID] = h
	}
	return hostidentity.Binding{PublicKey: h.key, Status: h.status, Secrets: h.secrets}, nil
}

func add(a, b hostidentity.Tally) hostidentity.Tally {
	if a.Count == 0 {
		return b
	}
	a.Count, a.Last, a.Addr = a.Count+b.Count, b.Last, b.Addr
	return a
}

// WriteObservations implements hostidentity.IngestStore.
func (s *MemStore) WriteObservations(_ context.Context, o hostidentity.Observations) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	for k, at := range o.Verified {
		if h := s.hosts[k.HostID]; h != nil {
			h.verified = &at
		}
	}
	for k, t := range o.Candidates {
		if h := s.hosts[k.HostID]; h != nil && h.key != k.PublicKey {
			c := h.candidates[k.PublicKey]
			if c.status == "" {
				c.status = hostidentity.CandidatePending
			}
			c.tally = add(c.tally, t)
			h.candidates[k.PublicKey] = c
		}
	}
	for k, t := range o.Failures {
		if h := s.hosts[k.HostID]; h != nil {
			h.failures[k.Reason] = add(h.failures[k.Reason], t)
		}
	}
	return nil
}

func (h *host) pending() bool {
	for _, c := range h.candidates {
		if c.status == hostidentity.CandidatePending {
			return true
		}
	}
	return false
}

// Overview implements hostidentity.ManagerStore.
func (s *MemStore) Overview(context.Context, string, time.Time) (hostidentity.Overview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := hostidentity.Overview{Mode: s.mode}
	for _, h := range s.hosts {
		if h.status == hostidentity.StatusActive {
			o.Active++
			if !h.secrets {
				o.Unapproved++
			}
		} else {
			o.Revoked++
		}
		if h.pending() {
			o.Pending++
		}
		if len(h.failures) > 0 {
			o.Failing++
		}
	}
	return o, s.err
}

// SetMode implements hostidentity.ManagerStore.
func (s *MemStore) SetMode(_ context.Context, _ string, m hostidentity.Mode, a hostidentity.Actor, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mode = m
	s.Audit = append(s.Audit, "host_identity.mode "+string(m)+" "+a.Email)
	return s.err
}

func (s *MemStore) view(id string, h *host) hostidentity.Host {
	v := hostidentity.Host{HostID: id, Fingerprint: wire.Fingerprint(h.key[:]), Status: h.status, EnrolledAt: h.enrolled,
		EnrolledFrom: h.from, LastVerifiedAt: h.verified, PasswordsAllowed: h.secrets}
	for k, c := range h.candidates {
		v.Candidates = append(v.Candidates, hostidentity.Candidate{Fingerprint: wire.Fingerprint(k[:]), Status: c.status,
			Requests: c.tally.Count, FirstSeenAt: c.tally.First, LastSeenAt: c.tally.Last, LastAddress: c.tally.Addr})
	}
	sort.Slice(v.Candidates, func(i, j int) bool { return v.Candidates[i].Fingerprint < v.Candidates[j].Fingerprint })
	for r, t := range h.failures {
		v.Failures = append(v.Failures, hostidentity.Failure{Reason: r, Requests: t.Count, FirstAt: t.First, LastAt: t.Last, LastAddress: t.Addr})
	}
	sort.Slice(v.Failures, func(i, j int) bool { return v.Failures[i].Reason < v.Failures[j].Reason })
	return v
}

// Hosts implements hostidentity.ManagerStore.
func (s *MemStore) Hosts(_ context.Context, _ string, f hostidentity.HostFilter) ([]hostidentity.Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []hostidentity.Host
	for id, h := range s.hosts {
		if id <= f.After || !strings.Contains(id, f.Query) || (f.State == "pending" && !h.pending()) ||
			(f.State == "failing" && len(h.failures) == 0) || (f.State == "unapproved" && (h.secrets || h.status != hostidentity.StatusActive)) ||
			(f.State == "revoked" && h.status != hostidentity.StatusRevoked) {
			continue
		}
		out = append(out, s.view(id, h))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].HostID < out[j].HostID })
	return out[:min(len(out), f.Limit)], s.err
}

// Host implements hostidentity.ManagerStore.
func (s *MemStore) Host(_ context.Context, _, hostID string) (hostidentity.Host, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hosts[hostID]
	if h == nil {
		return hostidentity.Host{}, hostidentity.ErrNotFound
	}
	return s.view(hostID, h), s.err
}

func (s *MemStore) candidate(hostID, fingerprint string) (*host, [32]byte, error) {
	h := s.hosts[hostID]
	if h == nil {
		return nil, [32]byte{}, hostidentity.ErrNotFound
	}
	for k := range h.candidates {
		if wire.Fingerprint(k[:]) == fingerprint {
			return h, k, nil
		}
	}
	return nil, [32]byte{}, hostidentity.ErrNotFound
}

// Approve implements hostidentity.ManagerStore.
func (s *MemStore) Approve(_ context.Context, _, hostID, fingerprint string, a hostidentity.Actor, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h := s.hosts[hostID]; h != nil && h.status == hostidentity.StatusActive && wire.Fingerprint(h.key[:]) == fingerprint {
		h.secrets = true
		s.Audit = append(s.Audit, "host_identity.approve "+hostID+" "+a.Email)
		return nil
	}
	h, k, err := s.candidate(hostID, fingerprint)
	if err != nil {
		return err
	}
	h.secrets = true
	delete(h.candidates, k)
	h.candidates[h.key] = candidate{status: hostidentity.CandidateReplaced, tally: hostidentity.Tally{First: at, Last: at}}
	h.key, h.status, h.enrolled, h.verified = k, hostidentity.StatusActive, at, nil
	delete(h.failures, wire.ReasonKeyMismatch)
	delete(h.failures, wire.ReasonRevoked)
	s.Audit = append(s.Audit, "host_identity.approve "+hostID+" "+a.Email)
	return nil
}

// Reject implements hostidentity.ManagerStore.
func (s *MemStore) Reject(_ context.Context, _, hostID, fingerprint string, a hostidentity.Actor, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, k, err := s.candidate(hostID, fingerprint)
	if err != nil {
		return err
	}
	c := h.candidates[k]
	c.status = hostidentity.CandidateRejected
	h.candidates[k] = c
	s.Audit = append(s.Audit, "host_identity.reject "+hostID+" "+a.Email)
	return nil
}

// Revoke implements hostidentity.ManagerStore.
func (s *MemStore) Revoke(_ context.Context, _, hostID, fingerprint string, a hostidentity.Actor, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hosts[hostID]
	switch {
	case h == nil:
		return hostidentity.ErrNotFound
	case wire.Fingerprint(h.key[:]) != fingerprint:
		return hostidentity.ErrChanged
	}
	h.status = hostidentity.StatusRevoked
	s.Audit = append(s.Audit, "host_identity.revoke "+hostID+" "+a.Email)
	return nil
}

// Forget implements hostidentity.ManagerStore.
func (s *MemStore) Forget(_ context.Context, _, hostID string, a hostidentity.Actor, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hosts[hostID] == nil {
		return hostidentity.ErrNotFound
	}
	delete(s.hosts, hostID)
	s.Audit = append(s.Audit, "host_identity.forget "+hostID+" "+a.Email)
	return nil
}
