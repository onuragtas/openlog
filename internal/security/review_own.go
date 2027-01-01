package security

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Reviews by openlog-reviewer (docs/contracts/security-review.md §11, D-184): a container of the installation that starts a tool of the
// person's own, such as Claude Code, for each review. openlog gives it the work and answers its questions; masking, limits, the record of what
// was sent and the checks of the answer stay here. How the tool signs in to its provider is between the person and the provider: openlog never
// sees, asks for, stores or passes on such a credential, and has no place for one.

// Who makes the reviews of an organization.
const (
	ProviderAPI = "api" // openlog itself, with the organization's Anthropic API key
	ProviderOwn = "own" // openlog-reviewer
)

// OwnReviewConsentVersion is the text an administrator agrees to before the first review by an own reviewer, like ReviewConsentVersion.
const OwnReviewConsentVersion = 1

const (
	// OwnReviewTime ends a review. A tool on the person's machine may be slower than the API.
	OwnReviewTime = 15 * time.Minute
	// reviewerGone: a reviewer that was not heard of for this long is not connected. It asks for work every few seconds.
	reviewerGone = 90 * time.Second
	// reviewerKept is how long one that is gone stays in the list.
	reviewerKept = 24 * time.Hour
	// A review that no reviewer takes does not wait for ever: this long without a connected one, and never longer than the second.
	ownQueueTime    = 10 * time.Minute
	ownQueueMaxTime = time.Hour
)

// ReviewerReady is the state of a reviewer that can work; every other one says what is missing.
const ReviewerReady = "ready"

// ReviewerStates are the states a reviewer can report. The consoles have a text for each.
var ReviewerStates = []string{ReviewerReady, "not_installed", "installing", "install_failed", "signed_out", "tool_failed", reviewerBusy, "idle"}

// reviewerBusy is a reviewer that waits until the machine has less to do.
const reviewerBusy = "busy_machine"

// Errors of a request for a review by an own reviewer.
var (
	ErrNoReviewer         = errors.New("no reviewer is connected. Its container may not run; Security > Settings says what to do")
	ErrReviewerNotReady   = errors.New("the reviewer is connected but cannot work yet. Security > Settings says what is missing")
	ErrReviewerNotAllowed = errors.New("this installation has several organizations or is open to others, so its operator allows the reviewer for each organization (operator console). It works with the operator's own account")
	ErrReviewerNotSetUp   = errors.New("the reviewer is not set up in this installation: OPENLOG_REVIEWER_TOKEN is empty. Run the installer of openlog again")
)

// SetReviewer says whether this installation has a reviewer, and whether it is open to others. Where it is not, an organization that is the only
// one may use the reviewer without being allowed to.
func (s *Store) SetReviewer(configured, open bool) { s.reviewer, s.reviewerOpen = configured, open }

// jobModel is the model of a new review; an own reviewer says afterwards which one answered.
func (x *ReviewSettings) jobModel() string {
	if x.Provider == ProviderOwn {
		return ""
	}
	return x.Model
}

// allowReviewer lets the only organization of an installation use its reviewer. That stays when others come later: the decision was made for
// this one. Everybody else needs the operator.
func (s *Store) allowReviewer(ctx context.Context, tx pgx.Tx, orgID string) error {
	if !s.reviewer {
		return ErrReviewerNotSetUp
	}
	only, err := s.onlyOrganization(ctx, tx)
	if err != nil {
		return err
	}
	if !only {
		return ErrReviewerNotAllowed
	}
	_, err = tx.Exec(ctx, `INSERT INTO org_saas_state (org_id, reviewer_allowed) VALUES ($1, true) ON CONFLICT (org_id) DO UPDATE SET reviewer_allowed = true, updated_at = now()`, orgID)
	return err
}

func (s *Store) onlyOrganization(ctx context.Context, q queryRower) (only bool, err error) {
	if s.reviewerOpen {
		return false, nil
	}
	err = q.QueryRow(ctx, `SELECT count(*) = 1 FROM organizations WHERE deleted_at IS NULL`).Scan(&only)
	return only, err
}

// ReviewerAvailable reports whether an organization can choose the installation's reviewer.
func (s *Store) ReviewerAvailable(ctx context.Context, x *ReviewSettings) (bool, error) {
	if x.ReviewerAllowed {
		return true, nil
	}
	return s.onlyOrganization(ctx, s.pool)
}

// Reviewer is a reviewer as it reported itself last.
type Reviewer struct {
	Instance    string
	Version     string
	Tool        string // claude-code, command
	ToolVersion string
	State       string
	LastSeenAt  time.Time
	LastJobAt   *time.Time
	Connected   bool

	TestRequestedAt  *time.Time
	TestFinishedAt   *time.Time
	TestError        string
	TestModel        string
	TestMilliseconds int
}

// Reviewers lists the reviewers of the installation, the one seen last first.
func (s *Store) Reviewers(ctx context.Context) ([]Reviewer, error) {
	now := s.clock()
	rows, err := s.pool.Query(ctx, `SELECT instance, version, tool, tool_version, state, last_seen_at, last_job_at, last_seen_at > $1, test_requested_at, test_finished_at, test_error, test_model,
		test_milliseconds FROM security_reviewers WHERE last_seen_at > $2 ORDER BY last_seen_at DESC, instance`, now.Add(-reviewerGone), now.Add(-reviewerKept))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Reviewer])
}

// ReviewerProblem says why an own reviewer cannot be asked now: "" = it can, ReviewErrNoReviewer = none is connected, otherwise its state.
func (s *Store) ReviewerProblem(ctx context.Context) (string, error) {
	return reviewerProblem(ctx, s.pool, s.clock())
}

func reviewerProblem(ctx context.Context, q queryRower, now time.Time) (string, error) {
	var state string
	err := q.QueryRow(ctx, `SELECT state FROM security_reviewers WHERE last_seen_at > $1 ORDER BY state = 'ready' DESC, state = 'busy_machine' DESC, last_seen_at DESC LIMIT 1`,
		now.Add(-reviewerGone)).Scan(&state)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ReviewErrNoReviewer, nil
	case err != nil:
		return "", err
	case state == ReviewerReady, state == reviewerBusy: // the second one waits a little and then works
		return "", nil
	}
	return state, nil
}

// reviewerReady refuses a request at once that nobody could work on.
func (s *Store) reviewerReady(ctx context.Context, q queryRower, set *ReviewSettings, now time.Time) error {
	if set.Provider != ProviderOwn {
		return nil
	}
	problem, err := reviewerProblem(ctx, q, now)
	switch {
	case err != nil:
		return err
	case problem == ReviewErrNoReviewer:
		return ErrNoReviewer
	case problem != "":
		return ErrReviewerNotReady
	}
	return nil
}

var reviewerWord = regexp.MustCompile(`^[a-z_-]{1,40}$`)

// ReviewerWork is the answer to a reviewer that asks for work.
type ReviewerWork struct {
	// Wanted: some organization chose it. Until then it installs and starts nothing.
	Wanted bool
	Test   bool
	Job    *ReviewJob
}

// ReviewerPoll records that a reviewer is there and gives it the next review, when it can work. A reviewer makes one review at a time: what it
// had when it asks again is lost.
func (s *Store) ReviewerPoll(ctx context.Context, r Reviewer) (*ReviewerWork, error) {
	if r.Instance = oneLine(r.Instance, 90); r.Instance == "" {
		r.Instance = "reviewer"
	}
	if !slices.Contains(ReviewerStates, r.State) {
		r.State = "tool_failed"
	}
	if !reviewerWord.MatchString(r.Tool) {
		r.Tool = ""
	}
	now := s.clock()
	w := &ReviewerWork{}
	if err := s.pool.QueryRow(ctx, `INSERT INTO security_reviewers AS x (instance, version, tool, tool_version, state, last_seen_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (instance) DO UPDATE SET version = $2, tool = $3, tool_version = $4, state = $5, last_seen_at = $6
		RETURNING EXISTS (SELECT 1 FROM security_review_settings y JOIN org_saas_state st ON st.org_id = y.org_id AND st.reviewer_allowed JOIN organizations o ON o.id = y.org_id AND o.deleted_at IS NULL
			WHERE y.provider = 'own' AND y.own_enabled), coalesce(x.test_requested_at > $7 AND (x.test_finished_at IS NULL OR x.test_finished_at < x.test_requested_at), false)`,
		r.Instance, oneLine(r.Version, 60), r.Tool, oneLine(r.ToolVersion, 60), r.State, now, now.Add(-ownQueueTime)).Scan(&w.Wanted, &w.Test); err != nil {
		return nil, err
	}
	owner := reviewerOwner(r.Instance)
	lost, err := s.pool.Query(ctx, `SELECT id::text FROM security_reviews WHERE owner = $1 AND status = 'running' UNION ALL SELECT id::text FROM security_questions WHERE owner = $1 AND status = 'running'`, owner)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(lost, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		j, err := s.OwnReview(ctx, r.Instance, id)
		if errors.Is(err, ErrLeaseLost) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := s.FinishReview(ctx, &j.ReviewJob, ReviewResult{ErrorCode: ReviewErrReviewerGone, Usage: ReviewUsage{Requests: 1}}); err != nil && !errors.Is(err, ErrLeaseLost) {
			return nil, err
		}
	}
	if !w.Wanted || w.Test || r.State != ReviewerReady {
		return w, nil
	}
	// More than one reviewer may work for an organization: each has its own.
	if w.Job, err = s.claimReview(ctx, owner, ProviderOwn, 100); err != nil || w.Job == nil {
		return w, err
	}
	_, err = s.pool.Exec(ctx, `UPDATE security_reviewers SET last_job_at = $2 WHERE instance = $1`, r.Instance, now)
	return w, err
}

const reviewerPrefix = "reviewer:"

func reviewerOwner(instance string) string { return reviewerPrefix + instance }

// RequestReviewerTest asks the connected reviewers to try their tool with a text that holds nothing of the organization.
func (s *Store) RequestReviewerTest(ctx context.Context, orgID string, a Actor) error {
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE security_reviewers SET test_requested_at = $1 WHERE last_seen_at > $2 AND (test_requested_at IS NULL OR test_requested_at < $3)`,
			now, now.Add(-reviewerGone), now.Add(-reviewTestInterval))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			if problem, err := reviewerProblem(ctx, tx, now); err != nil {
				return err
			} else if problem == ReviewErrNoReviewer {
				return ErrNoReviewer
			}
			return ErrReviewTestTooSoon
		}
		b := &pgx.Batch{}
		audit(b, orgID, a, "security.review.test", "security_review", "", map[string]any{"provider": ProviderOwn})
		return tx.SendBatch(ctx, b).Close()
	})
}

// FinishReviewerTest stores how a test ended; code "" = it worked.
func (s *Store) FinishReviewerTest(ctx context.Context, instance, code, model string, took time.Duration) error {
	if code != "" && !reviewerWord.MatchString(code) {
		code = "tool_failed"
	}
	_, err := s.pool.Exec(ctx, `UPDATE security_reviewers SET test_finished_at = $2, test_error = $3, test_model = $4, test_milliseconds = $5 WHERE instance = $1`,
		instance, s.clock(), code, oneLine(Mask(model), 80), min(max(took.Milliseconds(), 0), int64(OwnReviewTime/time.Millisecond)))
	return err
}

// OwnReviewJob is a review between two questions of its reviewer.
type OwnReviewJob struct {
	ReviewJob
	// Session is what the server remembers of it, as SaveOwnStep stored it.
	Session json.RawMessage
	Steps   []ReviewStep
}

// OwnReview returns a running review of a reviewer; ErrLeaseLost when it is not its any more.
func (s *Store) OwnReview(ctx context.Context, instance, id string) (*OwnReviewJob, error) {
	if !validID(id) {
		return nil, ErrLeaseLost
	}
	j := &OwnReviewJob{}
	j.Owner, j.Provider = reviewerOwner(instance), ProviderOwn
	var question *string
	err := s.pool.QueryRow(ctx, `SELECT r.id::text, r.org_id::text, o.tenant_id, r.finding_id, r.automatic, r.model, r.language, r.started_at, r.session, r.question FROM (
			SELECT id, org_id, finding_id::text, automatic, model, language, started_at, session, owner, status, provider, NULL::text AS question FROM security_reviews WHERE id = $1
			UNION ALL SELECT id, org_id, '', false, model, language, started_at, session, owner, status, provider, question FROM security_questions WHERE id = $1) r
		JOIN organizations o ON o.id = r.org_id WHERE r.owner = $2 AND r.status = 'running' AND r.provider = 'own'`, id, j.Owner).
		Scan(&j.ID, &j.OrgID, &j.TenantID, &j.FindingID, &j.Automatic, &j.Model, &j.Language, &j.StartedAt, &j.Session, &question)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrLeaseLost
	}
	if err != nil {
		return nil, err
	}
	if question != nil {
		j.Question = &QuestionJob{Text: *question}
	}
	_, steps, column := j.tables()
	rows, err := s.pool.Query(ctx, `SELECT n, tool, input, '', failed, at FROM `+steps+` WHERE `+column+` = $1 ORDER BY n`, j.ID)
	if err != nil {
		return nil, err
	}
	j.Steps, err = pgx.CollectRows(rows, scanStep)
	return j, err
}

// RenewOwnReview keeps a review; false = the reviewer has to stop.
func (s *Store) RenewOwnReview(ctx context.Context, j *ReviewJob) (bool, error) {
	if s.clock().Sub(j.StartedAt) >= OwnReviewTime {
		return false, nil // the lease ends, and SweepReviews with it the review
	}
	// It does not ask for work while it makes a review.
	if _, err := s.pool.Exec(ctx, `UPDATE security_reviewers SET last_seen_at = $2 WHERE instance = $1`, strings.TrimPrefix(j.Owner, reviewerPrefix), s.clock()); err != nil {
		return false, err
	}
	return s.RenewReview(ctx, j)
}

// SaveOwnStep records what is about to be sent, before it is, and what the server has to remember. Two questions at once cannot get the same
// number: the second one fails.
func (s *Store) SaveOwnStep(ctx context.Context, j *ReviewJob, st ReviewStep, session json.RawMessage) error {
	if st.Input == nil {
		st.Input = map[string]any{}
	}
	table, steps, column := j.tables()
	now := s.clock()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE `+table+` SET checks = $3, session = $4, lease_until = $5 WHERE id = $1 AND owner = $2 AND status = 'running' AND checks = $6`,
			j.ID, j.Owner, st.N, session, now.Add(reviewLease), max(st.N-1, 0))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrLeaseLost
		}
		_, err = tx.Exec(ctx, `INSERT INTO `+steps+` (`+column+`, org_id, n, tool, input, output, failed, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			j.ID, j.OrgID, st.N, st.Tool, st.Input, st.Output, st.Failed, now)
		return err
	})
}

// SaveOwnSession stores what the server has to remember without a step.
func (s *Store) SaveOwnSession(ctx context.Context, j *ReviewJob, session json.RawMessage) error {
	table, _, _ := j.tables()
	_, err := s.pool.Exec(ctx, `UPDATE `+table+` SET session = $3 WHERE id = $1 AND owner = $2 AND status = 'running'`, j.ID, j.Owner, session)
	return err
}

// expireOwnReviews ends what waits for a reviewer that does not come.
func (s *Store) expireOwnReviews(ctx context.Context) error {
	now := s.clock()
	problem, err := reviewerProblem(ctx, s.pool, now)
	if err != nil {
		return err
	}
	wait, code := ownQueueMaxTime, ReviewErrReviewerBusy
	if problem != "" {
		wait, code = ownQueueTime, ReviewErrNoReviewer
	}
	const owner = "expired"
	// Taken first, so that no reviewer that comes back at this moment works on it.
	for _, q := range []string{`UPDATE security_reviews SET status = 'running', owner = $1, started_at = $2, lease_until = $3 WHERE status = 'queued' AND provider = 'own' AND not_before < $4
			RETURNING id::text, org_id::text, finding_id::text, automatic, language, false`,
		`UPDATE security_questions SET status = 'running', owner = $1, started_at = $2, lease_until = $3 WHERE status = 'queued' AND provider = 'own' AND asked_at < $4
			RETURNING id::text, org_id::text, '', false, language, true`} {
		rows, err := s.pool.Query(ctx, q, owner, now, now.Add(reviewLease), now.Add(-wait))
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReviewJob, error) {
			j := ReviewJob{Owner: owner, Provider: ProviderOwn, StartedAt: now}
			question := false
			err := row.Scan(&j.ID, &j.OrgID, &j.FindingID, &j.Automatic, &j.Language, &question)
			if question {
				j.Question = &QuestionJob{}
			}
			return j, err
		})
		if err != nil {
			return err
		}
		for i := range list {
			if err := s.FinishReview(ctx, &list[i], ReviewResult{ErrorCode: code}); err != nil && !errors.Is(err, ErrLeaseLost) {
				return err
			}
		}
	}
	return nil
}
