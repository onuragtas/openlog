package security

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/dmarc"
)

// DMARC reports (docs/contracts/dmarc.md, D-176): who sends e-mail in the name of an organization's domains. This file reads the mailboxes
// and judges; dmarc_store.go keeps the reports. Only domains that the organization has proven for the scanner are looked at.

const (
	dmarcKeep        = 30 * 24 * time.Hour
	dmarcWindow      = 7 * 24 * time.Hour  // of a source that never passes
	dmarcQuiet       = 14 * 24 * time.Hour // without a failure, before a stricter policy is proposed
	dmarcQuietDays   = 10                  // of those, on how many there have to be reports
	dmarcFresh       = 3 * 24 * time.Hour  // reports come daily; without one for longer nothing is concluded
	dmarcInterval    = time.Hour
	dmarcMailsPerRun = 200
	dmarcLease       = 2 * time.Minute
	dmarcTimeout     = 100 * time.Second // below the lease
	// dmarcFailures in a row are a finding: a mail server that restarts is not.
	dmarcFailures = 2
	// A forged campaign comes from thousands of addresses. More than this are one finding.
	maxDMARCSources = 20
)

// CategoryDMARC are conclusions from DMARC reports. Built-in rules only.
const CategoryDMARC = "dmarc"

// States of CategoryDMARC.
const (
	DMARCUnauthorized = "unauthorized_source"
	DMARCReady        = "ready_for_reject"
	DMARCUnreadable   = "mailbox_unreadable"
)

// Subject types of the findings.
const (
	SubjectDomain  = "domain"
	SubjectMailbox = "mailbox"
)

// DMARCOptions configure a DMARCReader.
type DMARCOptions struct {
	Instance string
	// Dial connects to a mail server, at addresses the operator allows only.
	Dial       func(ctx context.Context, network, address string) (net.Conn, error)
	Log        *slog.Logger
	Registerer prometheus.Registerer

	mailbox func(*dmarc.Mailbox) // tests: another certificate authority
}

// DMARCReader reads the mailboxes of the organizations and judges their reports.
type DMARCReader struct {
	store *Store
	o     DMARCOptions
	runs  *prometheus.CounterVec
}

// NewDMARCReader creates a reader. Any number may run: the database gives each mailbox to one of them.
func NewDMARCReader(store *Store, o DMARCOptions) *DMARCReader {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	d := &DMARCReader{store: store, o: o, runs: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "openlog_security_dmarc_runs_total",
		Help: "Readings of an organization's DMARC mailbox and evaluations of its reports by result."}, []string{"result"})}
	if o.Registerer != nil {
		o.Registerer.MustRegister(d.runs)
	}
	return d
}

// Run works until ctx is done.
func (d *DMARCReader) Run(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := d.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			d.o.Log.Warn("DMARC round failed", "err", err)
		}
		if n > 0 && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(15 * time.Second):
		}
	}
}

// RunOnce handles one organization that is due and returns how many there were.
func (d *DMARCReader) RunOnce(ctx context.Context) (int, error) {
	box, err := d.store.claimDMARC(ctx, d.o.Instance)
	if err != nil || box == nil {
		return 0, err
	}
	rctx, cancel := context.WithTimeout(ctx, dmarcTimeout)
	defer cancel()
	result := "ok"
	var soon time.Duration
	if box.Host != "" {
		more, err := d.read(rctx, box)
		switch {
		case errors.Is(err, ErrLeaseLost): // the settings changed meanwhile, or another pod took over
			d.runs.WithLabelValues("lease_lost").Inc()
			return 1, nil
		case err != nil:
			if ctx.Err() != nil {
				return 1, ctx.Err()
			}
			result = "mailbox_error"
			d.o.Log.Warn("DMARC mailbox not read", "org_id", box.OrgID, "host", box.Host, "err", err)
		case more:
			soon = time.Second
		}
	}
	fctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer stop()
	err = d.store.evaluateDMARC(fctx, box)
	if err != nil {
		result, soon = "error", time.Minute
	}
	d.runs.WithLabelValues(result).Inc()
	return 1, errors.Join(err, d.store.finishDMARC(fctx, d.o.Instance, box, soon))
}

// read stores the new reports of the mailbox. The position is stored after every e-mail's reports are, so a crash reads some again, and a
// report that is there already changes nothing.
func (d *DMARCReader) read(ctx context.Context, box *dmarcBox) (more bool, err error) {
	s := d.store
	password, err := s.openDMARCPassword(ctx, box)
	if err != nil {
		return false, s.dmarcRead(ctx, d.o.Instance, box, dmarc.Position{Validity: box.Validity, UID: box.UID}, nil, err)
	}
	domains, err := s.provenDomains(ctx, box.OrgID)
	if err != nil {
		return false, err
	}
	m := dmarc.Mailbox{Host: box.Host, User: box.User, Password: password, Folder: box.Folder, Dial: d.o.Dial}
	if d.o.mailbox != nil {
		d.o.mailbox(&m)
	}
	var (
		res     DMARCResult
		storing error
	)
	pos, more, err := m.Read(ctx, dmarc.Position{Validity: box.Validity, UID: box.UID}, dmarcMailsPerRun, func(raw []byte) error {
		res.Mails++
		reports, perr := dmarc.ParseMail(raw)
		if perr != nil {
			res.NoReport++
			return nil // read once: it will not become a report
		}
		for _, r := range reports {
			if storing = s.addDMARCReport(ctx, box.OrgID, r, domains, &res); storing != nil {
				return storing
			}
		}
		return nil
	})
	if storing != nil {
		return false, storing // PostgreSQL, not the mailbox
	}
	return more && err == nil, errors.Join(s.dmarcRead(ctx, d.o.Instance, box, pos, &res, err), err)
}

// dmarcSource is what is known of one sending address of a domain.
type dmarcSource struct {
	Address                        string
	Messages, SPF, DKIM, Passed    int64
	FailedWeek, Fortnight, FailedF int64 // FailedF: of Fortnight
	LastSeen                       time.Time
}

// dmarcDomain is what is known of a domain.
type dmarcDomain struct {
	Domain              string
	Policy, SubPolicy   string
	Percent             int
	Reports             int
	Reporters           int
	FirstBegin, LastEnd time.Time
	Days                int // with reports, of the last fortnight
	Sources             []dmarcSource
}

// judgement is what follows from the reports.
type judgement struct {
	// Unauthorized never passed and sent more than the limit, the most active first.
	Unauthorized []dmarcSource
	Ready        bool
	Legitimate   int
	LegitimateN  int64
}

func allowedSource(address string, allowed []netip.Prefix) bool {
	a, err := netip.ParseAddr(address)
	return err == nil && slices.ContainsFunc(allowed, func(p netip.Prefix) bool { return p.Contains(a) })
}

// judgeDMARC draws the conclusions of a domain.
func judgeDMARC(d *dmarcDomain, allowed []netip.Prefix, minMessages int64, now time.Time) judgement {
	var j judgement
	ok := true
	for _, x := range d.Sources {
		known := allowedSource(x.Address, allowed)
		if x.Passed == 0 && !known {
			if x.FailedWeek > minMessages {
				j.Unauthorized = append(j.Unauthorized, x)
			}
			continue // never passes: not ours, and a stricter policy is there to stop it
		}
		if x.Fortnight > 0 {
			j.Legitimate++
			j.LegitimateN += x.Fortnight
			ok = ok && x.FailedF == 0
		}
	}
	slices.SortStableFunc(j.Unauthorized, func(a, b dmarcSource) int {
		return int(min(max(b.FailedWeek-a.FailedWeek, -1), 1))
	})
	since := now.Add(-dmarcQuiet)
	j.Ready = ok && j.Legitimate > 0 && (d.Policy == "none" || d.Policy == "quarantine") && d.Days >= dmarcQuietDays &&
		d.FirstBegin.Before(since.Add(24*time.Hour)) && now.Sub(d.LastEnd) <= dmarcFresh
	return j
}

// evaluateDMARC makes the findings equal to what the reports say. A domain without a recent report keeps its findings as they are.
func (s *Store) evaluateDMARC(ctx context.Context, box *dmarcBox) error {
	all, err := s.sensorRules(ctx, box.OrgID)
	if err != nil {
		return err
	}
	var rules []*Rule
	for _, r := range all {
		if r.Category == CategoryDMARC {
			rules = append(rules, r)
		}
	}
	now := s.clock()
	state := func(subject Subject, scope, name string, fields map[string]string, text string) []Observation {
		f := map[string]string{"State": name}
		for k, v := range fields {
			f[k] = v
		}
		e := Event{At: now, Category: CategoryDMARC, Fields: f}
		var out []Observation
		for _, r := range rules {
			if got, ok := r.Match(&e); ok {
				o := sensorObservation(r, &e, got, text)
				o.Kind, o.Subject, o.Scope, o.HostVerified = KindState, subject, scope, nil
				out = append(out, o)
			}
		}
		return out
	}

	var obs []Observation
	if box.Host != "" && box.Failures >= dmarcFailures {
		who := box.User + "@" + box.Host
		obs = state(Subject{Type: SubjectMailbox, ID: who, Name: who}, "dmarc-mailbox", DMARCUnreadable, nil, box.Error)
	}
	if box.Host == "" || box.Failures == 0 || len(obs) > 0 {
		if _, err := s.syncStates(ctx, box.OrgID, "dmarc-mailbox", obs); err != nil {
			return err
		}
	}

	domains, err := s.dmarcDomains(ctx, box.OrgID)
	if err != nil {
		return err
	}
	for i := range domains {
		d := &domains[i]
		if now.Sub(d.LastEnd) > dmarcFresh {
			continue
		}
		allowed, err := s.allowedNetworks(ctx, box.OrgID, d.Domain)
		if err != nil {
			return err
		}
		j := judgeDMARC(d, allowed, int64(box.MinMessages), now)
		scope, subject := "dmarc:"+d.Domain, Subject{Type: SubjectDomain, ID: d.Domain, Name: d.Domain}
		report, rest, err := s.pickSources(ctx, box.OrgID, scope, j.Unauthorized)
		if err != nil {
			return err
		}
		obs := []Observation{}
		for _, x := range report {
			obs = append(obs, state(subject, scope, DMARCUnauthorized, map[string]string{"Source": x.Address},
				fmt.Sprintf("%s sent %d messages in 7 days; none passed SPF or DKIM for %s", x.Address, x.FailedWeek, d.Domain))...)
		}
		if rest > 0 {
			obs = append(obs, state(subject, scope, DMARCUnauthorized, map[string]string{"Source": manySources},
				fmt.Sprintf("%d more addresses sent messages that never passed; the page of the domain lists them", rest))...)
		}
		if j.Ready {
			obs = append(obs, state(subject, scope, DMARCReady, map[string]string{"Policy": d.Policy},
				fmt.Sprintf("all %d messages of %d legitimate sources passed for 14 days; the policy is p=%s", j.LegitimateN, j.Legitimate, d.Policy))...)
		}
		if _, err := s.syncStates(ctx, box.OrgID, scope, obs); err != nil {
			return err
		}
	}
	return nil
}

const manySources = "many other addresses"

// pickSources chooses the sources that get a finding of their own: those that have one already, then the most active. Without the first
// part, findings would close and open as the order changes from day to day.
func (s *Store) pickSources(ctx context.Context, orgID, scope string, list []dmarcSource) (report []dmarcSource, rest int, err error) {
	if len(list) <= maxDMARCSources {
		return list, 0, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT item FROM security_findings WHERE org_id = $1 AND scope = $2 AND source = $3 AND status <> 'resolved'`, orgID, scope, SourceRules)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, 0, err
	}
	slices.SortStableFunc(list, func(a, b dmarcSource) int {
		x, y := slices.Contains(items, a.Address), slices.Contains(items, b.Address)
		switch {
		case x == y:
			return 0
		case x:
			return -1
		}
		return 1
	})
	n := maxDMARCSources
	for n < len(list) && slices.Contains(items, list[n].Address) {
		n++
	}
	return list[:n], len(list) - n, nil
}

// mailboxError is what the page and the finding say. Errors of the network name the host, never the password.
func mailboxError(err error) string { return Clean(Mask(strings.TrimSpace(err.Error())), 1000) }
