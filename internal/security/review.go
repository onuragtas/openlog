package security

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/onuragtas/openlog/internal/alert/secrets"
)

// A second opinion on a finding from Claude (docs/contracts/security-review.md, D-173). This file and review_*.go next to it are the
// store: who may ask, how often, what was sent and what came back. The conversation itself is in internal/security/aireview. A review
// never changes the finding it is about; it only adds lines to its history.

// ReviewConsentVersion is the text an administrator agrees to before anything is sent to Anthropic (security-review.md §2). Raise it when
// more is sent than the text says: reviews then stop until somebody agrees again.
//
// Version 2 added questions from Telegram: what people ask and what is answered (§10).
const ReviewConsentVersion = 2

// ReviewModel is a model that an organization can choose.
type ReviewModel struct {
	ID   string
	Name string
}

// ReviewModels are the models offered, the default first.
var ReviewModels = []ReviewModel{
	{"claude-opus-5-6", "Claude Opus 5.6"},
	{"claude-opus-5-5", "Claude Opus 5.5"},
	{"claude-sonnet-5-6", "Claude Sonnet 5.6"},
	{"claude-haiku-5-5", "Claude Haiku 5.5"},
}

// ReviewLanguages are the languages a review can be written in.
var ReviewLanguages = []string{"en", "tr"}

const (
	maxReviewsPerDay    = 500
	reviewWindow        = 24 * time.Hour
	reviewLease         = time.Minute
	reviewTestInterval  = 10 * time.Second
	reviewsAtOncePerOrg = 2
	// automaticReviewDelay lets the log lines and sensor events that follow the event arrive first.
	automaticReviewDelay = 90 * time.Second
	reviewStepsKept      = 90 * 24 * time.Hour
)

// Statuses of a review.
const (
	ReviewQueued  = "queued"
	ReviewRunning = "running"
	ReviewDone    = "done"
	ReviewFailed  = "failed"
)

// Verdicts.
const (
	VerdictAttack        = "attack"
	VerdictSuspicious    = "suspicious"
	VerdictAuthorized    = "likely_authorized"
	VerdictFalsePositive = "false_positive"
	VerdictUnclear       = "unclear"
)

// Verdicts lists the verdicts.
var Verdicts = []string{VerdictAttack, VerdictSuspicious, VerdictAuthorized, VerdictFalsePositive, VerdictUnclear}

// Why a review failed. The consoles have a text for each.
const (
	ReviewErrSwitchedOff = "switched_off"
	ReviewErrKey         = "key_unreadable"
	ReviewErrInterrupted = "interrupted"
	// Of an own reviewer (review_own.go).
	ReviewErrNoReviewer   = "no_reviewer"
	ReviewErrReviewerGone = "reviewer_gone"
	ReviewErrReviewerBusy = "reviewer_busy"
	ReviewErrTimeout      = "timeout"
)

// Errors of a request for a review.
var (
	ErrReviewsOff         = errors.New("reviews with AI are switched off; an admin can switch them on in Security > Settings")
	ErrReviewLimit        = errors.New("the daily limit of reviews is reached")
	ErrReviewActive       = errors.New("this finding is being reviewed already")
	ErrReviewNoSecretsKey = errors.New("the API key can only be stored encrypted: set OPENLOG_SECRETS_KEY first (openssl rand -base64 32)")
	ErrReviewNoKey        = errors.New("no Anthropic API key is stored")
	ErrReviewKeyUnread    = errors.New("the stored API key cannot be read, because OPENLOG_SECRETS_KEY has changed; enter it again")
	ErrReviewTestTooSoon  = errors.New("wait a few seconds between two tests")
)

// ReviewSettings are the review settings of one organization. The key is not in them.
type ReviewSettings struct {
	// Provider is who makes the reviews: ProviderAPI or ProviderOwn (review_own.go). Enabled is about the one that is chosen.
	Provider   string
	Enabled    bool
	Automatic  bool // review critical and high events by themselves
	Questions  bool // answer questions from Telegram (review_questions.go)
	Model      string
	Language   string
	DailyLimit int

	KeySet        bool
	KeySetAt      *time.Time
	KeyEmail      string
	KeyUnreadable bool

	ConsentVersion int // 0 = nobody agreed
	ConsentAt      *time.Time
	ConsentEmail   string
	// The consent to the text for an own reviewer.
	OwnConsentVersion int
	OwnConsentAt      *time.Time
	OwnConsentEmail   string
	// ReviewerAllowed: the operator lets the organization use the installation's reviewer.
	ReviewerAllowed bool
	// Used is how many reviews and questions the last 24 hours had.
	Used int

	sealed string
}

// Active reports whether reviews may run. An older consent does not cover what a newer text says.
func (x *ReviewSettings) Active() bool {
	if x.Provider == ProviderOwn {
		return x.Enabled && x.ReviewerAllowed && x.OwnConsentVersion >= OwnReviewConsentVersion
	}
	return x.Enabled && x.KeySet && x.ConsentVersion >= ReviewConsentVersion
}

// Usable is Active without a key that cannot be read.
func (x *ReviewSettings) Usable() bool { return x.Active() && !x.keyUnreadable() }

func (x *ReviewSettings) keyUnreadable() bool { return x.Provider != ProviderOwn && x.KeyUnreadable }

// reviewKeyAAD binds a stored key to its organization: copied into another one's row it does not decrypt.
func reviewKeyAAD(orgID string) string { return orgID + "/security_review_settings.api_key" }

const reviewSettingsSelect = `SELECT CASE WHEN x.provider = 'own' THEN x.own_enabled ELSE x.enabled END, x.automatic, x.model, x.language, x.daily_limit, x.api_key, x.api_key_set_at, coalesce(uk.email, ''), x.consent_version,
	x.consent_at, coalesce(uc.email, ''), x.questions, x.provider, x.own_consent_version, x.own_consent_at, coalesce(uo.email, ''),
	EXISTS (SELECT 1 FROM org_saas_state st WHERE st.org_id = x.org_id AND st.reviewer_allowed) FROM security_review_settings x LEFT JOIN users uk ON uk.id = x.api_key_set_by LEFT JOIN users uc ON uc.id = x.consent_by
	LEFT JOIN users uo ON uo.id = x.own_consent_by
	WHERE x.org_id = $1`

func (s *Store) readReviewSettings(orgID string, row pgx.Row) (*ReviewSettings, error) {
	x := &ReviewSettings{Provider: ProviderAPI, Language: "en", DailyLimit: 20}
	err := row.Scan(&x.Enabled, &x.Automatic, &x.Model, &x.Language, &x.DailyLimit, &x.sealed, &x.KeySetAt, &x.KeyEmail, &x.ConsentVersion, &x.ConsentAt, &x.ConsentEmail, &x.Questions,
		&x.Provider, &x.OwnConsentVersion, &x.OwnConsentAt, &x.OwnConsentEmail, &x.ReviewerAllowed)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if x.Model == "" {
		x.Model = ReviewModels[0].ID
	}
	if x.KeySet = x.sealed != ""; x.KeySet {
		_, err := s.openReviewKey(orgID, x)
		x.KeyUnreadable = err != nil
	}
	return x, nil
}

func (s *Store) openReviewKey(orgID string, x *ReviewSettings) (string, error) {
	b, err := s.keys.Decrypt(x.sealed, reviewKeyAAD(orgID))
	return string(b), err
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// reviewsUsed counts the reviews and questions of the last 24 hours. One that failed before anything was sent cost nothing.
func reviewsUsed(ctx context.Context, q queryRower, orgID string, now time.Time) (n int, err error) {
	err = q.QueryRow(ctx, `SELECT (SELECT count(*) FROM security_reviews WHERE org_id = $1 AND requested_at > $2 AND NOT (status = 'failed' AND requests = 0))
		+ (SELECT count(*) FROM security_questions WHERE org_id = $1 AND asked_at > $2 AND NOT (status = 'failed' AND requests = 0))`,
		orgID, now.Add(-reviewWindow)).Scan(&n)
	return n, err
}

// ReviewSettings returns the organization's review settings, without the key.
func (s *Store) ReviewSettings(ctx context.Context, orgID string) (*ReviewSettings, error) {
	x, err := s.readReviewSettings(orgID, s.pool.QueryRow(ctx, reviewSettingsSelect, orgID))
	if err != nil {
		return nil, err
	}
	x.Used, err = reviewsUsed(ctx, s.pool, orgID, s.clock())
	return x, err
}

var anthropicKey = regexp.MustCompile(`^[A-Za-z0-9_.-]{20,300}$`)

func checkReviewKey(key string) error {
	switch {
	case !anthropicKey.MatchString(key):
		return invalid("api_key", "this is not an API key")
	case strings.HasPrefix(key, "sk-ant-admin"):
		return invalid("api_key", "this is an Admin API key, which can manage the whole account at Anthropic. Create an ordinary API key")
	case strings.HasPrefix(key, "sk-ant-oat"):
		return invalid("api_key", "this is a sign-in token and not an API key")
	}
	return nil
}

// UpdateReviewSettings replaces the settings. key: nil keeps the stored one, "" removes it. consent is the version of the text the person
// agreed to with this request; switching reviews on needs it once per version.
func (s *Store) UpdateReviewSettings(ctx context.Context, orgID string, in ReviewSettings, key *string, consent int, a Actor) (*ReviewSettings, error) {
	if !slices.ContainsFunc(ReviewModels, func(m ReviewModel) bool { return m.ID == in.Model }) {
		return nil, invalid("model", "unknown model %q", in.Model)
	}
	if in.Provider == "" {
		in.Provider = ProviderAPI
	}
	if in.Provider != ProviderAPI && in.Provider != ProviderOwn {
		return nil, invalid("provider", "must be api or own")
	}
	if !slices.Contains(ReviewLanguages, in.Language) {
		return nil, invalid("language", "must be one of %s", strings.Join(ReviewLanguages, ", "))
	}
	if in.DailyLimit < 1 || in.DailyLimit > maxReviewsPerDay {
		return nil, invalid("daily_limit", "must be between 1 and %d", maxReviewsPerDay)
	}
	now := s.clock()
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO security_review_settings (org_id) VALUES ($1) ON CONFLICT DO NOTHING`, orgID); err != nil {
			return err
		}
		old, err := s.readReviewSettings(orgID, tx.QueryRow(ctx, reviewSettingsSelect+` FOR UPDATE OF x`, orgID))
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		sealed, change := old.sealed, "unchanged"
		switch {
		case key == nil:
		case *key == "":
			if sealed = ""; old.KeySet {
				change = "removed"
			}
			b.Queue(`UPDATE security_review_settings SET enabled = false, api_key = '', api_key_set_at = NULL, api_key_set_by = NULL WHERE org_id = $1`, orgID)
		default:
			if err := checkReviewKey(*key); err != nil {
				return err
			}
			if !s.keys.Configured() {
				return ErrReviewNoSecretsKey
			}
			if sealed, _, err = s.keys.Encrypt([]byte(*key), reviewKeyAAD(orgID)); err != nil {
				return err
			}
			change = "set"
			b.Queue(`UPDATE security_review_settings SET api_key = $2, api_key_set_at = $3, api_key_set_by = $4 WHERE org_id = $1`, orgID, sealed, now, nullID(a.UserID))
		}
		own := in.Provider == ProviderOwn
		if in.Enabled && !own && sealed == "" {
			return invalid("api_key", "enter the API key of your Anthropic account first")
		}
		if in.Enabled && own && !old.ReviewerAllowed {
			if err := s.allowReviewer(ctx, tx, orgID); err != nil {
				return err
			}
		}
		// Each way has a text of its own, and agreeing to one says nothing about the other.
		needed, given, column := ReviewConsentVersion, old.ConsentVersion, "consent"
		if own {
			needed, given, column = OwnReviewConsentVersion, old.OwnConsentVersion, "own_consent"
		}
		agreed := consent == needed && nullID(a.UserID) != nil && given < needed
		if in.Enabled && !agreed && given < needed {
			return invalid("consent_version", "agree to version %d of the text about what is sent first", needed)
		}
		if agreed { // first: the table refuses enabled without it
			b.Queue(`UPDATE security_review_settings SET `+column+`_version = $2, `+column+`_at = $3, `+column+`_by = $4 WHERE org_id = $1`, orgID, consent, now, nullID(a.UserID))
			audit(b, orgID, a, "security.review.consent", "security_review", "", map[string]any{"version": consent, "provider": in.Provider})
		}
		moved := old.Provider != in.Provider
		b.Queue(`UPDATE security_review_settings SET enabled = $2, automatic = $3, model = $4, language = $5, daily_limit = $6, updated_by = $7, updated_at = $8,
			questions = $9, provider = $10, own_enabled = $11 WHERE org_id = $1`, orgID, in.Enabled && !own, in.Automatic, in.Model, in.Language, in.DailyLimit, nullID(a.UserID), now, in.Questions, in.Provider, in.Enabled && own)
		if !in.Enabled || moved { // one that runs stops at its next heartbeat
			b.Queue(`UPDATE security_reviews SET status = 'failed', finished_at = $2, error_code = '`+ReviewErrSwitchedOff+`' WHERE org_id = $1 AND status = 'queued'`, orgID, now)
		}
		if !in.Enabled || moved || !in.Questions {
			b.Queue(`UPDATE security_questions SET status = 'failed', finished_at = $2, error_code = '`+ReviewErrSwitchedOff+`' WHERE org_id = $1 AND status = 'queued'`, orgID, now)
		}
		audit(b, orgID, a, "security.review.settings.update", "security_review", "", map[string]any{"enabled": in.Enabled, "provider": in.Provider, "automatic": in.Automatic, "questions": in.Questions, "model": in.Model,
			"language": in.Language, "daily_limit": in.DailyLimit, "api_key": change})
		return tx.SendBatch(ctx, b).Close()
	})
	if err != nil {
		return nil, err
	}
	return s.ReviewSettings(ctx, orgID)
}

// ReviewTestKey returns the stored key and the model for a test of the connection, at most once in a few seconds.
func (s *Store) ReviewTestKey(ctx context.Context, orgID string, a Actor) (key, model string, err error) {
	x, err := s.ReviewSettings(ctx, orgID)
	switch {
	case err != nil:
		return "", "", err
	case !x.KeySet:
		return "", "", ErrReviewNoKey
	case x.KeyUnreadable:
		return "", "", ErrReviewKeyUnread
	}
	now := s.clock()
	tag, err := s.pool.Exec(ctx, `UPDATE security_review_settings SET tested_at = $2 WHERE org_id = $1 AND (tested_at IS NULL OR tested_at < $3)`,
		orgID, now, now.Add(-reviewTestInterval))
	if err != nil {
		return "", "", err
	}
	if tag.RowsAffected() == 0 {
		return "", "", ErrReviewTestTooSoon
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.review.test", "security_review", "", map[string]any{"model": x.Model})
	if err := s.pool.SendBatch(ctx, b).Close(); err != nil {
		return "", "", err
	}
	key, err = s.openReviewKey(orgID, x)
	return key, x.Model, err
}

// RotateReviewKeys encrypts the stored keys with the current OPENLOG_SECRETS_KEY; with check it only counts.
func (s *Store) RotateReviewKeys(ctx context.Context, kr *secrets.Keyring, check bool) (rotated, failed, pending int, err error) {
	rows, err := s.pool.Query(ctx, `SELECT org_id::text, api_key FROM security_review_settings WHERE api_key <> ''`)
	if err != nil {
		return 0, 0, 0, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) ([2]string, error) {
		var x [2]string
		return x, row.Scan(&x[0], &x[1])
	})
	if err != nil {
		return 0, 0, 0, err
	}
	for _, x := range list {
		if !kr.NeedsRotation(x[1]) {
			continue
		}
		if check {
			pending++
			continue
		}
		plain, err := kr.Decrypt(x[1], reviewKeyAAD(x[0]))
		if err != nil {
			failed++
			continue
		}
		sealed, _, err := kr.Encrypt(plain, reviewKeyAAD(x[0]))
		if err != nil {
			return rotated, failed, pending, err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE security_review_settings SET api_key = $3 WHERE org_id = $1 AND api_key = $2`, x[0], x[1], sealed); err != nil {
			return rotated, failed, pending, err
		}
		rotated++
	}
	return rotated, failed, pending, nil
}

// ---- reviews ----

// ReviewReason is one reason of a verdict.
type ReviewReason struct {
	Text string `json:"text"`
	// Checks are the steps of the review it rests on, as Claude named them and as far as they exist; 0 is the finding itself.
	Checks []int `json:"checks"`
	// Supported: at least one of them was really made and had an answer.
	Supported bool `json:"supported"`
}

// ReviewAnswer is the checked answer of a review.
type ReviewAnswer struct {
	Summary string         `json:"summary"`
	Reasons []ReviewReason `json:"reasons"`
	Todo    []string       `json:"todo"`
	// Warnings are codes of what the checks of the answer found; the consoles have a text for each.
	Warnings []string `json:"warnings"`
	// StatedVerdict and StatedConfidence are what Claude said before the checks.
	StatedVerdict    string           `json:"stated_verdict"`
	StatedConfidence int              `json:"stated_confidence"`
	SuggestedNote    *ReviewNoteDraft `json:"suggested_note,omitempty"`
	// Sources are what the answer to a question rests on, in words: "logins on web-1".
	Sources []string `json:"sources,omitempty"`
}

// ReviewNoteDraft is a note that Claude proposes. A person adds it, or not.
type ReviewNoteDraft struct {
	Scope      string `json:"scope"`
	ScopeValue string `json:"scope_value"`
	Text       string `json:"text"`
}

// ReviewUsage is what a review cost. InputTokens are all tokens read, CachedTokens the part of them that came from the cache.
type ReviewUsage struct {
	Requests     int
	InputTokens  int64
	CachedTokens int64
	OutputTokens int64
}

// Review is one review of a finding.
type Review struct {
	ID             string
	FindingID      string
	Status         string
	Automatic      bool
	RequestedEmail string
	RequestedAt    time.Time
	StartedAt      *time.Time
	FinishedAt     *time.Time
	Model          string
	Language       string
	Verdict        string
	Confidence     int
	Answer         ReviewAnswer
	ErrorCode      string
	Error          string
	Checks         int
	Usage          ReviewUsage
	Steps          []ReviewStep // Review only
}

// ReviewStep is something that was sent: the finding (N = 0), or the answer to a question Claude asked.
type ReviewStep struct {
	N      int
	Tool   string
	Input  map[string]any
	Output string
	Failed bool
	At     time.Time
}

const reviewSelect = `SELECT r.id::text, r.finding_id::text, r.status, r.automatic, coalesce(u.email, ''), r.requested_at, r.started_at, r.finished_at, r.model, r.language,
	r.verdict, r.confidence, r.answer, r.error_code, r.error, r.checks, r.requests, r.input_tokens, r.cached_tokens, r.output_tokens
	FROM security_reviews r LEFT JOIN users u ON u.id = r.requested_by`

func scanReview(row pgx.CollectableRow) (Review, error) {
	var x Review
	err := row.Scan(&x.ID, &x.FindingID, &x.Status, &x.Automatic, &x.RequestedEmail, &x.RequestedAt, &x.StartedAt, &x.FinishedAt, &x.Model, &x.Language, &x.Verdict,
		&x.Confidence, &x.Answer, &x.ErrorCode, &x.Error, &x.Checks, &x.Usage.Requests, &x.Usage.InputTokens, &x.Usage.CachedTokens, &x.Usage.OutputTokens)
	return x, err
}

// Reviews returns the newest reviews of a finding, without what was sent.
func (s *Store) Reviews(ctx context.Context, orgID, findingID string, limit int) ([]Review, error) {
	if !validID(findingID) {
		return nil, ErrNotFound
	}
	rows, err := s.pool.Query(ctx, reviewSelect+` WHERE r.org_id = $1 AND r.finding_id = $2 ORDER BY r.requested_at DESC, r.id LIMIT $3`, orgID, findingID, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, scanReview)
	if out == nil {
		out = []Review{}
	}
	return out, err
}

// ViewReview returns one review with what was sent for it. That is log lines and command lines of hosts, so who reads it is recorded.
func (s *Store) ViewReview(ctx context.Context, orgID, findingID, id string, a Actor) (*Review, error) {
	rows, err := s.pool.Query(ctx, reviewSelect+` WHERE r.org_id = $1 AND r.finding_id::text = $2 AND r.id::text = $3`, orgID, findingID, id)
	if err != nil {
		return nil, err
	}
	x, err := pgx.CollectExactlyOneRow(rows, scanReview)
	if err != nil {
		return nil, mapErr(err)
	}
	if rows, err = s.pool.Query(ctx, `SELECT n, tool, input, output, failed, at FROM security_review_steps WHERE org_id = $1 AND review_id = $2 ORDER BY n`, orgID, x.ID); err != nil {
		return nil, err
	}
	if x.Steps, err = pgx.CollectRows(rows, scanStep); err != nil {
		return nil, err
	}
	b := &pgx.Batch{}
	audit(b, orgID, a, "security.review.view", "security_finding", x.FindingID, map[string]any{"review_id": x.ID})
	return &x, s.pool.SendBatch(ctx, b).Close()
}

// RequestReview asks for a review of a finding. It returns at once; the answer is added to the finding when it is there. The caller has
// made sure that the actor may change findings of this organization.
func (s *Store) RequestReview(ctx context.Context, orgID, findingID string, a Actor) error {
	return s.RequestReviewFrom(ctx, orgID, findingID, a, nil)
}

// RequestReviewFrom is RequestReview for somebody who waits under a Telegram message: the verdict, or why there is none, is sent there as an
// answer, whichever process finishes the review.
func (s *Store) RequestReviewFrom(ctx context.Context, orgID, findingID string, a Actor, to *ReplyTo) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		// The finding before the settings, in the order of the engine that queues automatic reviews.
		var title string
		if err := tx.QueryRow(ctx, `SELECT title FROM security_findings WHERE org_id = $1 AND id::text = $2 FOR KEY SHARE`, orgID, findingID).Scan(&title); err != nil {
			return mapErr(err)
		}
		set, err := s.readReviewSettings(orgID, tx.QueryRow(ctx, reviewSettingsSelect+` FOR UPDATE OF x`, orgID))
		switch {
		case err != nil:
			return err
		case !set.Active():
			return ErrReviewsOff
		case set.keyUnreadable():
			return ErrReviewKeyUnread
		}
		if err := s.reviewerReady(ctx, tx, set, now); err != nil {
			return err
		}
		used, err := reviewsUsed(ctx, tx, orgID, now)
		if err != nil {
			return err
		}
		active := false
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM security_reviews WHERE finding_id = $1 AND status IN ('queued', 'running'))`, findingID).Scan(&active); err != nil {
			return err
		}
		if active {
			return ErrReviewActive
		}
		if used >= set.DailyLimit {
			return ErrReviewLimit
		}
		var id string
		var channel, message, thread any
		if to != nil {
			channel, message, thread = nullID(to.ChannelID), to.MessageID, to.ThreadID
		}
		err = tx.QueryRow(ctx, `INSERT INTO security_reviews (org_id, finding_id, requested_by, requested_at, not_before, model, language, reply_channel_id, reply_message_id, reply_thread_id, provider)
			VALUES ($1, $2, $3, $4, $4, $5, $6, $7, $8, $9, $10) RETURNING id::text`, orgID, findingID, nullID(a.UserID), now, set.jobModel(), set.Language, channel, message, thread, set.Provider).Scan(&id)
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		history(b, orgID, findingID, historyReviewAsked, a, "", nil, now)
		audit(b, orgID, a, "security.review.request", "security_finding", findingID, map[string]any{"title": title, "review_id": id, "model": set.jobModel(), "provider": set.Provider})
		return tx.SendBatch(ctx, b).Close()
	})
}

// queueReviews asks for a review of the severe events among the findings that have just opened, when the organization wants that and as far as
// its daily limit goes. It runs in the transaction that opened them.
func (s *Store) queueReviews(ctx context.Context, tx pgx.Tx, orgID string, opened []notifiable, now time.Time) error {
	var ids []string
	for i := range opened {
		if n := &opened[i]; n.kind == KindEvent && severityRank(n.severity) <= severityRank(SeverityHigh) {
			ids = append(ids, n.id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	set, err := s.readReviewSettings(orgID, tx.QueryRow(ctx, reviewSettingsSelect+` AND (x.enabled OR x.own_enabled) AND x.automatic FOR UPDATE OF x`, orgID))
	if err != nil || !set.Active() {
		return err
	}
	used, err := reviewsUsed(ctx, tx, orgID, now)
	if err != nil {
		return err
	}
	// A quarter stays for people: after an eventful day somebody has to be able to ask.
	ids = ids[:min(len(ids), max(0, set.DailyLimit-set.DailyLimit/4-used))]
	_, err = tx.Exec(ctx, `INSERT INTO security_reviews (org_id, finding_id, automatic, requested_at, not_before, model, language, provider)
		SELECT $1, id, true, $3, $4, $5, $6, $7 FROM unnest($2::uuid[]) AS id ON CONFLICT DO NOTHING`, orgID, ids, now, now.Add(automaticReviewDelay), set.jobModel(), set.Language, set.Provider)
	return err
}

// ReviewJob is a review that this process works on.
type ReviewJob struct {
	ID        string
	OrgID     string
	TenantID  string
	FindingID string
	Automatic bool
	Model     string
	Language  string
	Owner     string
	Provider  string
	StartedAt time.Time
	APIKey    string // ProviderAPI only
	// Question is set when this is a question and not a review of a finding; FindingID is then empty.
	Question *QuestionJob
}

// table, and the table of the steps with its column for the id.
func (j *ReviewJob) tables() (table, steps, id string) {
	if j.Question != nil {
		return "security_questions", "security_question_steps", "question_id"
	}
	return "security_reviews", "security_review_steps", "review_id"
}

// ClaimReview takes the next review that is due; nil = none. One that cannot start is finished as failed, and the next is tried.
//
// Questions come first: somebody waits for the answer in a chat.
func (s *Store) ClaimReview(ctx context.Context, owner string) (*ReviewJob, error) {
	return s.claimReview(ctx, owner, ProviderAPI, reviewsAtOncePerOrg)
}

func (s *Store) claimReview(ctx context.Context, owner, provider string, atOnce int) (*ReviewJob, error) {
	for {
		now := s.clock()
		if j, err := s.claimQuestion(ctx, owner, provider, now); err != nil {
			return nil, err
		} else if j != nil {
			ok, err := s.startReview(ctx, j)
			if err != nil {
				return nil, err
			}
			if ok {
				return j, nil
			}
			continue
		}
		j := &ReviewJob{Owner: owner, Provider: provider, StartedAt: now}
		err := s.pool.QueryRow(ctx, `UPDATE security_reviews r SET status = 'running', owner = $1, started_at = $2, lease_until = $3 FROM organizations o
			WHERE o.id = r.org_id AND r.id = (SELECT q.id FROM security_reviews q JOIN organizations oq ON oq.id = q.org_id AND oq.deleted_at IS NULL
				WHERE q.status = 'queued' AND q.provider = $5 AND q.not_before <= $2 AND (SELECT count(*) FROM security_reviews x WHERE x.org_id = q.org_id AND x.status = 'running') < $4
				ORDER BY q.automatic, q.requested_at LIMIT 1 FOR UPDATE OF q SKIP LOCKED)
			RETURNING r.id::text, r.org_id::text, o.tenant_id, r.finding_id::text, r.automatic, r.model, r.language`, owner, now, now.Add(reviewLease), atOnce, provider).
			Scan(&j.ID, &j.OrgID, &j.TenantID, &j.FindingID, &j.Automatic, &j.Model, &j.Language)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if ok, err := s.startReview(ctx, j); err != nil || ok {
			if err != nil {
				return nil, err
			}
			return j, nil
		}
	}
}

// startReview gives a claimed job its key, or finishes it when it may not run (any more).
func (s *Store) startReview(ctx context.Context, j *ReviewJob) (bool, error) {
	set, err := s.ReviewSettings(ctx, j.OrgID)
	if err != nil {
		return false, err
	}
	code := ""
	if !set.Active() || set.Provider != j.Provider || (j.Question != nil && !set.Questions) {
		code = ReviewErrSwitchedOff
	} else if j.Provider == ProviderOwn {
		return true, nil
	} else if j.APIKey, err = s.openReviewKey(j.OrgID, set); err != nil {
		code = ReviewErrKey
	}
	if code == "" {
		return true, nil
	}
	return false, s.FinishReview(ctx, j, ReviewResult{ErrorCode: code})
}

// RenewReview keeps a running review. false: it must stop, because reviews were switched off or somebody else gave it up.
func (s *Store) RenewReview(ctx context.Context, j *ReviewJob) (bool, error) {
	table, _, _ := j.tables()
	tag, err := s.pool.Exec(ctx, `UPDATE `+table+` r SET lease_until = $3 WHERE r.id = $1 AND r.owner = $2 AND r.status = 'running'
		AND EXISTS (SELECT 1 FROM security_review_settings x WHERE x.org_id = r.org_id AND x.provider = r.provider
			AND CASE WHEN x.provider = 'own' THEN x.own_enabled ELSE x.enabled END AND (x.questions OR NOT $4))`, j.ID, j.Owner, s.clock().Add(reviewLease), j.Question != nil)
	return tag.RowsAffected() == 1, err
}

// SaveReviewStep records what is about to be sent, before it is.
func (s *Store) SaveReviewStep(ctx context.Context, j *ReviewJob, st ReviewStep) error {
	if st.Input == nil {
		st.Input = map[string]any{}
	}
	table, steps, id := j.tables()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO `+steps+` (`+id+`, org_id, n, tool, input, output, failed, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		j.ID, j.OrgID, st.N, st.Tool, st.Input, st.Output, st.Failed, s.clock())
	b.Queue(`UPDATE `+table+` SET checks = $2 WHERE id = $1`, j.ID, st.N)
	return s.pool.SendBatch(ctx, b).Close()
}

// ReviewResult is how a review ended: with a verdict, or with an error.
type ReviewResult struct {
	Model      string // that answered; "" = the one that was asked
	Verdict    string
	Confidence int
	Answer     ReviewAnswer
	ErrorCode  string
	Error      string
	Usage      ReviewUsage
}

// FinishReview stores the result, adds it to the history of the finding and, after an automatic review, tells the channels that got the
// finding. The finding itself stays as it is, whatever the verdict.
func (s *Store) FinishReview(ctx context.Context, j *ReviewJob, r ReviewResult) error {
	r.complete()
	if j.Question != nil {
		return s.finishQuestion(ctx, j, &r)
	}
	now := s.clock()
	route, err := s.loadRouting(ctx, j.OrgID)
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		f, err := scanFinding(tx.QueryRow(ctx, `SELECT `+findingColumns+findingFrom+` WHERE f.org_id = $1 AND f.id = $2 FOR KEY SHARE OF f`, j.OrgID, j.FindingID))
		if err != nil {
			return err
		}
		status := ReviewDone
		if r.ErrorCode != "" {
			status = ReviewFailed
		}
		var (
			checks          int
			channel         *string
			message, thread *int64
		)
		err = tx.QueryRow(ctx, `UPDATE security_reviews SET status = $3, finished_at = $4, lease_until = NULL, model = CASE WHEN $5 <> '' THEN $5 ELSE model END, verdict = $6,
			confidence = $7, answer = $8, error_code = $9, error = $10, requests = $11, input_tokens = $12, cached_tokens = $13, output_tokens = $14
			WHERE id = $1 AND owner = $2 AND status = 'running' RETURNING checks, reply_channel_id::text, reply_message_id, reply_thread_id`, j.ID, j.Owner, status, now, r.Model, r.Verdict, r.Confidence, r.Answer, r.ErrorCode,
			Clean(Mask(r.Error), 1000), r.Usage.Requests, r.Usage.InputTokens, r.Usage.CachedTokens, r.Usage.OutputTokens).Scan(&checks, &channel, &message, &thread)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLeaseLost
		}
		if err != nil {
			return err
		}
		b := &pgx.Batch{}
		if status == ReviewDone {
			history(b, j.OrgID, j.FindingID, historyReviewed, Actor{}, r.Answer.Summary, map[string]any{"verdict": r.Verdict, "confidence": r.Confidence, "checks": checks}, now)
		} else {
			history(b, j.OrgID, j.FindingID, historyReviewFailed, Actor{}, "", map[string]any{"error": r.ErrorCode}, now)
		}
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return err
		}
		if channel != nil && message != nil {
			to := ReplyTo{ChannelID: *channel, MessageID: *message}
			if thread != nil {
				to.ThreadID = *thread
			}
			return s.replyReview(ctx, tx, j, f, &r, checks, to, route.orgName)
		}
		if status != ReviewDone || !j.Automatic {
			return nil
		}
		return s.announceReview(ctx, tx, j, f, &r, checks, route, now)
	})
}

// complete makes the result one that can be stored: a failure has no verdict, and lists are never null.
func (r *ReviewResult) complete() {
	if r.ErrorCode != "" {
		r.Verdict, r.Confidence, r.Answer = "", 0, ReviewAnswer{}
	}
	if r.Answer.Reasons == nil {
		r.Answer.Reasons = []ReviewReason{}
	}
	if r.Answer.Todo == nil {
		r.Answer.Todo = []string{}
	}
	if r.Answer.Warnings == nil {
		r.Answer.Warnings = []string{}
	}
}

// SweepReviews ends the reviews whose process is gone as failed: what it had learned is lost, and starting over would spend the
// organization's tokens twice without anybody asking.
func (s *Store) SweepReviews(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT id::text, org_id::text, finding_id::text, owner, automatic, language, false, provider, started_at FROM security_reviews WHERE status = 'running' AND lease_until < $1
		UNION ALL SELECT id::text, org_id::text, '', owner, false, language, true, provider, started_at FROM security_questions WHERE status = 'running' AND lease_until < $1 LIMIT 100`, s.clock())
	if err != nil {
		return err
	}
	lost, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReviewJob, error) {
		var (
			j        ReviewJob
			question bool
		)
		err := row.Scan(&j.ID, &j.OrgID, &j.FindingID, &j.Owner, &j.Automatic, &j.Language, &question, &j.Provider, &j.StartedAt)
		if question {
			j.Question = &QuestionJob{}
		}
		return j, err
	})
	if err != nil {
		return err
	}
	for i := range lost {
		// Requests: 1, because something may have been sent, and the daily limit counts what may have cost something.
		code := ReviewErrInterrupted
		if lost[i].Provider == ProviderOwn {
			if code = ReviewErrReviewerGone; s.clock().Sub(lost[i].StartedAt) >= OwnReviewTime {
				code = ReviewErrTimeout
			}
		}
		if err := s.FinishReview(ctx, &lost[i], ReviewResult{ErrorCode: code, Usage: ReviewUsage{Requests: 1}}); err != nil && !errors.Is(err, ErrLeaseLost) {
			return err
		}
	}
	return s.expireOwnReviews(ctx)
}
