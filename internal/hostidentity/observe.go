package hostidentity

import (
	"context"
	"time"
)

func newObservations() Observations {
	return Observations{Verified: map[HostKey]time.Time{}, Candidates: map[CandidateKey]Tally{}, Failures: map[FailureKey]Tally{},
		Sensors: map[HostKey]Contact{}}
}

func (o Observations) empty() bool {
	return len(o.Verified) == 0 && len(o.Candidates) == 0 && len(o.Failures) == 0 && len(o.Sensors) == 0
}

func (t Tally) merge(u Tally) Tally {
	if t.Count == 0 {
		return u
	}
	t.Count += u.Count
	if u.First.Before(t.First) {
		t.First = u.First
	}
	if u.Last.After(t.Last) {
		t.Last, t.Addr = u.Last, u.Addr
	}
	return t
}

func (v *Verifier) sawVerified(h HostKey, at time.Time) {
	v.obsMu.Lock()
	defer v.obsMu.Unlock()
	v.obs.verified(h, at, v)
}

func (v *Verifier) sawCandidate(k CandidateKey, at time.Time, addr string) {
	v.obsMu.Lock()
	defer v.obsMu.Unlock()
	addTally(v, v.obs.Candidates, k, Tally{Count: 1, First: at, Last: at, Addr: addrHost(addr)})
}

func (v *Verifier) sawFailure(k FailureKey, at time.Time, addr string) {
	v.obsMu.Lock()
	defer v.obsMu.Unlock()
	addTally(v, v.obs.Failures, k, Tally{Count: 1, First: at, Last: at, Addr: addrHost(addr)})
}

// SawSensor records a sign of life of the security sensor of a verified host.
func (v *Verifier) SawSensor(res Result, hostName string) {
	host, ok := res.Verified()
	if !ok || res.org == nil {
		return
	}
	v.obsMu.Lock()
	defer v.obsMu.Unlock()
	v.obs.sensor(HostKey{res.org.org.ID, host}, Contact{At: v.o.Now(), HostName: hostName}, v)
}

func (o Observations) sensor(h HostKey, c Contact, v *Verifier) {
	old, ok := o.Sensors[h]
	if !ok && len(o.Sensors) >= v.o.MaxPending {
		v.lost.Inc()
		return
	}
	if c.At.After(old.At) {
		o.Sensors[h] = c
	}
}

func (o Observations) verified(h HostKey, at time.Time, v *Verifier) {
	old, ok := o.Verified[h]
	if !ok && len(o.Verified) >= v.o.MaxPending {
		v.lost.Inc()
		return
	}
	if at.After(old) {
		o.Verified[h] = at
	}
}

func addTally[K comparable](v *Verifier, m map[K]Tally, k K, t Tally) {
	old, ok := m[k]
	if !ok && len(m) >= v.o.MaxPending {
		v.lost.Add(float64(t.Count))
		return
	}
	m[k] = old.merge(t)
}

// Flush writes the pending observations. On failure they are kept for the next flush.
func (v *Verifier) Flush(ctx context.Context) error {
	v.obsMu.Lock()
	o := v.obs
	v.obs = newObservations()
	v.obsMu.Unlock()
	if o.empty() {
		return nil
	}
	err := v.store.WriteObservations(ctx, o)
	if err == nil {
		return nil
	}
	v.obsMu.Lock()
	defer v.obsMu.Unlock()
	for h, at := range o.Verified {
		v.obs.verified(h, at, v)
	}
	for h, c := range o.Sensors {
		v.obs.sensor(h, c, v)
	}
	for k, t := range o.Candidates {
		addTally(v, v.obs.Candidates, k, t)
	}
	for k, t := range o.Failures {
		addTally(v, v.obs.Failures, k, t)
	}
	return err
}

// Run writes observations every FlushInterval until ctx is done, then once more.
func (v *Verifier) Run(ctx context.Context) {
	t := time.NewTicker(v.o.FlushInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = v.Flush(fctx)
			cancel()
			return
		case <-t.C:
			fctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := v.Flush(fctx)
			// After the flush and only when it worked: "listening since" must not cover a time whose contacts are not stored.
			if s, ok := v.store.(LivenessStore); ok && err == nil {
				err = s.Alive(fctx, v.instance, v.o.Now())
			}
			if err != nil && ctx.Err() == nil {
				v.storeFailed("write observations", err)
			}
			cancel()
		}
	}
}
