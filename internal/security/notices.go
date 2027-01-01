package security

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
)

// The notifier (docs/contracts/security.md §6, §12 and §13, D-174) sends what announce queued. Between the two it finds out what makes a
// message worth reading: how the session got in, which container it was, whose the address is. That takes time the transaction that opened
// the finding must not have, and it is bounded here: a message goes out after noticeWait with what is known by then.

const (
	noticeWait  = 1500 * time.Millisecond
	noticeClaim = 30 * time.Second
	noticePoll  = time.Second
	// fillEvery is how often findings nobody is told about at once are looked at, and fillBack how old one may be.
	fillEvery   = 3 * time.Second
	fillBack    = time.Hour
	fillAtOnce  = 20
	fillTimeout = 20 * time.Second
)

// MessageButton is a button under a finding in Telegram, besides "Acknowledge" and "Open". What pressing it does is registered with the
// reader of the bot (telegrambot.Bots.Handle) under the same ID.
type MessageButton struct {
	ID    string
	Label string
	// For says which findings have it; nil = all.
	For func(f *Finding) bool
	// On says which organizations have it; nil = all. An error leaves it out.
	On func(ctx context.Context, orgID string) (bool, error)
}

// Ids of the buttons that every message has. The target is a finding, an attack or a notification.
const (
	ButtonAcknowledge        = "ack"
	ButtonAcknowledgeAttack  = "acka"
	ButtonAcknowledgeMessage = "ackm"
)

// AddMessageButton adds a button to every finding it is for. Call it before the engine runs.
func (s *Store) AddMessageButton(b MessageButton) { s.buttons = append(s.buttons, b) }

// notifier sends the queued findings and completes what is known about new ones.
type notifier struct {
	store     *Store
	reader    ContextReader // nil = only what the event itself said
	addresses *AddressBook  // nil = nothing is known about addresses
	instance  string
	wait      time.Duration
	log       *slog.Logger
	fillAfter time.Time // after a failure, not before
}

func (n *notifier) run(ctx context.Context) {
	var filled time.Time
	for ctx.Err() == nil {
		sent, err := n.sendDue(ctx)
		if err != nil && ctx.Err() == nil {
			n.log.Warn("cannot send security findings", "err", err)
		}
		if _, err := n.store.tellProtectionChanges(ctx); err != nil && ctx.Err() == nil {
			n.log.Warn("cannot tell what weakened the protection", "err", err)
		}
		if now := time.Now(); now.Sub(filled) >= fillEvery && now.After(n.fillAfter) {
			filled = now
			if err := n.fill(ctx); err != nil && ctx.Err() == nil {
				n.fillAfter = now.Add(30 * time.Second)
				n.log.Warn("cannot look up the context of security findings", "err", err)
			}
		}
		if sent > 0 && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(noticePoll):
		}
	}
}

// notice is a queued finding.
type notice struct {
	findingID   string
	reopenCount int
	reopened    bool
}

type bundle struct {
	orgID, tenantID, key string
	notices              []notice
}

// claimNotices takes the bundles that are due, each as a whole.
func (s *Store) claimNotices(ctx context.Context, instance string) ([]bundle, error) {
	rows, err := s.pool.Query(ctx, `WITH due AS (SELECT DISTINCT org_id, bundle FROM security_notices WHERE send_at <= $2 AND claimed_until < now() LIMIT 20),
			mine AS (SELECT n.finding_id, n.reopen_count FROM security_notices n JOIN due USING (org_id, bundle) WHERE n.claimed_until < now()
				ORDER BY n.finding_id, n.reopen_count FOR UPDATE OF n SKIP LOCKED)
		UPDATE security_notices n SET claimed_by = $1, claimed_until = now() + make_interval(secs => $3) FROM mine, organizations o
		WHERE n.finding_id = mine.finding_id AND n.reopen_count = mine.reopen_count AND o.id = n.org_id
		RETURNING n.org_id::text, o.tenant_id, n.bundle, n.finding_id::text, n.reopen_count, n.reopened`, instance, s.clock(), noticeClaim.Seconds())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []bundle
	for rows.Next() {
		var (
			b bundle
			n notice
		)
		if err := rows.Scan(&b.orgID, &b.tenantID, &b.key, &n.findingID, &n.reopenCount, &n.reopened); err != nil {
			return nil, err
		}
		i := slices.IndexFunc(out, func(x bundle) bool { return x.orgID == b.orgID && x.key == b.key })
		if i < 0 {
			i = len(out)
			out = append(out, b)
		}
		out[i].notices = append(out[i].notices, n)
	}
	return out, rows.Err()
}

func (n *notifier) sendDue(ctx context.Context) (int, error) {
	bundles, err := n.store.claimNotices(ctx, n.instance)
	if err != nil {
		return 0, err
	}
	errs := make([]error, len(bundles))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, b := range bundles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			// What has begun is finished during shutdown.
			sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noticeClaim-5*time.Second)
			defer cancel()
			errs[i] = n.send(sctx, b)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return len(bundles), err
		}
	}
	return len(bundles), nil
}

// told is a finding of a message with what belongs to it.
type told struct {
	notice
	f         *Finding
	addresses []AddressInfo
}

func (n *notifier) send(ctx context.Context, b bundle) error {
	s := n.store
	ids := make([]string, len(b.notices))
	for i, x := range b.notices {
		ids[i] = x.findingID
	}
	rows, err := s.pool.Query(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.id = ANY($2::uuid[])`, b.orgID, ids)
	if err != nil {
		return err
	}
	byID := map[string]*Finding{}
	for rows.Next() {
		f, err := scanFinding(rows)
		if err != nil {
			rows.Close()
			return err
		}
		byID[f.ID] = f
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var list []told
	for _, x := range b.notices {
		// Somebody was faster: what is acknowledged or closed needs no message. One that opened again since has a later notice.
		if f := byID[x.findingID]; f != nil && f.Status == StatusOpen && f.ReopenCount == x.reopenCount {
			list = append(list, told{notice: x, f: f})
		}
	}
	slices.SortStableFunc(list, func(a, b told) int {
		return cmp.Or(cmp.Compare(severityRank(a.f.Severity), severityRank(b.f.Severity)), a.f.LastSeenAt.Compare(b.f.LastSeenAt), strings.Compare(a.findingID, b.findingID))
	})

	wctx, cancel := context.WithTimeout(ctx, n.wait)
	var wg sync.WaitGroup
	for i := range list[:min(len(list), fillAtOnce)] {
		x := &list[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := n.complete(wctx, b.orgID, b.tenantID, x.f); err != nil && wctx.Err() == nil {
				n.log.Warn("a finding is sent without its context", "finding_id", x.f.ID, "err", err)
			}
			if n.addresses != nil {
				x.addresses = n.addresses.Lookup(wctx, b.orgID, b.tenantID, x.f.Addresses())
			}
		}()
	}
	wg.Wait()
	cancel()

	set, err := s.Settings(ctx, b.orgID)
	if err != nil {
		return err
	}
	route, err := s.loadRouting(ctx, b.orgID)
	if err != nil {
		return err
	}
	var buttons []MessageButton
	for _, x := range s.buttons {
		on := true
		if x.On != nil {
			if on, err = x.On(ctx, b.orgID); err != nil {
				n.log.Warn("a finding is sent without one of its buttons", "button", x.ID, "err", err)
				continue
			}
		}
		if on {
			buttons = append(buttons, x)
		}
	}
	return s.inTx(ctx, func(tx pgx.Tx) error { return s.sendTx(ctx, tx, n.instance, b, list, set, route, buttons) })
}

// complete looks up the rest of a finding's context and stores it. f has whatever was found, also when that was not all.
func (n *notifier) complete(ctx context.Context, orgID, tenantID string, f *Finding) error {
	if f.ContextAt != nil {
		return nil
	}
	var found map[string]string
	if n.reader != nil && f.Kind == KindEvent && f.Source == SourceRules && f.Subject.Type == SubjectHost && len(f.Context) > 0 {
		var err error
		found, err = n.reader.EventContext(ctx, ContextRequest{TenantID: tenantID, HostID: f.Subject.ID, At: f.LastSeenAt, Known: f.Context})
		if len(found) > 0 {
			all := maps.Clone(f.Context)
			maps.Copy(all, found)
			f.Context = cleanContext(all)
		}
		if err != nil {
			return err
		}
	}
	now := n.store.clock()
	// One that opened again in the meantime has a context of its own.
	_, err := n.store.pool.Exec(ctx, `UPDATE security_findings SET context = $3, context_at = $4 WHERE org_id = $1 AND id = $2 AND reopen_count = $5 AND context_at IS NULL`,
		orgID, f.ID, f.Context, now, f.ReopenCount)
	return err
}

// fill completes the findings nobody is waiting for, and asks about their addresses so that the answer is there when somebody looks.
func (n *notifier) fill(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, fillTimeout)
	defer cancel()
	s := n.store
	rows, err := s.pool.Query(ctx, `SELECT f.org_id::text, o.tenant_id, f.id::text FROM security_findings f JOIN organizations o ON o.id = f.org_id AND o.deleted_at IS NULL
		WHERE f.context_at IS NULL AND f.kind = 'event' AND f.source = 'rules' AND f.opened_at > $1 ORDER BY f.opened_at DESC LIMIT $2`, s.clock().Add(-fillBack), fillAtOnce)
	if err != nil {
		return err
	}
	type open struct{ org, tenant, id string }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (open, error) {
		var x open
		return x, row.Scan(&x.org, &x.tenant, &x.id)
	})
	if err != nil {
		return err
	}
	for _, x := range list {
		f, err := scanFinding(s.pool.QueryRow(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.id = $2`, x.org, x.id))
		if err != nil {
			return err
		}
		if err := n.complete(ctx, x.org, x.tenant, f); err != nil {
			return err
		}
		if n.addresses != nil {
			n.addresses.Lookup(ctx, x.org, x.tenant, f.Addresses())
		}
	}
	return nil
}

// bundledTypes show several findings as one message. The others keep count by finding: a webhook's receiver reads one from the payload, and
// an on-call provider opens one alert for each.
var bundledTypes = []string{notify.TypeTelegram, notify.TypeSlack, notify.TypeTeams, notify.TypeEmail}

// sendTx turns a bundle into messages and removes it from the queue, or does nothing when another process has done so.
func (s *Store) sendTx(ctx context.Context, tx pgx.Tx, instance string, b bundle, list []told, set *Settings, route *routing, buttons []MessageButton) error {
	now := s.clock()
	ids, counts := make([]string, len(b.notices)), make([]int, len(b.notices))
	for i, x := range b.notices {
		ids[i], counts[i] = x.findingID, x.reopenCount
	}
	tag, err := tx.Exec(ctx, `DELETE FROM security_notices n USING unnest($1::uuid[], $2::int[]) m(id, c) WHERE n.finding_id = m.id AND n.reopen_count = m.c AND n.claimed_by = $3`,
		ids, counts, instance)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(ids) {
		return fmt.Errorf("the findings of %s were taken over by another process", b.key)
	}
	if len(list) == 0 {
		return nil
	}
	var sent int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_finding_history WHERE org_id = $1 AND kind = 'notified' AND at > $2`, b.orgID, now.Add(-time.Hour)).Scan(&sent); err != nil {
		return err
	}
	var (
		batch   = &pgx.Batch{}
		waiting []string
		chosen  = map[string][]told{} // channel -> what it is told
		types   []alert.ChannelRef
		note    string
	)
	for _, x := range list {
		channels := route.channels(alert.TypeSecurityFinding, alertSeverity(x.f.Severity), x.f.labels(), now)
		if sent >= maxImmediatePerHour || len(channels) == 0 { // too many, or nobody to tell yet: the digest will
			waiting = append(waiting, x.f.ID)
			continue
		}
		if sent++; sent == maxImmediatePerHour {
			note = fmt.Sprintf("More than %d findings were sent in an hour. Further ones wait for the daily digest; see the findings page.", maxImmediatePerHour)
		}
		for _, c := range channels {
			if chosen[c.ID] == nil {
				types = append(types, c)
			}
			chosen[c.ID] = append(chosen[c.ID], x)
		}
		history(batch, b.orgID, x.f.ID, historyNotified, Actor{}, "", map[string]any{"channels": len(channels)}, now)
	}
	attacks, err := s.toldAttacks(ctx, tx, b.orgID, list)
	if err != nil {
		return err
	}
	var out []alert.Notification
	m := &messages{s: s, orgID: b.orgID, route: route, set: set, note: note, attacks: attacks, extra: buttons}
	for _, c := range types {
		for _, part := range m.split(c.Type, chosen[c.ID]) {
			out = append(out, m.notification(c, part))
		}
	}
	if len(waiting) > 0 {
		batch.Queue(`UPDATE security_findings SET digest_pending_since = $2 WHERE id = ANY($1::uuid[])`, waiting, now)
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}
	return alert.Enqueue(ctx, tx, out)
}

// toldAttack is the attack of a finding, and whether people know of it: another finding of it that is not closed was sent before.
type toldAttack struct {
	Attack
	known bool
}

func (s *Store) toldAttacks(ctx context.Context, tx pgx.Tx, orgID string, list []told) (map[string]toldAttack, error) {
	out := map[string]toldAttack{}
	var now []string
	for _, x := range list {
		now = append(now, x.f.ID)
	}
	for _, x := range list {
		id := x.f.AttackID
		if _, ok := out[id]; ok || id == "" {
			continue
		}
		rows, err := tx.Query(ctx, attackSelect+` WHERE a.org_id = $1 AND a.id = $2`, orgID, id)
		if err != nil {
			return nil, err
		}
		a, err := pgx.CollectExactlyOneRow(rows, scanAttack)
		if err != nil {
			return nil, err
		}
		t := toldAttack{Attack: a}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_attack_findings m JOIN security_findings f ON f.id = m.finding_id WHERE m.attack_id = $1 AND f.id <> ALL($2::uuid[])
			AND f.status <> 'resolved' AND EXISTS (SELECT 1 FROM security_finding_history h WHERE h.finding_id = f.id AND h.kind = 'notified'))`, id, now).Scan(&t.known); err != nil {
			return nil, err
		}
		if a.Findings > 1 { // the rest of it was deleted
			out[id] = t
		}
	}
	return out, nil
}

// messages builds the messages of one bundle.
type messages struct {
	s       *Store
	orgID   string
	route   *routing
	set     *Settings
	note    string
	attacks map[string]toldAttack
	extra   []MessageButton // besides those that every message has
}

// split decides what goes into one message. In a chat or a mail that is everything about the host, except that what was added to a known
// attack is told apart from what is new. A critical finding is always told in full.
func (m *messages) split(channelType string, list []told) [][]told {
	if !slices.Contains(bundledTypes, channelType) {
		out := make([][]told, len(list))
		for i := range list {
			out[i] = list[i : i+1]
		}
		return out
	}
	var full []told
	added := map[string][]told{}
	var order []string
	for _, x := range list {
		if a, ok := m.attacks[x.f.AttackID]; ok && a.known && x.f.Severity != SeverityCritical {
			if added[a.ID] == nil {
				order = append(order, a.ID)
			}
			added[a.ID] = append(added[a.ID], x)
			continue
		}
		full = append(full, x)
	}
	var out [][]told
	if len(full) > 0 {
		out = append(out, full)
	}
	for _, id := range order {
		out = append(out, added[id])
	}
	return out
}

func (m *messages) notification(c alert.ChannelRef, part []told) alert.Notification {
	top := part[0].f
	labels := top.labels()
	severity := top.Severity
	ev := notify.Event{Version: "1", Event: notify.EventFinding, Organization: notify.Org{ID: m.orgID, Name: m.route.orgName}, Note: m.note}
	for _, x := range part {
		ev.Findings = append(ev.Findings, m.finding(x))
	}
	// The attack is named when everything in the message belongs to it.
	if a, ok := m.attacks[top.AttackID]; ok && !slices.ContainsFunc(part, func(x told) bool { return x.f.AttackID != top.AttackID }) {
		ev.Attack = &notify.Attack{ID: a.ID, Severity: a.Severity, Findings: a.Findings, Hosts: a.HostNames, URL: m.s.link("/security/attacks/" + a.ID),
			Added: a.known && top.Severity != SeverityCritical && slices.Contains(bundledTypes, c.Type)}
		if a.Severity != a.BaseSeverity { // nothing is above critical
			ev.Attack.Reason = raisedText(a.RaisedBy)
		}
		if severityRank(a.Severity) < severityRank(severity) {
			severity = a.Severity
		}
	}
	summary := top.Title
	if top.Item != "" && !strings.Contains(top.Title, top.Item) {
		summary += " (" + top.Item + ")"
	}
	if part[0].reopened {
		summary += "\nThis finding was closed or accepted before and is open again."
	}
	if m.note != "" {
		summary += "\n" + m.note
	}
	ev.Rule = notify.RuleInfo{ID: top.RuleID, Name: top.Title, Type: alert.TypeSecurityFinding, Severity: alertSeverity(severity)}
	ev.Incident = notify.IncidentInfo{ID: top.ID, State: StatusOpen, URL: m.s.link("/security/findings/" + top.ID), Summary: summary, Labels: labels,
		OpenedAt: top.LastSeenAt.UTC().Format(time.RFC3339)}
	n := newNotification(m.orgID, c, alert.KindFinding, fmt.Sprintf("finding:%s:%d:%s", top.ID, part[0].reopenCount, c.ID), ev)
	if c.Type == notify.TypeTelegram {
		ev.Buttons = m.buttons(n.ID, ev, part)
		n = rebuild(n, ev)
	}
	return n
}

// maxButtonRows is how many findings of a message have buttons of their own.
const maxButtonRows = 5

func (m *messages) buttons(notificationID string, ev notify.Event, part []told) []notify.Button {
	var out []notify.Button
	row := 0
	for i, x := range part[:min(len(part), maxButtonRows)] {
		suffix := ""
		if len(part) > 1 {
			suffix = fmt.Sprintf(" %d", i+1)
		}
		out = append(out, notify.Button{ID: ButtonAcknowledge, Label: "Acknowledge" + suffix, Target: x.f.ID, Row: row})
		for _, b := range m.extra {
			if b.For == nil || b.For(x.f) {
				out = append(out, notify.Button{ID: b.ID, Label: b.Label + suffix, Target: x.f.ID, Row: row})
			}
		}
		if u := m.s.link("/security/findings/" + x.f.ID); u != "" {
			out = append(out, notify.Button{Label: "Open" + suffix, URL: u, Row: row})
		}
		row++
	}
	switch {
	case ev.Attack != nil:
		out = append(out, notify.Button{ID: ButtonAcknowledgeAttack, Label: fmt.Sprintf("Acknowledge all (%d)", ev.Attack.Findings), Target: ev.Attack.ID, Row: row})
		if ev.Attack.URL != "" {
			out = append(out, notify.Button{Label: "Open attack", URL: ev.Attack.URL, Row: row})
		}
	case len(part) > 1:
		out = append(out, notify.Button{ID: ButtonAcknowledgeMessage, Label: fmt.Sprintf("Acknowledge all (%d)", len(part)), Target: notificationID, Row: row})
	}
	return out
}

// NotifiedFindings returns the findings a message was about.
func (s *Store) NotifiedFindings(ctx context.Context, orgID, notificationID string) ([]string, error) {
	var ids []string
	err := s.pool.QueryRow(ctx, `SELECT coalesce((SELECT array_agg(x->>'id') FROM jsonb_array_elements(coalesce(n.payload->'findings', '[]'::jsonb)) x), '{}')
		FROM alert_notifications n WHERE n.org_id = $1 AND n.id::text = $2 AND n.kind = 'finding'`, orgID, notificationID).Scan(&ids)
	return ids, mapErr(err)
}

var raisedTexts = map[string]string{RaisedByHosts: "it is on several hosts", RaisedByPhases: "it combines access, execution or network", RaisedByChain: "it goes from a change at GitHub to the database"}

func raisedText(reasons []string) string {
	out := make([]string, 0, len(reasons))
	for _, r := range reasons {
		out = append(out, raisedTexts[r])
	}
	return strings.Join(out, ", and ")
}

func (m *messages) finding(x told) notify.Finding {
	f := x.f
	return notify.Finding{ID: f.ID, RuleID: f.RuleID, Severity: f.Severity, Title: f.Title, Subject: orDefault(f.Subject.Name, f.Subject.ID), URL: m.s.link("/security/findings/" + f.ID),
		Facts: facts(f, x.addresses, m.set.DigestTimezone), Context: f.Context, FirstSeenAt: f.FirstSeenAt.UTC().Format(time.RFC3339), LastSeenAt: f.LastSeenAt.UTC().Format(time.RFC3339),
		Occurrences: f.Occurrences, Reopened: x.reopened}
}

// maxFactText bounds one line of a message.
const maxFactText = 400

// facts are the lines of a message about a finding: what was seen first, then who, from where and how often.
func facts(f *Finding, addresses []AddressInfo, zone string) []notify.Fact {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc, zone = time.UTC, "UTC"
	}
	c := f.Context
	var out []notify.Fact
	add := func(label, value string) {
		if value != "" {
			out = append(out, notify.Fact{Label: label, Value: Clean(value, maxFactText)})
		}
	}
	command := c[CtxCommandLine]
	add("Command", command)
	if command == "" {
		// The newest samples; what the title says already is not said again.
		for i, n := len(f.Evidence)-1, 0; i >= 0 && n < 3; i-- {
			text := oneLine(f.Evidence[i].Text, maxFactText)
			if text == "" || strings.Contains(f.Title, text) || slices.ContainsFunc(out, func(x notify.Fact) bool { return x.Value == text }) {
				continue
			}
			add("Seen", text)
			n++
		}
	}
	info := map[string]AddressInfo{}
	for _, a := range addresses {
		info[a.Address] = a
	}
	if remote := c[CtxRemoteAddress]; remote != "" {
		add("Address", addressText(remote, c[CtxRemotePort], info))
	}
	who := c[CtxUser]
	if t := c[CtxTargetUser]; t != "" && t != who {
		who = strings.TrimSpace(who + " as " + t)
	}
	if l := c[CtxLoginUser]; l != "" && l != c[CtxUser] {
		who = strings.TrimSpace(who + ", logged in as " + l)
	}
	add("User", strings.TrimPrefix(who, ", "))
	if a := c[CtxLoginAddress]; a != "" && a != c[CtxRemoteAddress] {
		text := "SSH"
		if v := c[CtxLoginMethod]; v != "" {
			text += " (" + v + ")"
		}
		text += " from " + addressText(a, "", info)
		if at, err := time.Parse(time.RFC3339, c[CtxLoginAt]); err == nil {
			text += " at " + at.In(loc).Format("15:04")
		}
		if v := c[CtxLoginOthers]; v != "" {
			text += ". This user also logged in from " + v
		}
		add("Last login", text)
	}
	process := c[CtxProcess]
	if _, parents, ok := strings.Cut(c[CtxProcessChain], " < "); ok {
		process += ", started by " + parents
	} else if v := c[CtxParent]; v != "" && process != "" {
		process += ", started by " + path.Base(v)
	}
	add("Program", process)
	switch v := c[CtxContainer]; {
	case v == "yes":
		add("Runs in", "a container")
	case v != "":
		if img := c[CtxImage]; img != "" {
			v += " (" + img + ")"
		}
		add("Runs in", "container "+v)
	case process != "":
		add("Runs in", c[CtxUnit])
	}
	if v := c[CtxPackage]; v != "" {
		add("Package", v)
	}
	// The consoles and the digest count occurrences; here it matters whether it goes on.
	day := "2006-01-02 15:04:05"
	when := f.LastSeenAt.In(loc).Format(day)
	if f.Occurrences > 1 {
		when = fmt.Sprintf("%s, %d times since %s", when, f.Occurrences, f.FirstSeenAt.In(loc).Format(day))
	}
	add("Time", when+" ("+zone+")")
	return out
}

func addressText(address, port string, info map[string]AddressInfo) string {
	text := address
	if port != "" {
		text = netJoin(address, port)
	}
	a, ok := info[address]
	if !ok {
		return text
	}
	var parts []string
	if a.Host != nil {
		parts = append(parts, "your host "+orDefault(a.Host.Name, a.Host.ID))
	}
	if a.Scanner {
		parts = append(parts, "openlog's own scanner")
	}
	for _, h := range a.Lists {
		parts = append(parts, "ON THE LIST "+listName[h.List])
	}
	if a.Hostname != "" {
		parts = append(parts, a.Hostname)
	}
	if a.ASN != 0 {
		v := fmt.Sprintf("AS%d", a.ASN)
		if a.NetworkName != "" {
			v += " " + a.NetworkName
		}
		parts = append(parts, v)
	}
	if a.Country != "" {
		parts = append(parts, a.Country)
	}
	if r := a.Report; r != nil {
		parts = append(parts, fmt.Sprintf("AbuseIPDB score %d of 100, %d reports", r.Score, r.Reports))
	}
	if len(parts) == 0 {
		return text
	}
	return text + ", " + strings.Join(parts, ", ")
}

var listName = func() map[string]string {
	out := map[string]string{}
	for _, l := range (AddressListURLs{}).Lists() {
		out[l.ID] = l.Name
	}
	return out
}()
