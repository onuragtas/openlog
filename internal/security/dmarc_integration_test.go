//go:build integration

package security

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/secrets"
	"github.com/onuragtas/openlog/internal/dmarc"
	"github.com/onuragtas/openlog/internal/dmarc/dmarctest"
)

func dmarcKeys(t *testing.T, fill byte, previous ...byte) *secrets.Keyring {
	t.Helper()
	key := func(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }
	var old []string
	for _, p := range previous {
		old = append(old, key(p))
	}
	kr, err := secrets.NewKeyring(key(fill), strings.Join(old, ","))
	if err != nil {
		t.Fatal(err)
	}
	return kr
}

type dmarcEnv struct {
	*env
	srv *dmarctest.Server
	n   int
}

func newDMARCEnv(t *testing.T) *dmarcEnv {
	e := &dmarcEnv{env: newEnv(t), srv: dmarctest.New(t)}
	e.s.SetKeys(dmarcKeys(t, 1))
	e.prove("example.com", true)
	return e
}

func (e *dmarcEnv) prove(domain string, yes bool) {
	e.Helper()
	var at any
	if yes {
		at = e.clock()
	}
	e.exec(`INSERT INTO security_scan_targets (org_id, kind, ref, name, interval_days, verified_at, created_at, updated_at) VALUES ($1, 'domain', $2, $2, 7, $3, $4, $4)
		ON CONFLICT (org_id, kind, ref) DO UPDATE SET verified_at = EXCLUDED.verified_at`, e.org, domain, at, e.clock())
}

func (e *dmarcEnv) reader(instance string) *DMARCReader {
	return NewDMARCReader(e.s, DMARCOptions{Instance: instance, Dial: e.srv.Dial, Log: quiet(), mailbox: func(m *dmarc.Mailbox) { m.TLS = e.srv.TLS() }})
}

// run handles what is due now, and nothing that other organizations of the database want.
func (e *dmarcEnv) run() {
	e.Helper()
	d := e.reader(uuid.NewString())
	for i := 0; e.count(`SELECT count(*) FROM security_dmarc_settings WHERE org_id = $1 AND next_run_at <= $2`, e.org, e.clock()) > 0; i++ {
		if i == 50 {
			e.Fatal("does not get done")
		}
		_, err := d.RunOnce(e.ctx)
		e.must(err)
		e.advance(time.Second) // a folder with more in it is due again in a second
	}
}

func (e *dmarcEnv) settings(password *string) error {
	_, err := e.s.UpdateDMARCSettings(e.ctx, e.org, DMARCSettings{MinMessages: 10, Host: e.srv.Host, User: e.srv.User}, password, e.actor)
	return err
}

type row struct {
	ip        string
	n         int
	spf, dkim string
}

// report is the report of one day, which ended the given number of days ago.
func (e *dmarcEnv) report(domain, policy string, daysAgo int, rows ...row) string {
	e.n++
	end := e.clock().Add(-time.Duration(daysAgo) * 24 * time.Hour)
	s := fmt.Sprintf(`<feedback><report_metadata><org_name>receiver.example</org_name><report_id>r%d</report_id><date_range><begin>%d</begin><end>%d</end></date_range></report_metadata>
<policy_published><domain>%s</domain><p>%s</p></policy_published>`, e.n, end.Add(-24*time.Hour).Unix(), end.Unix(), domain, policy)
	for _, r := range rows {
		s += fmt.Sprintf(`<record><row><source_ip>%s</source_ip><count>%d</count><policy_evaluated><disposition>none</disposition><dkim>%s</dkim><spf>%s</spf></policy_evaluated></row></record>`, r.ip, r.n, r.dkim, r.spf)
	}
	return s + "</feedback>"
}

func letter(xml string) string {
	return "From: a@receiver.example\r\nContent-Type: text/xml\r\n\r\n" + xml
}

func (e *dmarcEnv) upload(files ...string) (res *DMARCResult) {
	e.Helper()
	for _, f := range files {
		var err error
		res, err = e.s.AddDMARCReports(e.ctx, e.org, []byte(f), e.actor)
		e.must(err)
	}
	return res
}

// open are the unresolved findings, as rule/item. That no channel is chosen is left out: most tests choose none.
func (e *env) open() []string {
	e.Helper()
	rows, err := e.s.pool.Query(e.ctx, `SELECT replace(rule_id, 'openlog.', '') || '/' || item FROM security_findings WHERE org_id = $1 AND status <> 'resolved'
		AND rule_id <> 'openlog.no-security-channel' ORDER BY 1`, e.org)
	e.must(err)
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		e.must(rows.Scan(&s))
		out = append(out, s)
	}
	return out
}

func (e *env) wantOpen(want ...string) {
	e.Helper()
	if got := e.open(); !slices.Equal(got, want) {
		e.Fatalf("open: %q, want %q", got, want)
	}
}

func TestDMARCMailbox(t *testing.T) {
	e := newDMARCEnv(t)
	pw := e.srv.Password
	if err := e.settings(nil); err == nil {
		t.Fatal("a mailbox without a password")
	}
	e.must(e.settings(&pw))
	forged, own := row{"192.0.2.66", 11, "fail", "fail"}, row{"198.51.100.1", 500, "pass", "pass"}
	xml := e.report("example.com", "none", 1, forged, own)
	e.srv.Add(letter(xml), letter("nothing to see"), letter(xml), letter(e.report("other.example.net", "none", 1, forged)), letter(e.report("mail.example.com", "none", 1, own)))
	e.run()
	e.wantOpen("dmarc-unauthorized-source/192.0.2.66")
	if f := e.only(); f.Severity != SeverityHigh || f.Subject.Type != SubjectDomain || f.Subject.ID != "example.com" || !strings.Contains(f.Evidence[0].Text, "11 messages") {
		t.Fatalf("%+v", f)
	}
	set, err := e.s.DMARCSettings(e.ctx, e.org)
	e.must(err)
	if r := set.LastResult; r.Mails != 5 || r.Added != 2 || r.Duplicate != 1 || r.NoReport != 1 || r.Unproven != 1 || !slices.Equal(r.UnprovenDomains, []string{"other.example.net"}) ||
		set.LastOKAt == nil || set.LastError != "" {
		t.Fatalf("%+v", set)
	}
	// Nothing new: nothing is fetched, and what the last reading found is still shown.
	e.srv.Commands()
	e.advance(dmarcInterval)
	e.run()
	if c := e.srv.Commands(); slices.Contains(c, "UID FETCH") {
		t.Fatalf("read again: %q", c)
	}
	// The domain is proven now: its reports are in the mailbox and are read again on request; nothing counts twice.
	e.prove("other.example.net", true)
	e.must(e.s.RequestDMARC(e.ctx, e.org, true, e.actor))
	e.run()
	e.wantOpen("dmarc-unauthorized-source/192.0.2.66", "dmarc-unauthorized-source/192.0.2.66")
	d, err := e.s.DMARCDomain(e.ctx, e.org, "example.com")
	e.must(err)
	if d.Messages != 511 || d.Passed != 500 || len(d.Sources) != 2 || !d.Sources[0].Unauthorized || d.Sources[0].Address != "192.0.2.66" || d.Unauthorized != 1 {
		t.Fatalf("%+v", d)
	}
	// A proof that is gone takes the domain out of sight and its finding stays.
	e.prove("other.example.net", false)
	if _, err := e.s.DMARCDomain(e.ctx, e.org, "other.example.net"); err != ErrNotFound {
		t.Fatal(err)
	}
	// Reading never tries to change anything, whatever happens.
	if c := e.srv.Commands(); slices.ContainsFunc(c, func(s string) bool { return s == "SELECT" || s == "STORE" || s == "UID STORE" || s == "EXPUNGE" }) {
		t.Fatalf("%q", c)
	}
}

func TestDMARCMailboxThatCannotBeRead(t *testing.T) {
	e := newDMARCEnv(t)
	pw := "wrong-password-1"
	e.must(e.settings(&pw))
	e.run()
	e.wantOpen() // once is not a finding
	set, err := e.s.DMARCSettings(e.ctx, e.org)
	e.must(err)
	if set.LastError != dmarc.ErrLogin.Error() {
		t.Fatalf("%q", set.LastError)
	}
	e.advance(dmarcInterval)
	e.run()
	e.wantOpen("dmarc-mailbox-unreadable/")
	if f := e.only(); f.Severity != SeverityLow || f.Evidence[0].Text != dmarc.ErrLogin.Error() {
		t.Fatalf("%+v", f)
	}
	right := e.srv.Password
	e.must(e.settings(&right))
	e.run()
	e.wantOpen()

	// The password is for one account on one server.
	_, err = e.s.UpdateDMARCSettings(e.ctx, e.org, DMARCSettings{MinMessages: 10, Host: "imap.attacker.example", User: e.srv.User}, nil, e.actor)
	if err == nil {
		t.Fatal("the stored password would be sent to another server")
	}
	// It moves to a new key when it is used, and without the key that made it openlog says so.
	sealed := func() (s string) {
		e.must(e.s.pool.QueryRow(e.ctx, `SELECT password FROM security_dmarc_settings WHERE org_id = $1`, e.org).Scan(&s))
		return s
	}
	before := sealed()
	if strings.Contains(before, right) {
		t.Fatal("stored in the clear")
	}
	e.s.SetKeys(dmarcKeys(t, 2, 1))
	e.advance(dmarcInterval)
	e.run()
	if sealed() == before {
		t.Fatal("still sealed with the old key")
	}
	e.s.SetKeys(dmarcKeys(t, 3))
	e.advance(dmarcInterval)
	e.run()
	if set, err = e.s.DMARCSettings(e.ctx, e.org); err != nil || !set.PasswordUnreadable || !strings.Contains(set.LastError, "OPENLOG_SECRETS_KEY") {
		t.Fatalf("%+v %v", set, err)
	}
}

// Two pods, and settings that change while one of them reads.
func TestDMARCMailboxIsReadByOnePod(t *testing.T) {
	e := newDMARCEnv(t)
	pw := e.srv.Password
	e.must(e.settings(&pw))
	for range 30 {
		e.srv.Add(letter(e.report("example.com", "none", 1, row{"198.51.100.1", 1, "pass", "pass"})))
	}
	var wg sync.WaitGroup
	for _, name := range []string{"a", "b", "c"} {
		wg.Go(func() { _, _ = e.reader(name).RunOnce(e.ctx) })
	}
	wg.Wait()
	logins := 0
	for _, c := range e.srv.Commands() {
		if c == "LOGIN" {
			logins++
		}
	}
	if n := e.count(`SELECT count(*) FROM security_dmarc_reports WHERE org_id = $1`, e.org); logins != 1 || n != 30 {
		t.Fatalf("%d logins, %d reports", logins, n)
	}

	e.advance(dmarcInterval)
	box, err := e.s.claimDMARC(e.ctx, "slow")
	e.must(err)
	e.must(e.settings(&pw))
	if err := e.s.dmarcRead(e.ctx, "slow", box, dmarc.Position{Validity: 99, UID: 99}, nil, nil); err != ErrLeaseLost {
		t.Fatalf("a run with old settings stored its position: %v", err)
	}
	// A request during a run is not lost when the run ends.
	box, err = e.s.claimDMARC(e.ctx, "slow")
	e.must(err)
	e.must(e.s.RequestDMARC(e.ctx, e.org, false, e.actor))
	e.must(e.s.finishDMARC(e.ctx, "slow", box, 0))
	if e.count(`SELECT count(*) FROM security_dmarc_settings WHERE org_id = $1 AND next_run_at <= $2`, e.org, e.clock()) != 1 {
		t.Fatal("the request was lost")
	}
}

func TestDMARCReadyForReject(t *testing.T) {
	e := newDMARCEnv(t)
	own := row{"198.51.100.1", 50, "pass", "fail"}
	for day := 15; day >= 0; day-- {
		e.upload(e.report("example.com", "quarantine", day, own, row{"192.0.2.66", 2, "fail", "fail"}))
	}
	e.run()
	e.wantOpen("dmarc-ready-for-reject/", "dmarc-unauthorized-source/192.0.2.66") // somebody else's failures do not stand in the way
	// A forwarder is ours, and p=reject would drop what it sends.
	e.must(e.s.AllowDMARCSource(e.ctx, e.org, DMARCAllowed{Domain: "example.com", Network: "192.0.2.0/24", Note: "list"}, e.actor))
	e.run()
	e.wantOpen()
	d, err := e.s.DMARCDomain(e.ctx, e.org, "example.com")
	e.must(err)
	if len(d.Allowed) != 1 || d.Allowed[0].Network != "192.0.2.0/24" || d.Ready || d.Unauthorized != 0 {
		t.Fatalf("%+v", d)
	}
	e.must(e.s.DeleteDMARCSource(e.ctx, e.org, d.Allowed[0].ID, e.actor))
	e.run()
	e.wantOpen("dmarc-ready-for-reject/", "dmarc-unauthorized-source/192.0.2.66")

	// Reports stop coming. That shows nothing, so nothing closes, for however long.
	e.advance(20 * 24 * time.Hour)
	e.exec(`UPDATE security_dmarc_settings SET next_run_at = $2 WHERE org_id = $1`, e.org, e.clock())
	e.run()
	e.wantOpen("dmarc-ready-for-reject/", "dmarc-unauthorized-source/192.0.2.66")
	// They come again, without the stranger and with p=reject.
	e.upload(e.report("example.com", "reject", 0, own))
	e.run()
	e.wantOpen()
	// After 30 days a report is gone, and it cannot come back.
	old := e.report("example.com", "reject", 0, row{"192.0.2.66", 1000, "fail", "fail"})
	e.advance(31 * 24 * time.Hour)
	e.must(e.s.Prune(e.ctx))
	if n := e.count(`SELECT count(*) FROM security_dmarc_reports WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d left", n)
	}
	if r := e.upload(old); r.Old != 1 || r.Added != 0 {
		t.Fatalf("%+v", r)
	}
	// Nor does one from the future, which would look recent forever.
	if r := e.upload(e.report("example.com", "reject", -400, own)); r.Old != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestDMARCForgedByThousands(t *testing.T) {
	e := newDMARCEnv(t)
	var rows []row
	for i := range 250 {
		rows = append(rows, row{fmt.Sprintf("192.0.2.%d", i), 11 + i, "fail", "fail"})
	}
	e.upload(e.report("example.com", "none", 1, rows...))
	e.run()
	first := e.open()
	if len(first) != maxDMARCSources+1 || !slices.Contains(first, "dmarc-unauthorized-source/"+manySources) {
		t.Fatalf("%d: %q", len(first), first)
	}
	slices.Reverse(rows) // others are the most active the next day
	for i := range rows {
		rows[i].n = 500 + i*10
	}
	e.upload(e.report("example.com", "none", 0, rows...))
	e.run()
	if got := e.open(); !slices.Equal(got, first) {
		t.Fatalf("the findings changed with the order: %q", got)
	}
}

// Names of senders are looked up a few at a time, and never of addresses that are not public or for an organization that does not want it.
func TestDMARCNamesOfSenders(t *testing.T) {
	e := newDMARCEnv(t)
	dns := &fakeDNS{}
	book := NewAddressBook(e.s, AddressBookOptions{Lookups: true, Resolver: dns, Log: quiet()})
	e.exec(`DELETE FROM security_address_info`)
	list := []string{"10.0.0.1", "192.0.2.1"}
	for i := range MaxTimelineAddresses + 2 {
		list = append(list, fmt.Sprintf("9.9.9.%d", i+1))
	}
	stored := func() int { return e.count(`SELECT count(*) FROM security_address_info`) }
	if got := book.Describe(e.ctx, e.org, list); len(got) != MaxTimelineAddresses || stored() != MaxTimelineAddresses {
		t.Fatalf("%d of %d, %d stored", len(got), len(list), stored())
	}
	if got := book.Describe(e.ctx, e.org, list); len(got) != MaxTimelineAddresses+2 {
		t.Fatalf("%d the second time", len(got))
	}
	e.exec(`UPDATE security_address_info SET hostname = 'mail.example.net', network_name = 'Example Net' WHERE address = '9.9.9.1'`)
	if got := book.Describe(e.ctx, e.org, list)["9.9.9.1"]; got.Name != "mail.example.net" || got.Owner != "Example Net" {
		t.Fatalf("%+v", got)
	}
	if _, err := e.s.UpdateAddressSettings(e.ctx, e.org, false, nil, e.actor); err != nil {
		t.Fatal(err)
	}
	if book.Describe(e.ctx, e.org, []string{"9.9.8.8"}); stored() != MaxTimelineAddresses+2 {
		t.Fatal("asked although it is switched off")
	}
}
