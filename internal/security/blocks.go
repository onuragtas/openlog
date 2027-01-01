package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/firewall"
	"github.com/onuragtas/openlog/internal/scantarget"
)

// Blocking an address at the firewall (docs/contracts/blocking.md, D-178). Three things hold whoever calls: a person approved it, it ends by
// itself, and it happens at the firewall. Nothing in openlog calls BlockAddress on its own, and nothing may.

// Limits of blocks. The table refuses a longer one as well.
const (
	MinBlockDuration     = time.Hour
	DefaultBlockDuration = 24 * time.Hour
	MaxBlockDuration     = 7 * 24 * time.Hour
	MaxActiveBlocks      = 200
)

// Why a block ended.
const (
	BlockExpired   = "expired"
	BlockUnblocked = "unblocked"
	BlockRenewed   = "renewed"   // another approval replaced it
	BlockProtected = "protected" // the address was added to the protected ones
)

// States of a block at one firewall (0148_security_blocks.sql).
const (
	blockPending  = "pending"
	blockApplied  = "applied"
	blockForeign  = "foreign"
	blockGone     = "gone"
	blockRemoving = "removing"
	blockRemoved  = "removed"
)

// Kinds of the history of a finding.
const (
	historyBlocked      = "address_blocked"
	historyUnblocked    = "address_unblocked"
	historyBlockExpired = "address_block_expired"
)

// BlockTarget is a block at one firewall.
type BlockTarget struct {
	FirewallID string    `json:"firewall_id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	State      string    `json:"state"`
	ChangedAt  time.Time `json:"changed_at"`
	// Error is why the firewall cannot be changed at the moment, for a step that is still to do.
	Error string `json:"error"`
}

// Block is an address that was blocked.
type Block struct {
	ID           string
	OrgID        string
	Address      string
	Reason       string
	FindingID    string
	FindingTitle string
	CreatedEmail string
	CreatedAt    time.Time
	ExpiresAt    time.Time
	EndedAt      *time.Time
	EndReason    string
	EndedEmail   string
	Targets      []BlockTarget
}

const blockSelect = `SELECT b.id::text, b.org_id::text, b.address, b.reason, coalesce(b.finding_id::text, ''), b.finding_title, b.created_email, b.created_at, b.expires_at, b.ended_at,
	b.end_reason, b.ended_email, (SELECT coalesce(jsonb_agg(jsonb_build_object('firewall_id', t.firewall_id, 'name', t.name, 'kind', t.kind, 'state', t.state,
		'changed_at', t.changed_at, 'error', CASE WHEN t.state IN ('pending', 'removing') THEN coalesce(f.last_error, '') ELSE '' END) ORDER BY t.name, t.firewall_id), '[]')
	 FROM security_block_targets t LEFT JOIN security_firewalls f ON f.id = t.firewall_id WHERE t.block_id = b.id)
	FROM security_blocks b`

func scanBlock(row pgx.CollectableRow) (Block, error) {
	var (
		b       Block
		targets []byte
	)
	if err := row.Scan(&b.ID, &b.OrgID, &b.Address, &b.Reason, &b.FindingID, &b.FindingTitle, &b.CreatedEmail, &b.CreatedAt, &b.ExpiresAt, &b.EndedAt, &b.EndReason,
		&b.EndedEmail, &targets); err != nil {
		return b, err
	}
	return b, json.Unmarshal(targets, &b.Targets)
}

// Blocks lists the active blocks, the one that ends first on top, or the past ones, newest first. A past block that is still at a firewall is in
// the list of the active ones: the address is blocked, whatever openlog meant.
func (s *Store) Blocks(ctx context.Context, orgID string, past bool, limit, offset int) ([]Block, int, error) {
	const there = `(b.ended_at IS NULL OR EXISTS (SELECT 1 FROM security_block_targets t WHERE t.block_id = b.id AND t.state = 'removing'))`
	where, order := there, `b.ended_at IS NULL, b.expires_at, b.id`
	if past {
		where, order = `NOT `+there, `b.ended_at DESC, b.id`
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM security_blocks b WHERE b.org_id = $1 AND `+where, orgID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, blockSelect+` WHERE b.org_id = $1 AND `+where+` ORDER BY `+order+` LIMIT $2 OFFSET $3`, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	out, err := pgx.CollectRows(rows, scanBlock)
	return out, total, err
}

// GetBlock returns one block.
func (s *Store) GetBlock(ctx context.Context, orgID, id string) (*Block, error) {
	rows, err := s.pool.Query(ctx, blockSelect+` WHERE b.org_id = $1 AND b.id::text = $2`, orgID, id)
	if err != nil {
		return nil, err
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanBlock)
	return &b, mapErr(err)
}

func activeBlocks(ctx context.Context, tx pgx.Tx, orgID string) ([]Block, error) {
	rows, err := tx.Query(ctx, blockSelect+` WHERE b.org_id = $1 AND b.ended_at IS NULL ORDER BY b.id FOR UPDATE OF b`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanBlock)
}

// BlockableAddresses are the addresses a finding names that are on the internet. Whether one may be blocked is decided when somebody asks.
func (f *Finding) BlockableAddresses() []string {
	out := []string{}
	for _, v := range f.Addresses() {
		if a, refused := firewall.ParseAddress(v); refused == nil && firewall.CheckShared(a) == nil {
			out = append(out, a.String())
		}
	}
	return out
}

// BlockLink is the page where a person approves blocking an address of a finding. A button outside the console (a chat, an e-mail) leads there and
// blocks nothing itself: the approval needs a browser session and the password. "" without a public address of the console.
func (s *Store) BlockLink(findingID, address string) string {
	return s.link("/security/findings/" + url.PathEscape(findingID) + "?block=" + url.QueryEscape(address))
}

// ---- what is never blocked ----

// BlockGuard is what only the caller knows about the addresses that must not be blocked.
type BlockGuard struct {
	Resolver scantarget.Resolver
	// OwnHost names the organization's host with this address, "" when it is none of them.
	OwnHost func(ctx context.Context, a netip.Addr) (string, error)
	// Openlog reports an address of this installation.
	Openlog func(ctx context.Context, a netip.Addr) bool
	// Asker is where the person is connected from.
	Asker string
}

// CheckAddress says whether an address may be blocked. A refusal is a *firewall.Refusal; any other error means that it could not be found out,
// and then the address is not blocked either.
func (s *Store) CheckAddress(ctx context.Context, orgID, address string, g BlockGuard) (netip.Addr, error) {
	a, refused := firewall.ParseAddress(address)
	if refused != nil {
		return a, refused
	}
	if x, err := netip.ParseAddr(g.Asker); err == nil && firewall.SameNetwork(a, x) {
		return a, &firewall.Refusal{Code: firewall.RefusedYourself}
	}
	protected, err := s.Protected(ctx, orgID)
	if err != nil {
		return a, err
	}
	if refused := checkProtected(protected, a); refused != nil {
		return a, refused
	}
	if refused := firewall.CheckShared(a); refused != nil {
		return a, refused
	}
	if g.OwnHost == nil || g.Openlog == nil || g.Resolver == nil {
		return a, errors.New("the own addresses are not known")
	}
	if g.Openlog(ctx, a) {
		return a, &firewall.Refusal{Code: firewall.RefusedOpenlog}
	}
	set, err := s.ScanSettings(ctx, orgID)
	if err != nil {
		return a, err
	}
	for _, v := range set.SourceAddresses {
		if x, ok := firewall.Canonical(v); ok && x == a {
			return a, &firewall.Refusal{Code: firewall.RefusedScanner}
		}
	}
	host, err := g.OwnHost(ctx, a)
	if err != nil {
		return a, fmt.Errorf("cannot look up the addresses of your hosts: %w", err)
	}
	if host != "" {
		return a, &firewall.Refusal{Code: firewall.RefusedOwnHost, Detail: oneLine(host, 200)}
	}
	refused, err = s.checkNames(ctx, orgID, a, g.Resolver)
	if err != nil {
		return a, err
	}
	if refused != nil {
		return a, refused
	}
	return a, nil
}

func checkProtected(protected []string, a netip.Addr) *firewall.Refusal {
	for _, v := range protected {
		p, err := firewall.ParseProtected([]string{v})
		if err == nil && firewall.Contains(p, a) {
			return &firewall.Refusal{Code: firewall.RefusedProtected, Detail: v}
		}
	}
	return nil
}

// checkNames refuses the addresses of the firewalls and of the organization's proven domains. A name that does not resolve at the moment says nothing.
func (s *Store) checkNames(ctx context.Context, orgID string, a netip.Addr, r scantarget.Resolver) (*firewall.Refusal, error) {
	type name struct{ host, code, detail string }
	var names []name
	list, err := s.Firewalls(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		f := &list[i]
		if x, err := netip.ParseAddr(f.LastFetchAddr); err == nil && x.Unmap() == a {
			return &firewall.Refusal{Code: firewall.RefusedFirewall, Detail: f.Name}, nil
		}
		if u, err := url.Parse(f.Config.URL); err == nil && u.Hostname() != "" {
			names = append(names, name{u.Hostname(), firewall.RefusedFirewall, f.Name})
		}
	}
	targets, err := s.ScanTargets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for i := range targets {
		if t := &targets[i]; t.Kind == scantarget.KindDomain && t.VerifiedAt != nil {
			names = append(names, name{t.Ref, firewall.RefusedOwnDomain, t.Ref})
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	hits := make([]bool, len(names))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 16)
	for i, n := range names {
		if x, err := netip.ParseAddr(n.host); err == nil {
			hits[i] = x.Unmap() == a
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			addrs, err := r.LookupNetIP(ctx, "ip", n.host)
			hits[i] = err == nil && slices.ContainsFunc(addrs, func(x netip.Addr) bool { return x.Unmap() == a })
		}()
	}
	wg.Wait()
	for i, hit := range hits {
		if hit {
			return &firewall.Refusal{Code: names[i].code, Detail: names[i].detail}, nil
		}
	}
	return nil, nil
}

// ---- block and unblock ----

// BlockRequest is what a person approved.
type BlockRequest struct {
	Address     string
	Reason      string
	Duration    time.Duration // 0 = DefaultBlockDuration
	FirewallIDs []string
	FindingID   string // "" = entered by hand
	// Renew replaces an active block of the address. It is an approval like the first one: it needs everything again.
	Renew bool
}

// BlockAddress blocks an address at the chosen firewalls. a must be a person who has just proven who they are; the caller checks that
// (internal/api/blocks.go). Every other rule is checked here.
func (s *Store) BlockAddress(ctx context.Context, orgID string, in BlockRequest, g BlockGuard, a Actor) (*Block, error) {
	if a.UserID == "" || a.APIKeyID != "" {
		return nil, errors.New("only a person can block an address")
	}
	if in.Duration == 0 {
		in.Duration = DefaultBlockDuration
	}
	if in.Duration < MinBlockDuration || in.Duration > MaxBlockDuration {
		return nil, invalid("duration_hours", "must be between 1 and %d", int(MaxBlockDuration.Hours()))
	}
	if in.Reason = Mask(oneLine(in.Reason, 500)); in.Reason == "" {
		return nil, invalid("reason", "is required")
	}
	in.Reason = Clean(in.Reason, 500)
	in.FirewallIDs = slices.Clone(in.FirewallIDs)
	slices.Sort(in.FirewallIDs)
	if in.FirewallIDs = slices.Compact(in.FirewallIDs); len(in.FirewallIDs) == 0 || len(in.FirewallIDs) > MaxFirewalls {
		return nil, invalid("firewall_ids", "choose at least one firewall")
	}
	addr, err := s.CheckAddress(ctx, orgID, in.Address, g)
	if err != nil {
		return nil, err
	}
	route, err := s.loadRouting(ctx, orgID)
	if err != nil {
		return nil, err
	}
	var id string
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		protected, err := lockBlocks(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if refused := checkProtected(protected, addr); refused != nil {
			return refused // added while the other checks ran
		}
		now := s.clock()
		title := ""
		if in.FindingID != "" {
			if err := tx.QueryRow(ctx, `SELECT title FROM security_findings WHERE org_id = $1 AND id::text = $2`, orgID, in.FindingID).Scan(&title); err != nil {
				return mapErr(err)
			}
		}
		// Locked before the rows of their blocks, as everywhere.
		rows, err := tx.Query(ctx, `SELECT id::text, name, enabled FROM security_firewalls WHERE org_id = $1 AND id::text = ANY($2) ORDER BY id FOR UPDATE`, orgID, in.FirewallIDs)
		if err != nil {
			return err
		}
		var names []string
		var off bool
		for rows.Next() {
			var fid, name string
			var enabled bool
			if err := rows.Scan(&fid, &name, &enabled); err != nil {
				rows.Close()
				return err
			}
			names, off = append(names, name), off || !enabled
		}
		rows.Close()
		switch err := rows.Err(); {
		case err != nil:
			return err
		case len(names) != len(in.FirewallIDs):
			return ErrNotFound
		case off:
			return ErrFirewallOff
		}
		active, err := activeBlocks(ctx, tx, orgID)
		if err != nil {
			return err
		}
		n := 0
		for i := range active {
			b := &active[i]
			switch {
			case !b.ExpiresAt.After(now): // its time has passed and no pod has written that down yet
				if err := s.endBlock(ctx, tx, b, BlockExpired, Actor{}); err != nil {
					return err
				}
			case b.Address != addr.String():
				n++
			case !in.Renew:
				return ErrAlreadyBlocked
			default:
				if err := s.endBlock(ctx, tx, b, BlockRenewed, a); err != nil {
					return err
				}
			}
		}
		if n >= MaxActiveBlocks {
			return ErrTooManyBlocks
		}
		until := now.Add(in.Duration)
		if err := tx.QueryRow(ctx, `INSERT INTO security_blocks (org_id, address, reason, finding_id, finding_title, created_by, created_email, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id::text`, orgID, addr.String(), in.Reason, nullID(in.FindingID), title, nullID(a.UserID), a.Email, now, until).Scan(&id); err != nil {
			return err
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_firewalls SET next_sync_at = $2 WHERE id::text = ANY($1) AND kind <> 'feed'`, in.FirewallIDs, now)
		b.Queue(`INSERT INTO security_block_targets (block_id, firewall_id, name, kind, changed_at)
			SELECT $1, id, name, kind, $3 FROM security_firewalls WHERE id::text = ANY($2)`, id, in.FirewallIDs, now)
		details := map[string]any{"address": addr.String(), "expires_at": until.Format(time.RFC3339), "firewalls": strings.Join(names, ", ")}
		if in.FindingID != "" {
			history(b, orgID, in.FindingID, historyBlocked, a, in.Reason, details, now)
		}
		full := map[string]any{"reason": in.Reason, "finding_id": in.FindingID, "renewed": in.Renew}
		for k, v := range details {
			full[k] = v
		}
		audit(b, orgID, a, "security.block.create", "security_block", id, full)
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		format := "%s blocks %s at %s until %s."
		if in.Renew {
			format = "%s goes on blocking %s at %s until %s."
		}
		return s.announceBlock(ctx, tx, orgID, route, blockNews{key: "blocked:" + id, id: id, state: StatusOpen, severity: SeverityInfo, address: addr.String(), at: now,
			title: func(l notify.Lang) string { return l.F("Address blocked: %s", addr) },
			text: func(l notify.Lang) string {
				return l.F(format, orDefault(a.Email, l.T("Somebody")), addr, strings.Join(names, ", "), until.Format("2006-01-02 15:04 UTC")) + "\n" + l.F("Reason: %s", in.Reason) + foundBy(l, title) +
					"\n" + l.T("A firewall that fetches its list blocks the address at its next fetch.")
			}}, in.FindingID)
	})
	if err != nil {
		return nil, err
	}
	return s.GetBlock(ctx, orgID, id)
}

func foundBy(l notify.Lang, title string) string {
	if title == "" {
		return ""
	}
	return "\n" + l.F("Finding: %s", oneLine(title, 300))
}

// Unblock ends a block now. Whoever may work on findings may do it: it opens nothing that was closed before the block.
func (s *Store) Unblock(ctx context.Context, orgID, id string, a Actor) (*Block, error) {
	route, err := s.loadRouting(ctx, orgID)
	if err != nil {
		return nil, err
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := lockBlocks(ctx, tx, orgID); err != nil {
			return err
		}
		active, err := activeBlocks(ctx, tx, orgID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(active, func(b Block) bool { return b.ID == id })
		if i < 0 {
			return nil // ended already, which is what was asked for; GetBlock says when it does not exist
		}
		b := &active[i]
		if err := s.endBlock(ctx, tx, b, BlockUnblocked, a); err != nil {
			return err
		}
		return s.announceBlock(ctx, tx, orgID, route, blockNews{key: "unblocked:" + id, id: id, state: StatusResolved, severity: SeverityInfo, address: b.Address, at: s.clock(),
			title: func(l notify.Lang) string { return l.F("Address unblocked: %s", b.Address) },
			text: func(l notify.Lang) string {
				return l.F("%s ended the block of %s before its time (%s).", orDefault(a.Email, orDefault(a.APIKeyName, l.T("Somebody"))), b.Address, b.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC")) +
					"\n" + l.T("A firewall that fetches its list lets the address through after its next fetch.")
			}}, b.FindingID)
	})
	if err != nil {
		return nil, err
	}
	return s.GetBlock(ctx, orgID, id)
}

// endBlock ends an active block that the caller has locked. Each firewall gets to know it from the state of its row.
func (s *Store) endBlock(ctx context.Context, tx pgx.Tx, x *Block, reason string, a Actor) error {
	now := s.clock()
	b := &pgx.Batch{}
	b.Queue(`UPDATE security_firewalls SET next_sync_at = $2 WHERE kind <> 'feed' AND id IN (SELECT firewall_id FROM security_block_targets WHERE block_id = $1
		AND state IN ('pending', 'applied'))`, x.ID, now)
	b.Queue(`UPDATE security_blocks SET ended_at = $2, end_reason = $3, ended_email = $4 WHERE id = $1 AND ended_at IS NULL`, x.ID, now, reason, orDefault(a.Email, a.APIKeyName))
	// What somebody else put there stays there. What was taken out there is out.
	b.Queue(`UPDATE security_block_targets SET state = CASE WHEN state IN ('pending', 'applied') THEN 'removing' ELSE 'removed' END, changed_at = $2, failure_notified_at = NULL
		WHERE block_id = $1 AND state IN ('pending', 'applied', 'foreign', 'gone')`, x.ID, now)
	kind, action := historyUnblocked, "security.block.end"
	switch reason {
	case BlockExpired:
		kind, action = historyBlockExpired, "security.block.expire"
	case BlockRenewed:
		kind = ""
	}
	details := map[string]any{"address": x.Address, "reason": reason}
	if kind != "" && x.FindingID != "" {
		history(b, x.OrgID, x.FindingID, kind, a, "", details, now)
	}
	audit(b, x.OrgID, a, action, "security_block", x.ID, details)
	return tx.SendBatch(ctx, b).Close()
}

// ExpireBlocks ends every block whose time has passed. Ending is one row lock and one update, so of several pods one does it.
func (s *Store) ExpireBlocks(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT org_id::text FROM security_blocks WHERE ended_at IS NULL AND expires_at <= $1`, s.clock())
	if err != nil {
		return 0, err
	}
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	n := 0
	for _, org := range orgs {
		ended := 0
		if err := s.inTx(ctx, func(tx pgx.Tx) error {
			ended = 0
			if _, err := lockBlocks(ctx, tx, org); err != nil {
				return err
			}
			active, err := activeBlocks(ctx, tx, org)
			if err != nil {
				return err
			}
			for i := range active {
				if active[i].ExpiresAt.After(s.clock()) {
					continue
				}
				if err := s.endBlock(ctx, tx, &active[i], BlockExpired, Actor{}); err != nil {
					return err
				}
				ended++
			}
			return nil
		}); err != nil {
			return n, err
		}
		n += ended
	}
	return n, nil
}

// ---- telling people ----

// blockNews is a message about a block.
type blockNews struct {
	key, id, state, severity, address string
	at                                time.Time
	// title and text are made for the language of each channel.
	title, text func(l notify.Lang) string
}

// ruleAddressBlock is what routing rules see of these messages.
const ruleAddressBlock = "openlog.address-block"

// announceBlock sends a message to where findings go, except on-call: somebody has just decided this, and nobody has to get up for it.
func (s *Store) announceBlock(ctx context.Context, tx pgx.Tx, orgID string, route *routing, n blockNews, findingID string) error {
	labels := map[string]string{"security.severity": n.severity, "security.source": SourcePipeline, "security.rule": ruleAddressBlock, "security.subject": "address:" + n.address,
		"alert.severity": alertSeverity(n.severity), "alert.rule_name": n.title(notify.LangEN)}
	page := "/security/blocks"
	if findingID != "" {
		page = "/security/findings/" + findingID
	}
	var out []alert.Notification
	for _, c := range route.channels(alert.TypeSecurityFinding, alertSeverity(n.severity), labels, n.at) {
		if t := route.types[c.ID]; t == notify.TypePagerDuty || t == notify.TypeOpsgenie {
			continue
		}
		l := route.lang(c.ID)
		ev := notify.Event{Version: "1", Event: notify.EventBlock, Language: string(l), Organization: notify.Org{ID: orgID, Name: route.orgName},
			Rule:     notify.RuleInfo{ID: ruleAddressBlock, Name: n.title(l), Type: alert.TypeSecurityFinding, Severity: alertSeverity(n.severity)},
			Incident: notify.IncidentInfo{ID: n.id, State: n.state, URL: s.link(page), Summary: n.text(l), Labels: labels, OpenedAt: n.at.UTC().Format(time.RFC3339)}}
		out = append(out, newNotification(orgID, c, alert.KindFinding, "block:"+n.key+":"+c.ID, ev))
	}
	return alert.Enqueue(ctx, tx, out)
}
