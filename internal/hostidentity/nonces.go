package hostidentity

import (
	"crypto/sha256"
	"sync"
	"time"
)

// nonces remembers the requests this replica accepted for as long as their timestamp would still be accepted.
//
// Two generations instead of an expiry per entry: a lookup is two map reads and forgetting is dropping a map, so the
// cost does not depend on how many are held. A generation lives for the longest time an entry can matter: a request
// signed maxSkew in the future is acceptable until 2*maxSkew from now.
type nonces struct {
	life time.Duration
	max  int // per generation

	mu        sync.Mutex
	cur, prev map[[16]byte]struct{}
	rotated   time.Time
}

func newNonces(maxSkew time.Duration, maxEntries int) *nonces {
	return &nonces{life: 2 * maxSkew, max: max(maxEntries/2, 1), cur: map[[16]byte]struct{}{}}
}

// add records a request and reports whether it is new. evicted reports that remembered requests had to be dropped
// early to bound memory: until the window has passed, those could be replayed to this replica.
func (n *nonces) add(tenantID string, pub [32]byte, nonce [16]byte, now time.Time) (isNew, evicted bool) {
	h := sha256.New()
	h.Write(pub[:])
	h.Write(nonce[:])
	h.Write([]byte(tenantID))
	var k [16]byte
	copy(k[:], h.Sum(nil))

	n.mu.Lock()
	defer n.mu.Unlock()
	switch since := now.Sub(n.rotated); {
	case since >= 2*n.life:
		n.prev, n.cur, n.rotated = nil, map[[16]byte]struct{}{}, now
	case since >= n.life:
		n.prev, n.cur, n.rotated = n.cur, map[[16]byte]struct{}{}, now
	}
	if _, ok := n.cur[k]; ok {
		return false, false
	}
	if _, ok := n.prev[k]; ok {
		return false, false
	}
	if len(n.cur) >= n.max {
		evicted = len(n.prev) > 0
		n.prev, n.cur, n.rotated = n.cur, map[[16]byte]struct{}{}, now
	}
	n.cur[k] = struct{}{}
	return true, evicted
}

func (n *nonces) len() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.cur) + len(n.prev)
}
