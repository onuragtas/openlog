package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/onuragtas/openlog/internal/dmarc"
	"github.com/onuragtas/openlog/internal/scantarget"
)

const (
	maxDMARCRows    = 300_000 // stored per organization
	maxDMARCAllowed = 200
	maxNamedDomains = 10
)

// AddressInfo says whose an address is. It is optional: without it the consoles show the address alone.
type AddressInfo interface {
	// Describe returns what is known without asking anybody else; an address that is not in the answer is not known.
	Describe(ctx context.Context, orgID string, addresses []string) (map[string]AddressDetails, error)
}

// AddressDetails describe an address.
type AddressDetails struct {
	Name  string // from reverse DNS
	Owner string // the network's owner
}

// SetAddressInfo sets where the consoles' names of addresses come from.
func (s *Store) SetAddressInfo(a AddressInfo) { s.addresses = a }

// DMARCResult counts what reading a mailbox or a file found.
type DMARCResult struct {
	Mails int `json:"mails"`
	// Added are new reports, Duplicate ones that were known, Old ones from more than 30 days ago.
	Added     int `json:"added"`
	Duplicate int `json:"duplicate"`
	Old       int `json:"old"`
	NoReport  int `json:"no_report"`
	// Full: reports left out because the organization stores as many as it may.
	Full int `json:"full"`
	// Unproven are reports about domains nobody has proven, and UnprovenDomains the first of those.
	Unproven        int      `json:"unproven"`
	UnprovenDomains []string `json:"unproven_domains"`
}

// DMARCSettings are the settings of an organization and how its mailbox was last read.
type DMARCSettings struct {
	MinMessages        int
	Host, User, Folder string
	PasswordSet        bool
	// PasswordUnreadable: it was encrypted with a key that openlog no longer has.
	PasswordUnreadable bool
	LastReadAt         *time.Time
	LastOKAt           *time.Time
	LastError          string
	LastResult         DMARCResult
	NextRunAt          *time.Time

	sealed string
}

func dmarcAAD(orgID, host, user string) string {
	return orgID + "/security_dmarc_settings.password/" + user + "/" + host
}

const dmarcSelect = `SELECT min_messages, host, username, folder, password, last_read_at, last_ok_at, last_error, last_result, next_run_at
	FROM security_dmarc_settings WHERE org_id = $1`

func (s *Store) scanDMARC(orgID string, row pgx.Row) (*DMARCSettings, error) {
	x := &DMARCSettings{MinMessages: 10, Folder: "INBOX"}
	var raw []byte
	err := row.Scan(&x.MinMessages, &x.Host, &x.User, &x.Folder, &x.sealed, &x.LastReadAt, &x.LastOKAt, &x.LastError, &raw, &x.NextRunAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return x, nil
	}
	if err != nil {
		return nil, err
	}
	if x.PasswordSet = x.sealed != ""; x.PasswordSet {
		_, err := s.keys.Decrypt(x.sealed, dmarcAAD(orgID, x.Host, x.User))
		x.PasswordUnreadable = err != nil
	}
	return x, json.Unmarshal(raw, &x.LastResult)
}

// DMARCSettings returns the settings, without the password.
func (s *Store) DMARCSettings(ctx context.Context, orgID string) (*DMARCSettings, error) {
	return s.scanDMARC(orgID, s.pool.QueryRow(ctx, dmarcSelect, orgID))
}

// UpdateDMARCSettings replaces the settings; in.Host "" removes the mailbox. password nil keeps the stored one. That one is for one account
// on one server: for another it has to be entered again, or whoever may change settings could have it sent to a machine of their own.
func (s *Store) UpdateDMARCSettings(ctx context.Context, orgID string, in DMARCSettings, password *string, a Actor) (*DMARCSettings, error) {
	if in.MinMessages < 1 || in.MinMessages > 1_000_000 {
		return nil, invalid("min_messages", "must be between 1 and 1000000")
	}
	in.Host, in.User, in.Folder = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(in.Host)), "."), strings.TrimSpace(in.User), strings.TrimSpace(in.Folder)
	if in.Folder == "" {
		in.Folder = "INBOX"
	}
	if in.Host == "" {
		in.User, in.Folder = "", "INBOX"
	} else {
		if _, err := netip.ParseAddr(in.Host); err == nil || len(in.Host) > 253 || strings.Trim(in.Host, "abcdefghijklmnopqrstuvwxyz0123456789-.") != "" {
			return nil, invalid("mailbox.host", "must be the name of the mail server, without a port; the connection always uses port 993 with TLS")
		}
		if in.User == "" || len(in.User) > 320 || in.User != oneLine(in.User, 320) {
			return nil, invalid("mailbox.username", "is required, at most 320 bytes")
		}
		if len(in.Folder) > 200 || strings.IndexFunc(in.Folder, func(r rune) bool { return r < 0x20 || r > 0x7e }) >= 0 {
			return nil, invalid("mailbox.folder", "at most 200 ASCII characters")
		}
		if password != nil && (*password == "" || len(*password) > 500 || strings.ContainsAny(*password, "\r\n\x00")) {
			return nil, invalid("mailbox.password", "must be 1 to 500 bytes without line breaks")
		}
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO security_dmarc_settings (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		old, err := s.scanDMARC(orgID, tx.QueryRow(ctx, dmarcSelect+` FOR UPDATE`, orgID))
		if err != nil {
			return err
		}
		account := in.Host != old.Host || in.User != old.User
		sealed := old.sealed
		switch {
		case in.Host == "":
			sealed = ""
		case password != nil:
			if !s.keys.Configured() {
				return errDMARCNoKey
			}
			if sealed, _, err = s.keys.Encrypt([]byte(*password), dmarcAAD(orgID, in.Host, in.User)); err != nil {
				return err
			}
		case sealed == "" || account:
			return invalid("mailbox.password", "enter the password: none is stored for this user on this server")
		}
		b := &pgx.Batch{}
		// Taking the lease away makes a run with the old settings give up before it stores a position.
		b.Queue(`UPDATE security_dmarc_settings SET min_messages = $2, host = $3, username = $4, folder = $5, password = $6, updated_by = $7, updated_at = $8,
			next_run_at = $8, owner = '', lease_until = 'epoch', failures = 0, last_error = '' WHERE org_id = $1`, orgID, in.MinMessages, in.Host, in.User, in.Folder, sealed,
			nullID(a.UserID), now)
		if account || in.Folder != old.Folder {
			b.Queue(`UPDATE security_dmarc_settings SET uid_validity = 0, last_uid = 0, last_read_at = NULL, last_ok_at = NULL, last_result = '{}' WHERE org_id = $1`, orgID)
		}
		audit(b, orgID, a, "security.dmarc.settings.update", "security_dmarc", "", map[string]any{"min_messages": in.MinMessages, "host": in.Host,
			"username": in.User, "folder": in.Folder, "password_changed": password != nil && in.Host != ""})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.DMARCSettings(ctx, orgID)
}

var errDMARCNoKey = &ValidationError{Field: "mailbox.password", Msg: "the password can only be stored encrypted: set OPENLOG_SECRETS_KEY first (openssl rand -base64 32)"}

// RequestDMARC reads the mailbox now; again: from its first e-mail on, for reports that were left out because their domain was not proven.
func (s *Store) RequestDMARC(ctx context.Context, orgID string, again bool, a Actor) error {
	b := &pgx.Batch{}
	b.Queue(`UPDATE security_dmarc_settings SET next_run_at = $2, owner = CASE WHEN $3 THEN '' ELSE owner END, lease_until = CASE WHEN $3 THEN 'epoch' ELSE lease_until END,
		last_uid = CASE WHEN $3 THEN 0 ELSE last_uid END WHERE org_id = $1 AND host <> ''`, orgID, s.clock(), again)
	audit(b, orgID, a, "security.dmarc.read", "security_dmarc", "", map[string]any{"from_start": again})
	return s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

// ---- reading ----

// dmarcBox is a claimed row of security_dmarc_settings.
type dmarcBox struct {
	OrgID              string
	MinMessages        int
	Host, User, Folder string
	Validity, UID      uint32
	Failures           int
	Error              string
	sealed             string
}

func (s *Store) claimDMARC(ctx context.Context, instance string) (*dmarcBox, error) {
	var (
		x             dmarcBox
		validity, uid int64
	)
	err := s.pool.QueryRow(ctx, `WITH due AS (SELECT x.org_id FROM security_dmarc_settings x JOIN organizations o ON o.id = x.org_id AND o.deleted_at IS NULL
			WHERE x.next_run_at <= $2 AND x.lease_until < now() ORDER BY x.next_run_at LIMIT 1 FOR UPDATE OF x SKIP LOCKED)
		UPDATE security_dmarc_settings s SET owner = $1, lease_until = now() + make_interval(secs => $3), next_run_at = $4 FROM due WHERE s.org_id = due.org_id
		RETURNING s.org_id::text, s.min_messages, s.host, s.username, s.folder, s.password, s.uid_validity, s.last_uid, s.failures, s.last_error`,
		instance, s.clock(), dmarcLease.Seconds(), s.clock().Add(dmarcInterval)).Scan(&x.OrgID, &x.MinMessages, &x.Host, &x.User, &x.Folder, &x.sealed, &validity, &uid, &x.Failures, &x.Error)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	x.Validity, x.UID = uint32(validity), uint32(uid)
	return &x, err
}

// dmarcRead records how reading went. Only the pod that holds the mailbox may.
func (s *Store) dmarcRead(ctx context.Context, instance string, box *dmarcBox, pos dmarc.Position, res *DMARCResult, failed error) error {
	box.Error, box.Failures = "", 0
	if failed != nil {
		box.Error = mailboxError(failed)
	}
	if res == nil {
		res = &DMARCResult{}
	}
	if res.UnprovenDomains == nil {
		res.UnprovenDomains = []string{}
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	// A run that found nothing new does not hide what the one before it found.
	err := s.pool.QueryRow(ctx, `UPDATE security_dmarc_settings SET uid_validity = $3, last_uid = $4, last_read_at = $5, last_ok_at = CASE WHEN $6 = '' THEN $5 ELSE last_ok_at END,
		last_error = $6, failures = CASE WHEN $6 = '' THEN 0 ELSE failures + 1 END, last_result = CASE WHEN $7 THEN $8::jsonb ELSE last_result END
		WHERE org_id = $1 AND owner = $2 AND lease_until > now() RETURNING failures`, box.OrgID, instance, int64(pos.Validity), int64(pos.UID), s.clock(), box.Error,
		res.Mails > 0, res).Scan(&box.Failures)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLeaseLost
	}
	return err
}

// finishDMARC gives the mailbox back. The claim has set when it is due next, which a request during the run may have moved closer; soon != 0
// moves it too.
func (s *Store) finishDMARC(ctx context.Context, instance string, box *dmarcBox, soon time.Duration) error {
	next := s.clock().Add(dmarcInterval)
	if soon > 0 {
		next = s.clock().Add(soon)
	}
	_, err := s.pool.Exec(ctx, `UPDATE security_dmarc_settings SET owner = '', lease_until = 'epoch', next_run_at = least(next_run_at, $3)
		WHERE org_id = $1 AND owner = $2`, box.OrgID, instance, next)
	return err
}

func (s *Store) openDMARCPassword(ctx context.Context, box *dmarcBox) (string, error) {
	aad := dmarcAAD(box.OrgID, box.Host, box.User)
	b, err := s.keys.Decrypt(box.sealed, aad)
	if err != nil {
		return "", errors.New("the stored password cannot be read with the configured OPENLOG_SECRETS_KEY; enter it again")
	}
	if s.keys.NeedsRotation(box.sealed) { // like alert channels, a secret moves to the current key when it is used
		if sealed, _, err := s.keys.Encrypt(b, aad); err == nil {
			if _, err := s.pool.Exec(ctx, `UPDATE security_dmarc_settings SET password = $3 WHERE org_id = $1 AND password = $2`, box.OrgID, box.sealed, sealed); err != nil {
				return "", err
			}
		}
	}
	return string(b), nil
}

// ---- reports ----

// provenDomains are the domains the organization has proven for the scanner (scan_targets.go).
func (s *Store) provenDomains(ctx context.Context, orgID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT ref FROM security_scan_targets WHERE org_id = $1 AND kind = $2 AND verified_at IS NOT NULL ORDER BY ref`, orgID, scantarget.KindDomain)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// provenDomain reports whether a domain is one of the proven ones or below one.
func provenDomain(domain string, domains []string) bool {
	return slices.ContainsFunc(domains, func(d string) bool { return domain == d || strings.HasSuffix(domain, "."+d) })
}

// AddDMARCReports stores the reports of an uploaded file.
func (s *Store) AddDMARCReports(ctx context.Context, orgID string, data []byte, a Actor) (*DMARCResult, error) {
	reports, err := dmarc.Parse(data)
	if errors.Is(err, dmarc.ErrNoReport) { // a saved e-mail is a file too
		if fromMail, merr := dmarc.ParseMail(data); !errors.Is(merr, dmarc.ErrNoReport) {
			reports, err = fromMail, merr
		}
	}
	if err != nil {
		return nil, invalid("file", "%s", Clean(err.Error(), 300))
	}
	domains, err := s.provenDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	res := &DMARCResult{UnprovenDomains: []string{}}
	for _, r := range reports {
		if err := s.addDMARCReport(ctx, orgID, r, domains, res); err != nil {
			return nil, err
		}
	}
	b := &pgx.Batch{}
	if res.Added > 0 { // judged now and not in an hour
		b.Queue(`INSERT INTO security_dmarc_settings (org_id, next_run_at) VALUES ($1, $2) ON CONFLICT (org_id) DO UPDATE SET next_run_at = $2`, orgID, s.clock())
	}
	audit(b, orgID, a, "security.dmarc.upload", "security_dmarc", "", map[string]any{"added": res.Added, "duplicate": res.Duplicate, "unproven": res.Unproven})
	return res, s.inTx(ctx, func(tx pgx.Tx) error { return tx.SendBatch(ctx, b).Close() })
}

func (s *Store) addDMARCReport(ctx context.Context, orgID string, r *dmarc.Report, domains []string, res *DMARCResult) error {
	now := s.clock()
	switch {
	case !provenDomain(r.Domain, domains):
		res.Unproven++
		if !slices.Contains(res.UnprovenDomains, r.Domain) && len(res.UnprovenDomains) < maxNamedDomains {
			res.UnprovenDomains = append(res.UnprovenDomains, r.Domain)
		}
		return nil
	case r.End.After(now.Add(24*time.Hour)) || now.Sub(r.End) > dmarcKeep: // one from the future would look recent forever
		res.Old++
		return nil
	}
	reporter, id := oneLine(r.Reporter, 200), oneLine(r.ID, 300)
	if reporter == "" || id == "" {
		res.NoReport++
		return nil
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		// The organization's row serializes the count with the insert.
		var stored int
		if err := tx.QueryRow(ctx, `SELECT coalesce(sum(r.sources), 0)::int FROM security_dmarc_reports r
			WHERE r.org_id = (SELECT id FROM organizations WHERE id = $1 FOR UPDATE)`, orgID).Scan(&stored); err != nil {
			return err
		}
		var report string
		err := tx.QueryRow(ctx, `INSERT INTO security_dmarc_reports (org_id, domain, reporter, report_id, begin_at, end_at, policy, sub_policy, percent, received_at, sources)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT DO NOTHING RETURNING id::text`, orgID, r.Domain, reporter, id, r.Begin, r.End, r.Policy, r.SubPolicy,
			r.Percent, now, len(r.Sources)).Scan(&report)
		if errors.Is(err, pgx.ErrNoRows) {
			res.Duplicate++
			return nil
		}
		if err != nil {
			return err
		}
		if stored+len(r.Sources) > maxDMARCRows {
			res.Full++
			_, err := tx.Exec(ctx, `DELETE FROM security_dmarc_reports WHERE id = $1`, report)
			return err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"security_dmarc_rows"}, []string{"report", "address", "spf", "dkim", "disposition", "messages"},
			pgx.CopyFromSlice(len(r.Sources), func(i int) ([]any, error) {
				x := r.Sources[i]
				return []any{report, x.Address, x.SPF, x.DKIM, x.Disposition, x.Count}, nil
			})); err != nil {
			return err
		}
		res.Added++
		return nil
	})
}

// dmarcDomains reads what is known of the proven domains with reports.
func (s *Store) dmarcDomains(ctx context.Context, orgID string) ([]dmarcDomain, error) {
	domains, err := s.provenDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT domain, (array_agg(policy ORDER BY end_at DESC))[1], (array_agg(sub_policy ORDER BY end_at DESC))[1],
			(array_agg(percent ORDER BY end_at DESC))[1], count(*), count(DISTINCT reporter), min(begin_at), max(end_at),
			count(DISTINCT (end_at AT TIME ZONE 'UTC')::date) FILTER (WHERE end_at > $2)
		FROM security_dmarc_reports WHERE org_id = $1 AND end_at > $3 GROUP BY domain ORDER BY domain`, orgID, now.Add(-dmarcQuiet), now.Add(-dmarcKeep))
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dmarcDomain, error) {
		var d dmarcDomain
		err := row.Scan(&d.Domain, &d.Policy, &d.SubPolicy, &d.Percent, &d.Reports, &d.Reporters, &d.FirstBegin, &d.LastEnd, &d.Days)
		return d, err
	})
	if err != nil {
		return nil, err
	}
	out = slices.DeleteFunc(out, func(d dmarcDomain) bool { return !provenDomain(d.Domain, domains) })
	for i := range out {
		if out[i].Sources, err = s.dmarcSources(ctx, orgID, out[i].Domain, now); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) dmarcSources(ctx context.Context, orgID, domain string, now time.Time) ([]dmarcSource, error) {
	rows, err := s.pool.Query(ctx, `SELECT x.address, sum(x.messages)::bigint, coalesce(sum(x.messages) FILTER (WHERE x.spf), 0)::bigint,
			coalesce(sum(x.messages) FILTER (WHERE x.dkim), 0)::bigint, coalesce(sum(x.messages) FILTER (WHERE x.spf OR x.dkim), 0)::bigint,
			coalesce(sum(x.messages) FILTER (WHERE NOT x.spf AND NOT x.dkim AND r.end_at > $3), 0)::bigint,
			coalesce(sum(x.messages) FILTER (WHERE r.end_at > $4), 0)::bigint,
			coalesce(sum(x.messages) FILTER (WHERE NOT x.spf AND NOT x.dkim AND r.end_at > $4), 0)::bigint, max(r.end_at)
		FROM security_dmarc_reports r JOIN security_dmarc_rows x ON x.report = r.id WHERE r.org_id = $1 AND r.domain = $2 AND r.end_at > $5
		GROUP BY x.address ORDER BY 2 DESC, 1`, orgID, domain, now.Add(-dmarcWindow), now.Add(-dmarcQuiet), now.Add(-dmarcKeep))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dmarcSource, error) {
		var x dmarcSource
		err := row.Scan(&x.Address, &x.Messages, &x.SPF, &x.DKIM, &x.Passed, &x.FailedWeek, &x.Fortnight, &x.FailedF, &x.LastSeen)
		return x, err
	})
}

// ---- allowed sources ----

// DMARCAllowed is a source that may fail for a domain: a forwarder or a mailing list.
type DMARCAllowed struct {
	ID, Domain, Network, Note, CreatedBy string
	CreatedAt                            time.Time
}

func (s *Store) allowedNetworks(ctx context.Context, orgID, domain string) ([]netip.Prefix, error) {
	rows, err := s.pool.Query(ctx, `SELECT network FROM security_dmarc_allowed WHERE org_id = $1 AND domain = $2`, orgID, domain)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[netip.Prefix])
}

// AllowDMARCSource lets an address or a network fail for a domain.
func (s *Store) AllowDMARCSource(ctx context.Context, orgID string, in DMARCAllowed, a Actor) error {
	in.Network = strings.TrimSpace(in.Network)
	p, err := netip.ParsePrefix(in.Network)
	if err != nil {
		addr, aerr := netip.ParseAddr(in.Network)
		if aerr != nil || addr.Zone() != "" {
			return invalid("network", "must be an address or a network such as 192.0.2.0/24")
		}
		p = netip.PrefixFrom(addr.Unmap(), addr.Unmap().BitLen())
	}
	// A wide network would let nearly anybody through.
	if p = p.Masked(); p.Addr().Is4() && p.Bits() < 16 || p.Addr().Is6() && p.Bits() < 32 {
		return invalid("network", "must be /16 or smaller, or /32 or smaller for IPv6")
	}
	domains, err := s.provenDomains(ctx, orgID)
	if err != nil {
		return err
	}
	if in.Domain = strings.ToLower(strings.TrimSpace(in.Domain)); !provenDomain(in.Domain, domains) {
		return invalid("domain", "is not a domain this organization has proven")
	}
	note := oneLine(in.Note, 500)
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO security_dmarc_settings (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE security_dmarc_settings SET next_run_at = $2 WHERE org_id = $1`, orgID, s.clock()); err != nil { // locks the row: additions wait for each other
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM security_dmarc_allowed WHERE org_id = $1`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= maxDMARCAllowed {
			return invalid("network", "at most %d allowed sources", maxDMARCAllowed)
		}
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO security_dmarc_allowed (org_id, domain, network, note, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
			orgID, in.Domain, p, note, nullID(a.UserID), s.clock()).Scan(&id)
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return invalid("network", "is allowed already")
		}
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.dmarc.source.allow", "security_dmarc", id, map[string]any{"domain": in.Domain, "network": p.String(), "note": note})
		return tx.SendBatch(ctx, b).Close()
	})
}

// DeleteDMARCSource takes the permission away.
func (s *Store) DeleteDMARCSource(ctx context.Context, orgID, id string, a Actor) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var domain, network string
		err := tx.QueryRow(ctx, `DELETE FROM security_dmarc_allowed WHERE org_id = $1 AND id::text = $2 RETURNING domain, network::text`, orgID, id).Scan(&domain, &network)
		if err != nil {
			return mapErr(err)
		}
		b := &pgx.Batch{}
		b.Queue(`UPDATE security_dmarc_settings SET next_run_at = $2 WHERE org_id = $1`, orgID, s.clock())
		audit(b, orgID, a, "security.dmarc.source.delete", "security_dmarc", id, map[string]any{"domain": domain, "network": network})
		return tx.SendBatch(ctx, b).Close()
	})
}

// ---- what people see ----

// DMARCSource is a sending address of a domain over the last 30 days.
type DMARCSource struct {
	Address                     string
	Details                     AddressDetails
	Messages, SPF, DKIM, Passed int64
	LastSeen                    time.Time
	Allowed, Unauthorized       bool
}

// DMARCDomain is a proven domain. Reports 0: none arrived in 30 days.
type DMARCDomain struct {
	Domain, Policy, SubPolicy string
	Percent                   int
	Reports, Reporters        int
	From, To                  *time.Time
	// Current: a report came in the last days, so that the findings say how it is now.
	Current          bool
	Messages, Passed int64
	SourceCount      int
	Unauthorized     int
	Ready            bool
	Sources          []DMARCSource // by messages; the list of domains has none
	Allowed          []DMARCAllowed
}

// DMARCDomains lists the proven domains.
func (s *Store) DMARCDomains(ctx context.Context, orgID string) ([]DMARCDomain, error) {
	names, err := s.provenDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	set, err := s.DMARCSettings(ctx, orgID)
	if err != nil {
		return nil, err
	}
	known, err := s.dmarcDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := []DMARCDomain{}
	for i := range known {
		v, err := s.dmarcView(ctx, orgID, &known[i], set.MinMessages)
		if err != nil {
			return nil, err
		}
		v.Sources = nil
		out = append(out, *v)
	}
	for _, n := range names {
		if !slices.ContainsFunc(out, func(d DMARCDomain) bool { return d.Domain == n }) {
			out = append(out, DMARCDomain{Domain: n})
		}
	}
	slices.SortFunc(out, func(a, b DMARCDomain) int { return strings.Compare(a.Domain, b.Domain) })
	return out, nil
}

const maxShownSources = 200

// DMARCDomain returns one domain with its sources.
func (s *Store) DMARCDomain(ctx context.Context, orgID, domain string) (*DMARCDomain, error) {
	names, err := s.provenDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if !provenDomain(domain, names) {
		return nil, ErrNotFound
	}
	set, err := s.DMARCSettings(ctx, orgID)
	if err != nil {
		return nil, err
	}
	known, err := s.dmarcDomains(ctx, orgID)
	if err != nil {
		return nil, err
	}
	d := &dmarcDomain{Domain: domain}
	if i := slices.IndexFunc(known, func(d dmarcDomain) bool { return d.Domain == domain }); i >= 0 {
		d = &known[i]
	}
	v, err := s.dmarcView(ctx, orgID, d, set.MinMessages)
	if err != nil {
		return nil, err
	}
	// Those that need a decision first, then by messages.
	slices.SortStableFunc(v.Sources, func(a, b DMARCSource) int {
		switch {
		case a.Unauthorized == b.Unauthorized:
			return 0
		case a.Unauthorized:
			return -1
		}
		return 1
	})
	v.Sources = v.Sources[:min(len(v.Sources), maxShownSources)]
	if s.addresses != nil && len(v.Sources) > 0 {
		list := make([]string, len(v.Sources))
		for i := range v.Sources {
			list[i] = v.Sources[i].Address
		}
		if info, err := s.addresses.Describe(ctx, orgID, list); err == nil { // a name is not worth an error
			for i := range v.Sources {
				v.Sources[i].Details = info[v.Sources[i].Address]
			}
		}
	}
	rows, err := s.pool.Query(ctx, `SELECT a.id::text, a.domain, a.network::text, a.note, coalesce(u.email, ''), a.created_at FROM security_dmarc_allowed a
		LEFT JOIN users u ON u.id = a.created_by WHERE a.org_id = $1 AND a.domain = $2 ORDER BY a.network`, orgID, domain)
	if err != nil {
		return nil, err
	}
	v.Allowed, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (DMARCAllowed, error) {
		var x DMARCAllowed
		err := row.Scan(&x.ID, &x.Domain, &x.Network, &x.Note, &x.CreatedBy, &x.CreatedAt)
		return x, err
	})
	return v, err
}

func (s *Store) dmarcView(ctx context.Context, orgID string, d *dmarcDomain, minMessages int) (*DMARCDomain, error) {
	allowed, err := s.allowedNetworks(ctx, orgID, d.Domain)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	j := judgeDMARC(d, allowed, int64(minMessages), now)
	bad := map[string]bool{}
	for _, x := range j.Unauthorized {
		bad[x.Address] = true
	}
	v := &DMARCDomain{Domain: d.Domain, Policy: d.Policy, SubPolicy: d.SubPolicy, Percent: d.Percent, Reports: d.Reports, Reporters: d.Reporters,
		SourceCount: len(d.Sources), Unauthorized: len(j.Unauthorized), Ready: j.Ready, Sources: make([]DMARCSource, 0, len(d.Sources))}
	if d.Reports > 0 {
		v.From, v.To, v.Current = &d.FirstBegin, &d.LastEnd, now.Sub(d.LastEnd) <= dmarcFresh
	}
	for _, x := range d.Sources {
		v.Messages, v.Passed = v.Messages+x.Messages, v.Passed+x.Passed
		v.Sources = append(v.Sources, DMARCSource{Address: x.Address, Messages: x.Messages, SPF: x.SPF, DKIM: x.DKIM, Passed: x.Passed, LastSeen: x.LastSeen,
			Allowed: allowedSource(x.Address, allowed), Unauthorized: bad[x.Address]})
	}
	return v, nil
}
