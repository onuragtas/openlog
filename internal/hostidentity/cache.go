package hostidentity

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"
)

// orgState is the cached state of one organization. The loaded hosts are immutable; hosts this replica enrolled since
// are added to extra, so an enrolment does not copy the whole map.
type orgState struct {
	org       Org
	fetched   time.Time // last successful load
	refreshAt time.Time // next load attempt

	mu    sync.RWMutex
	extra map[string]Binding
}

func (s *orgState) host(id string) (Binding, bool) {
	s.mu.RLock()
	b, ok := s.extra[id]
	s.mu.RUnlock()
	if ok {
		return b, true
	}
	b, ok = s.org.Hosts[id]
	return b, ok
}

func (s *orgState) add(id string, b Binding) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.extra == nil {
		s.extra = map[string]Binding{}
	}
	s.extra[id] = b
}

func (s *orgState) size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.org.Hosts) + len(s.extra)
}

// state returns the organization's identity state, following the license key cache (internal/tenant/cache.go): entries
// live for TTL, concurrent loads share one query, and while PostgreSQL fails the last known state is served for up to
// MaxStale. After that, or when nothing is cached, it returns ErrUnavailable.
//
// The state is loaded per organization, not per host: a sender inventing host ids causes no queries.
//
// newerThan asks for a state loaded after that time, for a key that does not match the cached binding: it may have
// just been approved on another replica.
func (v *Verifier) state(ctx context.Context, tenantID string, newerThan time.Time) (*orgState, error) {
	v.mu.RLock()
	cur := v.orgs[tenantID]
	v.mu.RUnlock()
	fresh := func(s *orgState) bool {
		return s != nil && v.o.Now().Before(s.refreshAt) && !s.fetched.Before(newerThan)
	}
	if fresh(cur) {
		v.cache.WithLabelValues("hit").Inc()
		return cur, nil
	}
	r, err, _ := v.sf.Do(tenantID, func() (any, error) {
		v.mu.RLock()
		cur := v.orgs[tenantID]
		v.mu.RUnlock()
		if fresh(cur) {
			return cur, nil
		}
		now := v.o.Now()
		// While the store fails, a forced reload must not turn into one query per request.
		if cur != nil && now.Before(cur.refreshAt) && now.Sub(v.lastFailure()) < v.o.RetryInterval {
			return cur, nil
		}
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), v.o.LookupTimeout)
		org, err := v.store.LoadOrg(lctx, tenantID)
		cancel()
		if errors.Is(err, ErrNotFound) {
			// The license key resolved, so this is an organization being deleted: nothing to check against.
			org, err = Org{Mode: ModeOff}, nil
		}
		if err == nil {
			// fetched is the time before the query: what changed while it ran may be missing.
			ns := &orgState{org: org, fetched: now, refreshAt: now.Add(v.o.TTL)}
			v.put(tenantID, ns, now)
			v.cache.WithLabelValues("miss").Inc()
			return ns, nil
		}
		v.storeFailed("load", err)
		if cur != nil && now.Sub(cur.fetched) <= v.o.MaxStale {
			cur.mu.RLock()
			ns := &orgState{org: cur.org, fetched: cur.fetched, refreshAt: now.Add(v.o.RetryInterval), extra: maps.Clone(cur.extra)}
			cur.mu.RUnlock()
			v.put(tenantID, ns, now)
			v.cache.WithLabelValues("stale").Inc()
			return ns, nil
		}
		v.cache.WithLabelValues("unavailable").Inc()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	})
	if err != nil {
		return nil, err
	}
	return r.(*orgState), nil
}

// put stores an entry. When the cache is full, organizations past MaxStale go first, then everything.
func (v *Verifier) put(tenantID string, s *orgState, now time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, ok := v.orgs[tenantID]; !ok && len(v.orgs) >= v.o.MaxOrgs {
		for k, old := range v.orgs {
			if now.Sub(old.fetched) > v.o.MaxStale {
				delete(v.orgs, k)
			}
		}
		if len(v.orgs) >= v.o.MaxOrgs {
			v.orgs = map[string]*orgState{}
		}
	}
	v.orgs[tenantID] = s
}

func (v *Verifier) lastFailure() time.Time {
	v.errMu.Lock()
	defer v.errMu.Unlock()
	return v.lastErr
}

// storeFailed remembers a failure and logs at most every 10 seconds.
func (v *Verifier) storeFailed(op string, err error) {
	now := v.o.Now()
	v.errMu.Lock()
	v.lastErr = now
	quiet := now.Sub(v.lastLog) < 10*time.Second
	if !quiet {
		v.lastLog = now
	}
	v.errMu.Unlock()
	if !quiet {
		v.o.Log.Warn("host identity store failed; serving cached state", "op", op, "err", err)
	}
}
