//go:build integration

package security

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/alert/secrets"
)

const reviewKey = "sk-ant-api03-0123456789-0123456789"

func keyring(t *testing.T, previous string) (*secrets.Keyring, string) {
	t.Helper()
	raw := base64.StdEncoding.EncodeToString([]byte(strings.ReplaceAll(uuid.NewString(), "-", ""))) // 32 bytes
	kr, err := secrets.NewKeyring(raw, previous)
	if err != nil {
		t.Fatal(err)
	}
	return kr, raw
}

// reviewing switches reviews on.
func (e *env) reviewing(automatic bool, limit int) {
	e.Helper()
	if e.s.keys == nil {
		kr, _ := keyring(e.T, "")
		e.s.SetKeys(kr)
	}
	key := reviewKey
	_, err := e.s.UpdateReviewSettings(e.ctx, e.org, ReviewSettings{Enabled: true, Automatic: automatic, Model: "claude-sonnet-5-6", Language: "tr", DailyLimit: limit}, &key, ReviewConsentVersion, e.actor)
	e.must(err)
}

// claim takes the next review of this organization; those of other tests that run at the same time are not there.
func (e *env) claim() *ReviewJob {
	e.Helper()
	j, err := e.s.ClaimReview(e.ctx, "p1")
	e.must(err)
	return j
}

func TestReviewSettings(t *testing.T) {
	e := newEnv(t)
	on := ReviewSettings{Enabled: true, Model: ReviewModels[0].ID, Language: "en", DailyLimit: 5}
	key := reviewKey
	var ve *ValidationError

	if _, err := e.s.UpdateReviewSettings(e.ctx, e.org, on, &key, ReviewConsentVersion, e.actor); !errors.Is(err, ErrReviewNoSecretsKey) {
		t.Fatalf("without OPENLOG_SECRETS_KEY: %v", err)
	}
	kr, raw := keyring(t, "")
	e.s.SetKeys(kr)
	for name, try := range map[string]struct {
		in      ReviewSettings
		key     string
		consent int
		actor   Actor
	}{
		"no consent":       {on, key, 0, e.actor},
		"another text":     {on, key, ReviewConsentVersion + 1, e.actor},
		"not a person":     {on, key, ReviewConsentVersion, Actor{APIKeyID: uuid.NewString()}},
		"no key":           {on, "", ReviewConsentVersion, e.actor},
		"admin key":        {on, "sk-ant-admin01-0123456789-0123456789", ReviewConsentVersion, e.actor},
		"unknown model":    {ReviewSettings{Model: "gpt", Language: "en", DailyLimit: 5}, key, 0, e.actor},
		"unknown language": {ReviewSettings{Model: on.Model, Language: "xx", DailyLimit: 5}, key, 0, e.actor},
		"no limit":         {ReviewSettings{Model: on.Model, Language: "en"}, key, 0, e.actor},
	} {
		if _, err := e.s.UpdateReviewSettings(e.ctx, e.org, try.in, &try.key, try.consent, try.actor); !errors.As(err, &ve) {
			t.Errorf("%s: %v", name, err)
		}
	}
	x, err := e.s.UpdateReviewSettings(e.ctx, e.org, on, &key, ReviewConsentVersion, e.actor)
	e.must(err)
	if !x.Active() || !x.KeySet || x.KeyEmail != e.actor.Email || x.ConsentEmail != e.actor.Email {
		t.Fatalf("%+v", x)
	}
	if n := e.count(`SELECT count(*) FROM security_review_settings WHERE org_id = $1 AND strpos(api_key, $2) > 0`, e.org, reviewKey); n != 0 {
		t.Error("the key is stored in the clear")
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND strpos(details::text, 'sk-ant') > 0`, e.org); n != 0 {
		t.Error("the key is in the audit log")
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'security.review.consent'`, e.org); n != 1 {
		t.Errorf("%d consents in the audit log", n)
	}
	// Another organization cannot use the stored text.
	other := newEnv(t)
	other.s.SetKeys(kr)
	other.exec(`INSERT INTO security_review_settings (org_id, enabled, api_key, consent_version) SELECT $1, true, api_key, 1 FROM security_review_settings WHERE org_id = $2`, other.org, e.org)
	if y, err := other.s.ReviewSettings(e.ctx, other.org); err != nil || !y.KeyUnreadable {
		t.Errorf("a copied key is readable: %+v %v", y, err)
	}
	// A new OPENLOG_SECRETS_KEY.
	next, _ := keyring(t, raw)
	rotated, _, _, err := e.s.RotateReviewKeys(e.ctx, next, false)
	e.must(err)
	e.s.SetKeys(next)
	if got, _, err := e.s.ReviewTestKey(e.ctx, e.org, e.actor); err != nil || got != reviewKey || rotated < 1 {
		t.Errorf("after the rotation: %v, %d rotated", err, rotated)
	}
	if _, _, err := e.s.ReviewTestKey(e.ctx, e.org, e.actor); !errors.Is(err, ErrReviewTestTooSoon) {
		t.Errorf("a second test at once: %v", err)
	}
	// Removing the key switches reviews off, whatever else the request says.
	none := ""
	if _, err := e.s.UpdateReviewSettings(e.ctx, e.org, on, &none, 0, e.actor); !errors.As(err, &ve) {
		t.Errorf("on without a key: %v", err)
	}
	on.Enabled = false
	if x, err = e.s.UpdateReviewSettings(e.ctx, e.org, on, &none, 0, e.actor); err != nil || x.KeySet || x.Enabled {
		t.Errorf("%+v %v", x, err)
	}
}

func TestRequestAReview(t *testing.T) {
	e := newEnv(t)
	e.observe(e.event("a", "a", SeverityMedium), e.event("b", "b", SeverityMedium), e.event("c", "c", SeverityMedium))
	list, _, err := e.s.List(e.ctx, e.org, Filter{})
	e.must(err)
	a, b, c := list[0].ID, list[1].ID, list[2].ID
	ask := func(id string) error { return e.s.RequestReview(e.ctx, e.org, id, e.actor) }
	if err := ask(a); !errors.Is(err, ErrReviewsOff) {
		t.Fatalf("while off: %v", err)
	}
	e.reviewing(false, 2)
	if err := ask(uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown finding: %v", err)
	}
	other := newEnv(t)
	other.reviewing(false, 5)
	if err := other.s.RequestReview(e.ctx, other.org, a, other.actor); !errors.Is(err, ErrNotFound) {
		t.Errorf("a finding of another organization: %v", err)
	}
	// Many at once: one is taken.
	var wg sync.WaitGroup
	var mu sync.Mutex
	taken := 0
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := ask(a)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				taken++
			} else if !errors.Is(err, ErrReviewActive) {
				t.Errorf("at the same time: %v", err)
			}
		}()
	}
	wg.Wait()
	if taken != 1 {
		t.Fatalf("%d taken", taken)
	}
	e.must(ask(b))
	if err := ask(c); !errors.Is(err, ErrReviewLimit) {
		t.Fatalf("over the limit: %v", err)
	}
	e.advance(25 * time.Hour)
	e.must(ask(c))

	j := e.claim()
	if j == nil || j.OrgID != e.org || j.APIKey != reviewKey || j.TenantID != e.tenant || j.Model != "claude-sonnet-5-6" || j.Language != "tr" {
		t.Fatalf("%+v", j)
	}
	e.must(e.s.SaveReviewStep(e.ctx, j, ReviewStep{N: 0, Output: "the finding"}))
	e.must(e.s.SaveReviewStep(e.ctx, j, ReviewStep{N: 1, Tool: "timeline", Input: map[string]any{"minutes_before": 5}, Output: "{}"}))
	before, err := e.s.Get(e.ctx, e.org, j.FindingID)
	e.must(err)
	e.must(e.s.FinishReview(e.ctx, j, ReviewResult{Verdict: VerdictFalsePositive, Confidence: 90, Answer: ReviewAnswer{Summary: "Nothing."}, Usage: ReviewUsage{Requests: 2, InputTokens: 10, OutputTokens: 5}}))
	after, err := e.s.Get(e.ctx, e.org, j.FindingID)
	e.must(err)
	if after.Status != StatusOpen || after.Severity != before.Severity || after.Exception != nil || len(after.History) != len(before.History)+1 || after.History[0].Kind != "reviewed" {
		t.Errorf("a verdict changed the finding: %+v", after)
	}
	rs, err := e.s.Reviews(e.ctx, e.org, j.FindingID, 10)
	e.must(err)
	if len(rs) != 1 || rs[0].Status != ReviewDone || rs[0].Checks != 1 || rs[0].RequestedEmail != e.actor.Email || rs[0].Usage.InputTokens != 10 {
		t.Fatalf("%+v", rs)
	}
	x, err := e.s.ViewReview(e.ctx, e.org, j.FindingID, rs[0].ID, e.actor)
	e.must(err)
	if len(x.Steps) != 2 || x.Steps[1].Tool != "timeline" {
		t.Errorf("%+v", x.Steps)
	}
	if _, err := other.s.ViewReview(e.ctx, other.org, j.FindingID, rs[0].ID, other.actor); !errors.Is(err, ErrNotFound) {
		t.Errorf("a review of another organization: %v", err)
	}
	if e.sent("finding") != 0 {
		t.Error("a review that a person asked for was sent to channels")
	}
}

func TestAReviewWhoseProcessIsGone(t *testing.T) {
	e := newEnv(t)
	e.observe(e.event("a", "a", SeverityMedium), e.event("b", "b", SeverityMedium))
	list, _, err := e.s.List(e.ctx, e.org, Filter{})
	e.must(err)
	e.reviewing(false, 5)
	e.must(e.s.RequestReview(e.ctx, e.org, list[0].ID, e.actor))
	j := e.claim()
	if ok, err := e.s.RenewReview(e.ctx, j); err != nil || !ok {
		t.Fatalf("%v %v", ok, err)
	}
	e.must(e.s.SweepReviews(e.ctx))
	e.advance(2 * time.Minute)
	e.must(e.s.SweepReviews(e.ctx))
	rs, err := e.s.Reviews(e.ctx, e.org, list[0].ID, 10)
	e.must(err)
	if rs[0].Status != ReviewFailed || rs[0].ErrorCode != ReviewErrInterrupted {
		t.Fatalf("%+v", rs[0])
	}
	if err := e.s.FinishReview(e.ctx, j, ReviewResult{Verdict: VerdictAttack}); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("the process came back: %v", err)
	}
	e.must(e.s.RequestReview(e.ctx, e.org, list[0].ID, e.actor)) // it can be asked for again
	// Switching off ends what waits at once and what runs at its next heartbeat.
	j = e.claim()
	e.must(e.s.RequestReview(e.ctx, e.org, list[1].ID, e.actor))
	_, err = e.s.UpdateReviewSettings(e.ctx, e.org, ReviewSettings{Model: ReviewModels[0].ID, Language: "en", DailyLimit: 5}, nil, 0, e.actor)
	e.must(err)
	if ok, err := e.s.RenewReview(e.ctx, j); err != nil || ok {
		t.Errorf("it goes on after reviews were switched off: %v", err)
	}
	if rs, err = e.s.Reviews(e.ctx, e.org, list[1].ID, 10); err != nil || rs[0].ErrorCode != ReviewErrSwitchedOff {
		t.Errorf("%+v %v", rs, err)
	}
}

func TestSevereEventsAreReviewedByThemselves(t *testing.T) {
	e := newEnv(t)
	slack, pager, quiet := e.channel("slack"), e.channel("pagerduty"), e.channel("telegram")
	e.useChannels(slack, pager)
	e.reviewing(true, 2)
	e.observe(e.event("low", "low", SeverityLow))
	if n := e.count(`SELECT count(*) FROM security_reviews WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("a low finding was sent to Anthropic")
	}
	e.observe(e.event("a", "a", SeverityCritical))
	e.observe(e.event("a", "a again", SeverityCritical)) // the same finding
	e.observe(e.event("b", "b", SeverityHigh), e.event("c", "c", SeverityHigh), e.event("d", "d", SeverityHigh))
	if n := e.count(`SELECT count(*) FROM security_reviews WHERE org_id = $1 AND automatic`, e.org); n != 2 {
		t.Fatalf("%d reviews, the limit is 2", n)
	}
	if e.claim() != nil {
		t.Fatal("it did not wait for what follows the event")
	}
	e.advance(time.Minute)
	e.tell()
	e.useChannels(quiet) // chosen after the finding was sent: it did not get the finding
	e.advance(2 * time.Minute)
	j := e.claim()
	sent := e.sent("finding")
	e.must(e.s.FinishReview(e.ctx, j, ReviewResult{Verdict: VerdictSuspicious, Confidence: 70, Answer: ReviewAnswer{Summary: "Büyük olasılıkla bir deneme.\nİkinci satır.", Todo: []string{"Hesabın sahibine sor."}}}))
	if n := e.sent("finding") - sent; n != 1 {
		t.Fatalf("%d messages, want one to slack only", n)
	}
	var payload []byte
	var channel string
	e.must(e.s.pool.QueryRow(e.ctx, `SELECT payload, channel_id::text FROM alert_notifications WHERE org_id = $1 AND idempotency_key LIKE 'finding-review:%'`, e.org).Scan(&payload, &channel))
	var ev notify.Event
	e.must(json.Unmarshal(payload, &ev))
	want := "Karar: şüpheli (güven %70, yapılan kontrol: 0)\nBüyük olasılıkla bir deneme. İkinci satır.\nYapılacaklar:\n- Hesabın sahibine sor."
	if channel != slack || ev.Event != notify.EventReview || ev.Incident.ID != j.FindingID || ev.Incident.Summary != want {
		t.Errorf("%s %+v", channel, ev)
	}
	// One that failed says nothing to the channels.
	j = e.claim()
	e.must(e.s.FinishReview(e.ctx, j, ReviewResult{ErrorCode: "auth"}))
	if n := e.sent("finding") - sent; n != 1 {
		t.Errorf("%d messages after a failed review", n)
	}
}

func TestReviewNotes(t *testing.T) {
	e := newEnv(t)
	o := e.event("root from 192.0.2.9", "x", SeverityHigh)
	o.Evidence = []Evidence{{Text: "x", Attributes: map[string]string{"src_ip": "192.0.2.9"}}}
	e.observe(o)
	save := func(scope, value, text string) (*ReviewNote, error) {
		return e.s.SaveReviewNote(e.ctx, e.org, ReviewNote{Scope: scope, ScopeValue: value, Text: text}, e.actor)
	}
	for _, n := range [][3]string{{"organization", "ignored", "all"}, {"host", "h1", "host"}, {"host", "h2", "other host"}, {"rule", "openlog.test", "rule"}, {"rule", "x", "other rule"},
		{"address", "192.0.2.15/28", "network"}, {"address", "192.0.2.90", "other address"}} {
		if _, err := save(n[0], n[1], n[2]); err != nil {
			t.Fatalf("%v: %v", n, err)
		}
	}
	for _, n := range [][3]string{{"host", "", "x"}, {"address", "web", "x"}, {"team", "x", "x"}, {"organization", "", " "}} {
		var ve *ValidationError
		if _, err := save(n[0], n[1], n[2]); !errors.As(err, &ve) {
			t.Errorf("%v: %v", n, err)
		}
	}
	got, err := e.s.NotesFor(e.ctx, e.org, e.only())
	e.must(err)
	texts := []string{}
	for _, n := range got {
		texts = append(texts, n.Text)
	}
	if strings.Join(texts, ",") != "network,host,rule,all" || got[0].ScopeValue != "192.0.2.0/28" || got[1].HostName != "web-1" {
		t.Fatalf("%v %+v", texts, got)
	}
	got[1].Text = "changed"
	if n, err := e.s.SaveReviewNote(e.ctx, e.org, got[1], e.actor); err != nil || n.Text != "changed" || n.ID != got[1].ID {
		t.Errorf("%+v %v", n, err)
	}
	other := newEnv(t)
	if _, err := other.s.SaveReviewNote(e.ctx, other.org, got[1], other.actor); !errors.Is(err, ErrNotFound) {
		t.Errorf("a note of another organization: %v", err)
	}
	if err := other.s.DeleteReviewNote(e.ctx, other.org, got[1].ID, other.actor); !errors.Is(err, ErrNotFound) {
		t.Errorf("a note of another organization: %v", err)
	}
	e.must(e.s.DeleteReviewNote(context.Background(), e.org, got[1].ID, e.actor))
}
