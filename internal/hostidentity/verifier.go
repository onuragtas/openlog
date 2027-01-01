package hostidentity

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/sync/singleflight"

	wire "github.com/onuragtas/openlog/libs/release/hostidentity"
)

// Options configure a Verifier. Zero values take the defaults in brackets.
type Options struct {
	TTL           time.Duration // organization state is reloaded after this [30s]
	MaxStale      time.Duration // serve it this long past its last successful load while the store fails [15m]
	RetryInterval time.Duration // while the store fails, retry at most this often [5s]
	LookupTimeout time.Duration // per store call [2s]
	MaxSkew       time.Duration // accepted distance between a signature's time and this clock, either way [5m]
	FlushInterval time.Duration // observations are written this often [10s]
	MaxOrgs       int           // cached organizations [100000]
	MaxHosts      int           // enrolled hosts per organization [100000]
	MaxNonces     int           // remembered requests [2000000]
	MaxPending    int           // observations of each kind held between two writes [50000]
	Registerer    prometheus.Registerer
	Log           *slog.Logger
	Now           func() time.Time
}

// rebindRefresh limits reloads caused by a key that does not match the cached binding.
const rebindRefresh = 5 * time.Second

func (o *Options) defaults() {
	dur := func(d *time.Duration, v time.Duration) {
		if *d <= 0 {
			*d = v
		}
	}
	num := func(n *int, v int) {
		if *n <= 0 {
			*n = v
		}
	}
	dur(&o.TTL, 30*time.Second)
	dur(&o.MaxStale, 15*time.Minute)
	dur(&o.RetryInterval, 5*time.Second)
	dur(&o.LookupTimeout, 2*time.Second)
	dur(&o.MaxSkew, 5*time.Minute)
	dur(&o.FlushInterval, 10*time.Second)
	num(&o.MaxOrgs, 100_000)
	num(&o.MaxHosts, 100_000)
	num(&o.MaxNonces, 2_000_000)
	num(&o.MaxPending, 50_000)
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	if o.Now == nil {
		o.Now = time.Now
	}
}

// Verifier checks request signatures on ingest. It is safe for concurrent use.
type Verifier struct {
	store IngestStore
	// instance names this process in ingest_liveness.
	instance string
	o        Options
	sf       singleflight.Group
	nonces   *nonces

	mu   sync.RWMutex
	orgs map[string]*orgState // by tenant id

	errMu            sync.Mutex
	lastErr, lastLog time.Time

	obsMu sync.Mutex
	obs   Observations

	requests *prometheus.CounterVec
	cache    *prometheus.CounterVec
	evicted  prometheus.Counter
	lost     prometheus.Counter
}

// NewVerifier creates a verifier. Call Run to write what it observes.
func NewVerifier(store IngestStore, o Options) *Verifier {
	o.defaults()
	v := &Verifier{store: store, instance: uuid.NewString(), o: o, orgs: map[string]*orgState{}, nonces: newNonces(o.MaxSkew, o.MaxNonces), obs: newObservations(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "openlog_host_identity_requests_total",
			Help: "Requests checked against the host identity, by organization mode and result: verified, enrolled (first key of a host), or the reason a check failed. In mode enforce the failed ones were refused.",
		}, []string{"mode", "result"}),
		cache: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "openlog_host_identity_cache_total",
			Help: "Host identity cache lookups by result: hit, miss (store load), stale (served while the store fails), unavailable.",
		}, []string{"result"}),
		evicted: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "openlog_host_identity_replay_evictions_total",
			Help: "Times the replay memory was full and its older half was dropped early.",
		}),
		lost: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "openlog_host_identity_observations_dropped_total",
			Help: "Observations (verified hosts, other keys, failed checks) not recorded because too many were waiting to be written.",
		}),
	}
	if o.Registerer != nil {
		o.Registerer.MustRegister(v.requests, v.cache, v.evicted, v.lost, prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "openlog_host_identity_replay_entries", Help: "Requests held in the replay memory.",
		}, func() float64 { return float64(v.nonces.len()) }))
	}
	return v
}

// Request is what Verify needs of an HTTP request.
type Request struct {
	TenantID   string // resolved from LicenseKey
	LicenseKey string
	Method     string
	Path       string
	Header     http.Header
	RemoteAddr string
	Body       []byte // after Content-Encoding was removed
}

// Result is the outcome of Verify.
type Result struct {
	// Signed reports that the request carried an identity header, valid or not. The remaining fields are empty when it
	// did not.
	Signed bool
	Mode   Mode
	// HostID is the claimed host id ("" when the header is malformed). It is proven only when Reason is "".
	HostID string
	// Reason is why the check failed (wire.Reason*); "" when it passed or the mode is off.
	Reason string

	org *orgState
}

// Verified returns the proven host id.
func (r Result) Verified() (string, bool) {
	return r.HostID, r.Signed && r.Mode != ModeOff && r.Reason == ""
}

// Secrets reports whether passwords may go into the answer: the request is from a proven host that an administrator approved.
func (r Result) Secrets() bool {
	id, ok := r.Verified()
	if !ok || r.org == nil {
		return false
	}
	b, ok := r.org.host(id)
	return ok && b.Secrets
}

// Refuse reports whether the whole request must be refused.
func (r Result) Refuse() bool { return r.Mode == ModeEnforce && r.Reason != "" }

// Verify checks the identity header of a request whose license key was resolved. A request without the header costs
// nothing here; HostData decides about it. The error is always ErrUnavailable.
//
// The payload is not looked at: the caller must compare every host.id in it with the result and report a difference
// with PayloadMismatch.
func (v *Verifier) Verify(ctx context.Context, r Request) (Result, error) {
	values := r.Header.Values(wire.Header)
	if len(values) == 0 {
		return Result{}, nil
	}
	st, err := v.state(ctx, r.TenantID, time.Time{})
	if err != nil {
		return Result{Signed: true}, err
	}
	res := Result{Signed: true, Mode: st.org.Mode, org: st}
	if res.Mode == ModeOff {
		return res, nil
	}
	enrolled := false
	res.Reason, enrolled, err = v.check(ctx, r, values, st, &res)
	if err != nil {
		if res.Mode == ModeEnforce {
			return res, err
		}
		res.Reason = wire.ReasonUnavailable // observe never refuses; the host is just not proven
	}
	switch {
	case res.Reason != "":
		v.fail(res, r.RemoteAddr)
	case enrolled:
		v.requests.WithLabelValues(string(res.Mode), "enrolled").Inc()
	default:
		v.requests.WithLabelValues(string(res.Mode), "verified").Inc()
	}
	return res, nil
}

func (v *Verifier) check(ctx context.Context, r Request, values []string, st *orgState, res *Result) (reason string, enrolled bool, err error) {
	if len(values) != 1 {
		return wire.ReasonMalformed, false, nil
	}
	c, perr := wire.Parse(values[0])
	if perr != nil {
		return wire.ReasonMalformed, false, nil
	}
	res.HostID = c.HostID
	now := v.o.Now()
	if d := now.Sub(c.Time); d > v.o.MaxSkew || d < -v.o.MaxSkew {
		return wire.ReasonClockSkew, false, nil
	}
	// The signature comes before everything that writes, waits or remembers: only the holder of a key gets that far.
	if !c.Verify(wire.Request{Method: r.Method, Path: r.Path, LicenseKey: r.LicenseKey, BodySHA256: wire.BodyDigest(r.Body)}) {
		return wire.ReasonBadSignature, false, nil
	}
	pub := [32]byte(c.PublicKey)
	b, bound := st.host(c.HostID)
	if bound && (b.PublicKey != pub || b.Status != StatusActive) {
		// Possibly approved a moment ago: look again before refusing.
		if st, err = v.state(ctx, r.TenantID, now.Add(-rebindRefresh)); err != nil {
			return "", false, err
		}
		res.org, res.Mode = st, st.org.Mode
		b, bound = st.host(c.HostID)
	}
	host := HostKey{OrgID: st.org.ID, HostID: c.HostID}
	if !bound {
		if res.Mode == ModeOff { // switched off meanwhile
			return "", false, nil
		}
		if st.size() >= v.o.MaxHosts {
			return wire.ReasonHostLimit, false, nil
		}
		ectx, cancel := context.WithTimeout(context.WithoutCancel(ctx), v.o.LookupTimeout)
		b, err = v.store.Enrol(ectx, host, pub, addrHost(r.RemoteAddr), now)
		cancel()
		if err != nil {
			v.storeFailed("enrol", err)
			return "", false, ErrUnavailable
		}
		st.add(c.HostID, b)
		enrolled = b.PublicKey == pub
	}
	switch {
	case b.PublicKey != pub:
		v.sawCandidate(CandidateKey{host, pub}, now, r.RemoteAddr)
		return wire.ReasonKeyMismatch, false, nil
	case b.Status != StatusActive:
		return wire.ReasonRevoked, false, nil
	}
	// Last, so that a request refused above does not use up its nonce.
	isNew, evicted := v.nonces.add(r.TenantID, pub, c.Nonce, now)
	if evicted {
		v.evicted.Inc()
	}
	if !isNew {
		return wire.ReasonReplay, false, nil
	}
	v.sawVerified(host, now)
	return "", enrolled, nil
}

// PayloadMismatch turns a passed check into a failed one: the payload names a host other than the signed one.
func (v *Verifier) PayloadMismatch(res *Result, remoteAddr string) {
	if _, ok := res.Verified(); !ok {
		return
	}
	res.Reason = wire.ReasonPayloadMismatch
	v.fail(*res, remoteAddr)
}

// fail counts a failed check. Per host only for bound hosts: anybody with a license key can name any other.
func (v *Verifier) fail(res Result, remoteAddr string) {
	v.requests.WithLabelValues(string(res.Mode), res.Reason).Inc()
	if res.HostID == "" || res.org == nil {
		return
	}
	if _, bound := res.org.host(res.HostID); bound {
		v.sawFailure(FailureKey{HostKey{res.org.org.ID, res.HostID}, res.Reason}, v.o.Now(), remoteAddr)
	}
}

// HostData decides about unsigned host data: hosts are the host ids it claims (what counts as host data is the
// caller's definition, see docs/contracts/host-identity.md §5). It returns those that must be refused: bound hosts of
// an organization in mode enforce. In observe they are only counted. The error is always ErrUnavailable.
func (v *Verifier) HostData(ctx context.Context, tenantID string, hosts []string, remoteAddr string) (refused map[string]bool, err error) {
	if len(hosts) == 0 {
		return nil, nil
	}
	st, err := v.state(ctx, tenantID, time.Time{})
	if err != nil {
		return nil, err
	}
	if st.org.Mode == ModeOff {
		return nil, nil
	}
	found := false
	for _, h := range hosts {
		if _, bound := st.host(h); !bound {
			continue
		}
		found = true
		v.sawFailure(FailureKey{HostKey{st.org.ID, h}, wire.ReasonUnsigned}, v.o.Now(), remoteAddr)
		if st.org.Mode == ModeEnforce {
			if refused == nil {
				refused = map[string]bool{}
			}
			refused[h] = true
		}
	}
	if found {
		v.requests.WithLabelValues(string(st.org.Mode), wire.ReasonUnsigned).Inc()
	}
	return refused, nil
}

// addrHost drops the port of a remote address.
func addrHost(addr string) string {
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	if len(addr) > 64 {
		return ""
	}
	return addr
}
